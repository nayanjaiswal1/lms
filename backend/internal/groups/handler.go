package groups

import (
	"net/http"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/storage"
	"github.com/mindforge/backend/internal/validate"
)

// Handler serves the core group API: tree, members, mentors, cover image.
type Handler struct {
	svc   *Service
	store storage.StorageClient
}

// NewHandler builds the core group handler. store backs cover-image uploads.
func NewHandler(svc *Service, store storage.StorageClient) *Handler {
	return &Handler{svc: svc, store: store}
}

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:      {Status: http.StatusNotFound, Message: "Group not found."},
	ErrInvalidParent: {Status: http.StatusUnprocessableEntity, Message: "Parent group not found in this organization."},
	ErrCyclicParent:  {Status: http.StatusConflict, Message: "Cannot move a group under its own descendant."},
}, "Something went wrong. Please try again.")

type groupRequest struct {
	Name        string     `json:"name"`
	ParentID    *string    `json:"parent_id"`
	Description *string    `json:"description"`
	LevelLabel  *string    `json:"level_label"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	MentorID    *string    `json:"mentor_id"`
}

// validate checks the editable fields and returns the cleaned input.
func (req groupRequest) validate() (GroupInput, map[string]string) {
	fields := map[string]string{}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		fields["name"] = "Name is required."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	return GroupInput{Name: name, Description: req.Description, LevelLabel: req.LevelLabel, StartsAt: req.StartsAt, EndsAt: req.EndsAt}, fields
}

// Create handles POST /api/groups.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req groupRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	in, fields := req.validate()
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	g, err := h.svc.Create(r.Context(), claims.OrgID, claims.UserID, req.ParentID, in, req.MentorID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	g.Access = LevelManager.String()
	httputil.WriteJSON(w, http.StatusCreated, g)
}

// List handles GET /api/groups: every group the caller can see.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	manager, err := h.svc.IsManager(r.Context(), claims)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Could not verify access.")
		return
	}
	items, err := h.svc.List(r.Context(), claims.OrgID, claims.UserID, manager)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"groups": items})
}

// ListMine handles GET /api/my/groups.
func (h *Handler) ListMine(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	items, err := h.svc.ListMine(r.Context(), claims.OrgID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"groups": items})
}

// Get handles GET /api/groups/{groupID}: the group, its students and its mentors.
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	id := httputil.URLParam(r, URLParamGroup)
	g, err := h.svc.Get(r.Context(), claims.OrgID, id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	g.Access = LevelFromContext(r.Context()).String()
	all, err := h.svc.ListMembers(r.Context(), claims.OrgID, id, "")
	if err != nil {
		writeDomainError(w, err)
		return
	}
	students, mentors := []Member{}, []Member{}
	for _, m := range all {
		if m.Role == RoleMentor {
			mentors = append(mentors, m)
		} else {
			students = append(students, m)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"group": g, "members": students, "mentors": mentors})
}

// Update handles PATCH /api/groups/{groupID}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req groupRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	in, fields := req.validate()
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	g, err := h.svc.Update(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), in)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	g.Access = LevelManager.String()
	httputil.WriteJSON(w, http.StatusOK, g)
}

// Move handles PUT /api/groups/{groupID}/parent.
func (h *Handler) Move(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		ParentID *string `json:"parent_id"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.svc.Move(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), req.ParentID); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"message": "Group moved."})
}

// Archive handles POST /api/groups/{groupID}/archive.
func (h *Handler) Archive(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.Archive(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup)); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ListMembers handles GET /api/groups/{groupID}/members?role=student|mentor.
func (h *Handler) ListMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	role := httputil.QueryStr(r, "role")
	if role != "" && role != RoleStudent && role != RoleMentor {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"role": "Role must be student or mentor."})
		return
	}
	members, err := h.svc.ListMembers(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), role)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"members": members})
}

// AddMembers handles POST /api/groups/{groupID}/members.
func (h *Handler) AddMembers(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		UserIDs []string `json:"user_ids"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.UserIDs) == 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"user_ids": "Select at least one user."})
		return
	}
	if err := h.svc.AddStudents(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), claims.UserID, req.UserIDs); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// RemoveMember handles DELETE /api/groups/{groupID}/members/{userID}.
func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.RemoveMember(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), httputil.URLParam(r, "userID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// SetMemberRole handles PUT /api/groups/{groupID}/members/{userID}/role.
func (h *Handler) SetMemberRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Role != RoleMentor && req.Role != RoleStudent {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"role": "Role must be student or mentor."})
		return
	}
	if err := h.svc.SetRole(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), httputil.URLParam(r, "userID"), claims.UserID, req.Role); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ListMentors handles GET /api/groups/{groupID}/mentors.
func (h *Handler) ListMentors(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	mentors, err := h.svc.ListMembers(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), RoleMentor)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"mentors": mentors})
}

// AddMentor handles POST /api/groups/{groupID}/mentors.
func (h *Handler) AddMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		UserID string `json:"user_id"`
		IsLead bool   `json:"is_lead"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.UserID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"user_id": "user_id is required."})
		return
	}
	if err := h.svc.AddMentor(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), req.UserID, claims.UserID, req.IsLead); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// RemoveMentor handles DELETE /api/groups/{groupID}/mentors/{userID}.
func (h *Handler) RemoveMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.RemoveMentor(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), httputil.URLParam(r, "userID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
