ALTER TABLE public.auth_tokens DROP CONSTRAINT auth_tokens_purpose_check;
ALTER TABLE public.auth_tokens ADD CONSTRAINT auth_tokens_purpose_check CHECK (purpose = ANY (ARRAY['email_verify', 'password_reset', 'oauth_exchange', 'calendar_feed', 'mcp_auth_code', 'mcp_access_token', 'gitlab_oauth_state', 'calendar_invite', 'sso_state', 'saml_assertion']));

ALTER TABLE public.social_accounts DROP CONSTRAINT social_accounts_provider_check;
ALTER TABLE public.social_accounts ADD CONSTRAINT social_accounts_provider_check CHECK (provider = ANY (ARRAY['google', 'github', 'microsoft', 'linkedin']) OR provider LIKE 'sso:%');

ALTER TABLE public.org_auth_config
    ADD COLUMN role_claim text CONSTRAINT org_auth_role_claim_len CHECK (length(role_claim) BETWEEN 1 AND 200),
    ADD COLUMN role_map jsonb NOT NULL DEFAULT '{}'::jsonb CONSTRAINT org_auth_role_map_object CHECK (jsonb_typeof(role_map) = 'object');
