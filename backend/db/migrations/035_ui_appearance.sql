-- 035_ui_appearance.sql
-- Per-user appearance customisation (Settings → Preferences → Customize appearance), next to ui_density / ui_accent / ui_nav.
-- NULL = never chosen (app default).
ALTER TABLE user_profiles
    ADD COLUMN ui_font_size smallint CHECK (ui_font_size BETWEEN 12 AND 20),
    ADD COLUMN ui_font      text     CHECK (ui_font IN ('default', 'system', 'serif', 'mono')),
    ADD COLUMN ui_leading   text     CHECK (ui_leading IN ('tight', 'normal', 'relaxed')),
    ADD COLUMN ui_radius    text     CHECK (ui_radius IN ('sharp', 'default', 'round')),
    ADD COLUMN ui_motion    text     CHECK (ui_motion IN ('system', 'reduced', 'full'));
