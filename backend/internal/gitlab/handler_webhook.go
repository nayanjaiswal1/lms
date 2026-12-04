package gitlab

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/nayanjaiswal1/kit/httputil"
)

type webhookEnvelope struct {
	Project struct {
		ID int64 `json:"id"`
	} `json:"project"`
}

const maxWebhookBodyBytes = 5 << 20

func (h *Handler) Webhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Could not read request body.")
		return
	}

	var env webhookEnvelope
	if jsonErr := json.Unmarshal(body, &env); jsonErr != nil || env.Project.ID == 0 {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ignored"})
		return
	}

	eventType := r.Header.Get("X-Gitlab-Event")
	eventUUID := r.Header.Get("X-Gitlab-Event-UUID")
	if eventType == "" || eventUUID == "" {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ignored"})
		return
	}
	token := r.Header.Get("X-Gitlab-Token")

	err = h.service.HandleWebhook(r.Context(), env.Project.ID, eventType, eventUUID, token, body)
	if err != nil {
		if errors.Is(err, ErrInvalidWebhookToken) {
			httputil.WriteError(w, http.StatusUnauthorized, "Invalid webhook token.")
			return
		}

		httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "error"})
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
