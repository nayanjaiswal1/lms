-- Version counters for the resolved feature config (features.Service.Resolve). Every table Resolve reads
-- bumps the counter of the scope it affects, so a cached config keyed by (global, org, user) versions is
-- stale the moment any input changes, whichever code path wrote it.
CREATE TABLE feature_config_versions (
    scope text NOT NULL,
    scope_id uuid NOT NULL,
    version bigint DEFAULT 1 NOT NULL,
    CONSTRAINT feature_config_versions_scope_check CHECK ((scope = ANY (ARRAY['global'::text, 'org'::text, 'user'::text]))),
    CONSTRAINT feature_config_versions_pkey PRIMARY KEY (scope, scope_id)
);

CREATE FUNCTION public.bump_feature_config_version(p_scope text, p_id uuid) RETURNS void
    LANGUAGE sql
    AS $$
    INSERT INTO feature_config_versions (scope, scope_id) VALUES (p_scope, p_id)
    ON CONFLICT (scope, scope_id) DO UPDATE SET version = feature_config_versions.version + 1;
$$;

-- One trigger function per scope; TG_ARGV[0] names the row column holding the scope id.
CREATE FUNCTION public.feature_config_bump_row() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    scope text := TG_ARGV[0];
    col text := TG_ARGV[1];
    id uuid;
BEGIN
    IF TG_OP IN ('UPDATE', 'DELETE') THEN
        EXECUTE format('SELECT ($1).%I', col) INTO id USING OLD;
        PERFORM bump_feature_config_version(scope, id);
    END IF;
    IF TG_OP IN ('INSERT', 'UPDATE') THEN
        EXECUTE format('SELECT ($1).%I', col) INTO id USING NEW;
        PERFORM bump_feature_config_version(scope, id);
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION public.feature_config_bump_global() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    PERFORM bump_feature_config_version('global', '00000000-0000-0000-0000-000000000000');
    RETURN NULL;
END;
$$;

CREATE TRIGGER feature_config_user_permission_overrides AFTER INSERT OR UPDATE OR DELETE ON public.user_permission_overrides
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'user_id');
CREATE TRIGGER feature_config_user_feature_flags AFTER INSERT OR UPDATE OR DELETE ON public.user_feature_flags
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'user_id');
CREATE TRIGGER feature_config_users_tier AFTER UPDATE OF tier_id ON public.users
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'id');
CREATE TRIGGER feature_config_org_feature_flags AFTER INSERT OR UPDATE OR DELETE ON public.org_feature_flags
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('org', 'org_id');
CREATE TRIGGER feature_config_org_settings AFTER INSERT OR UPDATE OR DELETE ON public.org_settings
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('org', 'org_id');
CREATE TRIGGER feature_config_organizations_tier AFTER UPDATE OF tier_id ON public.organizations
    FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('org', 'id');
CREATE TRIGGER feature_config_plan_limits AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.plan_limits
    FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();
CREATE TRIGGER feature_config_pricing_tiers AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.pricing_tiers
    FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();
CREATE TRIGGER feature_config_permissions AFTER INSERT OR UPDATE OR DELETE OR TRUNCATE ON public.permissions
    FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();
