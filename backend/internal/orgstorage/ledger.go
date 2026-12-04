package orgstorage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/entitlements"
)

var ErrLimitExceeded = errors.New("orgstorage: storage limit exceeded")

type LimitError struct {
	Key   string
	Used  int64
	Limit int64
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("orgstorage: %s limit exceeded (%d of %d)", e.Key, e.Used, e.Limit)
}

func (e *LimitError) Unwrap() error { return ErrLimitExceeded }

const LimitCode = "limit_exceeded"

const unlimited = int64(1) << 62

var (
	totalStart = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	totalEnd   = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)
)

type Ledger struct {
	pool         *pgxpool.Pool
	ent          *entitlements.Service
	defaultOrgID string
}

func NewLedger(pool *pgxpool.Pool, ent *entitlements.Service, defaultOrgID string) *Ledger {
	return &Ledger{pool: pool, ent: ent, defaultOrgID: defaultOrgID}
}

func (l *Ledger) Reserve(ctx context.Context, orgID, key string, size int64) error {
	if size < 0 {
		return fmt.Errorf("orgstorage: negative size %d", size)
	}
	limit := unlimited
	if orgID != l.defaultOrgID {
		n, found, err := l.ent.OrgQuotaLimit(ctx, orgID, entitlements.StorageQuotaKey)
		if err != nil {
			return fmt.Errorf("orgstorage: limit: %w", err)
		}
		if found {
			limit = n
		}
	}
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("orgstorage: begin reserve: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx,
		`INSERT INTO course_assets (org_id, storage_key, size_bytes) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		orgID, key, size)
	if err != nil {
		return fmt.Errorf("orgstorage: record asset: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}

	var used int64
	err = tx.QueryRow(ctx,
		`INSERT INTO usage_counters (account_id, feature_key, period_start, period_end, used_count, updated_at)
		 SELECT $1::uuid, $2::text, $3::date, $4::date, $5::bigint, now() WHERE $5::bigint <= $6::bigint
		 ON CONFLICT (account_id, feature_key, period_start) DO UPDATE
		   SET used_count = usage_counters.used_count + EXCLUDED.used_count, updated_at = now()
		   WHERE usage_counters.used_count + EXCLUDED.used_count <= $6::bigint
		 RETURNING used_count`,
		orgID, entitlements.StorageQuotaKey, totalStart, totalEnd, size, limit).Scan(&used)
	if errors.Is(err, pgx.ErrNoRows) {
		cur, uerr := l.Used(ctx, orgID)
		if uerr != nil {
			return uerr
		}
		return &LimitError{Key: entitlements.StorageQuotaKey, Used: cur, Limit: limit}
	}
	if err != nil {
		return fmt.Errorf("orgstorage: reserve: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("orgstorage: commit reserve: %w", err)
	}
	return nil
}

func Release(ctx context.Context, tx pgx.Tx, orgID, key string) error {
	var size int64
	err := tx.QueryRow(ctx,
		`DELETE FROM course_assets WHERE org_id = $1 AND storage_key = $2 RETURNING size_bytes`,
		orgID, key).Scan(&size)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("orgstorage: release asset: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE usage_counters SET used_count = GREATEST(used_count - $3, 0), updated_at = now()
		 WHERE account_id = $1 AND feature_key = $2 AND period_start = $4`,
		orgID, entitlements.StorageQuotaKey, size, totalStart); err != nil {
		return fmt.Errorf("orgstorage: decrement: %w", err)
	}
	return nil
}

func (l *Ledger) Discard(ctx context.Context, orgID, key string) error {
	tx, err := l.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("orgstorage: begin discard: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := Release(ctx, tx, orgID, key); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (l *Ledger) Used(ctx context.Context, orgID string) (int64, error) {
	var used int64
	err := l.pool.QueryRow(ctx,
		`SELECT used_count FROM usage_counters WHERE account_id = $1 AND feature_key = $2 AND period_start = $3`,
		orgID, entitlements.StorageQuotaKey, totalStart).Scan(&used)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("orgstorage: used: %w", err)
	}
	return used, nil
}
