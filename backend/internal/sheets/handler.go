package sheets

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

type Handler struct {
	repo *Repo
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{repo: NewRepo(pool)}
}

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotFound:         {Status: http.StatusNotFound, Message: "Not found."},
	ErrScheduleComplete: {Status: http.StatusConflict, Message: "Every revision step is already done."},
	ErrNoRevision:       {Status: http.StatusConflict, Message: "Revision is switched off for this problem."},
	ErrReviewDate:       {Status: http.StatusUnprocessableEntity, Message: "That date can't be in the future or before the previous step."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

// ListPublicSheets handles GET /api/sheets/public.
func (h *Handler) ListPublicSheets(w http.ResponseWriter, r *http.Request) {
	sheets, err := h.repo.ListPublicSheets(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sheets)
}

// GetSheetItems handles GET /api/sheets/:slug/items.
func (h *Handler) GetSheetItems(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	slug := chi.URLParam(r, "slug")

	sheet, err := h.repo.GetSheetBySlug(r.Context(), slug)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	hasAccess, err := h.repo.UserHasAccess(r.Context(), claims.UserID, sheet.ID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !hasAccess {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return
	}

	items, err := h.repo.ListItemsWithProgress(r.Context(), sheet.ID, claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	settings, err := h.repo.GetSheetSettings(r.Context(), claims.UserID, sheet.ID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, SheetItemsResponse{Sheet: sheet, Items: items, RevisionIntervals: settings.RevisionIntervals})
}

// ListUserSheets handles GET /api/user/sheets.
func (h *Handler) ListUserSheets(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheets, err := h.repo.ListUserSheets(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sheets)
}

// CreateSheet handles POST /api/sheets.
func (h *Handler) CreateSheet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CreateSheetRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"name": "name is required.",
		})
		return
	}

	sheet, err := h.repo.CreateSheet(r.Context(), claims.UserID, Slugify(req.Name), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, sheet)
}

// GetSheetPreview handles GET /api/sheets/:slug — minimal metadata for the
// share/join flow, visible to any authenticated user.
func (h *Handler) GetSheetPreview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	slug := chi.URLParam(r, "slug")

	preview, err := h.repo.GetSheetPreview(r.Context(), claims.UserID, slug)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, preview)
}

// UpdateSheet handles PATCH /api/sheets/:id.
func (h *Handler) UpdateSheet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")

	isOwner, err := h.repo.IsOwner(r.Context(), claims.UserID, sheetID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !isOwner {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return
	}

	var req UpdateSheetRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name != nil && *req.Name == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"name": "name cannot be empty.",
		})
		return
	}

	sheet, err := h.repo.UpdateSheet(r.Context(), sheetID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sheet)
}

// DeleteSheet handles DELETE /api/sheets/:id.
func (h *Handler) DeleteSheet(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")

	isOwner, err := h.repo.IsOwner(r.Context(), claims.UserID, sheetID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !isOwner {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return
	}

	if err := h.repo.DeleteSheet(r.Context(), sheetID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// CombineSheets handles POST /api/sheets/combine.
func (h *Handler) CombineSheets(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req CombineSheetsRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"name": "name is required.",
		})
		return
	}
	if len(req.SheetIDs) < 1 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"sheet_ids": "select at least one sheet.",
		})
		return
	}

	for _, id := range req.SheetIDs {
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

	sheet, err := h.repo.CombineSheets(r.Context(), claims.UserID, Slugify(req.Name), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, sheet)
}

// AddItem handles POST /api/sheets/:id/items.
func (h *Handler) AddItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")

	isOwner, err := h.repo.IsOwner(r.Context(), claims.UserID, sheetID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !isOwner {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return
	}

	var req AddItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Title == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"title": "title is required.",
		})
		return
	}

	item, err := h.repo.AddItem(r.Context(), sheetID, Slugify(req.Title), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, item)
}

// UpdateItem handles PATCH /api/sheets/:id/items/:itemId.
func (h *Handler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")
	itemID := chi.URLParam(r, "itemID")

	isOwner, err := h.repo.IsOwner(r.Context(), claims.UserID, sheetID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !isOwner {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return
	}

	var req UpdateItemRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	item, err := h.repo.UpdateItem(r.Context(), sheetID, itemID, req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// DeleteItem handles DELETE /api/sheets/:id/items/:itemId.
func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")
	itemID := chi.URLParam(r, "itemID")

	isOwner, err := h.repo.IsOwner(r.Context(), claims.UserID, sheetID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if !isOwner {
		httputil.WriteError(w, http.StatusForbidden, "Access denied.")
		return
	}

	if err := h.repo.DeleteItem(r.Context(), sheetID, itemID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Subscribe handles POST /api/sheets/:id/subscribe.
func (h *Handler) Subscribe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")

	if err := h.repo.Subscribe(r.Context(), claims.UserID, sheetID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Unsubscribe handles DELETE /api/sheets/:id/subscribe.
func (h *Handler) Unsubscribe(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := chi.URLParam(r, "id")

	if err := h.repo.Unsubscribe(r.Context(), claims.UserID, sheetID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

const maxImportBytes = 10 << 20 // 10MB

// ImportExcel handles POST /api/sheets/import/excel — a multipart .xlsx
// upload. Parses only; nothing is persisted until the client later submits
// the sheet with these rows as custom items.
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

	items, err := ParseSheetExcel(file)
	if err != nil {
		httputil.WriteError(w, http.StatusUnprocessableEntity, "Could not read the uploaded file: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// reviewTarget reads the sheet_id every revision-history endpoint needs to
// resolve the schedule, answering 422 when it is missing.
func reviewTarget(w http.ResponseWriter, sheetID string) bool {
	if sheetID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"sheet_id": "sheet_id is required to resolve the revision schedule.",
		})
		return false
	}
	return true
}

// RecordReview handles POST /api/progress/{topic_tag}/reviews — "I revised
// this": records a dated revision (default today) of an already-solved
// problem and dates the next step per the given sheet's schedule.
func (h *Handler) RecordReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req RecordReviewRequest
	if !httputil.DecodeJSON(w, r, &req) || !reviewTarget(w, req.SheetID) {
		return
	}
	if req.ReviewedAt != nil && req.ReviewedAt.IsZero() {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reviewed_at": "reviewed_at must be a timestamp."})
		return
	}
	item, err := h.repo.RecordReview(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), req.SheetID, req.ReviewedAt)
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
	if !httputil.DecodeJSON(w, r, &req) || !reviewTarget(w, req.SheetID) {
		return
	}
	if req.ReviewedAt.IsZero() {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"reviewed_at": "reviewed_at is required."})
		return
	}
	item, err := h.repo.UpdateReviewDate(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), req.SheetID, reviewNo, req.ReviewedAt)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// UndoLastReview handles DELETE /api/progress/{topic_tag}/reviews/last?sheet_id=.
func (h *Handler) UndoLastReview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !reviewTarget(w, r.URL.Query().Get("sheet_id")) {
		return
	}
	item, err := h.repo.UndoLastReview(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), r.URL.Query().Get("sheet_id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// ResetReviews handles DELETE /api/progress/{topic_tag}/reviews?sheet_id= —
// clears the revision history and restarts the schedule from the solve date.
func (h *Handler) ResetReviews(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !reviewTarget(w, r.URL.Query().Get("sheet_id")) {
		return
	}
	item, err := h.repo.ResetReviews(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), r.URL.Query().Get("sheet_id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// GetSheetSettings handles GET /api/sheets/settings?sheet_id=...
func (h *Handler) GetSheetSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	sheetID := r.URL.Query().Get("sheet_id")
	if sheetID == "" {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"sheet_id": "sheet_id is required.",
		})
		return
	}

	settings, err := h.repo.GetSheetSettings(r.Context(), claims.UserID, sheetID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, settings)
}

// UpdateSheetSettings handles PUT /api/sheets/settings.
func (h *Handler) UpdateSheetSettings(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req UpdateSheetSettingsRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	fieldErrors := map[string]string{}
	if req.SheetID == "" {
		fieldErrors["sheet_id"] = "sheet_id is required."
	}
	if err := ValidateIntervals(req.RevisionIntervals); err != nil {
		fieldErrors["revision_intervals"] = err.Error()
	}
	if len(fieldErrors) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fieldErrors)
		return
	}

	settings, err := h.repo.UpsertSheetSettings(r.Context(), claims.UserID, req.SheetID, req.RevisionIntervals)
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
// the caller's progress on one topic (shared by every sheet that tracks it):
// any of status, revision_at, notes, starred, no_revision. Marking "done" without an
// explicit revision_at, or switching no_revision off, needs sheet_id, whose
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
	if needsSchedule && !reviewTarget(w, req.SheetID) {
		return
	}
	patch := ProgressPatch{
		Status: req.Status, SheetID: req.SheetID, RevisionAt: req.RevisionAt,
		Notes: req.Notes, Starred: req.Starred, NoRevision: req.NoRevision,
	}

	item, err := h.repo.PatchProgress(r.Context(), claims.UserID, chi.URLParam(r, "topic_tag"), patch)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// Bulk request limits: a few seconds of clicking, never a bulk edit of a whole sheet.
const (
	maxBulkUpdates     = 100
	maxBulkOpsPerTopic = 50
	maxBulkOps         = 300
)

// validateBulk checks the shape of a bulk request (each op carries the fields its type needs); the first
// problem found is returned as a field-error map, empty when the request is well formed.
func validateBulk(req BulkProgressRequest) map[string]string {
	fail := func(field, msg string) map[string]string { return map[string]string{field: msg} }
	if req.SheetID == "" {
		return fail("sheet_id", "sheet_id is required to resolve the revision schedule.")
	}
	if len(req.Updates) == 0 || len(req.Updates) > maxBulkUpdates {
		return fail("updates", fmt.Sprintf("send between 1 and %d updates.", maxBulkUpdates))
	}
	total := 0
	for i, u := range req.Updates {
		at := fmt.Sprintf("updates[%d]", i)
		if u.TopicTag == "" {
			return fail(at+".topic_tag", "topic_tag is required.")
		}
		if len(u.Ops) == 0 || len(u.Ops) > maxBulkOpsPerTopic {
			return fail(at+".ops", fmt.Sprintf("send between 1 and %d ops per problem.", maxBulkOpsPerTopic))
		}
		total += len(u.Ops)
		for j, op := range u.Ops {
			if msg := validateOp(op); msg != "" {
				return fail(fmt.Sprintf("%s.ops[%d]", at, j), msg)
			}
		}
	}
	if total > maxBulkOps {
		return fail("updates", fmt.Sprintf("at most %d ops per request.", maxBulkOps))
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
// problems, applied in order in one transaction. It is what the sheet page's debounced save sends, so a burst
// of clicks costs one request and lands all or nothing.
func (h *Handler) BulkProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req BulkProgressRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if fields := validateBulk(req); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	items, err := h.repo.BulkProgress(r.Context(), claims.UserID, req.SheetID, req.Updates)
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
	httputil.WriteJSON(w, http.StatusOK, BulkProgressResponse{Items: items})
}

// GetSheetPreferences handles GET /api/sheets/preferences — the caller's saved view and grouping (null = never chosen).
func (h *Handler) GetSheetPreferences(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	prefs, err := h.repo.GetSheetPreferences(r.Context(), claims.UserID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, prefs)
}

// UpdateSheetPreferences handles PUT /api/sheets/preferences — saves the fields sent, keeps the rest.
func (h *Handler) UpdateSheetPreferences(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req UpdateSheetPreferencesRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	fields := map[string]string{}
	if req.View == nil && req.GroupBy == nil {
		fields["view"] = "send view and/or group_by."
	}
	if req.View != nil && !validSheetViews[*req.View] {
		fields["view"] = "view must be one of: list, table."
	}
	if req.GroupBy != nil && !validSheetGroupBys[*req.GroupBy] {
		fields["group_by"] = "group_by must be one of: none, topic, difficulty."
	}
	if len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return
	}
	prefs, err := h.repo.UpsertSheetPreferences(r.Context(), claims.UserID, req.View, req.GroupBy)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, prefs)
}
