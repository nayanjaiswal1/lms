DROP INDEX IF EXISTS idx_paths_forked_from;
ALTER TABLE paths DROP COLUMN IF EXISTS forked_from;
DROP INDEX IF EXISTS idx_path_items_schedule;
ALTER TABLE user_paths DROP COLUMN IF EXISTS started_on;
ALTER TABLE path_items DROP COLUMN IF EXISTS cue_text, DROP COLUMN IF EXISTS day_offset;
