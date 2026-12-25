ALTER TABLE public.paths ADD COLUMN shared_start_on date;
CREATE INDEX idx_user_paths_cohort ON public.user_paths (path_id, started_on);
