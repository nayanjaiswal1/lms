-- LinkedIn sign-in (#314).
ALTER TABLE social_accounts DROP CONSTRAINT social_accounts_provider_check;
ALTER TABLE social_accounts ADD CONSTRAINT social_accounts_provider_check
    CHECK (provider IN ('google', 'github', 'microsoft', 'linkedin'));
