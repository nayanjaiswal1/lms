-- An award that must happen once per user per thing (a solved problem) carries a ref_key; the index makes a repeat a no-op.
ALTER TABLE xp_events ADD COLUMN ref_key text;
CREATE UNIQUE INDEX xp_events_user_ref_key_uidx ON xp_events (user_id, ref_key) WHERE ref_key IS NOT NULL;
