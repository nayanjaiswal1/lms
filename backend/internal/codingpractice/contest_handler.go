package codingpractice

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/practice"
)

const (
	PermManageContests = "contests.manage"

	maxContestDuration = 14 * 24 * time.Hour
	defaultProblemPts  = 100
)

var contestErrors = map[error]httputil.ErrSpec{
	errContestNotFound:    {Status: http.StatusNotFound, Message: "Contest not found."},
	errContestStarted:     {Status: http.StatusConflict, Message: "This contest has started, so it can no longer be changed."},
	errContestNotRunning:  {Status: http.StatusConflict, Message: "This contest is not running, so submissions are closed."},
	errContestClosed:      {Status: http.StatusConflict, Message: "Registration for this contest is closed."},
	errContestNotEntered:  {Status: http.StatusForbidden, Message: "Register for the contest first."},
	errContestOrganiser:   {Status: http.StatusConflict, Message: "The contest organiser cannot compete in it."},
	errContestNoProblems:  {Status: http.StatusUnprocessableEntity, Message: "Add at least one problem before publishing, and set a start time in the future."},
	errContestBadProblems: {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"problems": "Pick problems from this organisation's courses."}},
	errContestHidden:      {Status: http.StatusForbidden, Message: "The problems open when the contest starts, for registered participants."},
}

var writeContestError = httputil.DomainErrorWriter(mergeErrors(domainErrors, contestErrors), "Something went wrong.")

func mergeErrors(maps ...map[error]httputil.ErrSpec) map[error]httputil.ErrSpec {
	out := map[error]httputil.ErrSpec{}
	for _, m := range maps {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

func (h *Handler) registerContestRoutes(r chi.Router, authzSvc *authz.Service) {
	h.authz = authzSvc
	r.With(authz.RequireAnyPermission(authzSvc, practice.PermUse, PermManageContests)).Group(func(r chi.Router) {
		r.Get("/api/contests", h.listContests)
		r.Get("/api/contests/{contestID}", h.getContest)
		r.Get("/api/contests/{contestID}/board", h.contestBoard)
		r.Get("/api/contests/{contestID}/problems", h.contestProblems)
		r.Post("/api/contests/{contestID}/register", h.registerContest)
		r.Get("/api/contests/{contestID}/problems/{problemID}/submissions", h.contestHistory)
		r.Post("/api/contests/{contestID}/problems/{problemID}/run", h.contestRun)
		r.Post("/api/contests/{contestID}/problems/{problemID}/submit", h.contestSubmit)
	})
	r.With(authz.RequirePermission(authzSvc, PermManageContests)).Group(func(r chi.Router) {
		r.Get("/api/contests/problem-options", h.problemOptions)
		r.Post("/api/contests", h.createContest)
		r.Put("/api/contests/{contestID}", h.updateContest)
		r.Post("/api/contests/{contestID}/publish", h.publishContest)
		r.Delete("/api/contests/{contestID}", h.deleteContest)
	})
}

func (h *Handler) viewer(w http.ResponseWriter, r *http.Request) (learner, bool, bool) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return learner{}, false, false
	}
	manager, err := h.authz.HasPermission(r.Context(), claims.UserID, claims.OrgID, PermManageContests)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "Something went wrong.")
		return learner{}, false, false
	}
	return learner{claims.OrgID, claims.UserID}, manager, true
}

func writeContest(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeContestError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}

func (h *Handler) listContests(w http.ResponseWriter, r *http.Request) {
	l, manager, ok := h.viewer(w, r)
	if !ok {
		return
	}
	p, ok := httputil.PageParams(w, r)
	if !ok {
		return
	}
	page, err := h.svc.listContests(r.Context(), l, manager, p)
	writeContest(w, page, err)
}

func (h *Handler) getContest(w http.ResponseWriter, r *http.Request) {
	l, manager, ok := h.viewer(w, r)
	if !ok {
		return
	}
	c, err := h.svc.getContest(r.Context(), l, manager, httputil.URLParam(r, "contestID"))
	writeContest(w, c, err)
}

func (h *Handler) contestBoard(w http.ResponseWriter, r *http.Request) {
	l, manager, ok := h.viewer(w, r)
	if !ok {
		return
	}
	b, err := h.svc.contestBoard(r.Context(), l, manager, httputil.URLParam(r, "contestID"))
	writeContest(w, b, err)
}

func (h *Handler) contestProblems(w http.ResponseWriter, r *http.Request) {
	l, manager, ok := h.viewer(w, r)
	if !ok {
		return
	}
	p, err := h.svc.contestProblems(r.Context(), l, manager, httputil.URLParam(r, "contestID"))
	writeContest(w, p, err)
}

func (h *Handler) registerContest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	c, err := h.svc.registerContest(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "contestID"))
	writeContest(w, c, err)
}

func (h *Handler) contestHistory(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	v, err := h.svc.contestHistory(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "contestID"), httputil.URLParam(r, "problemID"))
	writeContest(w, v, err)
}

func (h *Handler) contestRun(w http.ResponseWriter, r *http.Request) {
	contestID := httputil.URLParam(r, "contestID")
	executeWith(h, w, r, runBudget, writeContestError, func(ctx context.Context, l learner, problemID, language, code string) (assessment.RunResult, error) {
		return h.svc.contestRun(ctx, l, contestID, problemID, language, code)
	})
}

func (h *Handler) contestSubmit(w http.ResponseWriter, r *http.Request) {
	contestID := httputil.URLParam(r, "contestID")
	executeWith(h, w, r, submitBudget, writeContestError, func(ctx context.Context, l learner, problemID, language, code string) (SubmitResult, error) {
		return h.svc.contestSubmit(ctx, l, contestID, problemID, language, code)
	})
}

func (h *Handler) problemOptions(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if utf8.RuneCountInString(q) > 100 {
		q = string([]rune(q)[:100])
	}
	opts, err := h.svc.problemOptions(r.Context(), learner{claims.OrgID, claims.UserID}, q)
	writeContest(w, opts, err)
}

func decodeContestInput(w http.ResponseWriter, r *http.Request) (ContestInput, bool) {
	var in ContestInput
	if !httputil.DecodeJSON(w, r, &in) {
		return in, false
	}
	if fields := normalizeContestInput(&in, time.Now()); len(fields) > 0 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, fields)
		return in, false
	}
	return in, true
}

func normalizeContestInput(in *ContestInput, now time.Time) map[string]string {
	fields := map[string]string{}
	in.Title, in.Description = strings.TrimSpace(in.Title), strings.TrimSpace(in.Description)
	if n := utf8.RuneCountInString(in.Title); n == 0 || n > 200 {
		fields["title"] = "Give the contest a title (up to 200 characters)."
	}
	if utf8.RuneCountInString(in.Description) > 5000 {
		fields["description"] = "Keep the description under 5000 characters."
	}
	if in.Scoring == "" {
		in.Scoring = scoringICPC
	}
	if in.Scoring != scoringICPC && in.Scoring != scoringPoints {
		fields["scoring"] = "Pick ICPC or points scoring."
	}
	switch {
	case in.StartsAt.IsZero() || !in.StartsAt.After(now):
		fields["starts_at"] = "Pick a start time in the future."
	case !in.EndsAt.After(in.StartsAt):
		fields["ends_at"] = "The contest must end after it starts."
	case in.EndsAt.Sub(in.StartsAt) > maxContestDuration:
		fields["ends_at"] = "A contest can run for at most 14 days."
	case in.FreezeMinutes < 0 || time.Duration(in.FreezeMinutes)*time.Minute >= in.EndsAt.Sub(in.StartsAt):
		fields["freeze_minutes"] = "The freeze must be shorter than the contest."
	}
	seen := map[string]bool{}
	switch {
	case len(in.Problems) == 0:
		fields["problems"] = "Add at least one problem."
	case len(in.Problems) > maxContestProblems:
		fields["problems"] = "A contest can have at most 26 problems."
	}
	for i := range in.Problems {
		p := &in.Problems[i]
		if p.Points == 0 {
			p.Points = defaultProblemPts
		}
		if _, err := uuid.Parse(p.ProblemID); err != nil || seen[p.ProblemID] || p.Points < 1 || p.Points > 10000 {
			fields["problems"] = "Each problem appears once, with 1 to 10000 points."
		}
		seen[p.ProblemID] = true
	}
	return fields
}

func (h *Handler) createContest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	in, ok := decodeContestInput(w, r)
	if !ok {
		return
	}
	c, err := h.svc.createContest(r.Context(), learner{claims.OrgID, claims.UserID}, in)
	if err != nil {
		writeContestError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, c)
}

func (h *Handler) updateContest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	in, ok := decodeContestInput(w, r)
	if !ok {
		return
	}
	c, err := h.svc.updateContest(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "contestID"), in)
	writeContest(w, c, err)
}

func (h *Handler) publishContest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	c, err := h.svc.publishContest(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "contestID"))
	writeContest(w, c, err)
}

func (h *Handler) deleteContest(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.deleteContest(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "contestID")); err != nil {
		writeContestError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
