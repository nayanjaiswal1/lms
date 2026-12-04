package entries

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

func validateDate(w http.ResponseWriter, date string) bool {
	if _, err := time.Parse(entryDateFormat, date); err != nil {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"date": "date must be in YYYY-MM-DD format.",
		})
		return false
	}
	return true
}

func (h *Handler) GetDiaryToday(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	today := time.Now().Format(entryDateFormat)
	entry, err := h.repo.GetOrCreateDiaryDay(r.Context(), claims.UserID, today)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	resp, err := h.withGoals(r.Context(), claims.UserID, entry)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetDiaryDay(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	date := chi.URLParam(r, "date")
	if !validateDate(w, date) {
		return
	}
	entry, err := h.repo.GetDiaryDay(r.Context(), claims.UserID, date)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	resp, err := h.withGoals(r.Context(), claims.UserID, entry)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *Handler) withGoals(ctx context.Context, userID string, entry Entry) (DiaryDayResponse, error) {
	day, err := time.Parse(entryDateFormat, entry.EntryDate)
	if err != nil {
		return DiaryDayResponse{}, fmt.Errorf("entries: parse entry date: %w", err)
	}
	monthView, err := h.habits.MonthView(ctx, userID, day.Format("2006-01"))
	if err != nil {
		return DiaryDayResponse{}, fmt.Errorf("entries: load habits for goals section: %w", err)
	}
	completedPeriods := make(map[string]bool, len(monthView.Completions))
	for _, c := range monthView.Completions {
		completedPeriods[c.HabitID+"|"+c.PeriodStart] = true
	}
	goals := make([]GoalStatus, 0, len(monthView.Habits))
	for _, hb := range monthView.Habits {
		period := alignPeriod(day, hb.Cadence).Format(entryDateFormat)
		goals = append(goals, GoalStatus{
			ID: hb.ID, Name: hb.Name, Cadence: string(hb.Cadence),
			Done: completedPeriods[hb.ID+"|"+period], Period: period,
		})
	}
	return DiaryDayResponse{Entry: entry, Goals: goals}, nil
}

func (h *Handler) ListDiary(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	from, to, cursor := q.Get("from"), q.Get("to"), q.Get("cursor")
	for _, v := range []string{from, to, cursor} {
		if v != "" && !validateDate(w, v) {
			return
		}
	}
	limit := normalizeLimit(0)
	if raw := q.Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"limit": "limit must be an integer."})
			return
		}
		limit = normalizeLimit(n)
	}

	entries, err := h.repo.ListDiaryPreviews(r.Context(), claims.UserID, from, to, cursor, limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	resp := ListEntriesResponse{Entries: entries}
	if len(entries) == limit {
		next := entries[len(entries)-1].EntryDate
		resp.NextCursor = &next
	}
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func normalizeLimit(n int) int {
	if n <= 0 || n > diaryMaxListLimit {
		return diaryListLimit
	}
	return n
}

func (h *Handler) UpdateDiaryDay(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	date := chi.URLParam(r, "date")
	if !validateDate(w, date) {
		return
	}
	var req UpdateContentRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if len(req.Content) > MaxContentLength {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"content": fmt.Sprintf("content must be at most %d characters.", MaxContentLength),
		})
		return
	}

	existing, err := h.repo.GetOrCreateDiaryDay(r.Context(), claims.UserID, date)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	entry, err := h.repo.UpdateDiaryContent(r.Context(), claims.UserID, existing.ID, req.Content)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	httputil.WriteJSON(w, http.StatusOK, entry)
}

func (h *Handler) AnalyzePreview(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	date := chi.URLParam(r, "date")
	if !validateDate(w, date) {
		return
	}
	var req AnalyzePreviewRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Content == "" || len(req.Content) > MaxContentLength {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"content": fmt.Sprintf("content is required and must be at most %d characters.", MaxContentLength),
		})
		return
	}

	highlights, err := h.service.Preview(r.Context(), claims.UserID, date, req.Content, true)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, AnalyzePreviewResponse{Highlights: highlights})
}

func (h *Handler) AnalyzeApply(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	date := chi.URLParam(r, "date")
	if !validateDate(w, date) {
		return
	}
	var req ApplyAnalysisRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}

	entry, err := h.repo.GetDiaryDay(r.Context(), claims.UserID, date)
	if err != nil {
		writeDomainError(w, err)
		return
	}

	if _, err := h.service.Apply(r.Context(), entry, req.Highlights, true); err != nil {
		writeDomainError(w, err)
		return
	}

	updated, err := h.repo.GetDiaryDay(r.Context(), claims.UserID, date)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

func (h *Handler) FixEnglish(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	date := chi.URLParam(r, "date")
	if !validateDate(w, date) {
		return
	}
	var req FixEnglishRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Content == "" || len(req.Content) > MaxContentLength {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"content": fmt.Sprintf("content is required and must be at most %d characters.", MaxContentLength),
		})
		return
	}

	segments, err := h.service.FixEnglish(r.Context(), claims.UserID, req.Content)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, FixEnglishResponse{Segments: segments})
}
