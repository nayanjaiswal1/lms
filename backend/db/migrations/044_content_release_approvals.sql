-- Per-tenant release approval gate. An org with content_approval = 'required'
-- (the default) serves a tenant release to new learners only once a content.approve
-- holder approved that exact digest. content_releases.status is untouched.
ALTER TABLE org_settings
    ADD COLUMN content_approval text DEFAULT 'required'::text NOT NULL,
    ADD CONSTRAINT org_settings_content_approval_check CHECK (content_approval = ANY (ARRAY['required'::text, 'off'::text]));

CREATE TABLE content_release_approvals (
    release_id uuid NOT NULL,
    org_id uuid NOT NULL,
    digest text NOT NULL,
    state text DEFAULT 'pending'::text NOT NULL,
    submitted_by uuid,
    submitted_at timestamp with time zone DEFAULT now() NOT NULL,
    decided_by uuid,
    decided_at timestamp with time zone,
    comment text DEFAULT ''::text NOT NULL,
    CONSTRAINT content_release_approvals_pkey PRIMARY KEY (release_id),
    CONSTRAINT content_release_approvals_state_check CHECK (state = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])),
    CONSTRAINT content_release_approvals_decided_check CHECK ((state = 'pending') = (decided_at IS NULL)),
    CONSTRAINT content_release_approvals_release_id_fkey FOREIGN KEY (release_id) REFERENCES content_releases(id) ON DELETE RESTRICT,
    CONSTRAINT content_release_approvals_org_id_fkey FOREIGN KEY (org_id) REFERENCES organizations(id) ON DELETE CASCADE,
    CONSTRAINT content_release_approvals_submitted_by_fkey FOREIGN KEY (submitted_by) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT content_release_approvals_decided_by_fkey FOREIGN KEY (decided_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX idx_content_release_approvals_pending ON content_release_approvals USING btree (org_id, submitted_at DESC, release_id DESC)
    WHERE (state = 'pending'::text);

-- An approval is bound to the digest of the release it names, and to that release's org.
CREATE FUNCTION content_release_approvals_bind() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    rel_digest text;
    rel_org uuid;
BEGIN
    SELECT r.digest, c.org_id INTO rel_digest, rel_org
    FROM content_releases r JOIN courses c ON c.id = r.course_id WHERE r.id = NEW.release_id;
    IF rel_digest IS DISTINCT FROM NEW.digest OR rel_org IS DISTINCT FROM NEW.org_id THEN
        RAISE EXCEPTION 'content_release_approvals: approval must carry the digest and org of release %', NEW.release_id;
    END IF;
    RETURN NEW;
END;
$$;
CREATE TRIGGER content_release_approvals_bind BEFORE INSERT OR UPDATE ON content_release_approvals
    FOR EACH ROW EXECUTE FUNCTION content_release_approvals_bind();

-- Append-only audit trail. No foreign keys: the record outlives users and orgs.
CREATE TABLE content_release_approval_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    release_id uuid NOT NULL,
    org_id uuid NOT NULL,
    digest text NOT NULL,
    actor_id uuid,
    action text NOT NULL,
    comment text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT content_release_approval_events_pkey PRIMARY KEY (id),
    CONSTRAINT content_release_approval_events_action_check CHECK (action = ANY (ARRAY['submit'::text, 'approve'::text, 'reject'::text]))
);
CREATE INDEX idx_content_release_approval_events_release ON content_release_approval_events USING btree (release_id, created_at);

CREATE FUNCTION content_release_approval_events_append_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'content_release_approval_events is append-only';
END;
$$;
CREATE TRIGGER content_release_approval_events_append_only BEFORE UPDATE OR DELETE ON content_release_approval_events
    FOR EACH ROW EXECUTE FUNCTION content_release_approval_events_append_only();

INSERT INTO permissions (code, name, description, module) VALUES
    ('content.approve', 'Approve Content Releases', 'Approve or reject verified course content releases before they are served', 'content')
ON CONFLICT (code) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
CROSS JOIN permissions p
WHERE r.is_system AND r.name = 'tenant_admin' AND p.code = 'content.approve'
ON CONFLICT DO NOTHING;
