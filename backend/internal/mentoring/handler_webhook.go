package mentoring

import (
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mindforge/backend/internal/payments"
	"github.com/nayanjaiswal1/kit/httputil"
)

const maxWebhookBodyBytes = 1 << 20

func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Could not read request body.")
		return
	}

	provider := chi.URLParam(r, "provider")
	if err := h.service.HandleWebhook(r.Context(), provider, body, r.Header); err != nil {
		switch {
		case errors.Is(err, payments.ErrUnknownProvider):
			httputil.WriteError(w, http.StatusNotFound, "Unknown payment provider.")
		case errors.Is(err, payments.ErrInvalidSignature):
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid webhook signature.")
		default:

			httputil.WriteError(w, http.StatusInternalServerError, "Webhook processing failed.")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
