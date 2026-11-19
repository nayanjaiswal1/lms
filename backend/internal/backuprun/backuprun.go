// Package backuprun reads the backup_runs log written by the backup and
// restore-drill scripts (docs/backup-dr.md).
package backuprun

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Kinds recorded in backup_runs.kind.
const (
	KindBackup = "backup"
	KindDrill  = "drill"
)

// LastSuccess returns when the newest successful run of kind finished, or nil
// when none has ever been recorded.
func LastSuccess(ctx context.Context, pool *pgxpool.Pool, kind string) (*time.Time, error) {
	var t *time.Time
	if err := pool.QueryRow(ctx,
		`SELECT MAX(finished_at) FROM backup_runs WHERE kind = $1 AND status = 'ok'`, kind).Scan(&t); err != nil {
		return nil, fmt.Errorf("backuprun.LastSuccess %s: %w", kind, err)
	}
	return t, nil
}
