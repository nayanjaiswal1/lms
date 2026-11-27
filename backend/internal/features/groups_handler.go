package features

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

var writeGroupError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrUnknownFeatureKey: {Status: http.StatusNotFound, Message: "Unknown feature key."},
	ErrGroupNotFound:     {Status: http.StatusNotFound, Message: "Feature group not found."},
	ErrGroupExists:       {Status: http.StatusConflict, Fields: map[string]string{"slug": "A group with this ID already exists."}},
	ErrUserNotFound:      {Status: http.StatusNotFound, Fields: map[string]string{"email": "No active account with that email."}},
	ErrEmailUnverified:   {Status: http.StatusConflict, Fields: map[string]string{"email": "That user has not verified their email yet."}},
}, "Could not update feature groups.")

// ListGroups returns every feature group and the keys a group can hold.
func (h *Handler) ListGroups(w http.ResponseWriter, r *http.Request) {
	groups, keys, err := h.service.ListGroups(r.Context())
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": groups, "available_features": keys})
}

// CreateGroup adds an empty feature group.
func (h *Handler) CreateGroup(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var g Group
	if !httputil.DecodeJSON(w, r, &g) {
		return
	}
	if fields := ValidateGroup(&g); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if err := h.service.CreateGroup(r.Context(), claims.UserID, g); err != nil {
		writeGroupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AddGroupFeature puts a feature into the group's preview.
func (h *Handler) AddGroupFeature(w http.ResponseWriter, r *http.Request) {
	h.setGroupFeature(w, r, true)
}

// RemoveGroupFeature takes a feature out of the group's preview.
func (h *Handler) RemoveGroupFeature(w http.ResponseWriter, r *http.Request) {
	h.setGroupFeature(w, r, false)
}

func (h *Handler) setGroupFeature(w http.ResponseWriter, r *http.Request, assigned bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.SetGroupFeature(r.Context(), claims.UserID, chi.URLParam(r, "slug"), chi.URLParam(r, "key"), assigned); err != nil {
		writeGroupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListGroupMembers returns one page of a group's members.
func (h *Handler) ListGroupMembers(w http.ResponseWriter, r *http.Request) {
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.service.ListGroupMembers(r.Context(), chi.URLParam(r, "slug"), p)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// AddGroupMember adds an existing account to a group by email.
func (h *Handler) AddGroupMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Email string `json:"email"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.service.AddGroupMember(r.Context(), claims.UserID, chi.URLParam(r, "slug"), req.Email); err != nil {
		writeGroupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// RemoveGroupMember takes an account out of a group.
func (h *Handler) RemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	userID := chi.URLParam(r, "userID")
	if _, err := uuid.Parse(userID); err != nil {
		writeGroupError(w, ErrUserNotFound)
		return
	}
	if err := h.service.RemoveGroupMember(r.Context(), claims.UserID, chi.URLParam(r, "slug"), userID); err != nil {
		writeGroupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
