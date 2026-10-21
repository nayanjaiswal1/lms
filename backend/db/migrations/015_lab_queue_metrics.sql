-- 015_lab_queue_metrics.sql
-- Start-latency and free-pool queue-wait metrics for /platform/lab-economics.
-- running_at is when provisioning finished (start latency = running_at -
-- started_at). lab_capacity_rejections records each start turned away by the
-- free-pool cap; a user's queue wait is the gap from their first rejection to
-- the session that finally started.
ALTER TABLE lab_sessions ADD COLUMN running_at timestamptz;

CREATE TABLE lab_capacity_rejections (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    org_id uuid NOT NULL,
    rejected_at timestamptz DEFAULT now() NOT NULL
);
CREATE INDEX lab_capacity_rejections_user_idx ON lab_capacity_rejections (user_id, rejected_at DESC);
