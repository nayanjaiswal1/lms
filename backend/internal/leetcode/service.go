package leetcode

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/paths"
)

// ErrNotLinked: the user has no linked LeetCode account.
var ErrNotLinked = errors.New("leetcode: no linked account")

const (
	// autoSyncEvery is how stale an account gets before the hourly job syncs it again.
	autoSyncEvery = 6 * time.Hour
	// autoSyncBatch caps the accounts one job run syncs, and autoSyncPause spaces their requests,
	// so the job stays a polite client of LeetCode.
	// ponytail: one sequential batch per hour (~300 accounts × 4 syncs a day ≈ 1,800 linked accounts
	// fully covered); past that, fan out one job per account like weekly_recap.user.
	autoSyncBatch = 300
	autoSyncPause = 500 * time.Millisecond

	// lastErr* are what the settings card shows when the latest sync failed.
	lastErrNotFound = "LeetCode no longer has a user with this username."
	lastErrUpstream = "LeetCode didn't respond; the next sync will retry."
)

// Account is a user's linked LeetCode account and how its latest sync went.
type Account struct {
	Username         string     `json:"username"`
	LinkedAt         time.Time  `json:"linked_at"`
	LastSyncedAt     *time.Time `json:"last_synced_at"`
	LastFullImportAt *time.Time `json:"last_full_import_at"`
	LastMarked       int        `json:"last_marked"`
	LastError        *string    `json:"last_error"`
}

// SyncResult is one sync: how many solves LeetCode reported and how many were newly marked done.
type SyncResult struct {
	Checked int     `json:"checked"`
	Marked  int     `json:"marked"`
	Account Account `json:"account"`
}

type Service struct {
	pool   *pgxpool.Pool
	client *client
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, client: newClient()}
}

const accountSelect = `SELECT username, linked_at, last_synced_at, last_full_import_at, last_marked, last_error
	  FROM leetcode_accounts WHERE user_id = $1`

// Get returns the user's linked account, ErrNotLinked when there is none.
func (s *Service) Get(ctx context.Context, userID string) (Account, error) {
	var a Account
	err := s.pool.QueryRow(ctx, accountSelect, userID).Scan(
		&a.Username, &a.LinkedAt, &a.LastSyncedAt, &a.LastFullImportAt, &a.LastMarked, &a.LastError)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotLinked
	}
	if err != nil {
		return Account{}, fmt.Errorf("leetcode: get account: %w", err)
	}
	return a, nil
}

// Link checks that username exists on LeetCode, links it (replacing any earlier one) and imports
// its recent solves.
func (s *Service) Link(ctx context.Context, userID, username string) (SyncResult, error) {
	canonical, solves, err := s.client.recent(ctx, username)
	if err != nil {
		return SyncResult{}, err
	}
	return s.save(ctx, userID, canonical, solves, false)
}

// Sync imports the linked account's recent solves. A failure is recorded on the account so the
// settings card can say why auto-sync stopped marking problems.
func (s *Service) Sync(ctx context.Context, userID string) (SyncResult, error) {
	a, err := s.Get(ctx, userID)
	if err != nil {
		return SyncResult{}, err
	}
	canonical, solves, err := s.client.recent(ctx, a.Username)
	if err != nil {
		msg := lastErrUpstream
		if errors.Is(err, ErrUserNotFound) {
			msg = lastErrNotFound
		}
		if _, recErr := s.pool.Exec(ctx,
			`UPDATE leetcode_accounts SET last_synced_at = now(), last_error = $2 WHERE user_id = $1`,
			userID, msg); recErr != nil {
			return SyncResult{}, fmt.Errorf("leetcode: sync: record error: %w (sync: %w)", recErr, err)
		}
		return SyncResult{}, err
	}
	return s.save(ctx, userID, canonical, solves, false)
}

// Import uses a LEETCODE_SESSION cookie once to import every problem its owner solved, and links
// that owner's username. The cookie is never stored.
func (s *Service) Import(ctx context.Context, userID, session string) (SyncResult, error) {
	username, solves, err := s.client.allSolved(ctx, session)
	if err != nil {
		return SyncResult{}, err
	}
	// The full list is undated; the recent list adds real dates for the latest solves, so those
	// still enter the revision schedule. It goes first: MarkSolved keeps the first copy of a slug.
	if _, recent, err := s.client.recent(ctx, username); err == nil {
		solves = append(recent, solves...)
	} else {
		slog.WarnContext(ctx, "leetcode: import: recent solves unavailable, importing undated", "error", err)
	}
	return s.save(ctx, userID, username, solves, true)
}

// Unlink forgets the linked account; progress it marked stays.
func (s *Service) Unlink(ctx context.Context, userID string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM leetcode_accounts WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("leetcode: unlink: %w", err)
	}
	return nil
}

// save links username to userID and marks solves done, in one transaction.
func (s *Service) save(ctx context.Context, userID, username string, solves []paths.ExternalSolve, full bool) (SyncResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SyncResult{}, fmt.Errorf("leetcode: save: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	marked, err := paths.MarkSolved(ctx, tx, userID, solves, time.Now())
	if err != nil {
		return SyncResult{}, fmt.Errorf("leetcode: save: %w", err)
	}
	// A different username starts a new link; the same one keeps linked_at and its last full import.
	if _, err := tx.Exec(ctx,
		`INSERT INTO leetcode_accounts (user_id, username, last_synced_at, last_full_import_at, last_marked)
		 VALUES ($1, $2, now(), CASE WHEN $3 THEN now() END, $4)
		 ON CONFLICT (user_id) DO UPDATE SET
		   username = EXCLUDED.username,
		   linked_at = CASE WHEN leetcode_accounts.username = EXCLUDED.username THEN leetcode_accounts.linked_at ELSE now() END,
		   last_full_import_at = CASE WHEN $3 THEN now()
		                              WHEN leetcode_accounts.username = EXCLUDED.username THEN leetcode_accounts.last_full_import_at END,
		   last_synced_at = now(), last_marked = EXCLUDED.last_marked, last_error = NULL`,
		userID, username, full, marked); err != nil {
		return SyncResult{}, fmt.Errorf("leetcode: save: account: %w", err)
	}
	var a Account
	if err := tx.QueryRow(ctx, accountSelect, userID).Scan(
		&a.Username, &a.LinkedAt, &a.LastSyncedAt, &a.LastFullImportAt, &a.LastMarked, &a.LastError); err != nil {
		return SyncResult{}, fmt.Errorf("leetcode: save: reload: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return SyncResult{}, fmt.Errorf("leetcode: save: commit: %w", err)
	}
	return SyncResult{Checked: len(solves), Marked: marked, Account: a}, nil
}

// SyncStale is the auto-sync job: it syncs the accounts not synced for autoSyncEvery, stalest first.
// One account failing never stops the rest; it is recorded on that account (see Sync).
func (s *Service) SyncStale(ctx context.Context) (synced int, err error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id FROM leetcode_accounts
		  WHERE last_synced_at IS NULL OR last_synced_at < now() - make_interval(secs => $1)
		  ORDER BY last_synced_at NULLS FIRST LIMIT $2`,
		autoSyncEvery.Seconds(), autoSyncBatch)
	if err != nil {
		return 0, fmt.Errorf("leetcode: sync stale: list: %w", err)
	}
	userIDs, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("leetcode: sync stale: scan: %w", err)
	}
	for i, id := range userIDs {
		if i > 0 {
			select {
			case <-ctx.Done():
				return synced, ctx.Err()
			case <-time.After(autoSyncPause):
			}
		}
		if _, err := s.Sync(ctx, id); err != nil {
			slog.WarnContext(ctx, "leetcode: auto-sync failed", "user_id", id, "error", err)
			continue
		}
		synced++
	}
	return synced, nil
}
