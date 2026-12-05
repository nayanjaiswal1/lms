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
	"github.com/mindforge/backend/internal/dedupe"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/httputil"
)

type Handler struct {
	repo    *Repo
	service *Service
	guests  GuestForgetter
	buddies *Buddies
	journal *entries.Repo
	matcher *dedupe.Matcher
}

func (h *Handler) SetMatcher(m *dedupe.Matcher) { h.matcher = m }

type GuestForgetter interface {
	ForgetGuest(ctx context.Context, kind, subjectID, signedID string) error
}

func (h *Handler) SetGuestForgetter(g GuestForgetter) { h.guests = g }

func NewHandler(pool *pgxpool.Pool, jobsRegistry *jobs.Registry) *Handler {
	repo := NewRepo(pool)
	return &Handler{repo: repo, service: NewService(repo, pool, jobsRegistry), buddies: NewBuddies(pool, notifications.NewService(pool, jobsRegistry)), journal: entries.NewRepo(pool)}
}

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

func (h *Handler) ListAnonymousPaths(w http.ResponseWriter, r *http.Request) {
	paths, err := h.repo.ListAnonymousPaths(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, paths)
}

func (h *Handler) ListPublicPaths(w http.ResponseWriter, r *http.Request) {
	paths, err := h.repo.ListPublicPaths(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, paths)
}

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

	out, err := h.repo.AddItemsResolved(dedupe.WithSource(r.Context(), dedupe.SourceWeb), h.matcher, claims.UserID, pathID, []AddItemRequest{req}, nil)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, addItemResponse{PathItem: out[0].Item, Outcome: out[0].Outcome, Match: out[0].Match})
}

type addItemResponse struct {
	PathItem
	Outcome string      `json:"outcome"`
	Match   *dedupe.Hit `json:"match,omitempty"`
}

const (
	maxItemTitleLen    = 200
	maxItemCueLen      = 200
	maxItemCategoryLen = 100
	maxItemSkillLen    = 60
	maxItemDescLen     = 2000
	maxItemMinutes     = 1440
)

var validDifficulties = []string{"easy", "medium", "hard"}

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

func ValidateAddItem(req AddItemRequest) map[string]string {
	fields := ValidateItemFields(&req.Title, req.Difficulty, req.ExternalURL, req.CueText, req.Category, req.Description, req.DayOffset, req.EstimatedMinutes)
	validateItemPlacement(fields, req.ItemType, req.GroupPath)
	if req.Skill != nil && utf8.RuneCountInString(*req.Skill) > maxItemSkillLen {
		fields["skill"] = "skill is too long."
	}
	return fields
}

func ValidateUpdateItem(req UpdateItemRequest) map[string]string {
	fields := ValidateItemFields(req.Title, req.Difficulty, req.ExternalURL.Value, req.CueText.Value, req.Category, req.Description, req.DayOffset.Value, req.EstimatedMinutes.Value)
	validateItemPlacement(fields, req.ItemType, req.GroupPath)
	return fields
}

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

const maxImportBytes = 10 << 20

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

func reviewTarget(w http.ResponseWriter, pathID string) bool {
	if pathID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"path_id": "path_id is required to resolve the revision schedule.",
		})
		return false
	}
	return true
}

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

const maxProgressNotesBytes = 100 << 10

var validProgressStatuses = map[string]bool{"todo": true, "done": true, "revisit": true}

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

type bulkLimits struct{ updates, opsPerTopic, ops int }

var (
	clickLimits = bulkLimits{updates: 100, opsPerTopic: 50, ops: 300}

	importLimits = bulkLimits{updates: 2000, opsPerTopic: 50, ops: 20000}
)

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

func (h *Handler) BulkProgress(w http.ResponseWriter, r *http.Request) {
	h.serveBulk(w, r, "", clickLimits)
}

func (h *Handler) ImportProgress(w http.ResponseWriter, r *http.Request) {
	h.serveBulk(w, r, chi.URLParam(r, "id"), importLimits)
}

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

	if req.GuestID != "" && h.guests != nil {
		if err := h.guests.ForgetGuest(r.Context(), PresenceKind, req.PathID, req.GuestID); err != nil {
			slog.WarnContext(r.Context(), "paths: forget guest after import failed", "error", err)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, BulkProgressResponse{Items: items})
}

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

const (
	maxGoalLen      = 2000
	maxRoleLen      = 200
	maxFocusAreas   = 20
	maxFocusAreaLen = 100
	minTimeframe    = 1
)

var validSkillLevels = []string{"beginner", "intermediate", "advanced"}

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
