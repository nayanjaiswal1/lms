DROP TRIGGER IF EXISTS attempts_product_event ON public.assessment_attempts;
DROP TRIGGER IF EXISTS module_progress_product_event_update ON public.module_progress;
DROP TRIGGER IF EXISTS module_progress_product_event_insert ON public.module_progress;
DROP FUNCTION IF EXISTS public.attempts_product_event();
DROP FUNCTION IF EXISTS public.module_progress_product_event();
DROP FUNCTION IF EXISTS public.record_product_event(uuid, text, text, bigint);
DROP TABLE IF EXISTS public.user_active_days;
DROP TABLE IF EXISTS public.product_events_daily;
