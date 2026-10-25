DROP FUNCTION apply_path_durations();
DROP FUNCTION title_without_duration(text);
DROP FUNCTION title_duration_days(text);
ALTER TABLE paths DROP COLUMN duration_days;
