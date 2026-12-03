-- Org data export and per-org history retention.
--
-- org_data_exports: one row per requested export. A background job fills
-- storage_key/size_bytes and flips status to 'ready'; the download link stops
-- working at expires_at and a housekeeping job then deletes the file. The
-- partial unique index allows one queued/running export per org at a time.
--
-- org_retention: how long an org keeps activity and attempt-event history.
-- No row, or a NULL history_days, means keep everything (the default).

CREATE TABLE org_data_exports (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id       uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    requested_by uuid REFERENCES users(id) ON DELETE SET NULL,
    status       text NOT NULL DEFAULT 'queued'
        CONSTRAINT org_data_exports_status_check CHECK (status IN ('queued', 'running', 'ready', 'failed', 'expired')),
    storage_key  text,
    size_bytes   bigint CONSTRAINT org_data_exports_size_check CHECK (size_bytes >= 0),
    error        text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    expires_at   timestamptz,
    CONSTRAINT org_data_exports_ready_check CHECK (status <> 'ready' OR (storage_key IS NOT NULL AND expires_at IS NOT NULL))
);

CREATE UNIQUE INDEX org_data_exports_one_active ON org_data_exports (org_id) WHERE status IN ('queued', 'running');
CREATE INDEX org_data_exports_org_created ON org_data_exports (org_id, created_at DESC);
CREATE INDEX org_data_exports_expiry ON org_data_exports (expires_at) WHERE status = 'ready';

CREATE TABLE org_retention (
    org_id       uuid PRIMARY KEY REFERENCES organizations(id) ON DELETE CASCADE,
    history_days integer CONSTRAINT org_retention_days_check CHECK (history_days BETWEEN 30 AND 3650),
    updated_by   uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- The retention sweep deletes by (org, age); xp_events had no index for that.
CREATE INDEX IF NOT EXISTS idx_xp_events_org_created ON xp_events (org_id, created_at) WHERE org_id IS NOT NULL;
