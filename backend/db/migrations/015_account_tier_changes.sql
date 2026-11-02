-- Audit trail for platform-staff tier assignments (entitlements.Repo.ApplyTierChanges).
-- account_id is a users.id or organizations.id depending on account_kind, so it carries no FK.
CREATE TABLE account_tier_changes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    account_kind text NOT NULL,
    account_id uuid NOT NULL,
    old_tier_id text NOT NULL,
    new_tier_id text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    changed_by uuid,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT account_tier_changes_pkey PRIMARY KEY (id),
    CONSTRAINT account_tier_changes_kind_check CHECK ((account_kind = ANY (ARRAY['user'::text, 'org'::text]))),
    CONSTRAINT account_tier_changes_changed_by_fkey FOREIGN KEY (changed_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_account_tier_changes_account ON account_tier_changes USING btree (account_kind, account_id, changed_at DESC);
