package leetcode

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/authz"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/paths"
	"github.com/mindforge/backend/internal/ratelimit"
)

// Every call that reaches LeetCode (link, sync, import) shares one per-user budget.
const (
	rateKeyPrefix = "rl:leetcode:"
	rateMax       = 10
	rateWindow    = time.Hour
)

var domainErrors = map[error]httputil.ErrSpec{
	ErrNotLinked:      {Status: http.StatusNotFound, Message: "Link a LeetCode username first."},
	ErrUserNotFound:   {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"username": "LeetCode has no user with that username."}},
	ErrSessionInvalid: {Status: http.StatusUnprocessableEntity, Fields: map[string]string{"session": "That session isn't signed in to LeetCode. Copy a fresh LEETCODE_SESSION cookie and try again."}},
	ErrUpstream:       {Status: http.StatusBadGateway, Message: "LeetCode didn't respond. Try again in a few minutes."},
}

var writeDomainError = httputil.DomainErrorWriter(domainErrors, "Something went wrong.")

type Handler struct {
	svc     *Service
	limiter *ratelimit.Limiter
}

func New(pool *pgxpool.Pool, rdb *redis.Client) *Handler {
	return &Handler{svc: NewService(pool), limiter: ratelimit.New(rdb)}
}

// RegisterRoutes mounts the LeetCode sync API, gated like the path tracker it writes into. The caller
// applies RequireAuth + RequireCSRF.
func (h *Handler) RegisterRoutes(r chi.Router, authzSvc *authz.Service) {
	r.With(authz.RequirePermission(authzSvc, paths.PermUse)).Group(func(r chi.Router) {
		r.Get("/api/leetcode", h.GetAccount)
		r.Put("/api/leetcode", h.Link)
		r.Delete("/api/leetcode", h.Unlink)
		r.Post("/api/leetcode/sync", h.Sync)
		r.Post("/api/leetcode/import", h.Import)
	})
}

// GetAccount handles GET /api/leetcode: {account: Account|null}.
func (h *Handler) GetAccount(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	a, err := h.svc.Get(r.Context(), claims.UserID)
	if errors.Is(err, ErrNotLinked) {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"account": nil})
		return
	}
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"account": a})
}

// Link handles PUT /api/leetcode {username}: links the username and imports its recent solves.
func (h *Handler) Link(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Username string `json:"username"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	username := strings.TrimSpace(req.Username)
	if !usernameRe.MatchString(username) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"username": "Use your LeetCode username: up to 40 letters, digits, '.', '_' or '-'."})
		return
	}
	if !h.allow(w, r, claims.UserID) {
		return
	}
	res, err := h.svc.Link(r.Context(), claims.UserID, username)
	writeResult(w, res, err)
}

// Sync handles POST /api/leetcode/sync: imports the linked account's recent solves now.
func (h *Handler) Sync(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok || !h.allow(w, r, claims.UserID) {
		return
	}
	res, err := h.svc.Sync(r.Context(), claims.UserID)
	writeResult(w, res, err)
}

// Import handles POST /api/leetcode/import {session}: a one-shot full import with the user's
// LEETCODE_SESSION cookie. The value is validated, sent to leetcode.com once and dropped; it is
// never stored, logged or echoed back.
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req struct {
		Session string `json:"session"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	session := strings.TrimPrefix(strings.TrimSpace(req.Session), sessionCookie+"=")
	if !validSession(session) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{
			"session": "Paste only the value of the LEETCODE_SESSION cookie."})
		return
	}
	if !h.allow(w, r, claims.UserID) {
		return
	}
	res, err := h.svc.Import(r.Context(), claims.UserID, session)
	writeResult(w, res, err)
}

// Unlink handles DELETE /api/leetcode: forgets the account, keeps the progress it marked.
func (h *Handler) Unlink(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	if err := h.svc.Unlink(r.Context(), claims.UserID); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// allow spends one slot of the user's LeetCode budget, answering 429 when it is used up.
func (h *Handler) allow(w http.ResponseWriter, r *http.Request, userID string) bool {
	ok, wait := h.limiter.Allow(r.Context(), rateKeyPrefix+userID, rateMax, rateWindow)
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(wait)))
		httputil.WriteError(w, http.StatusTooManyRequests, "Too many LeetCode syncs. Try again later.")
	}
	return ok
}

func writeResult(w http.ResponseWriter, res SyncResult, err error) {
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}
