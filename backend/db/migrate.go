package db

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// migrationLockID is the Postgres advisory-lock key serialising RunMigrations ("MFMIGRAT" in hex).
const migrationLockID int64 = 0x4D464D4947524154 // = 5568222966414721364, repeated in migrate_lock_db_test.go

// MigrationsHash returns a hex digest of every embedded migration's path and
// contents, so callers can key caches (e.g. test templates) on the schema.
func MigrationsHash() string {
	h := sha256.New()
	// fs.WalkDir visits files in lexical order, so the digest is stable.
	_ = fs.WalkDir(migrationFS, "migrations", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := migrationFS.ReadFile(path)
		if err != nil {
			return err
		}
		h.Write([]byte(path))
		h.Write(b)
		return nil
	})
	return hex.EncodeToString(h.Sum(nil))
}

// RunMigrations creates the schema_migrations tracking table if it does not
// exist, then applies every *.sql file in db/migrations/ that has not yet been
// recorded, in alphabetical order. Down migrations (*down.sql) are skipped.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	// One runner at a time: the pre-upgrade migrate Job and replicas booting together would otherwise race
	// on the same pending file. The session lock lives on this connection and is released with it.
	lock, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("migrate: acquire lock connection: %w", err)
	}
	defer lock.Release()
	if _, err := lock.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockID); err != nil {
		return fmt.Errorf("migrate: take advisory lock: %w", err)
	}
	defer func() { _, _ = lock.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, migrationLockID) }()

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ DEFAULT now()
		)
	`)
	if err != nil {
		return fmt.Errorf("migrate: create tracking table: %w", err)
	}

	names, err := migrationNames()
	if err != nil {
		return err
	}

	if err := checkChainMatches(ctx, pool, names); err != nil {
		return err
	}

	for _, name := range names {
		var already bool
		if err := pool.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)`, name,
		).Scan(&already); err != nil {
			return fmt.Errorf("migrate: check %s: %w", name, err)
		}
		if already {
			continue
		}
		if err := applyMigration(ctx, pool, name); err != nil {
			return err
		}
		slog.Info("migration applied", "version", name)
	}

	return nil
}

// divergedMigrations returns applied versions this release does not ship but that sort at or
// below its newest migration: the database was built from a different chain (for example the
// pre-baseline 002_backfill_roadmap_ids against today's 002_leetcode_...), so "already applied"
// no longer means what the file names say. Versions above the newest known one are fine: they come
// from a newer release and an older binary may still run against them after a rollback.
func divergedMigrations(applied, known []string) []string {
	if len(known) == 0 {
		return nil
	}
	have := make(map[string]bool, len(known))
	for _, k := range known {
		have[k] = true
	}
	newest := known[len(known)-1]
	var diverged []string
	for _, a := range applied {
		if !have[a] && a <= newest {
			diverged = append(diverged, a)
		}
	}
	sort.Strings(diverged)
	return diverged
}

// migrationNames lists the embedded up migrations in apply order (down migrations are skipped).
func migrationNames() ([]string, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("migrate: read migration dir: %w", err)
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".down.sql") || !strings.HasSuffix(name, ".sql") {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// appliedMigrations returns every version recorded in schema_migrations.
func appliedMigrations(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	rows, err := pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("migrate: list applied: %w", err)
	}
	defer rows.Close()
	var applied []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("migrate: scan applied: %w", err)
		}
		applied = append(applied, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("migrate: list applied: %w", err)
	}
	return applied, nil
}

// checkChainMatches fails startup when the database was built from a different migration chain.
func checkChainMatches(ctx context.Context, pool *pgxpool.Pool, known []string) error {
	applied, err := appliedMigrations(ctx, pool)
	if err != nil {
		return err
	}
	return chainError(applied, known)
}

func chainError(applied, known []string) error {
	if d := divergedMigrations(applied, known); len(d) > 0 {
		return fmt.Errorf("migrate: database has migrations this release does not ship (%s): it was built from a different migration chain; deploy the matching release or recreate the database", strings.Join(d, ", "))
	}
	return nil
}

// pendingMigrations returns the known migrations not yet recorded as applied.
func pendingMigrations(applied, known []string) []string {
	done := make(map[string]bool, len(applied))
	for _, a := range applied {
		done[a] = true
	}
	var pending []string
	for _, k := range known {
		if !done[k] {
			pending = append(pending, k)
		}
	}
	return pending
}

// VerifyMigrations applies nothing: it fails when the database is behind this release or was built
// from a different chain. Pods use it when the pre-upgrade migrate Job owns schema changes
// (MIGRATE_ON_BOOT=false), so a pod never serves, or races to migrate, against a stale schema.
func VerifyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	names, err := migrationNames()
	if err != nil {
		return err
	}
	applied, err := appliedMigrations(ctx, pool)
	if err != nil {
		return err
	}
	if err := chainError(applied, names); err != nil {
		return err
	}
	if p := pendingMigrations(applied, names); len(p) > 0 {
		return fmt.Errorf("migrate: database is behind this release, pending: %s; the migrate Job must run first", strings.Join(p, ", "))
	}
	return nil
}

// applyMigration runs one migration and its schema_migrations row in one transaction.
func applyMigration(ctx context.Context, pool *pgxpool.Pool, name string) error {
	sql, err := migrationFS.ReadFile("migrations/" + name)
	if err != nil {
		return fmt.Errorf("migrate: read %s: %w", name, err)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("migrate: begin tx for %s: %w", name, err)
	}

	if _, err := tx.Exec(ctx, string(sql)); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("migrate: apply %s: %w", name, err)
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version) VALUES ($1)`, name,
	); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("migrate: record %s: %w", name, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("migrate: commit %s: %w", name, err)
	}
	return nil
}
