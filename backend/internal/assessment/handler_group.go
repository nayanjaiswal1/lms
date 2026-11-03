package assessment

import (
	"errors"
	"log/slog"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/httputil"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func writeGroupError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvitationExpired):
		httputil.WriteError(w, http.StatusBadRequest, "This invitation has expired.")
	case errors.Is(err, ErrInvitationAlreadyAccepted):
		httputil.WriteError(w, http.StatusConflict, "This invitation has already been accepted.")
	case errors.Is(err, ErrInvitationAlreadyDeclined):
		httputil.WriteError(w, http.StatusConflict, "This invitation has already been declined.")
	case errors.Is(err, ErrEmailMismatch):
		httputil.WriteError(w, http.StatusForbidden, "This invitation was sent to a different email address.")
	case errors.Is(err, ErrUserNotFound):
		httputil.WriteError(w, http.StatusNotFound, "Please register an account before accepting this invitation.")
	default:
		writeDomainError(w, err)
	}
}

func (h *Handler) AssignGroupCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	var body struct {
		CourseID string `json:"course_id"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if body.CourseID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "course_id is required.")
		return
	}
	if err := h.repo.AssignGroupCourse(r.Context(), claims.OrgID, groupID, body.CourseID, claims.UserID); err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) UnassignGroupCourse(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	courseID := chi.URLParam(r, "courseID")
	if err := h.repo.UnassignGroupCourse(r.Context(), claims.OrgID, groupID, courseID); err != nil {
		writeGroupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListGroupCourses(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	courses, err := h.repo.ListGroupCourses(r.Context(), claims.OrgID, groupID)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"courses": courses})
}

func (h *Handler) BulkInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	var body struct {
		Emails []string `json:"emails"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if len(body.Emails) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "At least one email is required.")
		return
	}
	if len(body.Emails) > 500 {
		httputil.WriteError(w, http.StatusBadRequest, "Maximum 500 emails per request.")
		return
	}
	valid := body.Emails[:0]
	for _, e := range body.Emails {
		if emailPattern.MatchString(e) {
			valid = append(valid, e)
		}
	}
	if len(valid) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "No valid email addresses provided.")
		return
	}
	tokens, err := h.repo.CreateGroupInvitations(r.Context(), claims.OrgID, groupID, claims.UserID, valid, nil)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"invited": len(tokens),
		"tokens":  tokens,
	})
}

func (h *Handler) ListInvitations(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.repo.ListGroupInvitations(r.Context(), claims.OrgID, groupID, p)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

func (h *Handler) RevokeInvitation(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	invID := chi.URLParam(r, "invID")
	if err := h.repo.RevokeInvitation(r.Context(), claims.OrgID, invID); err != nil {
		writeGroupError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ResendInvitation(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	invID := chi.URLParam(r, "invID")
	token, err := h.repo.ResendInvitation(r.Context(), claims.OrgID, invID)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, token)
}

func (h *Handler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var body struct {
		Token string `json:"token"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if body.Token == "" {
		httputil.WriteError(w, http.StatusBadRequest, "token is required.")
		return
	}
	var userEmail string
	if err := h.repo.pool.QueryRow(r.Context(),
		`SELECT email FROM users WHERE id = $1`, claims.UserID,
	).Scan(&userEmail); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not verify your account.")
		return
	}
	groupID, orgID, err := h.repo.AcceptInvitation(r.Context(), body.Token, claims.UserID, userEmail)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	// A check made while the user was not yet a member may have cached an
	// empty permission set for this org.
	if err := h.authzSvc.InvalidateUser(r.Context(), claims.UserID, orgID); err != nil {
		slog.Warn("assessment: accept invitation: invalidate permission cache", "user_id", claims.UserID, "org_id", orgID, "error", err)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"group_id": groupID, "org_id": orgID})
}

func (h *Handler) DeclineInvitation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Token string `json:"token"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}
	if body.Token == "" {
		httputil.WriteError(w, http.StatusBadRequest, "token is required.")
		return
	}
	if err := h.repo.DeclineInvitation(r.Context(), body.Token); err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) PreviewInvitation(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	preview, err := h.repo.GetInvitationPreview(r.Context(), token)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, preview)
}

func (h *Handler) GetGroupProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	progress, err := h.repo.GetGroupProgress(r.Context(), claims.OrgID, groupID)
	if err != nil {
		writeGroupError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"progress": progress})
}
