package authz

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) GetEffectivePermissions(ctx context.Context, userID, orgID string) ([]string, error) {
	const q = `SELECT code FROM acting_permissions WHERE user_id = $1 AND org_id = $2`

	rows, err := r.pool.Query(ctx, q, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("authz repo: get effective permissions: %w", err)
	}
	defer rows.Close()

	codes := []string{}
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, fmt.Errorf("authz repo: get effective permissions: %w", err)
		}
		codes = append(codes, code)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("authz repo: get effective permissions: %w", err)
	}
	return codes, nil
}

func (r *Repo) OrgPermissionHolders(ctx context.Context, orgID, code string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT user_id FROM effective_permissions WHERE org_id = $1 AND code = $2`, orgID, code)
	if err != nil {
		return nil, fmt.Errorf("authz repo: org permission holders: %w", err)
	}
	userIDs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("authz repo: org permission holders: %w", err)
	}
	return userIDs, nil
}

func (r *Repo) GetAssignmentsForRole(ctx context.Context, roleID string) ([]UserRoleAssignment, error) {
	const q = `SELECT user_id, org_id FROM user_roles WHERE role_id = $1`

	rows, err := r.pool.Query(ctx, q, roleID)
	if err != nil {
		return nil, fmt.Errorf("authz repo: get assignments for role: %w", err)
	}
	defer rows.Close()

	var assignments []UserRoleAssignment
	for rows.Next() {
		var a UserRoleAssignment
		if err := rows.Scan(&a.UserID, &a.OrgID); err != nil {
			return nil, fmt.Errorf("authz repo: get assignments for role: %w", err)
		}
		assignments = append(assignments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("authz repo: get assignments for role: %w", err)
	}
	return assignments, nil
}

func (r *Repo) IsProjectMember(ctx context.Context, userID, orgID string) (bool, error) {
	var member bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM project_members pm JOIN workspace_projects p ON p.id = pm.project_id
		  WHERE pm.user_id = $1 AND pm.status IN ('active','invited') AND p.org_id = $2)`,
		userID, orgID,
	).Scan(&member)
	if err != nil {
		return false, fmt.Errorf("authz repo: is project member: %w", err)
	}
	return member, nil
}

var ErrRoleNotHeld = errors.New("authz: role not held in this org")

func (r *Repo) MyRoles(ctx context.Context, userID, orgID string) ([]MyRole, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT r.id, r.name, COALESCE(r.id = om.active_role_id, false)
		FROM org_members om
		JOIN user_roles ur ON ur.user_id = om.user_id AND ur.org_id = om.org_id
		JOIN roles r ON r.id = ur.role_id AND r.is_active
		WHERE om.user_id = $1 AND om.org_id = $2 AND om.status = 'active'
		ORDER BY r.name`, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("authz repo: my roles: %w", err)
	}
	roles, err := pgx.CollectRows(rows, pgx.RowToStructByPos[MyRole])
	if err != nil {
		return nil, fmt.Errorf("authz repo: my roles: %w", err)
	}
	return roles, nil
}

func (r *Repo) SetActiveRole(ctx context.Context, userID, orgID string, roleID *string) error {
	var updated int
	err := r.pool.QueryRow(ctx, `
		WITH prev AS (
			SELECT om.id, om.active_role_id FROM org_members om
			WHERE om.user_id = $1 AND om.org_id = $2 AND om.status = 'active'
			  AND ($3::uuid IS NULL OR EXISTS (
			        SELECT 1 FROM user_roles ur JOIN roles r ON r.id = ur.role_id AND r.is_active
			        WHERE ur.user_id = om.user_id AND ur.org_id = om.org_id AND ur.role_id = $3::uuid))
			FOR UPDATE
		), upd AS (
			UPDATE org_members om SET active_role_id = $3::uuid, updated_at = now()
			FROM prev WHERE om.id = prev.id
			RETURNING om.id
		), audit AS (
			INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state)
			SELECT $2, $1, 'user.role.switch', 'user', $1,
			       jsonb_build_object('role_id', prev.active_role_id,
			                          'role', (SELECT name FROM roles WHERE id = prev.active_role_id)),
			       jsonb_build_object('role_id', $3::uuid,
			                          'role', (SELECT name FROM roles WHERE id = $3::uuid))
			FROM prev JOIN upd ON upd.id = prev.id
			WHERE prev.active_role_id IS DISTINCT FROM $3::uuid
		)
		SELECT count(*) FROM upd`,
		userID, orgID, roleID).Scan(&updated)
	if err != nil {
		return fmt.Errorf("authz repo: set active role: %w", err)
	}
	if updated == 0 {
		return ErrRoleNotHeld
	}
	return nil
}
