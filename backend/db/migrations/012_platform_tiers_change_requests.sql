-- Platform tiers + org change requests.
-- platform_role gains 'platform_admin' (limited staff); 'super_admin' stays the
-- platform owner. An org owner's security changes (auth config, AI connector,
-- domains, activation) become change requests that platform staff approve.

ALTER TABLE users DROP CONSTRAINT users_platform_role_check;
ALTER TABLE users ADD CONSTRAINT users_platform_role_check
    CHECK (platform_role = ANY (ARRAY['user'::text, 'platform_admin'::text, 'super_admin'::text]));

CREATE TABLE org_change_requests (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id        uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    kind          text NOT NULL CHECK (kind IN
                    ('auth_config', 'ai_connector_config', 'domain_add', 'domain_auto_join', 'domain_remove', 'org_activate')),
    payload       jsonb NOT NULL DEFAULT '{}',
    status        text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected', 'cancelled')),
    requested_by  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    decided_by    uuid REFERENCES users(id) ON DELETE SET NULL,
    decision_note text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    decided_at    timestamptz
);

-- One open request per (org, kind, target): a second identical ask is a 409.
CREATE UNIQUE INDEX uq_org_change_requests_pending
    ON org_change_requests (org_id, kind, (COALESCE(payload->>'target', '')))
    WHERE status = 'pending';

CREATE INDEX idx_org_change_requests_status ON org_change_requests (status, created_at DESC);

-- Platform-level (org-less) audit trail; audit_logs requires an org.
CREATE TABLE platform_audit_logs (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id  uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    action         text NOT NULL,
    target_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
    before_state   jsonb,
    after_state    jsonb,
    created_at     timestamptz NOT NULL DEFAULT now()
);
