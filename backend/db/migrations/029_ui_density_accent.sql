-- 029_ui_density_accent.sql
-- Per-user interface density, accent colour and navigation layout, next to ui_theme; NULL = never chosen (app default).
ALTER TABLE user_profiles
    ADD COLUMN ui_density text CHECK (ui_density IN ('compact', 'comfortable')),
    ADD COLUMN ui_accent  text CHECK (ui_accent  IN ('ink', 'amber')),
    ADD COLUMN ui_nav     text CHECK (ui_nav     IN ('sidebar', 'top'));
