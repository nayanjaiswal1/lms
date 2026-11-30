package session

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Every refresh-token revocation goes through this file.
//
// A single UPDATE is not enough under READ COMMITTED. A refresh revokes the
// live row and inserts its replacement in one transaction; a revoking UPDATE
// that waited on that row re-checks only the row itself, skips it, and never
// sees the replacement, which then stays live. The next statement does see it,
// so revoke repeats until a fresh statement finds nothing live. At that point no
// later refresh can succeed either: each one needs a live parent.

// RevokeFamilies revokes the live tokens of userID's listed session families in
// the caller's transaction and returns the families it revoked. After commit,
// pass them to Cache.EndFamilies so their access tokens stop working.
func RevokeFamilies(ctx context.Context, tx pgx.Tx, userID string, familyIDs []string) ([]string, error) {
	if len(familyIDs) == 0 {
		return nil, nil
	}
	return revoke(ctx, tx, userID, familyIDs)
}

// RevokeAllTokens revokes every refresh token of userID in the caller's
// transaction. It does not end access tokens: the caller must also bump
// users.session_version (RevokeUserSessions does both).
func RevokeAllTokens(ctx context.Context, tx pgx.Tx, userID string) error {
	_, err := revoke(ctx, tx, userID, nil)
	return err
}

// RevokeUserSessions ends every session of userID in the caller's transaction:
// all refresh tokens are revoked and session_version is bumped so live access
// tokens die too. Callers invalidate the version cache after commit.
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

// revoke revokes userID's live tokens in familyIDs, or in every family when
// familyIDs is nil.
func revoke(ctx context.Context, tx pgx.Tx, userID string, familyIDs []string) ([]string, error) {
	// The user row is locked before any token row, as sign-in does, so two
	// revocations of one account queue up instead of deadlocking. NO KEY UPDATE
	// leaves a refresh free to insert rows that reference the user.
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
