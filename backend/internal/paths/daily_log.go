package paths

// The day's study log of a tracked path, stored as the path-linked journal entry of that date.
//
//	GET /api/paths/{id}/daily-log?date=YYYY-MM-DD   (date defaults to today in the user's timezone)
//	    -> DailyLog {"date":"YYYY-MM-DD","text":".."}  (text "" when nothing is logged)
//	PUT /api/paths/{id}/daily-log                   body DailyLog; empty text removes the day's log
//	    -> DailyLog

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/journal"
	"github.com/mindforge/backend/internal/usertz"
)

// DailyLog is one path's study log for one date.
type DailyLog struct {
	Date string `json:"date"`
	Text string `json:"text"`
}

// logDate returns date when set (validated), else today in the user's timezone.
func (h *Handler) logDate(w http.ResponseWriter, r *http.Request, userID, date string) (string, bool) {
	if date != "" {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"date": "date must be YYYY-MM-DD."})
			return "", false
		}
		return date, true
	}
	loc, err := usertz.Location(r.Context(), h.repo.pool, userID)
	if err != nil {
		writeDomainError(w, err)
		return "", false
	}
	return time.Now().In(loc).Format(time.DateOnly), true
}

// GetDailyLog handles GET /api/paths/{id}/daily-log.
func (h *Handler) GetDailyLog(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	date, ok := h.logDate(w, r, claims.UserID, r.URL.Query().Get("date"))
	if !ok {
		return
	}
	if _, err := h.repo.TrackedPathTitle(r.Context(), claims.UserID, pathID); err != nil {
		writeDomainError(w, err)
		return
	}
	e, err := h.journal.FindPathDayEntry(r.Context(), claims.UserID, pathID, date)
	if err != nil && !errors.Is(err, journal.ErrNotFound) {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, DailyLog{Date: date, Text: e.Content})
}

// PutDailyLog handles PUT /api/paths/{id}/daily-log.
func (h *Handler) PutDailyLog(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req DailyLog
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if len(req.Text) > journal.MaxContentLength {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"text": "The log is too long."})
		return
	}
	date, ok := h.logDate(w, r, claims.UserID, req.Date)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	title, err := h.repo.TrackedPathTitle(r.Context(), claims.UserID, pathID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	if req.Text == "" {
		e, err := h.journal.FindPathDayEntry(r.Context(), claims.UserID, pathID, date)
		if err == nil {
			err = h.journal.DeleteEntry(r.Context(), claims.UserID, e.ID)
		}
		if err != nil && !errors.Is(err, journal.ErrNotFound) {
			writeDomainError(w, err)
			return
		}
	} else if _, err := h.journal.UpsertPathDayEntry(r.Context(), claims.UserID, pathID, title, date, nil, req.Text); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, DailyLog{Date: date, Text: req.Text})
}
