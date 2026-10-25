-- 036_ui_accent_custom.sql
-- Accent can be a custom colour: 'ink', 'amber' or a lowercase #rrggbb value.
ALTER TABLE user_profiles DROP CONSTRAINT IF EXISTS user_profiles_ui_accent_check;
ALTER TABLE user_profiles
    ADD CONSTRAINT user_profiles_ui_accent_check CHECK (ui_accent ~ '^(ink|amber|#[0-9a-f]{6})$');
