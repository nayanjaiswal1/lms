-- migrate-lint: allow-destructive both plan_limits changes only widen (int to bigint, which old pods scan into a Go int; one more allowed period) and the table is a few dozen config rows, so the rewrite is instant and old and new pods both keep working.
-- Course-file storage quota. plan_limits gains the 'total' period (a running
-- total that never resets) and a bigint value so a byte limit fits. The org
-- tiers get a storage_bytes limit; org_enterprise has no row, i.e. unlimited.
-- course_assets is the size ledger: one row per stored upload, so a delete can
-- give back exactly the bytes that upload reserved.

ALTER TABLE plan_limits ALTER COLUMN numeric_value TYPE bigint;
ALTER TABLE plan_limits DROP CONSTRAINT plan_limits_period_check;
ALTER TABLE plan_limits ADD CONSTRAINT plan_limits_period_check
    CHECK (period = ANY (ARRAY['day'::text, 'month'::text, 'concurrent'::text, 'total'::text]));

INSERT INTO plan_limits (tier_id, feature_key, kind, numeric_value, period)
VALUES ('org_starter', 'storage_bytes', 'quota', 5368709120, 'total'),
       ('org_growth',  'storage_bytes', 'quota', 53687091200, 'total')
ON CONFLICT (tier_id, feature_key) DO NOTHING;

CREATE TABLE course_assets (
    org_id      uuid   NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    storage_key text   NOT NULL,
    size_bytes  bigint NOT NULL CHECK (size_bytes >= 0),
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, storage_key)
);
