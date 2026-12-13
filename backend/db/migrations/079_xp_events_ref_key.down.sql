DROP INDEX IF EXISTS xp_events_user_ref_key_uidx;
ALTER TABLE xp_events DROP COLUMN IF EXISTS ref_key;
