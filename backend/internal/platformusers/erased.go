package platformusers

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/pagination"
	"github.com/mindforge/backend/internal/privacy"
)

// ErasedAccount is one account that asked for deletion. Erasure runs at once
// (privacy.AnonymizeAndDeletePII), so there is no pending window: the name and
// email are already scrubbed and only the id and the erasure time remain.
type ErasedAccount struct {
	ID       string    `json:"id"`
	ErasedAt time.Time `json:"erased_at"`
}

// ListErased pages the erased accounts, newest first.
func (s *Service) ListErased(ctx context.Context, p pagination.Params) (pagination.Page[ErasedAccount], error) {
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[ErasedAccount]{
		Select:  `SELECT id::text, status_changed_at FROM users WHERE status_reason = $1 AND status_changed_at IS NOT NULL`,
		Args:    []any{privacy.DeletionReason},
		TimeCol: "status_changed_at",
		IDCol:   "id",
		Scan: func(rows pgx.Rows) (ErasedAccount, error) {
			var a ErasedAccount
			err := rows.Scan(&a.ID, &a.ErasedAt)
			return a, err
		},
		Key: func(a ErasedAccount) (time.Time, string) { return a.ErasedAt, a.ID },
	})
	if err != nil {
		return page, fmt.Errorf("platformusers: list erased: %w", err)
	}
	return page, nil
}
