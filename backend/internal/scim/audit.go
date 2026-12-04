package scim

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func writeAudit(ctx context.Context, db execer, orgID string, actor *string, action, targetType string, targetID *string, before, after any) error {
	marshal := func(v any) (any, error) {
		if v == nil {
			return nil, nil
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	}
	b, err := marshal(before)
	if err != nil {
		return fmt.Errorf("scim: audit before: %w", err)
	}
	a, err := marshal(after)
	if err != nil {
		return fmt.Errorf("scim: audit after: %w", err)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, before_state, after_state, source)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'scim')`,
		orgID, actor, action, targetType, targetID, b, a); err != nil {
		return fmt.Errorf("scim: write audit: %w", err)
	}
	return nil
}
