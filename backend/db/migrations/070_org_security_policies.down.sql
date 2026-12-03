ALTER TABLE org_auth_config
    DROP COLUMN IF EXISTS ip_allowlist,
    DROP COLUMN IF EXISTS session_idle_minutes,
    DROP COLUMN IF EXISTS session_max_minutes,
    DROP COLUMN IF EXISTS mfa_required_since,
    DROP COLUMN IF EXISTS mfa_grace_days,
    DROP COLUMN IF EXISTS require_mfa;
