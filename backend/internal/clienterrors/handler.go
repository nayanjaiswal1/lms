package clienterrors

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/opsalert"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	MaxBodyBytes = 8 << 10

	maxMessage = 300
	maxStack   = 2000
	maxField   = 128
	maxRoute   = 200

	AlertType = "ops.client_error"

	alertRule = "client.error"

	alertsPerHour = 10
)

type Report struct {
	Message string `json:"message"`
	Stack   string `json:"stack"`
	Digest  string `json:"digest"`
	Route   string `json:"route"`
	Release string `json:"release"`
}

type Alerter interface {
	Rule(ctx context.Context, handler string) (opsalert.Rule, error)
	NotifyPlatformAdmins(ctx context.Context, alert opsalert.Alert) error
}

type Allower interface {
	Allow(ctx context.Context, key string, max int, window time.Duration) (bool, time.Duration)
}

type Handler struct {
	alerts  Alerter
	limiter Allower
	log     *slog.Logger
}

func NewHandler(alerts Alerter, limiter Allower) *Handler {
	return &Handler{
		alerts:  alerts,
		limiter: limiter,
		log:     slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
}

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

	secretRe = regexp.MustCompile(`[A-Za-z0-9_+/=-]{24,}`)

	queryRe  = regexp.MustCompile(`\?[^\s"')]*`)
	uuidRe   = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	idSegRe  = regexp.MustCompile(`/\d+(/|$)`)
	digestRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

	minifiedReactRe = regexp.MustCompile(`Minified React error #(\d+); visit \S+ for the full message or use the non-minified dev environment for full errors and additional helpful warnings\.?`)
)

var reactErrorMeaning = map[string]string{
	"185": "maximum update depth exceeded: a component keeps setting state while rendering",
	"300": "rendered fewer hooks than expected",
	"310": "rendered more hooks than during the previous render",
	"418": "hydration mismatch: the server HTML did not match the first client render",
}

func describeReactErrors(s string) string {
	return minifiedReactRe.ReplaceAllStringFunc(s, func(m string) string {
		code := minifiedReactRe.FindStringSubmatch(m)[1]
		if meaning, ok := reactErrorMeaning[code]; ok {
			return "React error #" + code + " (" + meaning + ")"
		}
		return "React error #" + code
	})
}

func Scrub(s string, max int) string {
	s = queryRe.ReplaceAllString(s, "")
	s = emailRe.ReplaceAllString(s, "[email]")
	s = uuidRe.ReplaceAllString(s, "[id]")
	s = secretRe.ReplaceAllString(s, "[redacted]")
	return truncate(s, max)
}

func truncate(s string, max int) string {
	s = strings.ToValidUTF8(s, "")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

func scrubRoute(s string) string {
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	s = uuidRe.ReplaceAllString(s, ":id")
	for idSegRe.MatchString(s) {
		s = idSegRe.ReplaceAllString(s, "/:id$1")
	}
	return truncate(s, maxRoute)
}

func Clean(r Report) (Report, bool) {
	out := Report{
		Message: Scrub(describeReactErrors(strings.TrimSpace(r.Message)), maxMessage),
		Stack:   Scrub(describeReactErrors(r.Stack), maxStack),
		Route:   scrubRoute(strings.TrimSpace(r.Route)),
		Release: truncate(Scrub(strings.TrimSpace(r.Release), maxField), maxField),
	}
	if d := strings.TrimSpace(r.Digest); digestRe.MatchString(d) {
		out.Digest = d
	}
	return out, out.Message != ""
}

func (r Report) Fingerprint() string {
	sum := sha256.Sum256([]byte(r.Route + "\x00" + r.Message))
	return hex.EncodeToString(sum[:8])
}

func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
	var in Report
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	rep, ok := Clean(in)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "message is required.")
		return
	}
	h.log.ErrorContext(r.Context(), "client_error",
		"event", "client_error",
		"request_id", chimw.GetReqID(r.Context()),
		"digest", rep.Digest,
		"route", rep.Route,
		"release", rep.Release,
		"message", rep.Message,
		"stack", rep.Stack,
		"fingerprint", rep.Fingerprint(),
	)
	h.alert(r.Context(), rep)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) alert(ctx context.Context, rep Report) {
	rule, err := h.alerts.Rule(ctx, alertRule)
	if err != nil {
		slog.ErrorContext(ctx, "clienterrors: load alert rule", "error", err)
		return
	}
	if !rule.Enabled {
		return
	}
	if ok, _ := h.limiter.Allow(ctx, "clienterr:alert", alertsPerHour, time.Hour); !ok {
		return
	}
	priority := notifications.PriorityNormal
	switch rule.Severity {
	case opsalert.SeverityHigh:
		priority = notifications.PriorityHigh
	case opsalert.SeverityLow:
		priority = notifications.PriorityLow
	}
	window := int64(rule.DedupeWindowMinutes) * 60
	alert := opsalert.Alert{
		Type:      AlertType,
		Title:     "Browser error on " + rep.Route,
		Body:      rep.Message + "\nRef: " + rep.Digest + "  Release: " + rep.Release,
		LinkURL:   "/platform",
		DedupeKey: fmt.Sprintf("clienterr:%s:%d", rep.Fingerprint(), time.Now().Unix()/window),
		Priority:  priority,
		AlsoEmail: rule.Severity == opsalert.SeverityHigh,
	}
	if err := h.alerts.NotifyPlatformAdmins(ctx, alert); err != nil {
		slog.ErrorContext(ctx, "clienterrors: alert failed", "error", err)
	}
}
