-- ── 002_leetcode_accounts ──
-- A user's linked LeetCode username. Solved problems are imported into user_problem_progress
-- (topic_tag = LeetCode slug), so every sheet containing them shows them done. The session cookie
-- used by a full import is never stored: only the username it proved.
CREATE TABLE leetcode_accounts (
    user_id uuid NOT NULL,
    username text NOT NULL,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    last_synced_at timestamp with time zone,
    last_full_import_at timestamp with time zone,
    last_marked integer DEFAULT 0 NOT NULL,
    last_error text,
    CONSTRAINT leetcode_accounts_username_check CHECK ((username ~ '^[A-Za-z0-9._-]{1,40}$')),
    CONSTRAINT leetcode_accounts_pkey PRIMARY KEY (user_id),
    CONSTRAINT leetcode_accounts_user_id_fkey FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
-- The auto-sync job picks the stalest accounts first.
CREATE INDEX idx_leetcode_accounts_synced ON leetcode_accounts USING btree (last_synced_at NULLS FIRST);

-- ── 003_feature_config_versions ──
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

-- ── 004_interview_prep_rounds_session_fk ──
-- interview_prep_rounds.practice_session_id holds a practice session id, which is an assessment_attempts
-- row (practice.Repo.CreateSession: "the attempt is the session"). Pin that with a foreign key; rounds
-- pointing at an attempt that no longer exists lose the dangling id first.
UPDATE interview_prep_rounds r SET practice_session_id = NULL
 WHERE practice_session_id IS NOT NULL
   AND NOT EXISTS (SELECT 1 FROM assessment_attempts a WHERE a.id = r.practice_session_id);

ALTER TABLE interview_prep_rounds
    ADD CONSTRAINT interview_prep_rounds_practice_session_id_fkey
    FOREIGN KEY (practice_session_id) REFERENCES assessment_attempts(id) ON DELETE SET NULL;

-- ── 005_presence_learner_percent ──
-- A guest's exact progress percent, so the community median is exact instead of a bucket midpoint.
-- NULL for rows written by clients that only send a bucket; the rollup falls back to the midpoint there.
ALTER TABLE presence_learners
    ADD COLUMN percent smallint,
    ADD CONSTRAINT presence_learners_percent_check CHECK (((percent >= 1) AND (percent <= 100)));

-- ── 006_work_item_doc_event_status ──
-- Doc events now record the doc status they moved to in to_value (the dashboard's doc turnaround and
-- review rounds read it). Backfill earlier events from the fixed reason each code path wrote.
UPDATE work_item_events SET to_value = CASE reason
        WHEN 'submitted for review' THEN 'in_review'
        WHEN 'spec changed after approval' THEN 'in_review'
        WHEN 'requirement changed' THEN 'in_review'
        WHEN 'changes requested' THEN 'changes_requested'
        WHEN 'approved' THEN 'approved'
    END
 WHERE kind = 'doc' AND to_value IS NULL
   AND reason IN ('submitted for review', 'spec changed after approval', 'requirement changed', 'changes requested', 'approved');

-- ── 007_path_dismissed_notices ──
-- Notices on path pages a signed-in user has closed, so a closed hint stays closed on every device.
ALTER TABLE user_path_preferences
    ADD COLUMN dismissed_notices text[] DEFAULT '{}'::text[] NOT NULL,
    ADD CONSTRAINT user_path_preferences_dismissed_notices_check CHECK ((cardinality(dismissed_notices) <= 20));
