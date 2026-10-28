package gitlab

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/httputil"
)

type createAssignmentRequest struct {
	CourseID            *string `json:"course_id"`
	LabID               *string `json:"lab_id"`
	Title               string  `json:"title"`
	Slug                string  `json:"slug"`
	Description         *string `json:"description"`
	TemplateProjectID   *int64  `json:"template_project_id"`
	TemplateProjectPath *string `json:"template_project_path"`
	// InstallationID pins this assignment to one of the org's GitLab pool
	// entries instead of following the org default — rejected by the service
	// (ErrOverrideNotAllowed, surfaced as 403) unless the org's
	// gitlab_org_config.allow_project_override is true.
	InstallationID       *string    `json:"installation_id"`
	Visibility           string     `json:"visibility"`
	RequiredApprovals    *int       `json:"required_approvals"`
	ProtectDefaultBranch *bool      `json:"protect_default_branch"`
	DefaultBranch        *string    `json:"default_branch"`
	StartsAt             *time.Time `json:"starts_at"`
	DueAt                *time.Time `json:"due_at"`
}

// CreateAssignment handles POST /api/groups/{groupID}/projects. The route's
// RequireAccess(LevelMentor) guard has already proven the group is in the
// caller's org and that they mentor it (or manage groups).
func (h *Handler) CreateAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	var req createAssignmentRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	if req.Visibility == "" {
		req.Visibility = VisibilityPrivate
	}

	fields := map[string]string{}
	if strings.TrimSpace(req.Title) == "" {
		fields["title"] = "A title is required."
	}
	if strings.TrimSpace(req.Slug) == "" {
		fields["slug"] = "A slug is required."
	}
	if req.Visibility != VisibilityPrivate && req.Visibility != VisibilityInternal {
		fields["visibility"] = "visibility must be 'private' or 'internal'."
	}
	if req.TemplateProjectID == nil && (req.TemplateProjectPath == nil || strings.TrimSpace(*req.TemplateProjectPath) == "") {
		fields["template_project_path"] = "A template project ID or path is required."
	}
	if req.DueAt != nil && req.StartsAt != nil && !req.DueAt.After(*req.StartsAt) {
		fields["due_at"] = "due_at must be after starts_at."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	requiredApprovals := 1
	if req.RequiredApprovals != nil {
		requiredApprovals = *req.RequiredApprovals
	}
	protectDefault := true
	if req.ProtectDefaultBranch != nil {
		protectDefault = *req.ProtectDefaultBranch
	}
	defaultBranch := "main"
	if req.DefaultBranch != nil && strings.TrimSpace(*req.DefaultBranch) != "" {
		defaultBranch = *req.DefaultBranch
	}

	assignment, err := h.service.CreateAssignment(r.Context(), claims.OrgID, claims.UserID, ProjectAssignment{
		GroupID:              &groupID,
		CourseID:             req.CourseID,
		LabID:                req.LabID,
		Title:                req.Title,
		Slug:                 req.Slug,
		Description:          req.Description,
		TemplateProjectID:    req.TemplateProjectID,
		TemplateProjectPath:  req.TemplateProjectPath,
		InstallationID:       req.InstallationID,
		Visibility:           req.Visibility,
		RequiredApprovals:    requiredApprovals,
		ProtectDefaultBranch: protectDefault,
		DefaultBranch:        defaultBranch,
		StartsAt:             req.StartsAt,
		DueAt:                req.DueAt,
	})
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, assignment)
}

// ListAssignments handles GET /api/group-projects?group_id=... — the org-wide
// list narrowed to what the caller may see (see Service.ListAssignments).
func (h *Handler) ListAssignments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var groupID *string
	if v := r.URL.Query().Get("group_id"); v != "" {
		groupID = &v
	}
	assignments, err := h.service.ListAssignments(r.Context(), claims, groupID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignments)
}

// ListGroupAssignments handles GET /api/groups/{groupID}/projects — the
// projects of the group and its subtree. The route's RequireAccess guard has
// already checked the caller's access to the group.
func (h *Handler) ListGroupAssignments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	groupID := chi.URLParam(r, groups.URLParamGroup)
	assignments, err := h.service.ListGroupAssignments(r.Context(), claims.OrgID, groupID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignments)
}

// GetAssignment handles GET /api/group-projects/{projectID}.
func (h *Handler) GetAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	assignment, err := h.service.GetAssignment(r.Context(), claims.OrgID, chi.URLParam(r, "projectID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignment)
}

// UpdateAssignment handles PATCH /api/group-projects/{projectID}.
func (h *Handler) UpdateAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	assignmentID := chi.URLParam(r, "projectID")
	var patch AssignmentPatch
	if !httputil.DecodeJSON(w, r, &patch) {
		return
	}
	if patch.Visibility != nil && *patch.Visibility != VisibilityPrivate && *patch.Visibility != VisibilityInternal {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"visibility": "visibility must be 'private' or 'internal'."})
		return
	}
	assignment, err := h.service.UpdateAssignment(r.Context(), claims.OrgID, assignmentID, patch)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignment)
}

type setAssignmentInstallationRequest struct {
	InstallationID *string `json:"installation_id"`
}

// SetAssignmentInstallation handles PUT /api/group-projects/{projectID}/installation —
// pins (installation_id set) or clears (installation_id omitted/null,
// reverting to the org default) which GitLab pool entry this assignment's
// teams provision against. A dedicated action rather than a field on the
// generic PATCH above — see ProjectAssignment.InstallationID's own doc
// comment for why.
func (h *Handler) SetAssignmentInstallation(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req setAssignmentInstallationRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	assignment, err := h.service.SetAssignmentInstallation(r.Context(), claims.OrgID, chi.URLParam(r, "projectID"), req.InstallationID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignment)
}

// DeleteAssignment handles DELETE /api/group-projects/{projectID}.
// Only draft assignments can be deleted this way — see Repo.DeleteAssignment's
// own doc comment for why a published one returns 409 instead.
func (h *Handler) DeleteAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteAssignment(r.Context(), claims.OrgID, chi.URLParam(r, "projectID")); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PublishAssignment handles POST /api/group-projects/{projectID}/publish
// — transitions draft -> active and kicks off real GitLab provisioning for
// every team already created under it.
func (h *Handler) PublishAssignment(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	assignment, err := h.service.PublishAssignment(r.Context(), claims.OrgID, chi.URLParam(r, "projectID"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignment)
}

// TemplateSync handles POST /api/group-projects/{projectID}/template-sync
// — instructor-triggered (Batch 6), opens a cross-fork merge request from
// the template's default branch into every ready team's fork.
func (h *Handler) TemplateSync(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.service.RequestTemplateSync(r.Context(), claims.OrgID, chi.URLParam(r, "projectID")); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusAccepted, map[string]string{"message": "Template sync started."})
}
