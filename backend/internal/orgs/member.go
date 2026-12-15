package orgs

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/authz/sysrole"
	"github.com/mindforge/backend/internal/middleware"
	"github.com/mindforge/backend/internal/session"
	"github.com/nayanjaiswal1/kit/pagination"
)

type MemberService struct {
	pool  *pgxpool.Pool
	cache *session.Cache

	invalidatePerms func(ctx context.Context, userID, orgID string) error
}

func NewMemberService(pool *pgxpool.Pool, cache *session.Cache) *MemberService {
	return &MemberService{pool: pool, cache: cache}
}

func (s *MemberService) invalidateSession(ctx context.Context, userID string) {
	if s.cache == nil {
		return
	}
	s.cache.InvalidateVersionCache(ctx, userID)
}

func (s *MemberService) invalidatePermissions(ctx context.Context, userID, orgID string) {
	if s.invalidatePerms == nil {
		return
	}
	if err := s.invalidatePerms(ctx, userID, orgID); err != nil {
		slog.Warn("orgs: invalidate permission cache", "user_id", userID, "org_id", orgID, "error", err)
	}
}

func outranks(actorRole, targetRole, actorUserID, targetUserID string) bool {
	if actorUserID == targetUserID || actorRole == RoleOwner {
		return true
	}
	return middleware.OrgRoleRank[actorRole] > middleware.OrgRoleRank[targetRole]
}

func (s *MemberService) List(ctx context.Context, orgID, cursor string, limit int) (*MemberPage, error) {
	cursorCreatedAt, cursorID, err := pagination.DecodeCursor(cursor, "orgs")
	if err != nil {
		cursor = ""
	}
	var rows pgx.Rows
	if cursor == "" {
		rows, err = s.pool.Query(ctx,
			`SELECT m.id, m.user_id, u.name, u.email, u.avatar_url, m.role, m.status, m.created_at, m.title
			 FROM org_members m
			 JOIN users u ON u.id = m.user_id
			 WHERE m.org_id = $1 AND m.status <> 'removed'
			 ORDER BY m.created_at ASC, m.id ASC
			 LIMIT $2`,
			orgID, limit+1,
		)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT m.id, m.user_id, u.name, u.email, u.avatar_url, m.role, m.status, m.created_at, m.title
			 FROM org_members m
			 JOIN users u ON u.id = m.user_id
			 WHERE m.org_id = $1 AND m.status <> 'removed'
			   AND (m.created_at, m.id) > ($2, $3)
			 ORDER BY m.created_at ASC, m.id ASC
			 LIMIT $4`,
			orgID, cursorCreatedAt, cursorID, limit+1,
		)
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: list members: query: %w", err)
	}
	defer rows.Close()

	var members []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.UserID, &m.Name, &m.Email, &m.AvatarURL, &m.Role, &m.Status, &m.JoinedAt, &m.Title); err != nil {
			return nil, fmt.Errorf("orgs: list members: scan: %w", err)
		}
		members = append(members, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("orgs: list members: rows: %w", err)
	}

	page := &MemberPage{Members: members}
	if len(members) == 0 {
		page.Members = []Member{}
	}
	if len(members) > limit {
		page.Members = members[:limit]
		last := page.Members[limit-1]
		page.NextCursor = pagination.EncodeCursor(last.JoinedAt, last.ID)
	}
	return page, nil
}

func (s *MemberService) Update(ctx context.Context, orgID, actorUserID, actorRole, memberID string, req UpdateMemberRequest) (*Member, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("orgs: update member: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var target Member
	err = tx.QueryRow(ctx,
		`SELECT m.id, m.user_id, u.name, u.email, u.avatar_url, m.role, m.status, m.created_at, m.title
		 FROM org_members m
		 JOIN users u ON u.id = m.user_id
		 WHERE m.id = $1 AND m.org_id = $2
		 FOR UPDATE OF m`,
		memberID, orgID,
	).Scan(&target.ID, &target.UserID, &target.Name, &target.Email, &target.AvatarURL, &target.Role, &target.Status, &target.JoinedAt, &target.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: update member: fetch target: %w", err)
	}

	if target.Role == RoleOwner && actorRole != RoleOwner {
		return nil, ErrForbidden
	}
	if !outranks(actorRole, target.Role, actorUserID, target.UserID) {
		return nil, ErrForbidden
	}

	if req.Role != nil {
		if !CanGrantRole(actorRole, *req.Role) {
			return nil, ErrForbidden
		}

		if actorRole != RoleOwner && middleware.OrgRoleRank[*req.Role] >= middleware.OrgRoleRank[actorRole] {
			return nil, ErrForbidden
		}
	}

	setClauses := []string{"updated_at = now()"}
	args := []any{}
	argIdx := 1

	if req.Role != nil {
		setClauses = append(setClauses, fmt.Sprintf("role = $%d", argIdx))
		args = append(args, *req.Role)
		argIdx++
	}
	if req.Status != nil {
		if target.Role == RoleOwner && actorRole != RoleOwner {
			return nil, ErrForbidden
		}
		allowed := map[string]bool{MemberActive: true, MemberSuspended: true}
		if !allowed[*req.Status] {
			return nil, fmt.Errorf("invalid_status")
		}
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *req.Status)
		argIdx++
	}
	if req.Title != nil {
		title, err := normalizeTitle(*req.Title)
		if err != nil {
			return nil, err
		}
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, title)
		argIdx++
	}

	args = append(args, memberID, orgID)
	query := fmt.Sprintf(
		`UPDATE org_members SET %s WHERE id = $%d AND org_id = $%d
		 RETURNING id, user_id, role, status, created_at`,
		strings.Join(setClauses, ", "), argIdx, argIdx+1,
	)

	var updated Member
	err = tx.QueryRow(ctx, query, args...).Scan(
		&updated.ID, &updated.UserID, &updated.Role, &updated.Status, &updated.JoinedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" && strings.Contains(pgErr.ConstraintName, "last_owner") {
			return nil, ErrLastOwner
		}
		return nil, fmt.Errorf("orgs: update member: %w", err)
	}

	roleChanged := req.Role != nil && *req.Role != target.Role
	statusChanged := req.Status != nil && *req.Status != target.Status
	if roleChanged {
		if err := sysrole.Sync(ctx, tx, orgID, updated.UserID, updated.Role, target.Role); err != nil {
			return nil, fmt.Errorf("orgs: update member: %w", err)
		}
	}

	if roleChanged || statusChanged {
		if _, err := tx.Exec(ctx,
			`UPDATE users SET session_version = session_version + 1 WHERE id = $1`,
			updated.UserID,
		); err != nil {
			return nil, fmt.Errorf("orgs: update member: bump session_version: %w", err)
		}
	}
	if statusChanged && updated.Status != MemberActive {
		if err := session.RevokeMCPConnections(ctx, tx, updated.UserID, orgID); err != nil {
			return nil, fmt.Errorf("orgs: update member: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("orgs: update member: commit: %w", err)
	}

	if roleChanged || statusChanged {
		s.invalidateSession(ctx, updated.UserID)
		s.invalidatePermissions(ctx, updated.UserID, orgID)
	}

	result, err := s.fetchMember(ctx, orgID, memberID)
	if err != nil {
		return nil, err
	}

	writeAuditLog(ctx, s.pool, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorUserID,
		Action:      "member.updated",
		TargetType:  "member",
		TargetID:    &memberID,
		BeforeState: target,
		AfterState:  result,
	})

	return result, nil
}

func (s *MemberService) Remove(ctx context.Context, orgID, actorUserID, actorRole, memberID string) error {
	var target Member
	err := s.pool.QueryRow(ctx,
		`SELECT m.id, m.user_id, m.role, m.status FROM org_members m WHERE m.id = $1 AND m.org_id = $2`,
		memberID, orgID,
	).Scan(&target.ID, &target.UserID, &target.Role, &target.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("orgs: remove member: fetch target: %w", err)
	}
	if target.Role == RoleOwner && actorRole != RoleOwner {
		return ErrForbidden
	}
	if !outranks(actorRole, target.Role, actorUserID, target.UserID) {
		return ErrForbidden
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("orgs: remove member: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx,
		`UPDATE org_members SET status = 'removed', updated_at = now() WHERE id = $1 AND org_id = $2`,
		memberID, orgID,
	); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" && strings.Contains(pgErr.ConstraintName, "last_owner") {
			return ErrLastOwner
		}
		return fmt.Errorf("orgs: remove member: %w", err)
	}

	if err := removeFromOrgWorkspaces(ctx, tx, orgID, target.UserID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND org_id = $2`, target.UserID, orgID); err != nil {
		return fmt.Errorf("orgs: remove member: revoke roles: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_permission_overrides WHERE user_id = $1 AND org_id = $2`, target.UserID, orgID); err != nil {
		return fmt.Errorf("orgs: remove member: revoke permission overrides: %w", err)
	}

	if err := session.RevokeUserSessions(ctx, tx, target.UserID); err != nil {
		return fmt.Errorf("orgs: remove member: %w", err)
	}
	if err := session.RevokeMCPConnections(ctx, tx, target.UserID, orgID); err != nil {
		return fmt.Errorf("orgs: remove member: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("orgs: remove member: commit: %w", err)
	}
	s.invalidatePermissions(ctx, target.UserID, orgID)
	s.invalidateSession(ctx, target.UserID)

	writeAuditLog(ctx, s.pool, auditEntry{
		OrgID:       orgID,
		ActorUserID: &actorUserID,
		Action:      "member.removed",
		TargetType:  "member",
		TargetID:    &memberID,
		BeforeState: target,
	})
	return nil
}

func removeFromOrgWorkspaces(ctx context.Context, tx pgx.Tx, orgID, userID string) error {
	rows, err := tx.Query(ctx,
		`SELECT p.id FROM workspace_projects p
		   JOIN project_members pm ON pm.project_id = p.id
		  WHERE p.org_id = $1 AND pm.user_id = $2 AND pm.role = 'owner' AND pm.status = 'active'`,
		orgID, userID,
	)
	if err != nil {
		return fmt.Errorf("orgs: remove member: find owned workspaces: %w", err)
	}
	var ownedProjectIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return fmt.Errorf("orgs: remove member: scan owned workspace: %w", err)
		}
		ownedProjectIDs = append(ownedProjectIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("orgs: remove member: iterate owned workspaces: %w", err)
	}
	for _, id := range ownedProjectIDs {
		slog.WarnContext(ctx, "orgs: org member removed while still owning a project workspace; ownership left in place",
			"org_id", orgID, "user_id", userID, "project_id", id)
	}

	if _, err := tx.Exec(ctx,
		`UPDATE project_members SET status = 'removed', left_at = now(), updated_at = now()
		  WHERE user_id = $2 AND role <> 'owner' AND status IN ('invited', 'active')
		    AND project_id IN (SELECT id FROM workspace_projects WHERE org_id = $1)`,
		orgID, userID,
	); err != nil {
		return fmt.Errorf("orgs: remove member: leave workspaces: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`DELETE FROM project_track_members
		  WHERE user_id = $2 AND project_id IN (SELECT id FROM workspace_projects WHERE org_id = $1)`,
		orgID, userID,
	); err != nil {
		return fmt.Errorf("orgs: remove member: delete track memberships: %w", err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO work_item_events (project_id, item_id, source, kind, field, from_value, reason)
		 SELECT w.project_id, w.id, 'system', 'unassign', 'owner', $2::uuid::text, 'member removed from organization'
		   FROM work_item_assignees wia
		   JOIN work_items w ON w.id = wia.item_id
		  WHERE wia.user_id = $2::uuid AND wia.role = 'owner'
		    AND w.project_id IN (SELECT id FROM workspace_projects WHERE org_id = $1)
		    AND w.archived_at IS NULL AND w.status NOT IN ('done','wont_do')`,
		orgID, userID,
	); err != nil {
		return fmt.Errorf("orgs: remove member: log owner unassign events: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM work_item_assignees wia USING work_items w
		  WHERE wia.item_id = w.id AND wia.user_id = $2
		    AND w.project_id IN (SELECT id FROM workspace_projects WHERE org_id = $1)
		    AND w.archived_at IS NULL AND w.status NOT IN ('done','wont_do')`,
		orgID, userID,
	); err != nil {
		return fmt.Errorf("orgs: remove member: drop open item assignments: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE project_tracks SET lead_user_id = NULL, updated_at = now()
		  WHERE lead_user_id = $2 AND project_id IN (SELECT id FROM workspace_projects WHERE org_id = $1)`,
		orgID, userID,
	); err != nil {
		return fmt.Errorf("orgs: remove member: clear led tracks: %w", err)
	}
	return nil
}

func (s *MemberService) fetchMember(ctx context.Context, orgID, memberID string) (*Member, error) {
	var m Member
	err := s.pool.QueryRow(ctx,
		`SELECT m.id, m.user_id, u.name, u.email, u.avatar_url, m.role, m.status, m.created_at, m.title
		 FROM org_members m
		 JOIN users u ON u.id = m.user_id
		 WHERE m.id = $1 AND m.org_id = $2`,
		memberID, orgID,
	).Scan(&m.ID, &m.UserID, &m.Name, &m.Email, &m.AvatarURL, &m.Role, &m.Status, &m.JoinedAt, &m.Title)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("orgs: fetch member: %w", err)
	}
	return &m, nil
}

func normalizeTitle(raw string) (*string, error) {
	title := strings.TrimSpace(raw)
	if title == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(title) > 100 {
		return nil, ErrInvalidTitle
	}
	return &title, nil
}
