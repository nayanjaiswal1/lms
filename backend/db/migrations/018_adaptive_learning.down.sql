ALTER TABLE public.org_settings DROP COLUMN IF EXISTS placement;
ALTER TABLE public.user_paths DROP COLUMN IF EXISTS adaptive;
DROP TABLE IF EXISTS public.placement_attempts;
DROP TABLE IF EXISTS public.daily_recommendations;
