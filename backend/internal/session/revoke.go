package session

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func RevokeFamilies(ctx context.Context, tx pgx.Tx, userID string, familyIDs []string) ([]string, error) {
	if len(familyIDs) == 0 {
		return nil, nil
	}
	return revoke(ctx, tx, userID, familyIDs)
}

func RevokeAllTokens(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := revoke(ctx, tx, userID, nil)
	return err
}

func RevokeUserSessions(ctx context.Context, tx pgx.Tx, userID string) error {
	if err := RevokeAllTokens(ctx, tx, userID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE users SET session_version = session_version + 1 WHERE id = $1`, userID,
	); err != nil {
		return fmt.Errorf("bump session_version: %w", err)
	}
	return nil
}

func RevokeMCPConnections(ctx context.Context, tx pgx.Tx, userID, orgID string) error {
	if _, err := tx.Exec(ctx,
		`UPDATE mcp_connections SET status = 'revoked', revoked_at = now()
		 WHERE user_id = $1 AND status = 'active' AND ($2::uuid IS NULL OR org_id = $2::uuid)`,
		userID, nullIfEmpty(orgID),
	); err != nil {
		return fmt.Errorf("revoke mcp connections: %w", err)
	}
	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func revoke(ctx context.Context, tx pgx.Tx, userID string, familyIDs []string) ([]string, error) {
	if _, err := tx.Exec(ctx, `SELECT 1 FROM users WHERE id = $1 FOR NO KEY UPDATE`, userID); err != nil {
		return nil, fmt.Errorf("revoke tokens: lock user: %w", err)
	}
	const scope = `user_id = $1 AND revoked_at IS NULL AND ($2::uuid[] IS NULL OR family_id = ANY($2::uuid[]))`
	var revoked []string
	seen := map[string]bool{}
	for {
		rows, err := tx.Query(ctx,
			`UPDATE refresh_tokens SET revoked_at = now() WHERE `+scope+` RETURNING family_id::text`,
			userID, familyIDs)
		if err != nil {
			return nil, fmt.Errorf("revoke tokens: %w", err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return nil, fmt.Errorf("revoke tokens: %w", err)
		}
		for _, id := range ids {
			if !seen[id] {
				seen[id] = true
				revoked = append(revoked, id)
			}
		}
		var left bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM refresh_tokens WHERE `+scope+`)`, userID, familyIDs,
		).Scan(&left); err != nil {
			return nil, fmt.Errorf("revoke tokens: check remaining: %w", err)
		}
		if !left {
			return revoked, nil
		}
	}
}
