-- 055: the sign-in session limit comes from the user's plan; users.max_sessions
-- becomes an optional per-user override (NULL = use the plan).

ALTER TABLE users ALTER COLUMN max_sessions DROP NOT NULL;
ALTER TABLE users ALTER COLUMN max_sessions DROP DEFAULT;
-- 2 was the column default, so it never meant a deliberate override.
UPDATE users SET max_sessions = NULL WHERE max_sessions = 2 OR max_sessions NOT BETWEEN 1 AND 100;
ALTER TABLE users ADD CONSTRAINT users_max_sessions_check CHECK (max_sessions BETWEEN 1 AND 100);

INSERT INTO plan_limits (tier_id, feature_key, kind, numeric_value, period)
SELECT id, 'login_sessions', 'quota', 2, 'concurrent' FROM pricing_tiers WHERE audience = 'individual'
ON CONFLICT (tier_id, feature_key) DO NOTHING;
