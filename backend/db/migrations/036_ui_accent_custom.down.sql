UPDATE user_profiles SET ui_accent = NULL WHERE ui_accent LIKE '#%';
ALTER TABLE user_profiles DROP CONSTRAINT IF EXISTS user_profiles_ui_accent_check;
ALTER TABLE user_profiles
    ADD CONSTRAINT user_profiles_ui_accent_check CHECK (ui_accent IN ('ink', 'amber'));
