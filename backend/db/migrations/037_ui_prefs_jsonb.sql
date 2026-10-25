-- 037_ui_prefs_jsonb.sql
-- Appearance settings (density, accent, nav, text size, font, line spacing, corners, motion) live in one jsonb
-- column instead of a column per setting, so a new setting needs no migration. Values are validated in Go
-- (onboarding.validateAppearance). Existing values are copied over, then the old columns are dropped.
ALTER TABLE user_profiles ADD COLUMN ui_prefs jsonb NOT NULL DEFAULT '{}'::jsonb;

UPDATE user_profiles SET ui_prefs = jsonb_strip_nulls(jsonb_build_object(
    'density',   ui_density,
    'accent',    ui_accent,
    'nav',       ui_nav,
    'font_size', ui_font_size,
    'font',      ui_font,
    'leading',   ui_leading,
    'radius',    ui_radius,
    'motion',    ui_motion
));

ALTER TABLE user_profiles
    DROP COLUMN ui_density, DROP COLUMN ui_accent, DROP COLUMN ui_nav,
    DROP COLUMN ui_font_size, DROP COLUMN ui_font, DROP COLUMN ui_leading, DROP COLUMN ui_radius, DROP COLUMN ui_motion;
