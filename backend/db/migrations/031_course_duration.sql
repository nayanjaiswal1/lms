-- 031_course_duration.sql
-- A course's duration as its own field (NULL = self-paced / open ended), like paths.duration_days.
ALTER TABLE courses ADD COLUMN duration_days integer CHECK (duration_days BETWEEN 1 AND 1095);

-- Fills it from what a course already says about its timeline, and tidies the title:
--   "45-Day Interview Preparation Bootcamp"  -> 45 days, title "Interview Preparation Bootcamp"
--   "100 Days of DevOps"                     -> 100 days, title kept (the number is the brand)
--   a scheduled course (starts_at .. ends_at) -> the days between them
-- Only fills an empty duration, so a value someone set is kept. Slugs are left alone.
CREATE FUNCTION apply_course_durations() RETURNS void LANGUAGE sql AS $$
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

SELECT apply_course_durations();
