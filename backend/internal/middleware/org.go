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
	"github.com/mindforge/backend/internal/tenant"
	"github.com/nayanjaiswal1/kit/httputil"
)

type orgCtxKey int

const orgKey orgCtxKey = 0

type OrgCtx struct {
	OrgID      string
	OrgStatus  string
	MemberID   string
	CallerRole string
}

func GetOrgCtx(ctx context.Context) (*OrgCtx, bool) {
	v, ok := ctx.Value(orgKey).(*OrgCtx)
	return v, ok
}

func OrgCtxOr403(w http.ResponseWriter, r *http.Request) (*OrgCtx, bool) {
	orgCtx, ok := GetOrgCtx(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusForbidden, "Org context missing.")
		return nil, false
	}
	return orgCtx, true
}

func RequireOrgMember(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}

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
			next.ServeHTTP(w, r.WithContext(tenant.WithOrg(ctx, resolvedOrgID)))
		})
	}
}

func orgBlockedMessage(status string) string {
	switch status {
	case "suspended":
		return "This organization is suspended."
	case "archived":
		return "This organization is archived."
	}
	return ""
}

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
