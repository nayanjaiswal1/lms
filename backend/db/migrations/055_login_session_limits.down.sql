DELETE FROM plan_limits WHERE feature_key = 'login_sessions';
ALTER TABLE users DROP CONSTRAINT users_max_sessions_check;
UPDATE users SET max_sessions = 2 WHERE max_sessions IS NULL;
ALTER TABLE users ALTER COLUMN max_sessions SET DEFAULT 2;
ALTER TABLE users ALTER COLUMN max_sessions SET NOT NULL;
