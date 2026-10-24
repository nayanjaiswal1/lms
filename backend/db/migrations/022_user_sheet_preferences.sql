-- 022_user_sheet_preferences.sql
-- How a user likes to see sheets: kept on the account so it follows them across browsers and devices.
-- NULL = never chosen (the app default applies).
CREATE TABLE user_sheet_preferences (
    user_id    uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    view       text CHECK (view IN ('list', 'table')),
    group_by   text CHECK (group_by IN ('none', 'topic', 'difficulty')),
    updated_at timestamptz NOT NULL DEFAULT now()
);
