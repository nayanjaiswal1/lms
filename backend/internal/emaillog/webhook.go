package emaillog

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/httputil"
)

const (
	providerBrevo   = "brevo"
	maxWebhookBytes = 64 << 10
)

// WebhookHandler ingests Brevo's transactional email webhooks. Brevo does not
// sign its payloads; it sends a header we configure, so the secret is compared
// in constant time against "Authorization: Bearer <secret>". With no secret
// configured the endpoint refuses everything instead of accepting unauthenticated
// events that could suppress arbitrary addresses.
type WebhookHandler struct {
	log    *Log
	secret string
}

// NewWebhookHandler returns the handler; secret is config.BrevoWebhookSecret.
func NewWebhookHandler(log *Log, secret string) *WebhookHandler {
	return &WebhookHandler{log: log, secret: secret}
}

// RegisterPublicRoutes mounts the endpoint outside the session/CSRF group: the
// provider is the caller and the secret is its credential.
func (h *WebhookHandler) RegisterPublicRoutes(r chi.Router) {
	r.Post("/api/webhooks/email/brevo", h.brevo)
}

// brevoPayload is the part of Brevo's event body we use.
type brevoPayload struct {
	Event     string `json:"event"`
	Email     string `json:"email"`
	MessageID string `json:"message-id"`
	TsEvent   int64  `json:"ts_event"`
	TsEpoch   int64  `json:"ts_epoch"`
	Ts        int64  `json:"ts"`
	Reason    string `json:"reason"`
}

// mapBrevoEvent normalizes Brevo's event names (snake_case in the webhook body,
// camelCase in newer docs) to ours; "" means the event is not one we act on
// (opens, clicks, deferrals, requests).
func mapBrevoEvent(name string) string {
	switch strings.ReplaceAll(strings.ToLower(name), "_", "") {
	case "delivered":
		return EventDelivered
	case "hardbounce", "invalidemail", "blocked":
		return EventHardBounce
	case "softbounce":
		return EventSoftBounce
	case "spam", "complaint":
		return EventComplaint
	}
	return ""
}

func (h *WebhookHandler) authorized(r *http.Request) bool {
	got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	return subtle.ConstantTimeCompare([]byte(got), []byte(h.secret)) == 1
}

func (h *WebhookHandler) brevo(w http.ResponseWriter, r *http.Request) {
	if h.secret == "" {
		httputil.WriteError(w, http.StatusServiceUnavailable, "Email webhooks are not configured.")
		return
	}
	if !h.authorized(r) {
		httputil.WriteError(w, http.StatusUnauthorized, "Invalid webhook credentials.")
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBytes))
	if err != nil {
		httputil.WriteError(w, http.StatusRequestEntityTooLarge, "Request body too large.")
		return
	}
	var p brevoPayload
	if err := json.Unmarshal(body, &p); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Malformed event.")
		return
	}
	evType := mapBrevoEvent(p.Event)
	if evType == "" {
		w.WriteHeader(http.StatusOK) // not an event we act on: acknowledge so Brevo does not retry
		return
	}
	if p.Email == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Event has no recipient.")
		return
	}
	ts := p.TsEvent
	if ts == 0 {
		ts = p.TsEpoch
	}
	if ts == 0 {
		ts = p.Ts
	}
	// Brevo's numeric "id" is not a stable per-event key; message + event + time is.
	eventID := p.MessageID + "|" + strings.ToLower(p.Event) + "|" + strconv.FormatInt(ts, 10)
	if p.MessageID == "" {
		eventID = Normalize(p.Email) + "|" + strings.ToLower(p.Event) + "|" + strconv.FormatInt(ts, 10)
	}
	out, err := h.log.ApplyEvent(r.Context(), Event{
		Provider: providerBrevo, EventID: eventID, Type: evType,
		Email: p.Email, MessageID: p.MessageID, Reason: p.Reason,
	})
	if err != nil {
		slog.ErrorContext(r.Context(), "emaillog: apply webhook event", "event", p.Event, "error", err)
		httputil.WriteError(w, http.StatusInternalServerError, "Could not record the event.")
		return
	}
	slog.InfoContext(r.Context(), "emaillog: webhook event", "event", evType, "duplicate", out.Duplicate,
		"advanced", out.Advanced, "suppressed", out.Suppressed)
	w.WriteHeader(http.StatusOK)
}
