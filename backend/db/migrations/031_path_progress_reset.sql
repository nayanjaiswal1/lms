-- Per-sheet reset: progress is stored once per problem and shared by every sheet that lists it. Resetting a sheet
-- stamps reset_at here instead of wiping the shared row; that sheet then shows a problem as untouched until it is
-- solved again after reset_at. NULL = never reset.
ALTER TABLE user_paths ADD COLUMN reset_at timestamptz;
