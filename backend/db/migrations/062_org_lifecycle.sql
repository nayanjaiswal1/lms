-- migrate-lint: allow-destructive created_at SET NOT NULL is safe mid-rollout: the column defaults to now() and no insert (old or new pods) sets it, so no writer can produce a NULL; existing NULLs are backfilled just above it.
-- Platform org lifecycle: suspend/restore and soft-delete with a grace period.
-- status already allows 'suspended' and 'archived'; these columns record why,
-- when, what to restore to, and when a pending deletion becomes final.
ALTER TABLE organizations
    ADD COLUMN status_reason     text,
    ADD COLUMN status_changed_at timestamptz,
    ADD COLUMN status_before     text,
    ADD COLUMN delete_after      timestamptz,
    ADD CONSTRAINT orgs_status_before_check CHECK (status_before IS NULL OR status_before = ANY (ARRAY['pending_verification','onboarding','active']));

-- The deletion sweep and the "pending deletion" filter read only archived rows.
CREATE INDEX idx_organizations_delete_after ON organizations (delete_after) WHERE delete_after IS NOT NULL;
-- The platform org list pages newest first by (created_at, id), so created_at must never be NULL.
UPDATE organizations SET created_at = COALESCE(activated_at, now()) WHERE created_at IS NULL;
ALTER TABLE organizations ALTER COLUMN created_at SET NOT NULL;
CREATE INDEX idx_organizations_created ON organizations (created_at DESC, id DESC);
