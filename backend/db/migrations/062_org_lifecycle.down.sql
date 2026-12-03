DROP INDEX IF EXISTS idx_organizations_created;
ALTER TABLE organizations ALTER COLUMN created_at DROP NOT NULL;
DROP INDEX IF EXISTS idx_organizations_delete_after;
ALTER TABLE organizations
    DROP CONSTRAINT IF EXISTS orgs_status_before_check,
    DROP COLUMN IF EXISTS delete_after,
    DROP COLUMN IF EXISTS status_before,
    DROP COLUMN IF EXISTS status_changed_at,
    DROP COLUMN IF EXISTS status_reason;
