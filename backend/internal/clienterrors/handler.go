// Package clienterrors receives browser-side crash reports from the Next.js
// error boundaries. Reports are written as one structured JSON log line (the
// cluster's Alloy/Loki pipeline collects stdout) and raise a deduplicated,
// globally capped alert to platform admins. Payloads are scrubbed of
// identifiers before they are logged.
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
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/opsalert"
)

const (
	// MaxBodyBytes bounds a report; the router applies it before decoding.
	MaxBodyBytes = 8 << 10

	maxMessage = 300
	maxStack   = 2000
	maxField   = 128
	maxRoute   = 200

	// AlertType is the notification type of the ops alert.
	AlertType = "ops.client_error"
	// alertRule is the ops_alert_rules key; absent a row it uses the '*' default.
	alertRule = "client.error"
	// alertsPerHour caps alerts across all fingerprints, so a flood of distinct
	// errors (or crafted payloads) cannot fill admins' inboxes.
	alertsPerHour = 10
)

// Report is the request body. Only these fields are accepted.
type Report struct {
	Message string `json:"message"`
	Stack   string `json:"stack"`
	Digest  string `json:"digest"`
	Route   string `json:"route"`
	Release string `json:"release"`
}

// Alerter raises the ops alert (implemented by *opsalert.Service).
type Alerter interface {
	Rule(ctx context.Context, handler string) (opsalert.Rule, error)
	NotifyPlatformAdmins(ctx context.Context, alert opsalert.Alert) error
}

// Allower is the shared sliding-window limiter (implemented by *ratelimit.Limiter).
type Allower interface {
	Allow(ctx context.Context, key string, max int, window time.Duration) (bool, time.Duration)
}

// Handler serves POST /api/client-errors.
type Handler struct {
	alerts  Alerter
	limiter Allower
	log     *slog.Logger
}

// NewHandler builds the handler. Reports always go to a JSON logger on stdout,
// whatever format the rest of the process logs in, so Loki can parse the fields.
func NewHandler(alerts Alerter, limiter Allower) *Handler {
	return &Handler{
		alerts:  alerts,
		limiter: limiter,
		log:     slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
}

var (
	emailRe = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	// Long opaque runs: JWTs, API keys, session ids, hex/base64 blobs.
	secretRe = regexp.MustCompile(`[A-Za-z0-9_+/=-]{24,}`)
	// Anything after "?" up to whitespace/quote: query strings in URLs.
	queryRe  = regexp.MustCompile(`\?[^\s"')]*`)
	uuidRe   = regexp.MustCompile(`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
	idSegRe  = regexp.MustCompile(`/\d+(/|$)`)
	digestRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
)

// Scrub removes e-mail addresses, query strings, UUIDs and long opaque tokens
// from free text, then cuts it to max runes.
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

// scrubRoute keeps only the path of a route and replaces id-like segments, so
// /courses/<uuid>/lessons/42 groups as /courses/:id/lessons/:id.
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

// Clean validates and scrubs r. ok is false when the report has no message.
func Clean(r Report) (Report, bool) {
	out := Report{
		Message: Scrub(strings.TrimSpace(r.Message), maxMessage),
		Stack:   Scrub(r.Stack, maxStack),
		Route:   scrubRoute(strings.TrimSpace(r.Route)),
		Release: truncate(Scrub(strings.TrimSpace(r.Release), maxField), maxField),
	}
	if d := strings.TrimSpace(r.Digest); digestRe.MatchString(d) {
		out.Digest = d
	}
	return out, out.Message != ""
}

// Fingerprint groups equal errors for alert dedupe: same route and message.
func (r Report) Fingerprint() string {
	sum := sha256.Sum256([]byte(r.Route + "\x00" + r.Message))
	return hex.EncodeToString(sum[:8])
}

// Submit handles POST /api/client-errors. It is public (errors happen signed
// out too); the router rate-limits it per client IP and caps the body.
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

// alert never fails the request: the report is already logged.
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
