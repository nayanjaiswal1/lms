-- 032_path_duration_from_description.sql
-- A path whose title has no duration may state its timeline in the description instead ("90-day plan covering 150
-- problems ..."): that fills an empty duration_days too. Titles are never touched for this.
CREATE OR REPLACE FUNCTION apply_path_durations() RETURNS void LANGUAGE sql AS $$
  UPDATE paths
     SET duration_days = COALESCE(duration_days, title_duration_days(name)),
         name = title_without_duration(name)
   WHERE deleted_at IS NULL AND title_duration_days(name) IS NOT NULL AND title_without_duration(name) <> '';

  UPDATE paths
     SET duration_days = title_duration_days(substring(description FROM '^\s*\d+[\s-]*(?:day|week|month)s?\M(?:\s+(?:plan|roadmap|track|program(?:me)?|challenge|schedule|bootcamp|sprint))'))
   WHERE deleted_at IS NULL AND duration_days IS NULL AND description IS NOT NULL
     AND description ~* '^\s*\d+[\s-]*(day|week|month)s?\M\s+(plan|roadmap|track|programme?|challenge|schedule|bootcamp|sprint)';
$$;

SELECT apply_path_durations();
