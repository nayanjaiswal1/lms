package middleware

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool" //nolint:staticcheck // shared pool type

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/tenant"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	RoleOwner      = "owner"
	RoleAdmin      = "admin"
	RoleInstructor = "instructor"
	RoleMentor     = "mentor"
	RoleLearner    = "learner"
)

var OrgRoleRank = map[string]int{
	RoleOwner:      5,
	RoleAdmin:      4,
	RoleMentor:     3,
	RoleInstructor: 2,
	RoleLearner:    1,
}

const (
	PlatformRoleSuperAdmin = "super_admin"
	PlatformRoleAdmin      = "platform_admin"
	PlatformRoleUser       = "user"
)

var PlatformStaff = []string{PlatformRoleAdmin, PlatformRoleSuperAdmin}

func LiveOrgRole(ctx context.Context, pool *pgxpool.Pool, userID, orgID string) (string, bool) {
	if orgID == "" {
		return "", false
	}

	var role string
	err := pool.QueryRow(ctx,
		`SELECT role FROM org_members
		 WHERE org_id = $1 AND user_id = $2 AND status = 'active'`,
		orgID, userID,
	).Scan(&role)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.ErrorContext(ctx, "LiveOrgRole: db query failed",
				"org_id", orgID, "user_id", userID, "err", err)
		}
		return "", false
	}
	return role, true
}

func IsPlatformSuperAdmin(ctx context.Context, pool *pgxpool.Pool, userID string) bool {
	var role string
	if err := pool.QueryRow(ctx, `SELECT platform_role FROM users WHERE id = $1`, userID).Scan(&role); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.ErrorContext(ctx, "IsPlatformSuperAdmin: db query failed", "user_id", userID, "err", err)
		}
		return false
	}
	return role == PlatformRoleSuperAdmin
}

func IsPlatformStaff(ctx context.Context, pool *pgxpool.Pool, userID string) bool {
	var role string
	if err := pool.QueryRow(ctx, `SELECT platform_role FROM users WHERE id = $1`, userID).Scan(&role); err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			slog.ErrorContext(ctx, "IsPlatformStaff: db query failed", "user_id", userID, "err", err)
		}
		return false
	}
	return slices.Contains(PlatformStaff, role)
}

func RequirePlatformStaff(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return RequirePlatformRole(pool, PlatformStaff...)
}

func RequirePlatformRole(pool *pgxpool.Pool, allowed ...string) func(http.Handler) http.Handler {
	permitted := make(map[string]struct{}, len(allowed))
	for _, role := range allowed {
		permitted[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.GetClaims(r.Context())
			if !ok {
				httputil.WriteError(w, http.StatusUnauthorized, "Authentication required.")
				return
			}

			var platformRole string
			err := pool.QueryRow(r.Context(),
				`SELECT platform_role FROM users WHERE id = $1`,
				claims.UserID,
			).Scan(&platformRole)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					httputil.WriteError(w, http.StatusUnauthorized, "User not found.")
					return
				}
				slog.ErrorContext(r.Context(), "RequirePlatformRole: db query failed",
					"user_id", claims.UserID,
					"err", err,
				)
				httputil.WriteError(w, http.StatusInternalServerError, "Failed to verify platform role.")
				return
			}

			if _, ok := permitted[platformRole]; !ok {
				httputil.WriteError(w, http.StatusForbidden, "You do not have permission to perform this action.")
				return
			}

			next.ServeHTTP(w, r.WithContext(tenant.AllOrgs(r.Context())))
		})
	}
}
