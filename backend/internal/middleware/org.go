package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
)

type orgCtxKey int

const orgKey orgCtxKey = 0

type OrgCtx struct {
	OrgID      string
	OrgStatus  string
	MemberID   string
	CallerRole string
}

// GetOrgCtx retrieves the OrgCtx injected by RequireOrgMember.
func GetOrgCtx(ctx context.Context) (*OrgCtx, bool) {
	v, ok := ctx.Value(orgKey).(*OrgCtx)
	return v, ok
}

// OrgCtxOr403 returns the OrgCtx RequireOrgMember injected, or writes a 403
// and reports false when the chain did not run it.
func OrgCtxOr403(w http.ResponseWriter, r *http.Request) (*OrgCtx, bool) {
	orgCtx, ok := GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return nil, false
	}
	return orgCtx, true
}

// RequireOrgMember validates that the authenticated user is an active member of
// the target organization. It must be chained after RequireAuth.
//
// Org resolution order:
//  1. Chi URL param {id} — used for /orgs/{id}/... routes.
//  2. X-Org-Id header.
//  3. OrgID embedded in the JWT claims.
func RequireOrgMember(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}

			// Resolve the target org ID.
			orgID := chi.URLParam(r, "id")
			if orgID == "" {
				orgID = r.Header.Get("X-Org-Id")
			}
			if orgID == "" {
				orgID = claims.OrgID
			}
			if orgID == "" {
				httputil.WriteError(w, http.StatusBadRequest, "No organization context provided.")
				return
			}

			var (
				resolvedOrgID string
				orgStatus     string
				memberID      string
				callerRole    string
			)

			err := pool.QueryRow(r.Context(),
				`SELECT o.id, o.status, om.id, om.role
				 FROM organizations o
				 JOIN org_members om ON o.id = om.org_id
				 WHERE o.id = $1 AND om.user_id = $2 AND om.status = 'active'`,
				orgID, claims.UserID,
			).Scan(&resolvedOrgID, &orgStatus, &memberID, &callerRole)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					httputil.WriteError(w, http.StatusForbidden, "Not a member of this organization.")
					return
				}
				slog.ErrorContext(r.Context(), "RequireOrgMember: db query failed",
					"org_id", orgID,
					"user_id", claims.UserID,
					"err", err,
				)
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify organization membership.")
				return
			}

			if msg := orgBlockedMessage(orgStatus); msg != "" {
				httputil.WriteError(w, http.StatusForbidden, msg)
				return
			}

			ctx := context.WithValue(r.Context(), orgKey, &OrgCtx{
				OrgID:      resolvedOrgID,
				OrgStatus:  orgStatus,
				MemberID:   memberID,
				CallerRole: callerRole,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// orgBlockedMessage is the 403 text for an org the platform has suspended or
// deleted, or "" when the org may be used. One place so the two gates agree.
func orgBlockedMessage(status string) string {
	switch status {
	case "suspended":
		return "This organization is suspended."
	case "archived":
		return "This organization is archived."
	}
	return ""
}

// RequireActiveOrg blocks every request from a user whose JWT org is suspended
// or archived. Orgs still onboarding or pending verification pass so they can
// finish setup. Chain after RequireAuth; users with no org pass through.
func RequireActiveOrg(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok || claims.OrgID == "" {
				next.ServeHTTP(w, r)
				return
			}
			var status string
			err := pool.QueryRow(r.Context(), `SELECT status FROM organizations WHERE id = $1`, claims.OrgID).Scan(&status)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				slog.ErrorContext(r.Context(), "RequireActiveOrg: db query failed", "org_id", claims.OrgID, "err", err)
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify organization status.")
				return
			}
			if msg := orgBlockedMessage(status); msg != "" {
				httputil.WriteError(w, http.StatusForbidden, msg)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

