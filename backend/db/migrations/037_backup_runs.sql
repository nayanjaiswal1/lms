-- Platform-level log of backup and restore-drill outcomes, written by
-- scripts/backup-prod.sh and scripts/restore-drill.sh. Feeds the
-- backup_last_success_timestamp_seconds metric and the ops.health stale-backup alert.
CREATE TABLE backup_runs (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind        text NOT NULL CHECK (kind IN ('backup', 'drill')),
    status      text NOT NULL CHECK (status IN ('ok', 'failed')),
    detail      text NOT NULL DEFAULT '',
    finished_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX idx_backup_runs_kind_ok ON backup_runs (kind, finished_at DESC) WHERE status = 'ok';
