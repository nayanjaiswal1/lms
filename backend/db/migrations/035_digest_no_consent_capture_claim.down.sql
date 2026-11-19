ALTER TABLE captures DROP COLUMN IF EXISTS claimed_at;
UPDATE revision_digests SET ai_status = 'skipped_unavailable' WHERE ai_status = 'skipped_no_consent';
ALTER TABLE revision_digests DROP CONSTRAINT IF EXISTS revision_digests_ai_status_check;
ALTER TABLE revision_digests ADD CONSTRAINT revision_digests_ai_status_check
    CHECK (ai_status = ANY (ARRAY['generated', 'skipped_budget', 'skipped_unavailable', 'failed']));
