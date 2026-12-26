package authz

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/db"
)

type AdminRepo struct {
	pool *pgxpool.Pool
}

func NewAdminRepo(pool *pgxpool.Pool) *AdminRepo {
	return &AdminRepo{pool: pool}
}

func (r *AdminRepo) ListPermissions(ctx context.Context, params ListPermissionsParams) ([]Permission, int, error) {
	args := []interface{}{}
	where := "WHERE 1=1"

	if params.Module != "" {
		args = append(args, params.Module)
		where += fmt.Sprintf(" AND module = $%d", len(args))
	}
	if params.Active != nil {
		args = append(args, *params.Active)
		where += fmt.Sprintf(" AND is_active = $%d", len(args))
	}

	countQ := "SELECT COUNT(*) FROM permissions " + where
	var total int
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("admin: list permissions: count: %w", err)
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	args = append(args, limit, params.Offset)
	listQ := fmt.Sprintf(`
		SELECT id, code, name, description, module, is_active, created_at, updated_at
		FROM permissions
		%s
		ORDER BY module, code
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("admin: list permissions: %w", err)
	}
	defer rows.Close()

	perms, err := scanPermissions(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("admin: list permissions: %w", err)
	}
	return perms, total, nil
}

func (r *AdminRepo) GetPermissionsByIDs(ctx context.Context, ids []string) ([]Permission, error) {
	for _, id := range ids {
		if !isValidUUID(id) {
			return nil, fmt.Errorf("admin: get permissions by ids: invalid uuid: %q", id)
		}
	}

	const q = `
		SELECT id, code, name, description, module, is_active, created_at, updated_at
		FROM permissions
		WHERE id = ANY($1::uuid[])`

	rows, err := r.pool.Query(ctx, q, ids)
	if err != nil {
		return nil, fmt.Errorf("admin: get permissions by ids: %w", err)
	}
	defer rows.Close()

	perms, err := scanPermissions(rows)
	if err != nil {
		return nil, fmt.Errorf("admin: get permissions by ids: %w", err)
	}
	return perms, nil
}

func (r *AdminRepo) ListRoles(ctx context.Context, params ListRolesParams) ([]Role, int, error) {
	args := []interface{}{params.OrgID}
	where := "WHERE (org_id = $1 OR is_system = true)"

	if params.Search != "" {
		args = append(args, "%"+params.Search+"%")
		where += fmt.Sprintf(" AND name ILIKE $%d", len(args))
	}
	if params.ActiveOnly {
		where += " AND is_active = true"
	}

	countQ := "SELECT COUNT(*) FROM roles " + where
	var total int
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("admin: list roles: count: %w", err)
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	args = append(args, limit, params.Offset)
	listQ := fmt.Sprintf(`
		SELECT id, org_id, name, description, is_system, is_editable, is_active, created_at, updated_at
		FROM roles
		%s
		ORDER BY is_system DESC, name ASC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("admin: list roles: %w", err)
	}
	defer rows.Close()

	roles, err := scanRoles(rows)
	if err != nil {
		return nil, 0, fmt.Errorf("admin: list roles: %w", err)
	}
	return roles, total, nil
}

func (r *AdminRepo) RoleMemberCounts(ctx context.Context, orgID string) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT ur.role_id::text, COUNT(DISTINCT ur.user_id)
		FROM user_roles ur
		JOIN org_members m ON m.user_id = ur.user_id AND m.org_id = ur.org_id AND m.status <> 'removed'
		WHERE ur.org_id = $1
		GROUP BY ur.role_id`, orgID)
	if err != nil {
		return nil, fmt.Errorf("admin: role member counts: %w", err)
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, fmt.Errorf("admin: role member counts: scan: %w", err)
		}
		counts[id] = n
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("admin: role member counts: %w", err)
	}
	return counts, nil
}

func (r *AdminRepo) GetRole(ctx context.Context, id string) (*Role, error) {
	const q = `
		SELECT id, org_id, name, description, is_system, is_editable, is_active, created_at, updated_at
		FROM roles
		WHERE id = $1`

	row := r.pool.QueryRow(ctx, q, id)
	role, err := scanRole(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("admin: get role: %w", err)
	}
	return role, nil
}

func (r *AdminRepo) CreateRole(ctx context.Context, orgID, name, description string) (*Role, error) {
	const q = `
		INSERT INTO roles (id, org_id, name, description, is_system, is_editable, is_active, created_at, updated_at)
		VALUES (gen_random_uuid(), $1, $2, $3, false, true, true, now(), now())
		RETURNING id, org_id, name, description, is_system, is_editable, is_active, created_at, updated_at`

	row := r.pool.QueryRow(ctx, q, orgID, name, description)
	role, err := scanRole(row)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return nil, ErrRoleNameTaken
		}
		return nil, fmt.Errorf("admin: create role: %w", err)
	}
	return role, nil
}

func (r *AdminRepo) UpdateRole(ctx context.Context, id string, req UpdateRoleRequest) (*Role, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("admin: update role: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var isSystem, isEditable bool
	if err := tx.QueryRow(ctx,
		`SELECT is_system, is_editable FROM roles WHERE id = $1 FOR UPDATE`, id,
	).Scan(&isSystem, &isEditable); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("admin: update role: role not found")
		}
		return nil, fmt.Errorf("admin: update role: lock: %w", err)
	}
	if isSystem {
		return nil, fmt.Errorf("admin: update role: cannot modify a system role")
	}
	if !isEditable {
		return nil, fmt.Errorf("admin: update role: role is not editable")
	}

	setClauses := []string{"updated_at = now()"}
	args := []interface{}{}

	if req.Name != nil {
		args = append(args, *req.Name)
		setClauses = append(setClauses, fmt.Sprintf("name = $%d", len(args)))
	}
	if req.Description != nil {
		args = append(args, *req.Description)
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", len(args)))
	}

	args = append(args, id)
	updateQ := fmt.Sprintf(`
		UPDATE roles SET %s WHERE id = $%d
		RETURNING id, org_id, name, description, is_system, is_editable, is_active, created_at, updated_at`,
		strings.Join(setClauses, ", "), len(args))

	role, err := scanRole(tx.QueryRow(ctx, updateQ, args...))
	if db.IsUniqueViolation(err) {
		return nil, ErrRoleNameTaken
	}
	if err != nil {
		return nil, fmt.Errorf("admin: update role: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("admin: update role: commit: %w", err)
	}
	return role, nil
}

const pgForeignKeyViolation = "23503"

func (r *AdminRepo) DeleteRole(ctx context.Context, id, orgID string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM roles WHERE id = $1 AND org_id = $2 AND NOT is_system AND is_editable`, id, orgID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
		return ErrRoleInUse
	}
	if err != nil {
		return fmt.Errorf("admin: delete role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("admin: delete role: role not found")
	}
	return nil
}

func (r *AdminRepo) DisableRole(ctx context.Context, id, orgID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("admin: disable role: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var isSystem, isEditable bool
	var roleOrgID pgtype.UUID
	if err := tx.QueryRow(ctx,
		`SELECT is_system, is_editable, org_id FROM roles WHERE id = $1 FOR UPDATE`, id,
	).Scan(&isSystem, &isEditable, &roleOrgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin: disable role: role not found")
		}
		return fmt.Errorf("admin: disable role: lock: %w", err)
	}
	if isSystem {
		return fmt.Errorf("admin: disable role: cannot disable a system role")
	}
	if !isEditable {
		return fmt.Errorf("admin: disable role: role is not editable")
	}
	if !roleOrgID.Valid || uuidToString(roleOrgID) != orgID {
		return fmt.Errorf("admin: disable role: role does not belong to this org")
	}

	if _, err := tx.Exec(ctx,
		`UPDATE roles SET is_active = false, updated_at = now() WHERE id = $1`, id,
	); err != nil {
		return fmt.Errorf("admin: disable role: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("admin: disable role: commit: %w", err)
	}
	return nil
}

func (r *AdminRepo) EnableRole(ctx context.Context, id, orgID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("admin: enable role: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var isSystem, isEditable bool
	var roleOrgID pgtype.UUID
	if err := tx.QueryRow(ctx,
		`SELECT is_system, is_editable, org_id FROM roles WHERE id = $1 FOR UPDATE`, id,
	).Scan(&isSystem, &isEditable, &roleOrgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin: enable role: role not found")
		}
		return fmt.Errorf("admin: enable role: lock: %w", err)
	}
	if isSystem {
		return fmt.Errorf("admin: enable role: cannot enable a system role")
	}
	if !isEditable {
		return fmt.Errorf("admin: enable role: role is not editable")
	}
	if !roleOrgID.Valid || uuidToString(roleOrgID) != orgID {
		return fmt.Errorf("admin: enable role: role does not belong to this org")
	}

	if _, err := tx.Exec(ctx,
		`UPDATE roles SET is_active = true, updated_at = now() WHERE id = $1`, id,
	); err != nil {
		return fmt.Errorf("admin: enable role: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("admin: enable role: commit: %w", err)
	}
	return nil
}

func (r *AdminRepo) GetRolePermissions(ctx context.Context, roleID string) ([]Permission, error) {
	const q = `
		SELECT p.id, p.code, p.name, p.description, p.module, p.is_active, p.created_at, p.updated_at
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id AND p.is_active = true
		WHERE rp.role_id = $1
		ORDER BY p.module, p.code`

	rows, err := r.pool.Query(ctx, q, roleID)
	if err != nil {
		return nil, fmt.Errorf("admin: get role permissions: %w", err)
	}
	defer rows.Close()

	perms, err := scanPermissions(rows)
	if err != nil {
		return nil, fmt.Errorf("admin: get role permissions: %w", err)
	}
	return perms, nil
}

func (r *AdminRepo) SetRolePermissions(ctx context.Context, roleID, orgID string, permissionIDs []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("admin: set role permissions: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var isSystem, isEditable bool
	var roleOrgID pgtype.UUID
	if err := tx.QueryRow(ctx,
		`SELECT is_system, is_editable, org_id FROM roles WHERE id = $1 FOR UPDATE`, roleID,
	).Scan(&isSystem, &isEditable, &roleOrgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin: set role permissions: role not found")
		}
		return fmt.Errorf("admin: set role permissions: lock: %w", err)
	}
	if isSystem {
		return fmt.Errorf("admin: set role permissions: cannot modify a system role")
	}
	if !isEditable {
		return fmt.Errorf("admin: set role permissions: role is not editable")
	}
	if !roleOrgID.Valid || uuidToString(roleOrgID) != orgID {
		return fmt.Errorf("admin: set role permissions: role does not belong to this org")
	}

	if _, err := tx.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return fmt.Errorf("admin: set role permissions: delete: %w", err)
	}

	for _, pid := range permissionIDs {
		if _, err := tx.Exec(ctx,
			`INSERT INTO role_permissions (role_id, permission_id) VALUES ($1, $2)`,
			roleID, pid,
		); err != nil {
			return fmt.Errorf("admin: set role permissions: insert %s: %w", pid, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("admin: set role permissions: commit: %w", err)
	}
	return nil
}

func (r *AdminRepo) ListUsers(ctx context.Context, params ListUsersParams) ([]UserSummary, int, error) {
	args := []interface{}{params.OrgID}
	where := "WHERE m.org_id = $1 AND m.status <> 'removed'"

	if params.Search != "" {
		args = append(args, "%"+params.Search+"%")
		where += fmt.Sprintf(" AND (u.name ILIKE $%d OR u.email ILIKE $%d)", len(args), len(args))
	}
	if params.Status != "" {
		args = append(args, params.Status)
		where += fmt.Sprintf(" AND m.status = $%d", len(args))
	}
	if params.Role != "" {
		args = append(args, params.Role)
		where += fmt.Sprintf(` AND EXISTS (SELECT 1 FROM user_roles fr JOIN roles frr ON frr.id = fr.role_id AND frr.is_active = true
			WHERE fr.user_id = u.id AND fr.org_id = $1 AND frr.name = $%d)`, len(args))
	}

	countQ := "SELECT COUNT(*) FROM org_members m JOIN users u ON u.id = m.user_id " + where
	var total int
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("admin: list users: count: %w", err)
	}

	limit := params.Limit
	if limit <= 0 {
		limit = 20
	} else if limit > 100 {
		limit = 100
	}

	args = append(args, params.OrgID, limit, params.Offset)
	listQ := fmt.Sprintf(`
		SELECT u.id, m.id, u.name, u.email, u.avatar_url, m.role, m.created_at, m.status, u.status, m.title,
		       COALESCE(ur.role_names, '{}'::text[]) AS role_names
		FROM org_members m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN (
			SELECT ur.user_id, array_agg(r.name ORDER BY r.name) AS role_names
			FROM user_roles ur
			JOIN roles r ON r.id = ur.role_id AND r.is_active = true
			WHERE ur.org_id = $%d
			GROUP BY ur.user_id
		) ur ON ur.user_id = u.id
		%s
		ORDER BY %s
		LIMIT $%d OFFSET $%d`, len(args)-2, where, userOrderBy(params.Sort, params.Desc), len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("admin: list users: %w", err)
	}
	defer rows.Close()

	users := []UserSummary{}
	for rows.Next() {
		var u UserSummary
		if err := rows.Scan(&u.ID, &u.MemberID, &u.Name, &u.Email, &u.AvatarURL, &u.OrgRole, &u.JoinedAt, &u.Status, &u.AccountStatus, &u.Title, &u.RoleNames); err != nil {
			return nil, 0, fmt.Errorf("admin: list users: scan: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("admin: list users: rows: %w", err)
	}
	return users, total, nil
}

var userSortColumns = map[string]string{
	"name":   "lower(u.name)",
	"email":  "lower(u.email)",
	"joined": "m.created_at",
}

func userOrderBy(sort string, desc bool) string {
	col, ok := userSortColumns[sort]
	if !ok {
		col = userSortColumns["name"]
	}
	dir := "ASC"
	if desc {
		dir = "DESC"
	}
	return col + " " + dir + ", u.id " + dir
}

func (r *AdminRepo) GetUser(ctx context.Context, userID, orgID string) (*UserSummary, error) {
	const q = `
		SELECT u.id, m.id, u.name, u.email, u.avatar_url, m.role, m.created_at, m.status, u.status, m.title,
		       COALESCE(ur.role_names, '{}'::text[]) AS role_names
		FROM org_members m
		JOIN users u ON u.id = m.user_id
		LEFT JOIN (
			SELECT ur.user_id, array_agg(r.name ORDER BY r.name) AS role_names
			FROM user_roles ur
			JOIN roles r ON r.id = ur.role_id AND r.is_active = true
			WHERE ur.org_id = $2
			GROUP BY ur.user_id
		) ur ON ur.user_id = u.id
		WHERE m.org_id = $2 AND m.status <> 'removed' AND u.id = $1`

	var u UserSummary
	err := r.pool.QueryRow(ctx, q, userID, orgID).Scan(
		&u.ID, &u.MemberID, &u.Name, &u.Email, &u.AvatarURL, &u.OrgRole, &u.JoinedAt, &u.Status, &u.AccountStatus, &u.Title, &u.RoleNames,
	)
	if err != nil {
		return nil, fmt.Errorf("admin: get user: %w", err)
	}
	return &u, nil
}

func (r *AdminRepo) GetUserRoles(ctx context.Context, userID, orgID string) ([]Role, error) {
	const q = `
		SELECT r.id, r.org_id, r.name, r.description, r.is_system, r.is_editable, r.is_active, r.created_at, r.updated_at
		FROM user_roles ur
		JOIN roles r ON r.id = ur.role_id AND r.is_active = true
		WHERE ur.user_id = $1 AND ur.org_id = $2`

	rows, err := r.pool.Query(ctx, q, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("admin: get user roles: %w", err)
	}
	defer rows.Close()

	roles, err := scanRoles(rows)
	if err != nil {
		return nil, fmt.Errorf("admin: get user roles: %w", err)
	}
	return roles, nil
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func requireOrgMembership(ctx context.Context, q rowQuerier, userID, orgID string) error {
	var isMember bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM org_members WHERE user_id = $1 AND org_id = $2 AND status = 'active')`,
		userID, orgID,
	).Scan(&isMember); err != nil {
		return fmt.Errorf("check org membership: %w", err)
	}
	if !isMember {
		return fmt.Errorf("user not found in this organization")
	}
	return nil
}

func (r *AdminRepo) AssignRole(ctx context.Context, userID, roleID, orgID string) error {
	if err := requireOrgMembership(ctx, r.pool, userID, orgID); err != nil {
		return fmt.Errorf("admin: assign role: %w", err)
	}

	var isSystem bool
	var roleOrgID pgtype.UUID
	if err := r.pool.QueryRow(ctx,
		`SELECT is_system, org_id FROM roles WHERE id = $1 AND is_active = true`, roleID,
	).Scan(&isSystem, &roleOrgID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin: assign role: role not found or inactive")
		}
		return fmt.Errorf("admin: assign role: lookup: %w", err)
	}

	if !isSystem {
		if !roleOrgID.Valid || uuidToString(roleOrgID) != orgID {
			return fmt.Errorf("admin: assign role: role is not accessible to this org")
		}
	}

	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_roles (user_id, role_id, org_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		userID, roleID, orgID,
	)
	if err != nil {
		if db.IsUniqueViolation(err) {
			return fmt.Errorf("admin: assign role: role already assigned to this user")
		}
		return fmt.Errorf("admin: assign role: %w", err)
	}
	return nil
}

func (r *AdminRepo) RevokeRole(ctx context.Context, userID, roleID, orgID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2 AND org_id = $3`,
		userID, roleID, orgID,
	)
	if err != nil {
		return fmt.Errorf("admin: revoke role: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("admin: revoke role: role was not assigned to this user")
	}
	return nil
}

func (r *AdminRepo) AnyOwnerOnly(ctx context.Context, codes []string) (bool, error) {
	var found bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM permissions WHERE code = ANY($1) AND owner_only)`, codes,
	).Scan(&found); err != nil {
		return false, fmt.Errorf("admin: any owner-only permission: %w", err)
	}
	return found, nil
}

func (r *AdminRepo) CountOtherOwnersWithRole(ctx context.Context, orgID, roleID, excludeUserID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM user_roles ur
		 JOIN org_members m ON m.org_id = ur.org_id AND m.user_id = ur.user_id
		 WHERE ur.org_id = $1 AND ur.role_id = $2 AND ur.user_id <> $3
		   AND m.role = 'owner' AND m.status = 'active'`,
		orgID, roleID, excludeUserID,
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("admin: count other owners with role: %w", err)
	}
	return n, nil
}

func (r *AdminRepo) GetUserPermissionOverrides(ctx context.Context, userID, orgID string) ([]Permission, error) {
	const q = `
		SELECT p.id, p.code, p.name, p.description, p.module, p.is_active, p.created_at, p.updated_at
		FROM user_permission_overrides upo
		JOIN permissions p ON p.id = upo.permission_id AND p.is_active = true
		WHERE upo.user_id = $1 AND upo.org_id = $2
		ORDER BY p.module, p.code`

	rows, err := r.pool.Query(ctx, q, userID, orgID)
	if err != nil {
		return nil, fmt.Errorf("admin: get user permission overrides: %w", err)
	}
	defer rows.Close()

	perms, err := scanPermissions(rows)
	if err != nil {
		return nil, fmt.Errorf("admin: get user permission overrides: %w", err)
	}
	return perms, nil
}

func (r *AdminRepo) GrantUserPermission(ctx context.Context, userID, orgID, permissionID, grantedBy string) error {
	if err := requireOrgMembership(ctx, r.pool, userID, orgID); err != nil {
		return fmt.Errorf("admin: grant user permission: %w", err)
	}

	var isActive bool
	if err := r.pool.QueryRow(ctx,
		`SELECT is_active FROM permissions WHERE id = $1`, permissionID,
	).Scan(&isActive); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin: grant user permission: permission not found")
		}
		return fmt.Errorf("admin: grant user permission: lookup: %w", err)
	}
	if !isActive {
		return fmt.Errorf("admin: grant user permission: permission is not active")
	}

	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_permission_overrides (user_id, org_id, permission_id, granted_by)
		 VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
		userID, orgID, permissionID, grantedBy,
	)
	if err != nil {
		return fmt.Errorf("admin: grant user permission: %w", err)
	}
	return nil
}

func (r *AdminRepo) RevokeUserPermission(ctx context.Context, userID, orgID, permissionID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM user_permission_overrides WHERE user_id = $1 AND org_id = $2 AND permission_id = $3`,
		userID, orgID, permissionID,
	)
	if err != nil {
		return fmt.Errorf("admin: revoke user permission: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("admin: revoke user permission: permission was not granted to this user")
	}
	return nil
}

func scanPermissions(rows pgx.Rows) ([]Permission, error) {
	var perms []Permission
	for rows.Next() {
		var p Permission
		if err := rows.Scan(
			&p.ID, &p.Code, &p.Name, &p.Description,
			&p.Module, &p.IsActive, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		perms = append(perms, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("authz.scanPermissions: %w", err)
	}
	if perms == nil {
		perms = []Permission{}
	}
	return perms, nil
}

func scanRoles(rows pgx.Rows) ([]Role, error) {
	var roles []Role
	for rows.Next() {
		r, err := scanRoleColumns(rows)
		if err != nil {
			return nil, fmt.Errorf("authz.scanRoles: %w", err)
		}
		roles = append(roles, *r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("authz.scanRoles: %w", err)
	}
	if roles == nil {
		roles = []Role{}
	}
	return roles, nil
}

func scanRole(row pgx.Row) (*Role, error) {
	var role Role
	var orgID pgtype.UUID
	if err := row.Scan(
		&role.ID, &orgID, &role.Name, &role.Description,
		&role.IsSystem, &role.IsEditable, &role.IsActive,
		&role.CreatedAt, &role.UpdatedAt,
	); err != nil {
		return nil, err
	}
	if orgID.Valid {
		s := uuidToString(orgID)
		role.OrgID = &s
	}
	return &role, nil
}

func scanRoleColumns(rows pgx.Rows) (*Role, error) {
	var role Role
	var orgID pgtype.UUID
	if err := rows.Scan(
		&role.ID, &orgID, &role.Name, &role.Description,
		&role.IsSystem, &role.IsEditable, &role.IsActive,
		&role.CreatedAt, &role.UpdatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan role: %w", err)
	}
	if orgID.Valid {
		s := uuidToString(orgID)
		role.OrgID = &s
	}
	return &role, nil
}

func (r *AdminRepo) SetUserStatus(ctx context.Context, userID, orgID, status, reason string) (string, error) {
	return r.setUserStatus(ctx, userID, status, reason, func(tx pgx.Tx) error {
		if err := requireOrgMembership(ctx, tx, userID, orgID); err != nil {
			return fmt.Errorf("admin: set user status: %w", err)
		}
		return nil
	}, nil)
}

func (r *AdminRepo) SetAccountStatus(ctx context.Context, userID, status, reason string, onChange func(tx pgx.Tx, previous string) error) (string, error) {
	return r.setUserStatus(ctx, userID, status, reason, nil, onChange)
}

var ErrOutranked = errors.New("forbidden: you cannot manage a member at or above your own role")

func (r *AdminRepo) IsSuperAdmin(ctx context.Context, userID string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE id = $1 AND platform_role = 'super_admin')`, userID,
	).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("admin: check super admin: %w", err)
	}
	return ok, nil
}

func (r *AdminRepo) SetMemberStatus(ctx context.Context, actorID, userID, orgID, status string) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("admin: set member status: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var actorRole, targetRole, previous string
	if err := tx.QueryRow(ctx,
		`SELECT role FROM org_members WHERE org_id = $1 AND user_id = $2 AND status = 'active'`, orgID, actorID,
	).Scan(&actorRole); err != nil {
		return "", fmt.Errorf("admin: set member status: actor is not an active member: %w", err)
	}
	if err := tx.QueryRow(ctx,
		`SELECT role, status FROM org_members WHERE org_id = $1 AND user_id = $2 AND status IN ('active','suspended') FOR UPDATE`,
		orgID, userID,
	).Scan(&targetRole, &previous); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("admin: set member status: user not found in this organization")
		}
		return "", fmt.Errorf("admin: set member status: lookup: %w", err)
	}
	if actorRole != middleware.RoleOwner && middleware.OrgRoleRank[actorRole] <= middleware.OrgRoleRank[targetRole] {
		return "", ErrOutranked
	}

	if previous != status {
		if _, err := tx.Exec(ctx,
			`UPDATE org_members SET status = $3, updated_at = now() WHERE org_id = $1 AND user_id = $2`,
			orgID, userID, status,
		); err != nil {
			return "", fmt.Errorf("admin: set member status: update: %w", err)
		}
		if err := session.RevokeUserSessions(ctx, tx, userID); err != nil {
			return "", fmt.Errorf("admin: set member status: %w", err)
		}
		if status != "active" {
			if err := session.RevokeMCPConnections(ctx, tx, userID, orgID); err != nil {
				return "", fmt.Errorf("admin: set member status: %w", err)
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("admin: set member status: commit: %w", err)
	}
	return previous, nil
}

func (r *AdminRepo) setUserStatus(ctx context.Context, userID, status, reason string, guard func(pgx.Tx) error, onChange func(pgx.Tx, string) error) (previous string, err error) {
	if status == "active" {
		reason = ""
	}
	var reasonArg *string
	if reason != "" {
		reasonArg = &reason
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", fmt.Errorf("admin: set user status: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if guard != nil {
		if err = guard(tx); err != nil {
			return "", fmt.Errorf("authz.setUserStatus: %w", err)
		}
	}

	if err = tx.QueryRow(ctx,
		`SELECT status FROM users WHERE id = $1 FOR UPDATE`, userID,
	).Scan(&previous); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("admin: set user status: user not found")
		}
		return "", fmt.Errorf("admin: set user status: lookup: %w", err)
	}

	bump := 0
	if previous != status {
		bump = 1
	}

	if _, err = tx.Exec(ctx,
		`UPDATE users
		 SET status = $2,
		     status_reason = $3,
		     status_changed_at = now(),
		     updated_at = now(),
		     session_version = session_version + $4
		 WHERE id = $1`,
		userID, status, reasonArg, bump,
	); err != nil {
		return "", fmt.Errorf("admin: set user status: update: %w", err)
	}

	if previous != status {
		if err = session.RevokeAllTokens(ctx, tx, userID); err != nil {
			return "", fmt.Errorf("admin: set user status: revoke refresh tokens: %w", err)
		}
		if status != "active" {
			if err = session.RevokeMCPConnections(ctx, tx, userID, ""); err != nil {
				return "", fmt.Errorf("admin: set user status: %w", err)
			}
		}
	}

	if onChange != nil {
		if err = onChange(tx, previous); err != nil {
			return "", fmt.Errorf("admin: set user status: %w", err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return "", fmt.Errorf("admin: set user status: commit: %w", err)
	}
	return previous, nil
}
