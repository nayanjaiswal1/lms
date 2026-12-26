CREATE FUNCTION public.app_org_id() RETURNS uuid
    LANGUAGE sql STABLE PARALLEL SAFE
    AS $$ SELECT NULLIF(current_setting('app.org_id', true), '')::uuid $$;

DO $$
DECLARE
    t text;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'webhook_endpoints',
        'webhook_deliveries',
        'scim_tokens',
        'org_invites',
        'org_change_requests',
        'org_data_exports',
        'org_retention',
        'org_meeting_connections',
        'coupons',
        'gifts',
        'earnings',
        'payouts',
        'payout_methods',
        'ai_drafts',
        'tutor_memory',
        'wiki_spaces',
        'gitlab_installations',
        'gitlab_connections',
        'gitlab_webhook_events'
    ] LOOP
        EXECUTE format('ALTER TABLE public.%I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('CREATE POLICY tenant_isolation ON public.%I USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()))', t);
    END LOOP;
END $$;

ALTER TABLE public.audit_logs ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON public.audit_logs FOR SELECT USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
CREATE POLICY tenant_insert ON public.audit_logs FOR INSERT WITH CHECK (true);
CREATE POLICY tenant_update ON public.audit_logs FOR UPDATE USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
CREATE POLICY tenant_delete ON public.audit_logs FOR DELETE USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));

ALTER TABLE public.org_auth_config ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON public.org_auth_config FOR SELECT USING (true);
CREATE POLICY tenant_insert ON public.org_auth_config FOR INSERT WITH CHECK ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
CREATE POLICY tenant_update ON public.org_auth_config FOR UPDATE USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
CREATE POLICY tenant_delete ON public.org_auth_config FOR DELETE USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));

ALTER TABLE public.org_domains ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_read ON public.org_domains FOR SELECT USING (true);
CREATE POLICY tenant_insert ON public.org_domains FOR INSERT WITH CHECK ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
CREATE POLICY tenant_update ON public.org_domains FOR UPDATE USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
CREATE POLICY tenant_delete ON public.org_domains FOR DELETE USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));

ALTER FUNCTION public.enrollments_webhook() SECURITY DEFINER SET search_path = public, pg_temp;
ALTER FUNCTION public.purchases_webhook() SECURITY DEFINER SET search_path = public, pg_temp;
ALTER FUNCTION public.certificates_webhook() SECURITY DEFINER SET search_path = public, pg_temp;
