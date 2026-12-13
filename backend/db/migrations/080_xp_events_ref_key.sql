-- CREATE INDEX CONCURRENTLY cannot run here: db.RunMigrations wraps each file in a transaction (docs/release.md).
-- The index covers a new, all-NULL column, so the build is short; if xp_events is huge, create it CONCURRENTLY by hand before deploy.
-- An award that must happen once per user per thing (a solved problem) carries a ref_key; the index makes a repeat a no-op.
ALTER TABLE xp_events ADD COLUMN ref_key text;
CREATE UNIQUE INDEX IF NOT EXISTS xp_events_user_ref_key_uidx ON xp_events (user_id, ref_key) WHERE ref_key IS NOT NULL;
