-- the previous apply_path_durations() (title only) is restored by re-running 030's definition
CREATE OR REPLACE FUNCTION apply_path_durations() RETURNS void LANGUAGE sql AS $$
  UPDATE paths
     SET duration_days = COALESCE(duration_days, title_duration_days(name)),
         name = title_without_duration(name)
   WHERE deleted_at IS NULL AND title_duration_days(name) IS NOT NULL AND title_without_duration(name) <> '';
$$;
