// Package orgstorage enforces the per-org course-file storage quota. Every
// stored upload is a course_assets row with its size, and the running total
// lives in usage_counters under entitlements.StorageQuotaKey, so a check +
// reserve is one atomic UPDATE and a release gives back exactly what the
// upload reserved.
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

// ErrLimitExceeded is a reservation that would pass the org's plan limit.
var ErrLimitExceeded = errors.New("orgstorage: storage limit exceeded")

// LimitError carries the stable code, key and standing the API returns.
type LimitError struct {
	Key   string
	Used  int64
	Limit int64
}

func (e *LimitError) Error() string {
	return fmt.Sprintf("orgstorage: %s limit exceeded (%d of %d)", e.Key, e.Used, e.Limit)
}

func (e *LimitError) Unwrap() error { return ErrLimitExceeded }

// LimitCode is the stable machine-readable code of a LimitError response.
const LimitCode = "limit_exceeded"

// unlimited stands in for "no limit row"; far from int64 overflow when added to.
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

// NewLedger builds the ledger. defaultOrgID is the shared org every individual
// user sits in: it is recorded but never limited, since its org tier is not a
// customer's plan.
func NewLedger(pool *pgxpool.Pool, ent *entitlements.Service, defaultOrgID string) *Ledger {
	return &Ledger{pool: pool, ent: ent, defaultOrgID: defaultOrgID}
}

// Reserve records an upload of size bytes under key and counts it against orgID's
// limit, in one transaction. Re-reserving a key that is already recorded is a
// no-op, so a retry never double-counts. Over the limit it returns a *LimitError.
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
	// The WHERE on the conflict branch is the check: no row back means the
	// total would pass the limit. A first row has no conflict, so its size is
	// compared up front.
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

// Release removes key's ledger row and gives its bytes back inside tx, so the
// caller's delete and the decrement commit together. A key with no row is a no-op.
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

// Discard releases key in its own transaction, for an upload that failed after
// it was reserved.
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

// Used returns the bytes counted against orgID.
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
