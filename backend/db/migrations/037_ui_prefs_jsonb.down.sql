ALTER TABLE user_profiles
    ADD COLUMN ui_density text, ADD COLUMN ui_accent text, ADD COLUMN ui_nav text,
    ADD COLUMN ui_font_size smallint, ADD COLUMN ui_font text, ADD COLUMN ui_leading text,
    ADD COLUMN ui_radius text, ADD COLUMN ui_motion text;

UPDATE user_profiles SET
    ui_density   = ui_prefs->>'density',
    ui_accent    = ui_prefs->>'accent',
    ui_nav       = ui_prefs->>'nav',
    ui_font_size = (ui_prefs->>'font_size')::smallint,
    ui_font      = ui_prefs->>'font',
    ui_leading   = ui_prefs->>'leading',
    ui_radius    = ui_prefs->>'radius',
    ui_motion    = ui_prefs->>'motion';

ALTER TABLE user_profiles DROP COLUMN ui_prefs;
