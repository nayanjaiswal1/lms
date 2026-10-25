-- 029_ui_density_accent.sql
-- Per-user interface density and accent colour, next to ui_theme; NULL = never chosen (app default).
ALTER TABLE user_profiles
    ADD COLUMN ui_density text CHECK (ui_density IN ('compact', 'comfortable')),
    ADD COLUMN ui_accent  text CHECK (ui_accent  IN ('ink', 'amber'));
