-- Opt-in daily reminder: the local time of day the user wants a nudge about their path's items due that day.
ALTER TABLE user_paths ADD COLUMN IF NOT EXISTS remind_time time;
