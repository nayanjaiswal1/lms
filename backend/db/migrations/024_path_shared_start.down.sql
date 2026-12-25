DROP INDEX IF EXISTS public.idx_user_paths_cohort;
ALTER TABLE public.paths DROP COLUMN IF EXISTS shared_start_on;
