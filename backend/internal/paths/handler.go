package paths

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
)

type Handler struct {
	repo    *Repo
	service *Service
	guests  GuestForgetter
	buddies *Buddies
	journal *entries.Repo
}

// GuestForgetter drops a guest's anonymous community-stats row once they import their progress into an
// account (presence.Service).
type GuestForgetter interface {
	ForgetGuest(ctx context.Context, kind, subjectID, signedID string) error
}

// SetGuestForgetter wires the presence service; without it an import simply leaves the guest row to expire.
func (h *Handler) SetGuestForgetter(g GuestForgetter) { h.guests = g }

func NewHandler(pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Handler {
	repo := NewRepo(pool)
	return &Handler{repo: repo, service: NewService(repo, pool, jobsRegistry), buddies: NewBuddies(pool, notifications.NewService(pool, jobsRegistry)), journal: entries.NewRepo(pool)}
}

// maxDiscoverPageSize caps the Discover gallery page size.
const maxDiscoverPageSize = 50

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:         {Status: http.StatusNotFound, Message: "Not found."},
	ErrScheduleComplete: {Status: http.StatusConflict, Message: "Every revision step is already done."},
	ErrNoRevision:       {Status: http.StatusConflict, Message: "Revision is switched off for this problem."},
	ErrReviewDate:       {Status: http.StatusUnprocessableEntity, Message: "That date can't be in the future or before the previous step."},

	ErrGeneratedPath:      {Status: http.StatusBadRequest, Message: "This isn't available for generated paths."},
	ErrNotReady:           {Status: http.StatusConflict, Message: "This path isn't ready yet."},
	ErrAlreadyGenerating:  {Status: http.StatusConflict, Message: "This path is already generating."},
	ErrNotBehind:          {Status: http.StatusConflict, Message: "This path is on track, so there is nothing to re-plan."},
	ErrNotPaused:          {Status: http.StatusConflict, Message: "This path isn't waiting on a day."},
	ErrNotActive:          {Status: http.StatusConflict, Message: "Only active paths can be re-planned."},
	ErrInvalidGoal:        {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"goal_description": "goal_description is required."}},
	jobs.ErrQuotaExceeded: {Status: http.StatusTooManyRequests, Message: "Too many background jobs are queued for your organization. Please try again shortly."},
	ErrGenerationLimit:    {Status: http.StatusTooManyRequests, Message: "You've reached today's limit for roadmap generations. Please try again tomorrow."},
	ErrBuddyTransition:    {Status: http.StatusConflict, Message: "That isn't possible in the invite's current state."},
	ErrBuddyInvite:        {Status: http.StatusNotFound, Message: "This invite isn't valid."},
	ErrBuddyLimit:         {Status: http.StatusConflict, Message: "You have reached the study buddy limit for this path."},
	ErrBuddyExists:        {Status: http.StatusConflict, Message: "You are already paired on this path."},
	ErrGroupExists:        {Status: http.StatusConflict, Message: "A group with that name already exists here."},
	ErrGenerationBusy:     {Status: http.StatusConflict, Message: "Another generation is starting. Please try again in a moment."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

// requireOwner answers 403 (or the domain error) and returns false unless userID owns pathID.
func (h *Handler) requireOwner(w http.ResponseWriter, r *http.Request, userID, pathID string) bool {
	isOwner, err := h.repo.IsOwner(r.Context(), userID, pathID)
	if err != nil {
		writeDomainError(w, err)
		return false
	}
	if !isOwner {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return false
	}
	return true
}

// ListAnonymousPaths handles GET /api/paths/catalog: the public system lists, no authentication.
func (h *Handler) ListAnonymousPaths(w http.ResponseWriter, r *http.Request) {
	paths, err := h.repo.ListAnonymousPaths(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, paths)
}

// ListPublicPaths handles GET /api/paths/public.
func (h *Handler) ListPublicPaths(w http.ResponseWriter, r *http.Request) {
	paths, err := h.repo.ListPublicPaths(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, paths)
}

// GetPathItems handles GET /api/paths/:slug/items. It is mounted with optional auth (see
// RegisterOptionalAuthRoutes): an anonymous caller may only read a path published to Discover or a public system list;
// a signed-in caller reads what they track plus published paths (read-only, nothing of the
// owner's progress). A path that isn't the caller's and isn't published is 404, never 403.
func (h *Handler) GetPathItems(w http.ResponseWriter, r *http.Request) {
	var userID string
	if claims, ok := auth.GetClaims(r.Context()); ok {
		userID = claims.UserID
	}
	path, err := h.repo.GetPathBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	hasAccess := false
	if userID != "" || (path.IsPublic) {
		if hasAccess, err = h.repo.UserHasAccess(r.Context(), userID, path.ID); err != nil {
			writeDomainError(w, err)
			return
		}
	}
	if !hasAccess {
		switch {
		case userID == "":
			httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		default:
			httputil.WriteError(w, http.StatusNotFound, "Not found.")
		}
		return
	}

	items, err := h.repo.ListItemsWithProgress(r.Context(), path.ID, userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	resp := PathItemsResponse{Path: path, Items: items, RevisionIntervals: DefaultRevisionIntervals()}
	if userID != "" {
		settings, err := h.repo.GetPathSettings(r.Context(), userID, path.ID)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		resp.RevisionIntervals = settings.RevisionIntervals
	}
	if userID != "" {
		if err = h.repo.fillDay(r.Context(), &resp.Path, userID); err != nil {
			writeDomainError(w, err)
			return
		}
	}
	resp.Path.ItemCount = len(items)
	for _, it := range items {
		if it.Status == "done" {
			resp.Path.SolvedCount++
		}
	}
	resp.Path.applyPace(time.Now())
	if path.CreatedBy == nil || *path.CreatedBy != userID {
		resp.Path.redactForReader()
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

// ListUserPaths handles GET /api/user/paths; generated paths carry pace.
func (h *Handler) ListUserPaths(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	paths, err := h.repo.ListUserPaths(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, paths)
}

// CreatePath handles POST /api/paths.
func (h *Handler) CreatePath(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CreatePathRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"name": "name is required.",
		})
		return
	}
	if req.DurationDays != nil && (*req.DurationDays < 0 || *req.DurationDays > maxDurationDays) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"duration_days": "duration must be between 0 and 1095 days.",
		})
		return
	}
	if fields := validateIcons(req.Icon, nil); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	res, err := h.repo.CreatePathUnique(r.Context(), claims.UserID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	status := http.StatusCreated
	if !res.Created {
		status = http.StatusOK
	}
	httputil.WriteJSON(w, status, res)
}

// GetPathPreview handles GET /api/paths/:slug — minimal metadata for the
// share/join flow, visible to any authenticated user.
func (h *Handler) GetPathPreview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	slug := chi.URLParam(r, "slug")

	preview, err := h.repo.GetPathPreview(r.Context(), claims.UserID, slug)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, preview)
}

// UpdatePath handles PATCH /api/paths/:id (name, description; roadmaps also status and is_public).
func (h *Handler) UpdatePath(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")

	if !h.requireOwner(w, r, claims.UserID, pathID) {
		return
	}

	var req UpdatePathRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name != nil && *req.Name == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"name": "name cannot be empty.",
		})
		return
	}

	if req.Status != nil && *req.Status != StatusActive && *req.Status != StatusArchived {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"status": "status must be one of: active, archived.",
		})
		return
	}

	if req.DurationDays != nil && (*req.DurationDays < 0 || *req.DurationDays > maxDurationDays) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"duration_days": "duration must be between 0 and 1095 days.",
		})
		return
	}
	if fields := validateIcons(req.Icon, req.GroupIcons); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	if req.SkillLevel != nil && *req.SkillLevel != "" && !slices.Contains(validSkillLevels, *req.SkillLevel) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"skill_level": "skill_level must be one of: beginner, intermediate, advanced.",
		})
		return
	}
	if req.TargetRole != nil && utf8.RuneCountInString(*req.TargetRole) > maxItemTitleLen {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"target_role": fmt.Sprintf("target_role must be %d characters or fewer.", maxItemTitleLen),
		})
		return
	}

	if _, err := h.repo.UpdatePath(r.Context(), pathID, req); err != nil {
		writeDomainError(w, err)
		return
	}
	path, err := h.repo.GetPath(r.Context(), pathID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, path)
}

// DeletePath handles DELETE /api/paths/:id.
func (h *Handler) DeletePath(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")

	if !h.requireOwner(w, r, claims.UserID, pathID) {
		return
	}

	if err := h.repo.DeletePath(r.Context(), pathID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CombinePaths handles POST /api/paths/combine.
func (h *Handler) CombinePaths(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CombinePathsRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"name": "name is required.",
		})
		return
	}
	if len(req.PathIDs) < 1 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"path_ids": "select at least one path.",
		})
		return
	}

	for _, id := range req.PathIDs {
		hasAccess, err := h.repo.UserHasAccess(r.Context(), claims.UserID, id)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		if !hasAccess {
			httputil.WriteError(w, http.StatusForbidden, "Access denied.")
			return
		}
	}

	path, err := h.repo.CombinePaths(r.Context(), claims.UserID, Slugify(req.Name), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, path)
}

// AddItem handles POST /api/paths/:id/items.
func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")

	if !h.requireOwner(w, r, claims.UserID, pathID) {
		return
	}

	var req AddItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := ValidateAddItem(req); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	item, err := h.repo.AddItem(r.Context(), pathID, "", req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, item)
}

// Item field limits; the frontend mirrors them in PATH_ITEM_LIMITS.
const (
	maxItemTitleLen    = 200
	maxItemCueLen      = 200
	maxItemCategoryLen = 100
	maxItemSkillLen    = 60
	maxItemDescLen     = 2000
	maxItemMinutes     = 1440
)

var validDifficulties = []string{"easy", "medium", "hard"}

// ValidateItemFields is the one check for the fields AddItem and UpdateItem share (the HTTP handlers and the
// MCP tools), run before any DB call.
// A nil argument is "not being set" (title is nil on a partial update); it returns field -> message.
func ValidateItemFields(title, difficulty, externalURL, cue, category, description *string, dayOffset, minutes *int) map[string]string {
	fields := map[string]string{}
	if title != nil {
		switch n := utf8.RuneCountInString(strings.TrimSpace(*title)); {
		case n == 0:
			fields["title"] = "title is required."
		case utf8.RuneCountInString(*title) > maxItemTitleLen:
			fields["title"] = fmt.Sprintf("title must be %d characters or fewer.", maxItemTitleLen)
		}
	}
	if difficulty != nil && !slices.Contains(validDifficulties, *difficulty) {
		fields["difficulty"] = "difficulty must be one of: easy, medium, hard."
	}
	if externalURL != nil && *externalURL != "" {
		if u, err := url.Parse(*externalURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			fields["external_url"] = "external_url must start with http:// or https://."
		}
	}
	if cue != nil && utf8.RuneCountInString(*cue) > maxItemCueLen {
		fields["cue_text"] = fmt.Sprintf("cue_text must be %d characters or fewer.", maxItemCueLen)
	}
	if category != nil && utf8.RuneCountInString(*category) > maxItemCategoryLen {
		fields["category"] = fmt.Sprintf("category must be %d characters or fewer.", maxItemCategoryLen)
	}
	if description != nil && utf8.RuneCountInString(*description) > maxItemDescLen {
		fields["description"] = fmt.Sprintf("description must be %d characters or fewer.", maxItemDescLen)
	}
	if dayOffset != nil && (*dayOffset < 0 || *dayOffset > maxDurationDays) {
		fields["day_offset"] = fmt.Sprintf("day_offset must be between 0 and %d.", maxDurationDays)
	}
	if minutes != nil && (*minutes < 1 || *minutes > maxItemMinutes) {
		fields["estimated_minutes"] = fmt.Sprintf("estimated_minutes must be between 1 and %d.", maxItemMinutes)
	}
	return fields
}

// ValidateAddItem checks every field of a new item (HTTP handler and MCP bulk add); it returns field -> message.
func ValidateAddItem(req AddItemRequest) map[string]string {
	fields := ValidateItemFields(&req.Title, req.Difficulty, req.ExternalURL, req.CueText, req.Category, req.Description, req.DayOffset, req.EstimatedMinutes)
	validateItemPlacement(fields, req.ItemType, req.GroupPath)
	if req.Skill != nil && utf8.RuneCountInString(*req.Skill) > maxItemSkillLen {
		fields["skill"] = "skill is too long."
	}
	return fields
}

// ValidateUpdateItem checks the fields an item update sets (HTTP handler and MCP bulk update); it returns field -> message.
func ValidateUpdateItem(req UpdateItemRequest) map[string]string {
	fields := ValidateItemFields(req.Title, req.Difficulty, req.ExternalURL.Value, req.CueText.Value, req.Category, req.Description, req.DayOffset.Value, req.EstimatedMinutes.Value)
	validateItemPlacement(fields, req.ItemType, req.GroupPath)
	return fields
}

// validateItemPlacement adds to fields the errors of an item's type and group (phase, milestone).
func validateItemPlacement(fields map[string]string, itemType *string, groupPath *[]string) {
	if itemType != nil && !validItemTypes[*itemType] {
		fields["item_type"] = "item_type must be one of: course, lab, dsa_problem, project, reading, quiz."
	}
	if groupPath == nil {
		return
	}
	if len(*groupPath) > 2 {
		fields["group_path"] = "group_path holds at most a phase and a milestone."
		return
	}
	for _, g := range *groupPath {
		if strings.TrimSpace(g) == "" || strings.Contains(g, "/") || utf8.RuneCountInString(g) > maxItemTitleLen {
			fields["group_path"] = fmt.Sprintf("group names must be 1 to %d characters and contain no \"/\".", maxItemTitleLen)
			return
		}
	}
}

// SetStart handles PATCH /api/paths/:id/start — the caller's own start date; 404 when they don't track the path.
func (h *Handler) SetStart(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req SetStartRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if _, err := time.Parse(time.DateOnly, req.StartedOn); err != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"started_on": "started_on must be a date as YYYY-MM-DD.",
		})
		return
	}
	pathID := chi.URLParam(r, "id")
	if err := h.repo.SetStartedOn(r.Context(), claims.UserID, pathID, req.StartedOn); err != nil {
		writeDomainError(w, err)
		return
	}
	path, err := h.repo.GetPath(r.Context(), pathID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, path)
}

// AdvancePath handles POST /api/paths/:id/advance — the caller leaves the day their path is paused on and gets
// the refreshed plan; 409 when the path is not paused, 404 when they don't track it.
func (h *Handler) AdvancePath(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	plan, err := h.repo.AdvancePath(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, plan)
}

// UpdateItem handles PATCH /api/paths/:id/items/:itemId.
func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	itemID := chi.URLParam(r, "itemID")

	if !h.requireOwner(w, r, claims.UserID, pathID) {
		return
	}

	var req UpdateItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := ValidateUpdateItem(req); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	item, err := h.repo.UpdateItem(r.Context(), pathID, itemID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// DeleteItem handles DELETE /api/paths/:id/items/:itemId.
func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	itemID := chi.URLParam(r, "itemID")

	if !h.requireOwner(w, r, claims.UserID, pathID) {
		return
	}

	if err := h.repo.DeleteItem(r.Context(), pathID, itemID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Subscribe handles POST /api/paths/:id/subscribe.
func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")

	if err := h.repo.Subscribe(r.Context(), claims.UserID, pathID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Unsubscribe handles DELETE /api/paths/:id/subscribe.
func (h *Handler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")

	if err := h.repo.Unsubscribe(r.Context(), claims.UserID, pathID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

const maxImportBytes = 10 << 20 // 10MB

// ImportExcel handles POST /api/paths/import/excel — a multipart .xlsx
// upload. Parses only; nothing is persisted until the client later submits
// the path with these rows as custom items.
func (h *Handler) ImportExcel(w http.ResponseWriter, r *http.Request) {
	if _, ok := auth.RequireClaims(w, r); !ok {
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxImportBytes+1)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httputil.WriteMultipartParseError(w, err, "Import file must be under 10 MB.")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "An .xlsx file is required.")
		return
	}
	defer file.Close()

	items, err := ParsePathExcel(file)
	if err != nil {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Could not read the uploaded file: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// reviewTarget reads the path_id every revision-history endpoint needs to
// resolve the schedule, answering 422 when it is missing.
func reviewTarget(w http.ResponseWriter, pathID string) bool {
	if pathID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"path_id": "path_id is required to resolve the revision schedule.",
		})
		return false
	}
	return true
}

// RecordReview handles POST /api/progress/{topic_tag}/reviews — "I revised
// this": records a dated revision (default today) of an already-solved
// problem and dates the next step per the given path's schedule.
func (h *Handler) RecordReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req RecordReviewRequest
	if !httputil.DecodeJSON(w, r, &req) || !reviewTarget(w, req.PathID) {
		return
	}
	if req.ReviewedAt != nil && req.ReviewedAt.IsZero() {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reviewed_at": "reviewed_at must be a timestamp."})
		return
	}
	item, err := h.repo.RecordReview(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), req.PathID, req.ReviewedAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// UpdateReviewDate handles PATCH /api/progress/{topic_tag}/reviews/{review_no}
// — correct the date of one revision already made.
func (h *Handler) UpdateReviewDate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	reviewNo, err := strconv.Atoi(chi.URLParam(r, "review_no"))
	if err != nil || reviewNo < 1 {
		httputil.WriteError(w, http.StatusNotFound, "Not found.")
		return
	}
	var req ReviewDateRequest
	if !httputil.DecodeJSON(w, r, &req) || !reviewTarget(w, req.PathID) {
		return
	}
	if req.ReviewedAt.IsZero() {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reviewed_at": "reviewed_at is required."})
		return
	}
	item, err := h.repo.UpdateReviewDate(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), req.PathID, reviewNo, req.ReviewedAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// UndoLastReview handles DELETE /api/progress/{topic_tag}/reviews/last?path_id=.
func (h *Handler) UndoLastReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !reviewTarget(w, r.URL.Query().Get("path_id")) {
		return
	}
	item, err := h.repo.UndoLastReview(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), r.URL.Query().Get("path_id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// ResetReviews handles DELETE /api/progress/{topic_tag}/reviews?path_id= —
// clears the revision history and restarts the schedule from the solve date.
func (h *Handler) ResetReviews(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !reviewTarget(w, r.URL.Query().Get("path_id")) {
		return
	}
	item, err := h.repo.ResetReviews(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), r.URL.Query().Get("path_id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// GetPathSettings handles GET /api/paths/settings?path_id=...
func (h *Handler) GetPathSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := r.URL.Query().Get("path_id")
	if pathID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"path_id": "path_id is required.",
		})
		return
	}

	settings, err := h.repo.GetPathSettings(r.Context(), claims.UserID, pathID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, settings)
}

// UpdatePathSettings handles PUT /api/paths/settings.
func (h *Handler) UpdatePathSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req UpdatePathSettingsRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	fieldErrors := map[string]string{}
	if req.PathID == "" {
		fieldErrors["path_id"] = "path_id is required."
	}
	if err := ValidateIntervals(req.RevisionIntervals); err != nil {
		fieldErrors["revision_intervals"] = err.Error()
	}
	if len(fieldErrors) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fieldErrors)
		return
	}

	settings, err := h.repo.UpsertPathSettings(r.Context(), claims.UserID, req.PathID, req.RevisionIntervals)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, settings)
}

// maxProgressNotesBytes caps a topic note (TipTap JSON).
const maxProgressNotesBytes = 100 << 10

var validProgressStatuses = map[string]bool{"todo": true, "done": true, "revisit": true}

// PatchProgress handles PATCH /api/progress/{topic_tag} — a partial update of
// the caller's progress on one topic (shared by every path that tracks it):
// any of status, revision_at, notes, starred, no_revision. Marking "done" without an
// explicit revision_at, or switching no_revision off, needs path_id, whose
// schedule dates the next revision; revision_at alone reschedules a done/revisit item.
func (h *Handler) PatchProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req ProgressPatchRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if req.Status == nil && req.RevisionAt == nil && req.Notes == nil && req.Starred == nil && req.NoRevision == nil {
		fields["status"] = "provide at least one of status, revision_at, notes, starred, no_revision."
	}
	if req.Status != nil && !validProgressStatuses[*req.Status] {
		fields["status"] = "status must be one of: todo, done, revisit."
	}
	if req.Notes != nil && (!json.Valid(*req.Notes) || len(*req.Notes) > maxProgressNotesBytes) {
		fields["notes"] = "notes must be valid JSON of at most 100 KB."
	}
	if req.RevisionAt != nil && req.RevisionAt.IsZero() {
		fields["revision_at"] = "revision_at must be a timestamp."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}

	needsSchedule := (req.Status != nil && *req.Status == "done" && req.RevisionAt == nil) ||
		(req.NoRevision != nil && !*req.NoRevision)
	if needsSchedule && !reviewTarget(w, req.PathID) {
		return
	}
	patch := ProgressPatch{
		Status: req.Status, PathID: req.PathID, RevisionAt: req.RevisionAt,
		Notes: req.Notes, Starred: req.Starred, NoRevision: req.NoRevision,
	}

	item, err := h.repo.PatchProgress(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), patch)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// bulkLimits caps one bulk request: updates (problems), ops per problem and ops overall.
type bulkLimits struct{ updates, opsPerTopic, ops int }

var (
	// a few seconds of clicking, never a bulk edit of a whole path
	clickLimits = bulkLimits{updates: 100, opsPerTopic: 50, ops: 300}
	// a restored backup: every problem of a sheet in one transaction
	importLimits = bulkLimits{updates: 2000, opsPerTopic: 50, ops: 20000}
)

// validateBulk checks the shape of a bulk request (each op carries the fields its type needs); the first
// problem found is returned as a field-error map, empty when the request is well formed.
func validateBulk(req BulkProgressRequest, lim bulkLimits) map[string]string {
	fail := func(field, msg string) map[string]string { return map[string]string{field: msg} }
	if req.PathID == "" {
		return fail("path_id", "path_id is required to resolve the revision schedule.")
	}
	if len(req.GuestID) > 128 {
		return fail("guest_id", "guest_id is too long.")
	}
	if len(req.Updates) == 0 || len(req.Updates) > lim.updates {
		return fail("updates", fmt.Sprintf("send between 1 and %d updates.", lim.updates))
	}
	total := 0
	for i, u := range req.Updates {
		at := fmt.Sprintf("updates[%d]", i)
		if u.TopicTag == "" {
			return fail(at+".topic_tag", "topic_tag is required.")
		}
		if len(u.Ops) == 0 || len(u.Ops) > lim.opsPerTopic {
			return fail(at+".ops", fmt.Sprintf("send between 1 and %d ops per problem.", lim.opsPerTopic))
		}
		total += len(u.Ops)
		for j, op := range u.Ops {
			if msg := validateOp(op); msg != "" {
				return fail(fmt.Sprintf("%s.ops[%d]", at, j), msg)
			}
		}
	}
	if total > lim.ops {
		return fail("updates", fmt.Sprintf("at most %d ops per request.", lim.ops))
	}
	return nil
}

func validateOp(op ProgressOp) string {
	switch op.Type {
	case OpStatus:
		if op.Status == nil || !validProgressStatuses[*op.Status] {
			return "status must be one of: todo, done, revisit."
		}
	case OpStarred:
		if op.Starred == nil {
			return "starred is required."
		}
	case OpNoRevision:
		if op.NoRevision == nil {
			return "no_revision is required."
		}
	case OpRevisionAt:
		if op.RevisionAt == nil || op.RevisionAt.IsZero() {
			return "revision_at must be a timestamp."
		}
	case OpSolvedAt:
		if op.SolvedAt == nil || op.SolvedAt.IsZero() {
			return "solved_at must be a timestamp."
		}
	case OpReviewAdd:
		if op.ReviewedAt != nil && op.ReviewedAt.IsZero() {
			return "reviewed_at must be a timestamp."
		}
	case OpReviewDate:
		if op.ReviewNo < 1 || op.ReviewedAt == nil || op.ReviewedAt.IsZero() {
			return "review_no (1 or more) and reviewed_at are required."
		}
	case OpReviewUndo, OpReviewReset:
	default:
		return fmt.Sprintf("unknown op type %q.", op.Type)
	}
	return ""
}

// BulkProgress handles POST /api/progress/bulk — many progress changes (status, star, revisions...) to many
// problems, applied in order in one transaction. It is what the path page's debounced save sends, so a burst
// of clicks costs one request and lands all or nothing.
func (h *Handler) BulkProgress(w http.ResponseWriter, r *http.Request) {
	h.serveBulk(w, r, "", clickLimits)
}

// ImportProgress handles POST /api/paths/:id/progress/import — a restored backup: the same body as the bulk
// endpoint, with limits sized for a whole sheet, applied in one transaction.
func (h *Handler) ImportProgress(w http.ResponseWriter, r *http.Request) {
	h.serveBulk(w, r, chi.URLParam(r, "id"), importLimits)
}

// serveBulk applies a bulk request under lim; a non-empty pathID overrides the one in the body.
func (h *Handler) serveBulk(w http.ResponseWriter, r *http.Request, pathID string, lim bulkLimits) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req BulkProgressRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if pathID != "" {
		req.PathID = pathID
	}
	if fields := validateBulk(req, lim); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	items, err := h.repo.BulkProgress(r.Context(), claims.UserID, req.PathID, req.Updates)
	if err != nil {
		var bulkErr *BulkError
		if errors.As(err, &bulkErr) {
			// name the problem whose change failed, so the page can tell the user which one
			for sentinel, spec := range domainErrors {
				if errors.Is(bulkErr.Err, sentinel) {
					httputil.WriteError(w, spec.Status, fmt.Sprintf("%s (%s)", spec.Message, bulkErr.TopicTag))
					return
				}
			}
		}
		writeDomainError(w, err)
		return
	}
	// Best effort: the import already succeeded, and the guest row expires on its own if this fails.
	if req.GuestID != "" && h.guests != nil {
		if err := h.guests.ForgetGuest(r.Context(), PresenceKind, req.PathID, req.GuestID); err != nil {
			slog.WarnContext(r.Context(), "paths: forget guest after import failed", "error", err)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, BulkProgressResponse{Items: items})
}

// ResetPathProgress handles POST /api/paths/:id/progress/reset — resets the caller's progress on this sheet: wipes the problems that
// belong to this sheet and hides the shared ones on it only (see Repo.ResetPathProgress).
func (h *Handler) ResetPathProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	kept, err := h.repo.ResetPathProgress(r.Context(), claims.UserID, pathID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, ResetProgressResponse{KeptShared: kept})
}

// GetPathPreferences handles GET /api/paths/preferences — the caller's saved view and grouping (null = never chosen).
func (h *Handler) GetPathPreferences(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	prefs, err := h.repo.GetPathPreferences(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, prefs)
}

// UpdatePathPreferences handles PUT /api/paths/preferences — saves the fields sent, keeps the rest.
func (h *Handler) UpdatePathPreferences(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req UpdatePathPreferencesRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if req.View == nil && req.GroupBy == nil && req.IndexView == nil && req.DismissNotice == nil && req.ShowBuddies == nil {
		fields["view"] = "send view, group_by, index_view, show_buddies and/or dismiss_notice."
	}
	if req.DismissNotice != nil && !PathNotices[*req.DismissNotice] {
		fields["dismiss_notice"] = "dismiss_notice must name a path notice."
	}
	if req.View != nil && !validPathViews[*req.View] {
		fields["view"] = "view must be one of: list, table."
	}
	if req.GroupBy != nil && !validPathGroupBy.MatchString(*req.GroupBy) {
		fields["group_by"] = "group_by must be none, topic, difficulty or meta:<key>."
	}
	if req.IndexView != nil && !validIndexViews[*req.IndexView] {
		fields["index_view"] = "index_view must be one of: cards, sheet."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	prefs, err := h.repo.UpsertPathPreferences(r.Context(), claims.UserID, req.View, req.GroupBy, req.IndexView, req.DismissNotice, req.ShowBuddies)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, prefs)
}

// Generate handles POST /api/paths/generate — creates a roadmap shell (status generating) and enqueues the AI job.
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req GenerateRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := validateGenerateRequest(req); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	path, err := h.service.Generate(r.Context(), claims.UserID, orgIDPtr(claims), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, path)
}

// Generate request limits; the frontend mirrors them in ROADMAP_LIMITS.
const (
	maxGoalLen      = 2000
	maxRoleLen      = 200
	maxFocusAreas   = 20
	maxFocusAreaLen = 100
	minTimeframe    = 1
)

var validSkillLevels = []string{"beginner", "intermediate", "advanced"}

// validateGenerateRequest checks the generate body before any DB or AI call; it returns field -> message.
func validateGenerateRequest(req GenerateRequest) map[string]string {
	fields := map[string]string{}
	if n := utf8.RuneCountInString(strings.TrimSpace(req.GoalDescription)); n == 0 {
		fields["goal_description"] = "goal_description is required."
	} else if n > maxGoalLen {
		fields["goal_description"] = fmt.Sprintf("goal_description must be %d characters or fewer.", maxGoalLen)
	}
	if utf8.RuneCountInString(req.Title) > maxItemTitleLen {
		fields["title"] = fmt.Sprintf("title must be %d characters or fewer.", maxItemTitleLen)
	}
	if utf8.RuneCountInString(req.TargetRole) > maxRoleLen {
		fields["target_role"] = fmt.Sprintf("target_role must be %d characters or fewer.", maxRoleLen)
	}
	if req.SkillLevel != "" && !slices.Contains(validSkillLevels, req.SkillLevel) {
		fields["skill_level"] = "skill_level must be one of: beginner, intermediate, advanced."
	}
	if req.TimeframeWeeks != 0 && (req.TimeframeWeeks < minTimeframe || req.TimeframeWeeks > MaxTimeframeWeeks) {
		fields["timeframe_weeks"] = fmt.Sprintf("timeframe_weeks must be between %d and %d.", minTimeframe, MaxTimeframeWeeks)
	}
	if len(req.FocusAreas) > maxFocusAreas {
		fields["focus_areas"] = fmt.Sprintf("focus_areas can have at most %d entries.", maxFocusAreas)
	} else if slices.ContainsFunc(req.FocusAreas, func(a string) bool { return utf8.RuneCountInString(a) > maxFocusAreaLen }) {
		fields["focus_areas"] = fmt.Sprintf("each focus area must be %d characters or fewer.", maxFocusAreaLen)
	}
	return fields
}

// Regenerate handles POST /api/paths/{id}/regenerate — owner only (404 otherwise), 409 while generating.
func (h *Handler) Regenerate(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	path, err := h.service.Regenerate(r.Context(), chi.URLParam(r, "id"), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, path)
}

// Replan handles POST /api/paths/{id}/replan — re-estimates a behind-schedule roadmap (deterministic, no AI).
func (h *Handler) Replan(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	path, err := h.repo.Replan(r.Context(), chi.URLParam(r, "id"), claims.UserID, time.Now())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, path)
}

// Fork handles POST /api/paths/{id}/fork — copies a viewable list, or a public roadmap, into a new one owned by the caller: 201 for a new copy, 200 when the caller already had one.
func (h *Handler) Fork(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	path, created, err := h.service.Fork(r.Context(), chi.URLParam(r, "id"), claims.UserID, orgIDPtr(claims))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	httputil.WriteJSON(w, status, path)
}

// ListDiscover handles GET /api/paths/discover — public, no auth: one page of the published roadmaps gallery.
func (h *Handler) ListDiscover(w http.ResponseWriter, r *http.Request) {
	limit := min(httputil.QueryIntPositive(r, "limit", maxDiscoverPageSize), maxDiscoverPageSize)
	offset := httputil.QueryIntNonNegative(r, "offset", 0)
	paths, err := h.repo.ListDiscover(r.Context(), limit, offset)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, paths)
}

func orgIDPtr(claims *auth.Claims) *string {
	if claims.OrgID == "" {
		return nil
	}
	return &claims.OrgID
}
