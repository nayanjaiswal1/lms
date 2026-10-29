// Package sysrole is the single writer that keeps user_roles in step with
// org_members.role. Every org membership insert or label change calls Sync in
// the same transaction, so a member's RBAC permission set always contains the
// system role mapped from their label.
//
// It lives in its own leaf package (pgx only) rather than in authz because
// authz imports auth, and auth is one of the callers.
package sysrole

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"
)

// Execer is satisfied by *pgxpool.Pool, *pgx.Conn and pgx.Tx.
type Execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

// OwnerRole is the system role only an org_members.role = 'owner' holds, on top
// of tenant_admin. It carries admin.manage_security and is never assignable
// through the RBAC admin: the member label is its only source.
const OwnerRole = "org_owner"

// byLabel maps an org_members.role label to the names of the system roles
// (roles.is_system = true) it grants.
var byLabel = map[string][]string{
	"owner":      {"tenant_admin", OwnerRole},
	"admin":      {"tenant_admin"},
	"instructor": {"instructor"},
	"mentor":     {"mentor"},
	"learner":    {"member"},
}

// Sync grants userID the system roles mapped from newLabel in orgID and, when
// the label changed, revokes the ones mapped from prevLabel that newLabel does
// not also map to (owner -> admin keeps tenant_admin, drops org_owner). Any
// other role the user holds (custom roles, extra system roles assigned through
// the RBAC admin) is left untouched. Pass prevLabel "" for a brand-new
// membership. Idempotent.
func Sync(ctx context.Context, db Execer, orgID, userID, newLabel, prevLabel string) error {
	newRoles, ok := byLabel[newLabel]
	if !ok {
		return fmt.Errorf("sysrole: sync: unknown member label %q", newLabel)
	}
	if prevLabel != "" && prevLabel != newLabel {
		prevRoles, ok := byLabel[prevLabel]
		if !ok {
			return fmt.Errorf("sysrole: sync: unknown previous member label %q", prevLabel)
		}
		revoke := slices.DeleteFunc(slices.Clone(prevRoles), func(r string) bool { return slices.Contains(newRoles, r) })
		if len(revoke) > 0 {
			if _, err := db.Exec(ctx,
				`DELETE FROM user_roles
				 WHERE user_id = $1 AND org_id = $2
				   AND role_id IN (SELECT id FROM roles WHERE name = ANY($3) AND is_system = true)`,
				userID, orgID, revoke,
			); err != nil {
				return fmt.Errorf("sysrole: sync: revoke %v: %w", revoke, err)
			}
		}
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id, org_id)
		 SELECT $1, id, $2 FROM roles WHERE name = ANY($3) AND is_system = true
		 ON CONFLICT DO NOTHING`,
		userID, orgID, newRoles,
	); err != nil {
		return fmt.Errorf("sysrole: sync: grant %v: %w", newRoles, err)
	}
	return nil
}
