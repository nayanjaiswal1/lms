CREATE TABLE public.org_meeting_connections (
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    provider text NOT NULL CHECK (provider IN ('google_meet', 'zoom')),
    access_token_enc bytea NOT NULL,
    refresh_token_enc bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'expired')),
    is_default boolean NOT NULL DEFAULT false,
    connected_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    connected_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (org_id, provider)
);
CREATE UNIQUE INDEX org_meeting_connections_one_default ON public.org_meeting_connections (org_id) WHERE is_default;
CREATE INDEX idx_org_meeting_connections_connected_by ON public.org_meeting_connections (connected_by);

ALTER TABLE public.mentor_sessions
    ADD COLUMN meeting_provider text CONSTRAINT mentor_sessions_meeting_provider_chk CHECK (meeting_provider IN ('google_meet', 'zoom')),
    ADD COLUMN external_meeting_id text,
    ADD COLUMN link_status text CONSTRAINT mentor_sessions_link_status_chk CHECK (link_status IN ('pending', 'ready', 'failed')),
    ADD COLUMN link_error text NOT NULL DEFAULT '',
    ADD COLUMN link_attempts integer NOT NULL DEFAULT 0,
    ADD COLUMN link_next_at timestamptz;
CREATE INDEX idx_mentor_sessions_link_due ON public.mentor_sessions (link_next_at) WHERE link_next_at IS NOT NULL;

ALTER TABLE public.auth_tokens DROP CONSTRAINT auth_tokens_purpose_check;
ALTER TABLE public.auth_tokens ADD CONSTRAINT auth_tokens_purpose_check CHECK (purpose = ANY (ARRAY['email_verify', 'password_reset', 'oauth_exchange', 'calendar_feed', 'mcp_auth_code', 'mcp_access_token', 'gitlab_oauth_state', 'calendar_invite', 'sso_state', 'saml_assertion', 'meeting_oauth_state']));
