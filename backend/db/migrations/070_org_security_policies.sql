-- Org security policies: required MFA (with a grace period), session lifetime
-- and idle timeout, and an optional sign-in IP allowlist. They live beside the
-- other sign-in settings in org_auth_config.
--
-- mfa_required_since is stamped when require_mfa is switched on; the grace
-- period counts from it, so members get the same notice whatever day they sign in.
ALTER TABLE org_auth_config
    ADD COLUMN require_mfa boolean NOT NULL DEFAULT false,
    ADD COLUMN mfa_grace_days smallint NOT NULL DEFAULT 7
        CONSTRAINT org_auth_mfa_grace_check CHECK (mfa_grace_days BETWEEN 0 AND 90),
    ADD COLUMN mfa_required_since timestamptz,
    ADD COLUMN session_max_minutes integer
        CONSTRAINT org_auth_session_max_check CHECK (session_max_minutes BETWEEN 15 AND 43200),
    ADD COLUMN session_idle_minutes integer
        CONSTRAINT org_auth_session_idle_check CHECK (session_idle_minutes BETWEEN 5 AND 10080),
    ADD COLUMN ip_allowlist text[] NOT NULL DEFAULT '{}'
        CONSTRAINT org_auth_ip_allowlist_size CHECK (cardinality(ip_allowlist) <= 100);
