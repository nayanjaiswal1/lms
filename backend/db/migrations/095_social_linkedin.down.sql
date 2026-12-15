-- migrate-lint: allow-destructive unlinks LinkedIn sign-ins so the old provider check can be restored
DELETE FROM social_accounts WHERE provider = 'linkedin';
ALTER TABLE social_accounts DROP CONSTRAINT social_accounts_provider_check;
ALTER TABLE social_accounts ADD CONSTRAINT social_accounts_provider_check
    CHECK (provider IN ('google', 'github', 'microsoft'));
