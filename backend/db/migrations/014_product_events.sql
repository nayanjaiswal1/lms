CREATE TABLE public.product_events_daily (
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    day date NOT NULL,
    event text NOT NULL,
    subject text NOT NULL,
    count bigint DEFAULT 0 NOT NULL,
    PRIMARY KEY (org_id, day, event, subject)
);
CREATE INDEX product_events_daily_day_idx ON public.product_events_daily (day);

CREATE TABLE public.user_active_days (
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES public.users(id) ON DELETE CASCADE,
    day date NOT NULL,
    PRIMARY KEY (org_id, day, user_id)
);
CREATE INDEX user_active_days_user_idx ON public.user_active_days (user_id);
CREATE INDEX user_active_days_day_idx ON public.user_active_days (day);

CREATE FUNCTION public.record_product_event(p_org uuid, p_event text, p_subject text, p_count bigint) RETURNS void
    LANGUAGE sql AS $$
    INSERT INTO product_events_daily (org_id, day, event, subject, count)
    SELECT p_org, (now() AT TIME ZONE 'UTC')::date, p_event, p_subject, p_count WHERE p_org IS NOT NULL
    ON CONFLICT (org_id, day, event, subject) DO UPDATE SET count = product_events_daily.count + EXCLUDED.count
$$;

CREATE FUNCTION public.module_progress_product_event() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    PERFORM record_product_event((SELECT org_id FROM courses WHERE id = NEW.course_id),
        CASE WHEN NEW.status = 'completed' THEN 'lesson.completed' ELSE 'lesson.started' END, NEW.module_id::text, 1);
    RETURN NULL;
END $$;

CREATE FUNCTION public.attempts_product_event() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    PERFORM record_product_event(NEW.org_id, 'quiz.submitted', NEW.assessment_id::text, 1);
    RETURN NULL;
END $$;

CREATE TRIGGER module_progress_product_event_insert AFTER INSERT ON public.module_progress
    FOR EACH ROW WHEN (NEW.status <> 'not_started') EXECUTE FUNCTION public.module_progress_product_event();
CREATE TRIGGER module_progress_product_event_update AFTER UPDATE OF status ON public.module_progress
    FOR EACH ROW WHEN (NEW.status IS DISTINCT FROM OLD.status AND NEW.status <> 'not_started')
    EXECUTE FUNCTION public.module_progress_product_event();
CREATE TRIGGER attempts_product_event AFTER UPDATE OF submitted_at ON public.assessment_attempts
    FOR EACH ROW WHEN (OLD.submitted_at IS NULL AND NEW.submitted_at IS NOT NULL)
    EXECUTE FUNCTION public.attempts_product_event();
