-- Platform-wide switches a super_admin flips from the UI instead of redeploying.
-- signup_mode ("open" | "closed"); a missing row falls back to SIGNUP_MODE.
CREATE TABLE platform_settings (
    key text PRIMARY KEY,
    value text NOT NULL,
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamp with time zone NOT NULL DEFAULT now(),
    CONSTRAINT platform_settings_signup_mode_check
        CHECK (key <> 'signup_mode' OR value IN ('open', 'closed'))
);

-- Per super_admin opt-out for the "new access request" email (default: on).
CREATE TABLE platform_admin_prefs (
    user_id uuid PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    notify_access_requests boolean NOT NULL DEFAULT true,
    updated_at timestamp with time zone NOT NULL DEFAULT now()
);
