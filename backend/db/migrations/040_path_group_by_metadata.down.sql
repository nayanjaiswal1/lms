-- 040_path_group_by_metadata.down.sql
UPDATE user_path_preferences SET group_by = NULL WHERE group_by LIKE 'meta:%';
ALTER TABLE user_path_preferences DROP CONSTRAINT user_path_preferences_group_by_check;
ALTER TABLE user_path_preferences
    ADD CONSTRAINT user_path_preferences_group_by_check CHECK (group_by IN ('none', 'topic', 'difficulty'));
