-- 034_ui_nav.sql
-- Per-user navigation layout (sidebar or top bar), next to ui_density / ui_accent; NULL = never chosen (sidebar).
ALTER TABLE user_profiles
    ADD COLUMN ui_nav text CHECK (ui_nav IN ('sidebar', 'top'));
