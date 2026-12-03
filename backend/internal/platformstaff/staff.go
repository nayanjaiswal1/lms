// Package platformstaff lets the platform owner (users.platform_role =
// 'super_admin') appoint and remove platform admins: limited staff who review
// orgs and approve org change requests but hold no tenant content access.
package platformstaff

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	apimiddleware "github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/platformaudit"
)

const (
	actionPromoted = "platform_admin.promoted"
	actionDemoted  = "platform_admin.demoted"
)

var (
	ErrNotFound        = errors.New("user not found")
	ErrSelf            = errors.New("cannot change your own platform role")
	ErrOwner           = errors.New("cannot change the platform owner")
	ErrNotActive       = errors.New("user is not active")
	ErrEmailUnverified = errors.New("user has not verified their email")
)

var writeDomainError = httputil.DomainErrorWriter(map[error]httputil.ErrSpec{
	ErrNotFound:        {Status: http.StatusNotFound, Message: "User not found."},
	ErrSelf:            {Status: http.StatusForbidden, Message: "You cannot change your own platform role."},
	ErrOwner:           {Status: http.StatusForbidden, Message: "The platform owner's role cannot be changed."},
	ErrNotActive:       {Status: http.StatusConflict, Message: "That account is not active."},
	ErrEmailUnverified: {Status: http.StatusConflict, Message: "That user must verify their email before becoming a platform admin."},
}, "Something went wrong.")

// Member is one platform staff row.
type Member struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	PlatformRole string `json:"platform_role"`
}

type Router struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Router { return &Router{pool: pool} }

// RegisterPlatformRoutes mounts the owner-only staff management endpoints.
// Caller must already be inside an authenticated group (RequireAuth + RequireCSRF).
func (rt *Router) RegisterPlatformRoutes(r chi.Router) {
	r.Route("/api/admin/platform/staff", func(r chi.Router) {
		r.Use(apimiddleware.RequirePlatformRole(rt.pool, apimiddleware.PlatformRoleSuperAdmin))
		r.Get("/", rt.list)
		r.Get("/lookup", rt.lookup)
		r.Put("/{userID}", rt.setRole)
	})
}

func (rt *Router) list(w http.ResponseWriter, r *http.Request) {
	rows, err := rt.pool.Query(r.Context(),
		`SELECT id, name, email, platform_role FROM users
		  WHERE platform_role IN ('platform_admin', 'super_admin')
		  ORDER BY (platform_role = 'super_admin') DESC, name, id`)
	if err != nil {
		writeDomainError(w, fmt.Errorf("platformstaff: list: %w", err))
		return
	}
	staff, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
	if err != nil {
		writeDomainError(w, fmt.Errorf("platformstaff: list scan: %w", err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": staff})
}

// lookup resolves one exact (case-insensitive) email to an account, so the
// owner can pick a person to appoint without copying a user ID. Exact match
// only: it must not turn into a way to browse accounts.
func (rt *Router) lookup(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.URL.Query().Get("email"))
	if _, err := mail.ParseAddress(email); err != nil || len(email) > 254 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"email": "Enter a valid email address."})
		return
	}
	var m Member
	err := rt.pool.QueryRow(r.Context(),
		`SELECT id, name, email, platform_role FROM users WHERE lower(email) = lower($1)`, email,
	).Scan(&m.ID, &m.Name, &m.Email, &m.PlatformRole)
	if errors.Is(err, pgx.ErrNoRows) {
		writeDomainError(w, ErrNotFound)
		return
	}
	if err != nil {
		writeDomainError(w, fmt.Errorf("platformstaff: lookup: %w", err))
		return
	}
	httputil.WriteJSON(w, http.StatusOK, m)
}

func (rt *Router) setRole(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.GetClaims(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
		return
	}
	targetID := chi.URLParam(r, "userID")
	if _, err := uuid.Parse(targetID); err != nil {
		writeDomainError(w, ErrNotFound)
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if req.Role != apimiddleware.PlatformRoleAdmin && req.Role != apimiddleware.PlatformRoleUser {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"role": "Role must be platform_admin or user."})
		return
	}
	m, err := rt.SetRole(r.Context(), claims.UserID, targetID, req.Role)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, m)
}

// SetRole moves targetID between 'user' and 'platform_admin'. The row is
// locked, the change and its audit record commit together, and session_version
// is bumped so live sessions drop: a demoted admin loses access at once, and a
// promoted one signs in again and is held to mandatory MFA.
func (rt *Router) SetRole(ctx context.Context, actorID, targetID, role string) (*Member, error) {
	if actorID == targetID {
		return nil, ErrSelf
	}
	tx, err := rt.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("platformstaff: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	var (
		m        Member
		status   string
		verified bool
	)
	err = tx.QueryRow(ctx,
		`SELECT id, name, email, platform_role, status, email_verified FROM users WHERE id = $1 FOR UPDATE`, targetID,
	).Scan(&m.ID, &m.Name, &m.Email, &m.PlatformRole, &status, &verified)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("platformstaff: lock user: %w", err)
	}
	switch {
	case m.PlatformRole == apimiddleware.PlatformRoleSuperAdmin:
		return nil, ErrOwner
	case status != "active":
		return nil, ErrNotActive
	case role == apimiddleware.PlatformRoleAdmin && !verified:
		return nil, ErrEmailUnverified
	}

	if m.PlatformRole != role {
		action := actionPromoted
		if role == apimiddleware.PlatformRoleUser {
			action = actionDemoted
		}
		if _, err := tx.Exec(ctx,
			`UPDATE users SET platform_role = $2, session_version = session_version + 1, updated_at = now() WHERE id = $1`,
			targetID, role,
		); err != nil {
			return nil, fmt.Errorf("platformstaff: update role: %w", err)
		}
		if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
			ActorID: actorID, Action: action,
			TargetType: platformaudit.TargetUser, TargetID: targetID,
			Before: map[string]string{"platform_role": m.PlatformRole}, After: map[string]string{"platform_role": role},
		}); err != nil {
			return nil, fmt.Errorf("platformstaff: audit: %w", err)
		}
		m.PlatformRole = role
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("platformstaff: commit: %w", err)
	}
	return &m, nil
}
