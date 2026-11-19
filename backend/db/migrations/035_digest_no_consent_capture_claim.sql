-- Distinguish "user has not granted AI consent" from "no provider configured"
-- in digest status, and timestamp capture claims so a crashed worker cannot
-- strand a capture in processing forever.
ALTER TABLE revision_digests DROP CONSTRAINT IF EXISTS revision_digests_ai_status_check;
ALTER TABLE revision_digests ADD CONSTRAINT revision_digests_ai_status_check
    CHECK (ai_status = ANY (ARRAY['generated', 'skipped_budget', 'skipped_unavailable', 'skipped_no_consent', 'failed']));
ALTER TABLE captures ADD COLUMN IF NOT EXISTS claimed_at timestamptz;
