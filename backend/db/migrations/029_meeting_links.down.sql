DELETE FROM public.auth_tokens WHERE purpose = 'meeting_oauth_state';
ALTER TABLE public.auth_tokens DROP CONSTRAINT auth_tokens_purpose_check;
ALTER TABLE public.auth_tokens ADD CONSTRAINT auth_tokens_purpose_check CHECK (purpose = ANY (ARRAY['email_verify', 'password_reset', 'oauth_exchange', 'calendar_feed', 'mcp_auth_code', 'mcp_access_token', 'gitlab_oauth_state', 'calendar_invite', 'sso_state', 'saml_assertion']));

DROP INDEX public.idx_mentor_sessions_link_due;
ALTER TABLE public.mentor_sessions
    DROP COLUMN link_next_at,
    DROP COLUMN link_attempts,
    DROP COLUMN link_error,
    DROP COLUMN link_status,
    DROP COLUMN external_meeting_id,
    DROP COLUMN meeting_provider;

DROP TABLE public.org_meeting_connections;
