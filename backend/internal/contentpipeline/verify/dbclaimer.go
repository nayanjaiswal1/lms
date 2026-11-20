package verify

import (
	"context"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MaxPendingPerTenant bounds one tenant's queued + running jobs.
const MaxPendingPerTenant = 2

const maxJobErrorBytes = 500

var (
	// ErrBacklog means the tenant already has MaxPendingPerTenant live jobs.
	ErrBacklog = errors.New("verify: tenant verification backlog is full")
	// ErrDuplicate means the release already has a queued or running job.
	ErrDuplicate = errors.New("verify: release is already queued for verification")
)

// DBClaimer is the multi-replica Claimer over content_verify_jobs (migration
// 043). A Job's Payload is the release id (text form of a uuid) and its
// TenantID the org id. Every claim runs under one advisory lock so the
// per-tenant running cap cannot be overshot by concurrent workers; the
// SKIP LOCKED row lock keeps a claimed row away from other transactions.
type DBClaimer struct {
	pool *pgxpool.Pool
	// staleAfter reclaims a 'running' job whose worker vanished (crash,
	// partition): it is failed so the tenant's slot frees. It must exceed the
	// queue's job timeout.
	staleAfter time.Duration
}

func NewDBClaimer(pool *pgxpool.Pool, staleAfter time.Duration) *DBClaimer {
	return &DBClaimer{pool: pool, staleAfter: staleAfter}
}

func (c *DBClaimer) Enqueue(ctx context.Context, j Job) error {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("verify.DBClaimer.Enqueue: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('content_verify_enqueue:' || $1::text, 0))`, j.TenantID); err != nil {
		return fmt.Errorf("verify.DBClaimer.Enqueue: lock: %w", err)
	}
	var pending int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM content_verify_jobs WHERE org_id = $1 AND state IN ('queued','running')`, j.TenantID).Scan(&pending); err != nil {
		return fmt.Errorf("verify.DBClaimer.Enqueue: count: %w", err)
	}
	tag, err := tx.Exec(ctx, `INSERT INTO content_verify_jobs (id, org_id, release_id) VALUES ($1, $2, $3)
		ON CONFLICT (release_id) WHERE state IN ('queued','running') DO NOTHING`, j.ID, j.TenantID, string(j.Payload))
	if err != nil {
		return fmt.Errorf("verify.DBClaimer.Enqueue: insert: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrDuplicate
	}
	if pending >= MaxPendingPerTenant {
		return ErrBacklog // rolled back: the row above is not kept
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("verify.DBClaimer.Enqueue: commit: %w", err)
	}
	return nil
}

// Claim picks the queued job of the tenant served least recently among tenants
// below tenantCap running jobs (FIFO within a tenant).
func (c *DBClaimer) Claim(ctx context.Context, tenantCap int) (*Job, error) {
	tx, err := c.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("verify.DBClaimer.Claim: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('content_verify_claim', 0))`); err != nil {
		return nil, fmt.Errorf("verify.DBClaimer.Claim: lock: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE content_verify_jobs SET state = 'failed', finished_at = now(), error = 'verification worker lost (timed out)'
		WHERE state = 'running' AND claimed_at < now() - make_interval(secs => $1)`, c.staleAfter.Seconds()); err != nil {
		return nil, fmt.Errorf("verify.DBClaimer.Claim: reclaim stale: %w", err)
	}
	var j Job
	var payload string
	err = tx.QueryRow(ctx, `
		WITH picked AS (
			SELECT q.id FROM content_verify_jobs q
			WHERE q.state = 'queued'
			  AND (SELECT count(*) FROM content_verify_jobs r WHERE r.org_id = q.org_id AND r.state = 'running') < $1
			ORDER BY (SELECT coalesce(max(s.claimed_at), '-infinity'::timestamptz) FROM content_verify_jobs s WHERE s.org_id = q.org_id), q.created_at
			LIMIT 1 FOR UPDATE SKIP LOCKED)
		UPDATE content_verify_jobs j SET state = 'running', claimed_at = now()
		FROM picked WHERE j.id = picked.id
		RETURNING j.id::text, j.org_id::text, j.release_id::text`, tenantCap).Scan(&j.ID, &j.TenantID, &payload)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, tx.Commit(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("verify.DBClaimer.Claim: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("verify.DBClaimer.Claim: commit: %w", err)
	}
	j.Payload = []byte(payload)
	return &j, nil
}

// Complete records the outcome. A job already reclaimed as stale keeps its
// failed state.
func (c *DBClaimer) Complete(ctx context.Context, id string, jobErr error) error {
	state, msg := "done", (*string)(nil)
	if jobErr != nil {
		s := truncateUTF8(jobErr.Error(), maxJobErrorBytes)
		state, msg = "failed", &s
	}
	if _, err := c.pool.Exec(ctx, `UPDATE content_verify_jobs SET state = $2, error = $3, finished_at = now() WHERE id = $1 AND state = 'running'`, id, state, msg); err != nil {
		return fmt.Errorf("verify.DBClaimer.Complete: %w", err)
	}
	return nil
}

func truncateUTF8(s string, n int) string {
	if len(s) <= n {
		return s
	}
	s = s[:n]
	for !utf8.ValidString(s) {
		s = s[:len(s)-1]
	}
	return s
}
