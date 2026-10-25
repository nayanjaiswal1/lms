-- 026_path_index_view.sql
-- How a user likes the /paths index laid out (cards or one table row per path); NULL = never chosen.
ALTER TABLE user_path_preferences
    ADD COLUMN index_view text CHECK (index_view IN ('cards', 'sheet'));
