-- Whether the user wants their study buddies' progress shown on the path page (NULL = never chose, so off).
ALTER TABLE user_path_preferences ADD COLUMN show_buddies boolean;
