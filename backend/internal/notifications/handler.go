package notifications

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

const defaultListLimit = 50

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func claimsOrUnauthorized(w http.ResponseWriter, r *http.Request) (userID string, ok bool) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return "", false
	}
	return claims.UserID, true
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	notifs, err := h.service.List(r.Context(), userID, defaultListLimit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load notifications.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ListView{Notifications: notifs})
}

func (h *Handler) UnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	count, err := h.service.UnreadCount(r.Context(), userID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not load unread count.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, UnreadCountView{UnreadCount: count})
}

func (h *Handler) MarkRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "Notification not found.")
		return
	}
	if err := h.service.MarkRead(r.Context(), userID, id.String()); err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Notification not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Could not mark notification read.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Notification marked read."})
}

func (h *Handler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	if err := h.service.MarkAllRead(r.Context(), userID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not mark notifications read.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "All notifications marked read."})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "Notification not found.")
		return
	}
	if err := h.service.Delete(r.Context(), userID, id.String()); err != nil {
		if errors.Is(err, ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "Notification not found.")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "Could not delete notification.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Notification deleted."})
}

func (h *Handler) ClearAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	if err := h.service.ClearAll(r.Context(), userID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not clear notifications.")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "All notifications cleared."})
}

func (h *Handler) PushConfig(w http.ResponseWriter, r *http.Request) {
	if _, ok := claimsOrUnauthorized(w, r); !ok {
		return
	}
	key := h.service.PushPublicKey()
	httputil.WriteJSON(w, http.StatusOK, PushConfigView{Enabled: key != "", PublicKey: key})
}

func (h *Handler) SavePushSubscription(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	if h.service.PushPublicKey() == "" {
		httputil.WriteError(w, http.StatusNotFound, "Push notifications are not available.")
		return
	}
	var in PushSubscriptionInput
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	if err := in.Validate(); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid push subscription.")
		return
	}
	userAgent := r.UserAgent()
	if len(userAgent) > 500 {
		userAgent = userAgent[:500]
	}
	if err := h.service.SavePushSubscription(r.Context(), userID, in, userAgent); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not save push subscription.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeletePushSubscription(w http.ResponseWriter, r *http.Request) {
	userID, ok := claimsOrUnauthorized(w, r)
	if !ok {
		return
	}
	var in PushEndpointInput
	if !httputil.DecodeJSON(w, r, &in) {
		return
	}
	if err := validEndpoint(in.Endpoint); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "Invalid push subscription.")
		return
	}
	if err := h.service.DeletePushSubscription(r.Context(), userID, in.Endpoint); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not remove push subscription.")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
