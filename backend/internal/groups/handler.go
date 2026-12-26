package groups

import (
	"net/http"
	"strings"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/orgstorage"
	"github.com/mindforge/backend/internal/validate"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/storage"
)

type Handler struct {
	svc   *Service
	store storage.StorageClient
	quota *orgstorage.Ledger
}

func NewHandler(svc *Service, store storage.StorageClient, quota *orgstorage.Ledger) *Handler {
	return &Handler{svc: svc, store: store, quota: quota}
}

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:       {Status: http.StatusNotFound, Message: "Group not found."},
	ErrParentArchived: {Status: http.StatusConflict, Message: "Restore the group above this one first."},
	ErrInvalidParent:  {Status: http.StatusUnprocessableEntity, Message: "Parent group not found in this organization."},
	ErrCyclicParent:   {Status: http.StatusConflict, Message: "Cannot move a group under its own descendant."},
	ErrGroupFull:      {Status: http.StatusConflict, Message: "Every student seat in this group is taken."},
	ErrLeadProtected:  {Status: http.StatusForbidden, Message: "Only a group manager can change or remove the group lead."},
}, "Something went wrong. Please try again.")

type groupRequest struct {
	Name        string     `json:"name"`
	ParentID    *string    `json:"parent_id"`
	Description *string    `json:"description"`
	LevelLabel  *string    `json:"level_label"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	MentorID    *string    `json:"mentor_id"`
	MaxMembers  *int       `json:"max_members"`
}

func (req groupRequest) validate() (GroupInput, map[string]string) {
	fields := map[string]string{}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		fields["name"] = "Name is required."
	}
	validate.CheckRange(req.StartsAt, req.EndsAt, fields)
	if req.MaxMembers != nil && *req.MaxMembers < 1 {
		fields["max_members"] = "Capacity must be at least 1, or empty for no limit."
	}
	return GroupInput{Name: name, Description: req.Description, LevelLabel: req.LevelLabel, StartsAt: req.StartsAt, EndsAt: req.EndsAt, MaxMembers: req.MaxMembers}, fields
}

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
	status := httputil.QueryStr(r, "status")
	if status == "" {
		status = StatusActive
	}
	if status != StatusActive && status != StatusArchived {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"status": "Status must be active or archived."})
		return
	}
	items, err := h.svc.List(r.Context(), claims.OrgID, claims.UserID, manager, status)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"groups": items})
}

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
	g.Access = LevelFromContext(r.Context()).String()
	httputil.WriteJSON(w, http.StatusOK, g)
}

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

func (h *Handler) Restore(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.Restore(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup)); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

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
	res, err := h.svc.AddStudents(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), claims.UserID, req.UserIDs)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) ListWaitlist(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	entries, err := h.svc.ListWaitlist(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"waitlist": entries})
}

func (h *Handler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.RemoveMember(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), httputil.URLParam(r, "userID"), belowManager(r)); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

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
	if err := h.svc.SetRole(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), httputil.URLParam(r, "userID"), claims.UserID, req.Role, belowManager(r)); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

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
	if req.IsLead && belowManager(r) {
		writeDomainError(w, ErrLeadProtected)
		return
	}
	if err := h.svc.AddMentor(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), req.UserID, claims.UserID, req.IsLead); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *Handler) RemoveMentor(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.RemoveMentor(r.Context(), claims.OrgID, httputil.URLParam(r, URLParamGroup), httputil.URLParam(r, "userID"), belowManager(r)); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func belowManager(r *http.Request) bool {
	return LevelFromContext(r.Context()) < LevelManager
}
