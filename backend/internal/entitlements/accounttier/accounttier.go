package accounttier

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const (
	KindUser = "user"
	KindOrg  = "org"
)

var Tables = map[string]string{KindUser: "users", KindOrg: "organizations"}

func ReplaceTx(ctx context.Context, tx pgx.Tx, kind, accountID, from, to, reason string) (bool, error) {
	table, ok := Tables[kind]
	if !ok {
		return false, fmt.Errorf("accounttier: unknown account kind %q", kind)
	}
	if from == to {
		return false, nil
	}
	tag, err := tx.Exec(ctx, `UPDATE `+table+` SET tier_id = $3, updated_at = now() WHERE id = $1 AND tier_id = $2`, accountID, from, to)
	if err != nil {
		return false, fmt.Errorf("accounttier: replace %s tier: %w", kind, err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO account_tier_changes (account_kind, account_id, old_tier_id, new_tier_id, reason) VALUES ($1, $2, $3, $4, $5)`,
		kind, accountID, from, to, reason); err != nil {
		return false, fmt.Errorf("accounttier: audit tier change: %w", err)
	}
	return true, nil
}
