CREATE OR REPLACE FUNCTION public.apply_course_durations() RETURNS void
    LANGUAGE sql
    AS $$
  UPDATE courses
     SET duration_days = COALESCE(duration_days, title_duration_days(title)),
         title = title_without_duration(title)
   WHERE title_duration_days(title) IS NOT NULL AND title_without_duration(title) <> '';

  UPDATE courses
     SET duration_days = (regexp_match(title, '^(\d+)\s+days?\s+of\M', 'i'))[1]::int
   WHERE duration_days IS NULL AND title ~* '^\d+\s+days?\s+of\M' AND (regexp_match(title, '^(\d+)', 'i'))[1]::int BETWEEN 1 AND 1095;

  UPDATE courses
     SET duration_days = LEAST(1095, GREATEST(1, CEIL(EXTRACT(EPOCH FROM (ends_at - starts_at)) / 86400)::int))
   WHERE duration_days IS NULL AND starts_at IS NOT NULL AND ends_at IS NOT NULL AND ends_at > starts_at;
$$;
