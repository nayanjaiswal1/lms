ALTER FUNCTION public.enrollments_webhook() SECURITY INVOKER RESET search_path;
ALTER FUNCTION public.purchases_webhook() SECURITY INVOKER RESET search_path;
ALTER FUNCTION public.certificates_webhook() SECURITY INVOKER RESET search_path;

DO $$
DECLARE
    p record;
BEGIN
    FOR p IN SELECT tablename, policyname FROM pg_policies
             WHERE schemaname = 'public' AND policyname IN ('tenant_isolation', 'tenant_read', 'tenant_insert', 'tenant_update', 'tenant_delete') LOOP
        EXECUTE format('DROP POLICY %I ON public.%I', p.policyname, p.tablename);
        EXECUTE format('ALTER TABLE public.%I DISABLE ROW LEVEL SECURITY', p.tablename);
    END LOOP;
END $$;

DROP FUNCTION public.app_org_id();
