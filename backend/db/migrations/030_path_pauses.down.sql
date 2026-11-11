DROP TABLE IF EXISTS path_pauses;
ALTER TABLE user_paths DROP COLUMN IF EXISTS current_day_since, DROP COLUMN IF EXISTS current_day_offset;
