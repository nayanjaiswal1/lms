package sysrole

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"
)

type Execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

const OwnerRole = "org_owner"

var byLabel = map[string][]string{
	"owner":      {"tenant_admin", OwnerRole},
	"admin":      {"tenant_admin"},
	"instructor": {"instructor"},
	"mentor":     {"mentor"},
	"learner":    {"member"},
}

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
