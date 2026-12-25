package sysrole

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func SeatAvailable(ctx context.Context, tx pgx.Tx, orgID string) (bool, error) {
	var limit *int
	var active int
	if err := tx.QueryRow(ctx,
		`SELECT o.seat_limit, (SELECT count(*) FROM org_members WHERE org_id = o.id AND status = 'active')
		 FROM organizations o WHERE o.id = $1 FOR UPDATE`, orgID).Scan(&limit, &active); err != nil {
		return false, fmt.Errorf("sysrole: seat check: %w", err)
	}
	return limit == nil || active < *limit, nil
}
