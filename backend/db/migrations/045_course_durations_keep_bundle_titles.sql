-- apply_course_durations() moves a hand-written "45-Day" out of a title into duration_days. A bundle course's title is
-- the immutable content of its release, and the seed runs this after publishing: it rewrote the title of
-- interview-prep-45, so `mf drift --db` reported the course as differing from its release. A bundle course keeps its
-- authored title and still gets duration_days; only legacy courses have the prefix stripped.
CREATE OR REPLACE FUNCTION public.apply_course_durations() RETURNS void
    LANGUAGE sql
    AS $$
  UPDATE courses
     SET duration_days = COALESCE(duration_days, title_duration_days(title))
   WHERE source = 'bundle' AND duration_days IS NULL AND title_duration_days(title) IS NOT NULL;

  UPDATE courses
     SET duration_days = COALESCE(duration_days, title_duration_days(title)),
         title = title_without_duration(title)
   WHERE source IS DISTINCT FROM 'bundle' AND title_duration_days(title) IS NOT NULL AND title_without_duration(title) <> '';

  UPDATE courses
     SET duration_days = (regexp_match(title, '^(\d+)\s+days?\s+of\M', 'i'))[1]::int
   WHERE duration_days IS NULL AND title ~* '^\d+\s+days?\s+of\M' AND (regexp_match(title, '^(\d+)', 'i'))[1]::int BETWEEN 1 AND 1095;

  UPDATE courses
     SET duration_days = LEAST(1095, GREATEST(1, CEIL(EXTRACT(EPOCH FROM (ends_at - starts_at)) / 86400)::int))
   WHERE duration_days IS NULL AND starts_at IS NOT NULL AND ends_at IS NOT NULL AND ends_at > starts_at;
$$;

-- Repair the one row the old function already rewrote on the live database: restore the bundle's title.
UPDATE courses SET title = '45-Day Interview Preparation Bootcamp'
 WHERE slug = 'interview-prep-45' AND source = 'bundle' AND title = 'Interview Preparation Bootcamp';
