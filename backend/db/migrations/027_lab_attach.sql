CREATE TABLE public.lab_attachments (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    session_id uuid NOT NULL REFERENCES public.lab_sessions(id) ON DELETE CASCADE,
    mentor_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    status text DEFAULT 'requested' NOT NULL
        CHECK (status IN ('requested', 'active', 'declined', 'expired', 'ended')),
    can_write boolean DEFAULT false NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    decided_at timestamp with time zone,
    ended_at timestamp with time zone,
    CHECK (NOT can_write OR status = 'active')
);
CREATE UNIQUE INDEX lab_attachments_open_idx ON public.lab_attachments (session_id, mentor_id)
    WHERE status IN ('requested', 'active');
CREATE INDEX lab_attachments_live_idx ON public.lab_attachments (status) WHERE status IN ('requested', 'active');
CREATE INDEX lab_attachments_session_idx ON public.lab_attachments (session_id, requested_at DESC);
CREATE INDEX lab_attachments_mentor_idx ON public.lab_attachments (mentor_id);
CREATE INDEX lab_attachments_org_idx ON public.lab_attachments (org_id);

CREATE TABLE public.lab_recordings (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    session_id uuid NOT NULL UNIQUE REFERENCES public.lab_sessions(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    status text DEFAULT 'recording' NOT NULL CHECK (status IN ('recording', 'ready')),
    size_bytes integer DEFAULT 0 NOT NULL,
    duration_ms bigint DEFAULT 0 NOT NULL,
    truncated boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ended_at timestamp with time zone
);
CREATE INDEX lab_recordings_user_idx ON public.lab_recordings (user_id, created_at DESC, id DESC);
CREATE INDEX lab_recordings_org_idx ON public.lab_recordings (org_id, created_at DESC, id DESC);
CREATE INDEX lab_recordings_open_idx ON public.lab_recordings (created_at) WHERE status = 'recording';
CREATE INDEX lab_recordings_age_idx ON public.lab_recordings (created_at);

CREATE TABLE public.lab_recording_tombstones (
    recording_id uuid PRIMARY KEY,
    session_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE FUNCTION public.lab_recordings_tombstone() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO public.lab_recording_tombstones (recording_id, session_id)
    VALUES (OLD.id, OLD.session_id) ON CONFLICT DO NOTHING;
    RETURN NULL;
END $$;
CREATE TRIGGER lab_recordings_tombstone AFTER DELETE ON public.lab_recordings
    FOR EACH ROW EXECUTE FUNCTION public.lab_recordings_tombstone();

GRANT SELECT ON TABLE public.lab_attachments TO labproxy;

INSERT INTO public.permissions (code, name, description, module) VALUES
    ('labs.attach', 'Watch Learner Labs',
     'Ask to watch a learner''s running lab terminal, and replay recordings the learner made', 'labs')
ON CONFLICT (code) DO NOTHING;

INSERT INTO public.role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM public.roles r CROSS JOIN public.permissions p
WHERE r.is_system AND r.name IN ('mentor', 'instructor', 'tenant_admin') AND p.code = 'labs.attach'
ON CONFLICT DO NOTHING;
