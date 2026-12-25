ALTER TABLE public.org_auth_config DROP COLUMN role_map, DROP COLUMN role_claim;

DELETE FROM public.social_accounts WHERE provider LIKE 'sso:%';
ALTER TABLE public.social_accounts DROP CONSTRAINT social_accounts_provider_check;
ALTER TABLE public.social_accounts ADD CONSTRAINT social_accounts_provider_check CHECK (provider = ANY (ARRAY['google', 'github', 'microsoft', 'linkedin']));

DELETE FROM public.auth_tokens WHERE purpose IN ('sso_state', 'saml_assertion');
ALTER TABLE public.auth_tokens DROP CONSTRAINT auth_tokens_purpose_check;
ALTER TABLE public.auth_tokens ADD CONSTRAINT auth_tokens_purpose_check CHECK (purpose = ANY (ARRAY['email_verify', 'password_reset', 'oauth_exchange', 'calendar_feed', 'mcp_auth_code', 'mcp_access_token', 'gitlab_oauth_state', 'calendar_invite']));
