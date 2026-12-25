DROP TABLE IF EXISTS public.course_prerequisites;
DROP INDEX IF EXISTS public.course_modules_requires_idx;
ALTER TABLE public.course_modules
    DROP CONSTRAINT IF EXISTS course_modules_requires_other,
    DROP COLUMN IF EXISTS requires_module_id,
    DROP COLUMN IF EXISTS unlock_after_days;
ALTER TABLE public.courses
    DROP COLUMN IF EXISTS meta_keywords,
    DROP COLUMN IF EXISTS meta_description,
    DROP COLUMN IF EXISTS meta_title;
