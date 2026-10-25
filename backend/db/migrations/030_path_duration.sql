-- 030_path_duration.sql
-- A path's duration as its own field (NULL = open ended), so a title no longer has to say "12-week" by hand.
-- Roadmaps without one fall back to timeframe_weeks * 7 when read (see pathColumnsTpl).
ALTER TABLE paths ADD COLUMN duration_days integer CHECK (duration_days BETWEEN 1 AND 1095);

-- A duration written into a title ("... 12-week Roadmap", "(90 days) ...", "30-Day Sprint", "12 Week Roadmap" after a dash).
-- Only a duration next to a plan-like word, or at the very end or start, counts: "30 Days of Code" is not one.
-- title_duration_days reads it; title_without_duration returns the title with it taken out. Paths and courses share them.
CREATE FUNCTION title_duration_days(t text) RETURNS integer LANGUAGE sql IMMUTABLE AS $$
  SELECT LEAST(1095, (hit)[1]::int * CASE lower((hit)[2]) WHEN 'day' THEN 1 WHEN 'week' THEN 7 ELSE 30 END)
    FROM (SELECT COALESCE(
            regexp_match(t, '[\s(\-–—:]*\m(\d+)[\s-]*(day|week|month)s?\M(?=[\s)\-–—:]*(roadmap|plan|path|track|sprint|bootcamp|programme?|challenge|schedule|crash course|course)?[\s)]*$)', 'i'),
            regexp_match(t, '^(\d+)[\s-]*(day|week|month)s?\M(?![\s]*of\M)', 'i')) AS hit) x
   WHERE hit IS NOT NULL
$$;

CREATE FUNCTION title_without_duration(t text) RETURNS text LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN regexp_match(t, '[\s(\-–—:]*\m(\d+)[\s-]*(day|week|month)s?\M(?=[\s)\-–—:]*(roadmap|plan|path|track|sprint|bootcamp|programme?|challenge|schedule|crash course|course)?[\s)]*$)', 'i') IS NOT NULL
           THEN btrim(regexp_replace(regexp_replace(t, '[\s(\-–—:]*\m(\d+)[\s-]*(day|week|month)s?\M(?=[\s)\-–—:]*(roadmap|plan|path|track|sprint|bootcamp|programme?|challenge|schedule|crash course|course)?[\s)]*$)[\s)\-–—:]*', ' ', 'i'), '\s{2,}', ' ', 'g'))
         WHEN regexp_match(t, '^(\d+)[\s-]*(day|week|month)s?\M(?![\s]*of\M)', 'i') IS NOT NULL
           THEN btrim(regexp_replace(t, '^(\d+)[\s-]*(day|week|month)s?\M(?![\s]*of\M)[\s:\-–—]*', '', 'i'))
         ELSE t
    END
$$;

-- Moves each path's title duration into duration_days (keeping one already set) and out of the name. The slug is left
-- alone so links keep working. Safe to call again: a clean name matches nothing.
CREATE FUNCTION apply_path_durations() RETURNS void LANGUAGE sql AS $$
  UPDATE paths
     SET duration_days = COALESCE(duration_days, title_duration_days(name)),
         name = title_without_duration(name)
   WHERE deleted_at IS NULL AND title_duration_days(name) IS NOT NULL AND title_without_duration(name) <> '';
$$;

SELECT apply_path_durations();
