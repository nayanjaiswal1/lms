CREATE TABLE public.webhook_endpoints (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    url text NOT NULL CHECK (char_length(url) BETWEEN 10 AND 500),
    description text DEFAULT '' NOT NULL CHECK (char_length(description) <= 200),
    events text[] NOT NULL CHECK (cardinality(events) > 0),
    secret_ciphertext bytea NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_by uuid REFERENCES public.users(id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE INDEX webhook_endpoints_org_idx ON public.webhook_endpoints (org_id, created_at DESC, id DESC);
CREATE INDEX webhook_endpoints_created_by_idx ON public.webhook_endpoints (created_by);

CREATE TABLE public.webhook_deliveries (
    id uuid DEFAULT gen_random_uuid() PRIMARY KEY,
    endpoint_id uuid NOT NULL REFERENCES public.webhook_endpoints(id) ON DELETE CASCADE,
    org_id uuid NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    event_id uuid NOT NULL,
    event_type text NOT NULL,
    payload jsonb NOT NULL,
    status text DEFAULT 'pending' NOT NULL CHECK (status IN ('pending', 'succeeded', 'failed')),
    attempts integer DEFAULT 0 NOT NULL,
    next_attempt_at timestamp with time zone DEFAULT now() NOT NULL,
    response_status integer,
    last_error text,
    delivered_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);
CREATE INDEX webhook_deliveries_due_idx ON public.webhook_deliveries (next_attempt_at) WHERE status = 'pending';
CREATE INDEX webhook_deliveries_endpoint_idx ON public.webhook_deliveries (endpoint_id, created_at DESC, id DESC);
CREATE INDEX webhook_deliveries_org_idx ON public.webhook_deliveries (org_id);
CREATE INDEX webhook_deliveries_created_idx ON public.webhook_deliveries (created_at);

CREATE FUNCTION public.emit_webhook_event(p_org uuid, p_type text, p_data jsonb) RETURNS void
    LANGUAGE sql AS $$
    INSERT INTO webhook_deliveries (endpoint_id, org_id, event_id, event_type, payload)
    SELECT e.id, e.org_id, ev.id, p_type,
           jsonb_build_object('id', ev.id, 'type', p_type, 'created_at', now(), 'data', p_data)
    FROM (SELECT gen_random_uuid() AS id) ev, webhook_endpoints e
    WHERE e.org_id = p_org AND e.active AND p_type = ANY (e.events)
$$;

CREATE FUNCTION public.webhook_user(p_user uuid) RETURNS jsonb
    LANGUAGE sql STABLE AS $$
    SELECT jsonb_build_object('id', id, 'name', name, 'email', email) FROM users WHERE id = p_user
$$;

CREATE FUNCTION public.webhook_course(p_course uuid) RETURNS jsonb
    LANGUAGE sql STABLE AS $$
    SELECT jsonb_build_object('id', id, 'title', title, 'slug', slug) FROM courses WHERE id = p_course
$$;

CREATE FUNCTION public.enrollments_webhook() RETURNS trigger
    LANGUAGE plpgsql AS $$
DECLARE v_org uuid;
BEGIN
    SELECT org_id INTO v_org FROM courses WHERE id = NEW.course_id;
    IF TG_OP = 'INSERT' THEN
        PERFORM emit_webhook_event(v_org, 'enrollment.created', jsonb_build_object(
            'enrollment_id', NEW.id, 'user', webhook_user(NEW.user_id), 'course', webhook_course(NEW.course_id)));
    ELSE
        PERFORM emit_webhook_event(v_org, 'course.completed', jsonb_build_object(
            'enrollment_id', NEW.id, 'completed_at', NEW.completed_at,
            'user', webhook_user(NEW.user_id), 'course', webhook_course(NEW.course_id)));
    END IF;
    RETURN NULL;
END $$;

CREATE FUNCTION public.purchases_webhook() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.status NOT IN ('completed', 'refunded') OR (TG_OP = 'UPDATE' AND OLD.status = NEW.status) THEN
        RETURN NULL;
    END IF;
    PERFORM emit_webhook_event(NEW.org_id, 'payment.' || NEW.status, jsonb_build_object(
        'purchase_id', NEW.id, 'product_type', NEW.product_type, 'amount_cents', NEW.amount_cents,
        'currency', NEW.currency, 'receipt_number', NEW.receipt_number,
        'user', webhook_user(NEW.user_id), 'course', webhook_course(NEW.course_id)));
    RETURN NULL;
END $$;

CREATE FUNCTION public.certificates_webhook() RETURNS trigger
    LANGUAGE plpgsql AS $$
DECLARE v_org uuid;
BEGIN
    SELECT org_id INTO v_org FROM courses WHERE id = NEW.course_id;
    PERFORM emit_webhook_event(v_org, 'certificate.issued', jsonb_build_object(
        'certificate_id', NEW.id, 'certificate_uuid', NEW.cert_uuid, 'issued_at', NEW.issued_at,
        'user', webhook_user(NEW.user_id), 'course', webhook_course(NEW.course_id)));
    RETURN NULL;
END $$;

CREATE FUNCTION public.enrollment_open_modules(p_user uuid, p_course uuid) RETURNS TABLE (enrollment_id uuid, total bigint, open bigint)
    LANGUAGE sql STABLE AS $$
    SELECT e.id, count(cm.id), count(cm.id) FILTER (WHERE mp.status IS DISTINCT FROM 'completed')
    FROM enrollments e
    JOIN course_modules cm ON cm.course_id = e.course_id AND cm.deleted_at IS NULL
         AND (e.release_id IS NULL OR cm.id IN (
              SELECT (ent->>'id')::uuid FROM content_releases cr, jsonb_array_elements(cr.manifest->'entities') ent
              WHERE cr.id = e.release_id AND ent->>'kind' = 'module'))
    LEFT JOIN module_progress mp ON mp.module_id = cm.id AND mp.user_id = e.user_id
    WHERE e.user_id = p_user AND e.course_id = p_course AND e.completed_at IS NULL
    GROUP BY e.id
$$;

CREATE FUNCTION public.module_progress_complete_course() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    UPDATE enrollments e SET completed_at = now()
    FROM enrollment_open_modules(NEW.user_id, NEW.course_id) o
    WHERE e.id = o.enrollment_id AND o.total > 0 AND o.open = 0;
    RETURN NULL;
END $$;

UPDATE public.enrollments e
SET completed_at = COALESCE((SELECT max(mp.completed_at) FROM module_progress mp
                             WHERE mp.user_id = e.user_id AND mp.course_id = e.course_id), now())
FROM (SELECT DISTINCT user_id, course_id FROM module_progress WHERE status = 'completed') p,
     LATERAL enrollment_open_modules(p.user_id, p.course_id) o
WHERE e.id = o.enrollment_id AND o.total > 0 AND o.open = 0;

CREATE TRIGGER module_progress_complete_course_insert AFTER INSERT ON public.module_progress
    FOR EACH ROW WHEN (NEW.status = 'completed') EXECUTE FUNCTION public.module_progress_complete_course();
CREATE TRIGGER module_progress_complete_course_update AFTER UPDATE OF status ON public.module_progress
    FOR EACH ROW WHEN (NEW.status = 'completed' AND OLD.status <> 'completed')
    EXECUTE FUNCTION public.module_progress_complete_course();
CREATE TRIGGER enrollments_webhook_created AFTER INSERT ON public.enrollments
    FOR EACH ROW EXECUTE FUNCTION public.enrollments_webhook();
CREATE TRIGGER enrollments_webhook_completed AFTER UPDATE OF completed_at ON public.enrollments
    FOR EACH ROW WHEN (OLD.completed_at IS NULL AND NEW.completed_at IS NOT NULL)
    EXECUTE FUNCTION public.enrollments_webhook();
CREATE TRIGGER purchases_webhook AFTER INSERT OR UPDATE OF status ON public.purchases
    FOR EACH ROW EXECUTE FUNCTION public.purchases_webhook();
CREATE TRIGGER certificates_webhook AFTER INSERT ON public.certificates
    FOR EACH ROW WHEN (NEW.course_id IS NOT NULL) EXECUTE FUNCTION public.certificates_webhook();
