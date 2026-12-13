package labs

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/courses"
	"github.com/nayanjaiswal1/kit/httputil"
)

type studentTaskView struct {
	TaskID      string `json:"task_id"`
	Position    int    `json:"position"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int    `json:"points"`
	IsOptional  bool   `json:"is_optional"`

	Grader string `json:"grader"`
}

func newStudentTaskView(t TaskSnapshot) studentTaskView {
	grader := t.Grader
	if grader == "" {
		grader = GraderScript
	}
	return studentTaskView{
		TaskID: t.ID, Position: t.Position, Title: t.Title, Description: t.Description,
		Points: t.Points, IsOptional: t.IsOptional, Grader: grader,
	}
}

type labStudentResponse struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	LabType     string  `json:"lab_type"`
	Description *string `json:"description,omitempty"`

	Language       *string `json:"language"`
	MaxDuration    int     `json:"max_duration"`
	MaxResets      int     `json:"max_resets"`
	HintPenaltyPct int     `json:"hint_penalty_pct"`
	IsRequired     bool    `json:"is_required"`

	Layout string `json:"layout"`

	PreviewPort int `json:"preview_port"`

	HasRunScript bool `json:"has_run_script"`

	HasCluster bool              `json:"has_cluster"`
	Tasks      []studentTaskView `json:"tasks"`
}

func newLabStudentResponse(lab *LabDefinition) labStudentResponse {
	return labStudentResponse{
		ID:             lab.ID,
		Title:          lab.Title,
		LabType:        lab.LabType,
		Description:    lab.Description,
		Language:       lab.Language,
		MaxDuration:    lab.MaxDuration,
		MaxResets:      lab.MaxResets,
		HintPenaltyPct: lab.HintPenaltyPct,
		IsRequired:     lab.IsRequired,
		Layout:         lab.WorkspaceLayout,
		PreviewPort:    lab.PreviewPort,
		HasRunScript:   lab.RunScript != nil && strings.TrimSpace(*lab.RunScript) != "",
		HasCluster:     hasKubectl(lab.Environment),
		Tasks:          []studentTaskView{},
	}
}

func BuildStudentPreview(lab *LabDefinition, tasks []TaskSnapshot) any {
	resp := newLabStudentResponse(lab)
	views := make([]studentTaskView, len(tasks))
	for i, t := range tasks {
		views[i] = newStudentTaskView(t)
	}
	resp.Tasks = views
	return resp
}

func (h *Handler) requireLabAccess(w http.ResponseWriter, r *http.Request, claims *auth.Claims, lab *LabDefinition, moduleID *string) bool {
	ok, err := h.repo.CanAccessLab(r.Context(), claims.UserID, claims.OrgID, lab, moduleID)
	if err != nil {
		writeDomainError(w, err)
		return false
	}
	if !ok {
		writeDomainError(w, ErrForbidden)
		return false
	}
	return h.requireModuleUnlocked(w, r, claims, lab, moduleID)
}

func (h *Handler) requireModuleUnlocked(w http.ResponseWriter, r *http.Request, claims *auth.Claims, lab *LabDefinition, moduleID *string) bool {
	if h.service.coursesSvc == nil {
		return true
	}
	if moduleID == nil {
		if lab.Scope == ScopeStandalone {
			return true
		}
		id, err := h.repo.PlacementModuleID(r.Context(), lab.ID, claims.OrgID)
		if err != nil {
			writeDomainError(w, err)
			return false
		}
		if id == "" {
			return true
		}
		moduleID = &id
	}
	_, err := h.service.coursesSvc.CheckModuleAccess(r.Context(), claims.OrgID, claims.UserID, *moduleID)
	var locked courses.ModuleLockedError
	if errors.As(err, &locked) {
		httputil.WriteErrorCodeWithData(w, http.StatusForbidden, "module_locked", "Complete the previous module to unlock this lab.",
			map[string]string{"unlocks_after_module_id": locked.BlockingModuleID})
		return false
	}
	return true
}

func (h *Handler) HandleGetLab(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	labID := chi.URLParam(r, "labID")

	lab, err := h.repo.GetLabForPlacement(r.Context(), labID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if !h.requireLabAccess(w, r, claims, lab, nil) {
		return
	}

	resp := newLabStudentResponse(lab)

	versionID := lab.PublishedVersionID
	if !lab.IsPublished {
		versionID = nil
	}
	if pinned := r.URL.Query().Get("task_version_id"); pinned != "" {
		if _, err := uuid.Parse(pinned); err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "task_version_id must be a UUID")
			return
		}
		ok, err := h.repo.TaskVersionBelongsToLab(r.Context(), pinned, labID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if !ok {
			writeDomainError(w, ErrNotFound)
			return
		}
		versionID = &pinned
	}
	if versionID != nil {
		tasks, err := h.repo.GetPublishedVersion(r.Context(), *versionID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		views := make([]studentTaskView, len(tasks))
		for i, t := range tasks {
			views[i] = newStudentTaskView(t)
		}
		resp.Tasks = views
	}

	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) HandleGetLabByModule(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	moduleID := chi.URLParam(r, "moduleID")

	lab, err := h.repo.GetLabByModuleID(r.Context(), moduleID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if !h.requireLabAccess(w, r, claims, lab, &moduleID) {
		return
	}

	resp := newLabStudentResponse(lab)

	if lab.IsPublished && lab.PublishedVersionID != nil {
		tasks, err := h.repo.GetPublishedVersion(r.Context(), *lab.PublishedVersionID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		views := make([]studentTaskView, len(tasks))
		for i, t := range tasks {
			views[i] = newStudentTaskView(t)
		}
		resp.Tasks = views
	}

	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) HandleStartSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	labID := chi.URLParam(r, "labID")

	idempotencyKey := r.Header.Get("Idempotency-Key")

	var body struct {
		ModuleID string `json:"module_id"`
	}
	if !httputil.DecodeJSONAllowEmpty(w, r, &body) {
		return
	}

	startLab, err := h.repo.GetLabForPlacement(r.Context(), labID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	var moduleID *string
	if body.ModuleID != "" {
		placed, err := h.repo.GetLabByModuleID(r.Context(), body.ModuleID, claims.OrgID)
		if err != nil || placed.ID != labID {
			httputil.WriteError(w, http.StatusUnprocessableEntity, "module_id does not link to this lab.")
			return
		}
		moduleID = &body.ModuleID
	}
	if !h.requireLabAccess(w, r, claims, startLab, moduleID) {
		return
	}

	session, err := h.service.StartSession(r.Context(), labID, claims.UserID, claims.OrgID, false, idempotencyKey, moduleID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusAccepted, session)
}

func (h *Handler) HandleListActiveSessions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}

	sessions, err := h.service.ListActiveSessions(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, sessions)
}

func (h *Handler) HandleGetSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	session, completions, err := h.service.GetSession(r.Context(), sessionID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	resp := map[string]any{
		"session":          session,
		"task_completions": completions,
	}

	if session.VariantKey != nil {
		key, payload, ok, err := h.service.SessionKindPayload(r.Context(), session)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if ok {
			resp[key] = payload

			mode, err := h.service.DebugUIFor(r.Context(), session.OrgID)
			if err != nil {
				writeDomainError(w, err)
				return
			}
			resp["lab_ui"] = mode
		}
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) HandleSessionEvents(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	if _, err := h.repo.GetSession(r.Context(), sessionID, claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}

	h.service.WaitForReadiness(r.Context(), w, sessionID)
}

func (h *Handler) HandleMintWSToken(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	token, err := h.service.MintWSToken(r.Context(), sessionID, claims.UserID, h.jwtSecret, h.jwtIssuer)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]string{"session_token": token})
}

func (h *Handler) HandleVerifyTask(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")
	taskID := chi.URLParam(r, "taskID")

	var body struct {
		Code string `json:"code"`
	}
	if !httputil.DecodeJSON(w, r, &body) {
		return
	}

	session, err := h.repo.GetSession(r.Context(), sessionID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	lab, err := h.repo.GetLabForSession(r.Context(), session)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if lab.LabType == LabTypeCode && body.Code == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Write some code before you run it.")
		return
	}

	result, err := h.service.VerifyTask(r.Context(), sessionID, taskID, claims.UserID, body.Code)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) HandleHint(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")
	taskID := chi.URLParam(r, "taskID")

	result, err := h.service.RequestHint(r.Context(), sessionID, taskID, claims.UserID, r.Header.Get("Idempotency-Key"))
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, result)
}

func (h *Handler) HandleResetSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	session, completions, err := h.service.ResetSession(r.Context(), sessionID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"session":          session,
		"task_completions": completions,
	})
}

func (h *Handler) HandleEndSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	if err := h.service.EndSession(r.Context(), sessionID, claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
