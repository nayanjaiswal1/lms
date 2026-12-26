package authz

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepo struct {
	pool *pgxpool.Pool
}

func NewAuditRepo(pool *pgxpool.Pool) *AuditRepo {
	return &AuditRepo{pool: pool}
}

func (r *AuditRepo) Write(ctx context.Context, orgID, actorID, action, entityType, entityID string, diff *AuditDiff) error {
	var before, after json.RawMessage
	var targetID *string

	if isValidUUID(entityID) {
		targetID = &entityID
		if diff != nil {
			before, _ = json.Marshal(diff.Before)
			after, _ = json.Marshal(diff.After)
		}
	} else if diff != nil {
		before, _ = json.Marshal(diff.Before)
		afterMap := map[string]any{"original_entity_id": entityID}
		if diff.After != nil {
			if b, err := json.Marshal(diff.After); err == nil {
				_ = json.Unmarshal(b, &afterMap)
				afterMap["original_entity_id"] = entityID
			}
		}
		after, _ = json.Marshal(afterMap)
	} else {
		after, _ = json.Marshal(map[string]any{"original_entity_id": entityID})
	}

	const q = `
		INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, now())`

	var actorParam interface{}
	if actorID != "" {
		actorParam = actorID
	}

	_, err := r.pool.Exec(ctx, q, orgID, actorParam, action, entityType, targetID, before, after)
	if err != nil {
		return fmt.Errorf("audit: write: %w", err)
	}
	return nil
}

func (r *AuditRepo) List(ctx context.Context, params ListAuditParams) ([]AuditEntry, int, error) {
	limit := params.Limit
	switch {
	case limit <= 0:
		limit = 20
	case limit > 100:
		limit = 100
	}

	args := []interface{}{params.OrgID}
	where := "WHERE org_id = $1"

	if params.EntityType != "" {
		args = append(args, params.EntityType)
		where += fmt.Sprintf(" AND target_type = $%d", len(args))
	}
	if params.EntityID != "" {
		args = append(args, params.EntityID)

		where += fmt.Sprintf(" AND target_id::text = $%d", len(args))
	}

	if params.SubjectID != "" {
		args = append(args, params.SubjectID)
		n := len(args)

		where += fmt.Sprintf(` AND (target_id = $%[1]d::uuid OR actor_user_id = $%[1]d::uuid
			OR target_id IN (SELECT id FROM org_members WHERE user_id = $%[1]d::uuid AND org_id = $1))`, n)
	}

	if params.Action != "" {
		args = append(args, params.Action)
		where += fmt.Sprintf(" AND action = $%d", len(args))
	} else {
		where += " AND NOT (source = 'mcp' AND before_state IS NULL AND after_state IS NULL)"
	}
	if params.ActorID != "" {
		args = append(args, params.ActorID)
		where += fmt.Sprintf(" AND actor_user_id = $%d::uuid", len(args))
	}

	countQ := "SELECT COUNT(*) FROM audit_logs " + where
	var total int
	if err := r.pool.QueryRow(ctx, countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("audit: list: count: %w", err)
	}

	args = append(args, limit, params.Offset)
	listQ := fmt.Sprintf(`
		SELECT al.id, al.org_id, al.actor_user_id, al.action, al.target_type, al.target_id,
			al.before_state, al.after_state, al.created_at, u.name, u.email,
			host(al.ip_address), o.name
		FROM audit_logs al
		LEFT JOIN users u ON u.id = al.actor_user_id
		LEFT JOIN organizations o ON o.id = al.org_id
		%s
		ORDER BY al.created_at DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, listQ, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("audit: list: %w", err)
	}
	defer rows.Close()

	var entries []AuditEntry
	for rows.Next() {
		var e AuditEntry
		var orgID pgtype.UUID
		var actorID pgtype.UUID
		var targetID pgtype.UUID
		var before, after []byte

		if err := rows.Scan(
			&e.ID,
			&orgID,
			&actorID,
			&e.Action,
			&e.EntityType,
			&targetID,
			&before,
			&after,
			&e.CreatedAt,
			&e.ActorName,
			&e.ActorEmail,
			&e.IPAddress,
			&e.OrgName,
		); err != nil {
			return nil, 0, fmt.Errorf("audit: list: scan: %w", err)
		}

		if orgID.Valid {
			s := uuidToString(orgID)
			e.OrgID = &s
		}
		if actorID.Valid {
			s := uuidToString(actorID)
			e.ActorID = &s
		}
		if targetID.Valid {
			e.EntityID = uuidToString(targetID)
		}

		diff := AuditDiff{}
		if before != nil {
			_ = json.Unmarshal(before, &diff.Before)
		}
		if after != nil {
			_ = json.Unmarshal(after, &diff.After)
		}
		if diffJSON, err := json.Marshal(diff); err == nil {
			e.Diff = diffJSON
		}

		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("audit: list: %w", err)
	}
	if entries == nil {
		entries = []AuditEntry{}
	}
	return entries, total, nil
}

const auditActionsMax = 500

func (r *AuditRepo) ListActions(ctx context.Context, orgID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT DISTINCT action FROM audit_logs WHERE org_id = $1 ORDER BY action LIMIT $2`, orgID, auditActionsMax)
	if err != nil {
		return nil, fmt.Errorf("audit: list actions: %w", err)
	}
	defer rows.Close()
	actions := []string{}
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, fmt.Errorf("audit: list actions: scan: %w", err)
		}
		actions = append(actions, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("audit: list actions: %w", err)
	}
	return actions, nil
}

func (r *AuditRepo) ListSecurityEvents(ctx context.Context, userID string, limit int) ([]SecurityEvent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT event, ip, ts FROM auth_events WHERE user_id = $1 ORDER BY ts DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("audit: security events: %w", err)
	}
	defer rows.Close()
	events := []SecurityEvent{}
	for rows.Next() {
		var e SecurityEvent
		if err := rows.Scan(&e.Event, &e.IP, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("audit: security events: scan: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("audit: security events: %w", err)
	}
	return events, nil
}

func uuidToString(u pgtype.UUID) string {
	b := u.Bytes
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
