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

var ErrNotLinked = errors.New("leetcode: no linked account")

const (
	autoSyncEvery = 6 * time.Hour

	AutoSyncPause = 500 * time.Millisecond

	lastErrNotFound = "LeetCode no longer has a user with this username."
	lastErrUpstream = "LeetCode didn't respond; the next sync will retry."
)

type Account struct {
	Username         string     `json:"username"`
	LinkedAt         time.Time  `json:"linked_at"`
	LastSyncedAt     *time.Time `json:"last_synced_at"`
	LastFullImportAt *time.Time `json:"last_full_import_at"`
	LastMarked       int        `json:"last_marked"`
	LastError        *string    `json:"last_error"`
}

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

func (s *Service) Link(ctx context.Context, userID, username string) (SyncResult, error) {
	canonical, solves, err := s.client.recent(ctx, username)
	if err != nil {
		return SyncResult{}, err
	}
	return s.save(ctx, userID, canonical, solves, false)
}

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

func (s *Service) Import(ctx context.Context, userID, session string) (SyncResult, error) {
	username, solves, err := s.client.allSolved(ctx, session)
	if err != nil {
		return SyncResult{}, err
	}

	if _, recent, err := s.client.recent(ctx, username); err == nil {
		solves = append(recent, solves...)
	} else {
		slog.WarnContext(ctx, "leetcode: import: recent solves unavailable, importing undated", "error", err)
	}
	return s.save(ctx, userID, username, solves, true)
}

func (s *Service) Unlink(ctx context.Context, userID string) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM leetcode_accounts WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("leetcode: unlink: %w", err)
	}
	return nil
}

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

type StaleAccount struct {
	UserID       string
	LastSyncedAt *time.Time
}

func (s *Service) StaleAccounts(ctx context.Context) ([]StaleAccount, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT user_id, last_synced_at FROM leetcode_accounts
		  WHERE last_synced_at IS NULL OR last_synced_at < now() - make_interval(secs => $1)
		  ORDER BY last_synced_at NULLS FIRST`,
		autoSyncEvery.Seconds())
	if err != nil {
		return nil, fmt.Errorf("leetcode: stale accounts: list: %w", err)
	}
	accounts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (StaleAccount, error) {
		var a StaleAccount
		err := row.Scan(&a.UserID, &a.LastSyncedAt)
		return a, err
	})
	if err != nil {
		return nil, fmt.Errorf("leetcode: stale accounts: scan: %w", err)
	}
	return accounts, nil
}
