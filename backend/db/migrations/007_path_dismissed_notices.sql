-- Notices on path pages a signed-in user has closed, so a closed hint stays closed on every device.
ALTER TABLE user_path_preferences
    ADD COLUMN dismissed_notices text[] DEFAULT '{}'::text[] NOT NULL,
    ADD CONSTRAINT user_path_preferences_dismissed_notices_check CHECK ((cardinality(dismissed_notices) <= 20));
