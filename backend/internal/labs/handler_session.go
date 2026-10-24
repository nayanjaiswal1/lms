package labs

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/httputil"
)

// ─── Student-safe view types ─────────────────────────────────────────────────

// studentTaskView strips secrets (verification_script, hint_context,
// explanation_context) from a TaskSnapshot before sending it to students.
type studentTaskView struct {
	TaskID      string `json:"task_id"`
	Position    int    `json:"position"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Points      int    `json:"points"`
	IsOptional  bool   `json:"is_optional"`
	// Grader is "script" (Check button) or "writeup_review" (submitted for
	// review, no hints) — lets the UI treat a write-up task differently.
	Grader string `json:"grader"`
}

// newStudentTaskView projects a TaskSnapshot to its student-safe view.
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

// labStudentResponse is the shape returned by HandleGetLab.
type labStudentResponse struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	LabType     string  `json:"lab_type"`
	Description *string `json:"description,omitempty"`
	// Language is the authoritative language for "code" type labs; nil for
	// other lab types. The frontend locks its editor/dropdown to this value
	// instead of letting the student pick a language independent of what the
	// task's verification script actually expects.
	Language       *string `json:"language"`
	MaxDuration    int     `json:"max_duration"`
	MaxResets      int     `json:"max_resets"`
	HintPenaltyPct int     `json:"hint_penalty_pct"`
	IsRequired     bool    `json:"is_required"`
	// Layout selects the student workspace arrangement: "split" or "console".
	// See LabDefinition.WorkspaceLayout.
	Layout string `json:"layout"`
	// PreviewPort is the container port of the lab's running app; 0 = the
	// workspace shows no live preview pane. See LabDefinition.PreviewPort.
	PreviewPort int `json:"preview_port"`
	// HasRunScript tells the workspace whether to show a Run button (sandbox
	// labs). The script body itself never crosses the wire — students only
	// ever see its output via POST /sessions/:id/run.
	HasRunScript bool `json:"has_run_script"`
	// HasCluster tells the workspace whether this lab's environment image
	// bundles kubectl/a cluster (see hasKubectl) — gates the Resources tab
	// and the file editor's Validate button, both meaningless on a plain
	// container. The environment image string itself is never exposed to
	// students (see LabDefinition.Environment), only this derived boolean.
	HasCluster bool              `json:"has_cluster"`
	Tasks      []studentTaskView `json:"tasks"`
}

// newLabStudentResponse builds the student-safe lab view shared by
// HandleGetLab and HandleGetLabByModule.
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

// BuildStudentPreview returns the same student-safe lab projection
// (labStudentResponse + studentTaskView) that HandleGetLab/HandleGetLabByModule
// serve, for library.Service's GET /api/library/lab/{id}/preview — a lab
// looks identical whether reached through a course placement or the library
// picker. tasks may be nil/empty (unpublished lab, or a playground lab with
// no tasks by design).
func BuildStudentPreview(lab *LabDefinition, tasks []TaskSnapshot) any {
	resp := newLabStudentResponse(lab)
	views := make([]studentTaskView, len(tasks))
	for i, t := range tasks {
		views[i] = newStudentTaskView(t)
	}
	resp.Tasks = views
	return resp
}

// ─── Handlers ────────────────────────────────────────────────────────────────

// requireLabAccess writes a 403/500 and returns false unless the caller may
// open lab (see Repo.CanAccessLab).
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

// requireModuleUnlocked applies the course's enforce_sequential gate to the
// module placing lab: the caller's module_id, or for a course lab started
// without one, the lab's own placement. Enrollment is already settled by
// CanAccessLab, so only a lock verdict blocks here.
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

// HandleGetLab returns lab metadata and a student-safe task list.
//
//	GET /api/labs/{labID}
func (h *Handler) HandleGetLab(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	labID := chi.URLParam(r, "labID")

	lab, err := h.repo.GetLab(r.Context(), labID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if !h.requireLabAccess(w, r, claims, lab, nil) {
		return
	}

	resp := newLabStudentResponse(lab)

	// A session is pinned to the task version it started on; its pages ask for that
	// version so a later republish does not orphan the session's completions.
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

// HandleGetLabByModule returns the published lab linked to a course module.
//
//	GET /api/modules/{moduleID}/lab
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

// HandleStartSession starts (or resumes) a lab session for the authenticated user.
//
//	POST /api/labs/{labID}/sessions
//
// Idempotency-Key is optional and passed through verbatim — StartSession only
// treats it as a cache hit while the cached session is still non-terminal
// (see StartSession's own doc comment). No default key is synthesized here:
// a synthesized userID-labID key previously meant ANY repeat start click
// within 10 minutes of a session ending would resurrect the dead, terminal
// session instead of starting a fresh one. Real double-submit protection
// against a still-active session is already handled by StartSession's
// active-session lookup and the DB's own unique index — the header exists
// for genuine client-retry idempotency, not as an implicit key.
func (h *Handler) HandleStartSession(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	labID := chi.URLParam(r, "labID")

	idempotencyKey := r.Header.Get("Idempotency-Key")

	// Body is optional — ModuleLabClient sends {"module_id"} when launching
	// from a course placement; the standalone /labs/[labId] page and library
	// "try" sends no body at all.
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
		// Confirm this module placement actually links to the lab the caller
		// is starting — rejects a mismatched/stale module_id instead of
		// silently recording a session against the wrong placement.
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

// HandleListActiveSessions returns the authenticated user's currently active
// lab sessions (provisioning/running/paused) across all labs.
//
//	GET /api/labs/sessions/active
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

// HandleGetSession returns a session and its task completion records.
//
//	GET /api/labs/sessions/{sessionID}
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
	// Pluggable lab kinds contribute their own student-safe workspace block
	// (e.g. "debug": {brief, ide_port, app_ports}) keyed by kind name — only
	// once the container is up, and never root cause/fix/rubric/bundles.
	if session.VariantKey != nil {
		key, payload, ok, err := h.service.SessionKindPayload(r.Context(), session)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if ok {
			resp[key] = payload
			// The org's workspace mode is resolved here, server-side, so the
			// client never has to guess which debug workspace to mount.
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

// HandleSessionEvents streams Server-Sent Events for container readiness.
//
//	GET /api/labs/sessions/{sessionID}/events
func (h *Handler) HandleSessionEvents(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sessionID := chi.URLParam(r, "sessionID")

	// IDOR check: ensure the session belongs to this user.
	if _, err := h.repo.GetSession(r.Context(), sessionID, claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}

	h.service.WaitForReadiness(r.Context(), w, sessionID)
}

// HandleMintWSToken issues a short-lived JWT for the in-browser terminal WebSocket.
//
//	POST /api/labs/sessions/{sessionID}/ws-token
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

// HandleVerifyTask runs the task's verification harness and records the
// result. Code-type labs run the student's submitted code through Piston,
// executed under the lab's own `language` column — never a client-supplied
// value, since that previously let a stale/mismatched frontend language
// setting run a task's verification script under the wrong interpreter.
// Terminal/guided/playground labs run the verification script inside the
// session's Docker container and ignore the request body entirely.
//
//	POST /api/labs/sessions/{sessionID}/tasks/{taskID}/verify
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

	// code is only required for code-type labs — look up the lab type via the
	// session before enforcing that. IDOR is enforced by GetSession itself
	// (user_id must match the caller).
	session, err := h.repo.GetSession(r.Context(), sessionID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	lab, err := h.repo.GetLab(r.Context(), session.LabID, claims.OrgID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if lab.LabType == LabTypeCode && body.Code == "" {
		httputil.WriteError(w, http.StatusBadRequest, "code is required.")
		return
	}

	result, err := h.service.VerifyTask(r.Context(), sessionID, taskID, claims.UserID, body.Code)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, result)
}

// HandleHint serves the generic lab hint endpoint (docs/labs.md "AI
// Integration" § Hint System). IDOR is enforced inside Service.RequestHint
// via GetSession(sessionID, userID) — same as every other session-scoped
// handler in this file.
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

// HandleResetSession clears all task completions and zeroes the score,
// consuming one of the session's allowed resets.
//
//	POST /api/labs/sessions/{sessionID}/reset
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

// HandleEndSession terminates an active session and resolves its final status.
//
//	POST /api/labs/sessions/{sessionID}/end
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
