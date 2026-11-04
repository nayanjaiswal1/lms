-- Day-by-day scheduling for user-authored lists: an item lands day_offset days after the user's start date.
ALTER TABLE path_items
    ADD COLUMN IF NOT EXISTS day_offset integer CHECK (day_offset BETWEEN 0 AND 1095),
    ADD COLUMN IF NOT EXISTS cue_text text CHECK (char_length(cue_text) <= 200);
ALTER TABLE user_paths ADD COLUMN IF NOT EXISTS started_on date;
UPDATE user_paths SET started_on = added_at::date WHERE started_on IS NULL;
CREATE INDEX IF NOT EXISTS idx_path_items_schedule ON path_items USING btree (path_id, day_offset, order_index);
-- A fork records its source so forking twice finds the copy; a combine of one list stays distinguishable.
ALTER TABLE paths ADD COLUMN IF NOT EXISTS forked_from uuid REFERENCES paths(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_paths_forked_from ON paths (created_by, forked_from) WHERE forked_from IS NOT NULL;
