-- 040_path_group_by_metadata.sql
-- group_by may also name a path-item metadata key ("meta:day"), so a new grouping needs no schema or code change.
ALTER TABLE user_path_preferences DROP CONSTRAINT user_path_preferences_group_by_check;
ALTER TABLE user_path_preferences
    ADD CONSTRAINT user_path_preferences_group_by_check CHECK (group_by ~ '^(none|topic|difficulty|meta:[a-z][a-z0-9_]{0,31})$');
