package codingpractice

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/practice"
	"github.com/mindforge/backend/internal/rewards"
	"github.com/nayanjaiswal1/kit/httputil"
	"github.com/nayanjaiswal1/kit/ratelimit"
)

const (
	rateWindow   = time.Minute
	maxCodeBytes = 64 * 1024
)

type budget struct {
	keyPrefix string
	max       int
}

var (
	runBudget    = budget{"rl:codingpractice:run:", 20}
	submitBudget = budget{"rl:codingpractice:submit:", 10}
)

var domainErrors = map[error]httputil.ErrSpec{
	errProblemNotFound:                {Status: http.StatusNotFound, Message: "Problem not found."},
	errEditorialLocked:                {Status: http.StatusForbidden, Message: editorialLockedMsg},
	errNoEditorial:                    {Status: http.StatusNotFound, Message: "This problem has no editorial."},
	errNoMoreHints:                    {Status: http.StatusNotFound, Message: "There are no more hints for this problem."},
	errTooFewAttempts:                 {Status: http.StatusConflict, Message: "Submit at least 3 attempts before you give up."},
	errBadLanguage:                    {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"language": "This problem doesn't offer that language."}},
	courses.ErrNotFound:               {Status: http.StatusNotFound, Message: "Not found."},
	courses.ErrForbidden:              {Status: http.StatusForbidden, Message: "Enroll in the course to practice these problems."},
	assessment.ErrExecutorUnavailable: {Status: http.StatusServiceUnavailable, Message: "Code execution is not available right now."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.", courses.WriteModuleLocked)

type Handler struct {
	svc     *service
	limiter *ratelimit.Limiter
	authz   *authz.Service
}

func New(pool *pgxpool.Pool, rdb *redis.Client, coursesSvc *courses.Service, rewardsSvc *rewards.Service, cfg *config.Config) *Handler {
	return &Handler{svc: newService(pool, rdb, coursesSvc, rewardsSvc, cfg), limiter: ratelimit.New(rdb)}
}

func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	h.svc.authz = authzSvc
	r.With(authz.RequirePermission(authzSvc, practice.PermUse)).Group(func(r chi.Router) {
		r.Get("/api/modules/{moduleID}/problems", h.list)
		r.Get("/api/problems/{problemID}/submissions", h.history)
		r.Put("/api/problems/bookmarks", h.bookmarks)
		r.Get("/api/problems/{problemID}/editorial", h.editorial)
		r.Post("/api/problems/{problemID}/give-up", h.giveUp)
		r.Post("/api/problems/{problemID}/hints", h.revealHint)
		r.Post("/api/problems/{problemID}/run", h.run)
		r.Post("/api/problems/{problemID}/submit", h.submit)
	})
	h.registerContestRoutes(r, authzSvc)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	problems, err := h.svc.list(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "moduleID"))
	write(w, problems, err)
}

func (h *Handler) history(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	submissions, err := h.svc.history(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "problemID"))
	write(w, submissions, err)
}

func (h *Handler) run(w http.ResponseWriter, r *http.Request) {
	execute(h, w, r, runBudget, h.svc.run)
}

func (h *Handler) submit(w http.ResponseWriter, r *http.Request) {
	execute(h, w, r, submitBudget, h.svc.submit)
}

func execute[T any](h *Handler, w http.ResponseWriter, r *http.Request, limit budget,
	grade func(ctx context.Context, l learner, problemID, language, code string) (T, error)) {
	executeWith(h, w, r, limit, writeDomainError, grade)
}

func executeWith[T any](h *Handler, w http.ResponseWriter, r *http.Request, limit budget, writeErr func(http.ResponseWriter, error),
	grade func(ctx context.Context, l learner, problemID, language, code string) (T, error)) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Language string `json:"language"`
		Code     string `json:"code"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.Code) == "" || len(req.Code) > maxCodeBytes {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity,
			map[string]string{"code": "Write some code first (up to 64 KB)."})
		return
	}
	if allowed, wait := h.limiter.Allow(r.Context(), limit.keyPrefix+claims.UserID, limit.max, rateWindow); !allowed {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many runs. Wait a moment and try again.")
		return
	}
	res, err := grade(r.Context(), learner{claims.OrgID, claims.UserID}, httputil.URLParam(r, "problemID"), req.Language, req.Code)
	if err != nil {
		writeErr(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func write(w http.ResponseWriter, v any, err error) {
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, v)
}
