package authz

import (
	"context"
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
	const q = `SELECT code FROM effective_permissions WHERE user_id = $1 AND org_id = $2`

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
