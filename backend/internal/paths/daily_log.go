package paths

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/entries"
	"github.com/mindforge/backend/internal/usertz"
	"github.com/nayanjaiswal1/kit/httputil"
)

type DailyLog struct {
	Date string `json:"date"`
	Text string `json:"text"`
}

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
	if err != nil && !errors.Is(err, entries.ErrNotFound) {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, DailyLog{Date: date, Text: e.Content})
}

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
	if len(req.Text) > entries.MaxContentLength {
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
		if err != nil && !errors.Is(err, entries.ErrNotFound) {
			writeDomainError(w, err)
			return
		}
	} else if _, err := h.journal.UpsertPathDayEntry(r.Context(), claims.UserID, pathID, title, date, nil, req.Text); err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, DailyLog{Date: date, Text: req.Text})
}
