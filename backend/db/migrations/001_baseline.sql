-- Baseline: the full schema and seed rows as of migration 104, squashed (docs/migrations.md).
-- The runner wraps this file in one transaction. Next migration is 002_*.

-- roles are cluster-wide, so pg_dump does not carry them
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'labproxy') THEN
        CREATE ROLE labproxy NOLOGIN;
    END IF;
END
$$;

--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16
-- Dumped by pg_dump version 16.16

SET LOCAL check_function_bodies = false;

--
-- Name: btree_gist; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public;


--
-- Name: EXTENSION btree_gist; Type: COMMENT; Schema: -; Owner: -
--



--
-- Name: citext; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS citext WITH SCHEMA public;


--
-- Name: EXTENSION citext; Type: COMMENT; Schema: -; Owner: -
--



--
-- Name: pg_stat_statements; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pg_stat_statements WITH SCHEMA public;


--
-- Name: EXTENSION pg_stat_statements; Type: COMMENT; Schema: -; Owner: -
--



--
-- Name: pg_trgm; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;


--
-- Name: EXTENSION pg_trgm; Type: COMMENT; Schema: -; Owner: -
--



--
-- Name: pgcrypto; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pgcrypto WITH SCHEMA public;


--
-- Name: EXTENSION pgcrypto; Type: COMMENT; Schema: -; Owner: -
--



--
-- Name: apply_course_durations(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.apply_course_durations() RETURNS void
    LANGUAGE sql
    AS $$
  UPDATE courses
     SET duration_days = COALESCE(duration_days, title_duration_days(title))
   WHERE source = 'bundle' AND duration_days IS NULL AND title_duration_days(title) IS NOT NULL;

  UPDATE courses
     SET duration_days = COALESCE(duration_days, title_duration_days(title)),
         title = title_without_duration(title)
   WHERE source IS DISTINCT FROM 'bundle' AND title_duration_days(title) IS NOT NULL AND title_without_duration(title) <> '';

  UPDATE courses
     SET duration_days = (regexp_match(title, '^(\d+)\s+days?\s+of\M', 'i'))[1]::int
   WHERE duration_days IS NULL AND title ~* '^\d+\s+days?\s+of\M' AND (regexp_match(title, '^(\d+)', 'i'))[1]::int BETWEEN 1 AND 1095;

  UPDATE courses
     SET duration_days = LEAST(1095, GREATEST(1, CEIL(EXTRACT(EPOCH FROM (ends_at - starts_at)) / 86400)::int))
   WHERE duration_days IS NULL AND starts_at IS NOT NULL AND ends_at IS NOT NULL AND ends_at > starts_at;
$$;


--
-- Name: apply_path_durations(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.apply_path_durations() RETURNS void
    LANGUAGE sql
    AS $$
  UPDATE paths
     SET duration_days = COALESCE(duration_days, title_duration_days(name)),
         name = title_without_duration(name)
   WHERE deleted_at IS NULL AND title_duration_days(name) IS NOT NULL AND title_without_duration(name) <> '';

  UPDATE paths
     SET duration_days = title_duration_days(substring(description FROM '^\s*\d+[\s-]*(?:day|week|month)s?\M(?:\s+(?:plan|roadmap|track|program(?:me)?|challenge|schedule|bootcamp|sprint))'))
   WHERE deleted_at IS NULL AND duration_days IS NULL AND description IS NOT NULL
     AND description ~* '^\s*\d+[\s-]*(day|week|month)s?\M\s+(plan|roadmap|track|programme?|challenge|schedule|bootcamp|sprint)';
$$;


--
-- Name: apply_path_icons(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.apply_path_icons() RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
  UPDATE paths
     SET icon = icon_for_topic(name || ' ' || coalesce(category, ''), CASE WHEN goal_description IS NOT NULL THEN 'map' ELSE 'list-checks' END)
   WHERE icon IS NULL AND deleted_at IS NULL;

  -- Groups: a hand-made path's topics are its items' categories; a generated path's are its phases (the group_meta keys without "/").
  WITH groups AS (
    SELECT p.id, x.key
      FROM paths p
      CROSS JOIN LATERAL (
        SELECT DISTINCT category AS key FROM path_items WHERE path_id = p.id AND category IS NOT NULL AND p.goal_description IS NULL
        UNION
        SELECT k FROM jsonb_object_keys(COALESCE(p.group_meta, '{}')) k WHERE p.goal_description IS NOT NULL AND k NOT LIKE '%/%'
      ) x
     WHERE p.deleted_at IS NULL
  ), merged AS (
    SELECT g.id,
           jsonb_object_agg(g.key, COALESCE(p.group_meta -> g.key, '{}'::jsonb)
                                   || jsonb_build_object('icon', icon_for_topic(g.key, 'book-open'))) AS meta
      FROM groups g JOIN paths p ON p.id = g.id
     WHERE COALESCE(p.group_meta -> g.key ->> 'icon', '') = ''
     GROUP BY g.id
  )
  UPDATE paths p SET group_meta = COALESCE(p.group_meta, '{}') || m.meta FROM merged m WHERE p.id = m.id;
END
$$;


--
-- Name: attempt_answers_pin_version(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.attempt_answers_pin_version() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.version_id IS NULL THEN
        SELECT version_id INTO NEW.version_id FROM assessment_questions WHERE id = NEW.assessment_question_id;
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: auth_events_deny_mutation(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.auth_events_deny_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' AND current_setting('mindforge.purge_auth_events', true) = 'on' THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'auth_events is append-only';
END;
$$;


--
-- Name: bump_feature_config_version(text, uuid); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.bump_feature_config_version(p_scope text, p_id uuid) RETURNS void
    LANGUAGE sql
    AS $$
    INSERT INTO feature_config_versions (scope, scope_id) VALUES (p_scope, p_id)
    ON CONFLICT (scope, scope_id) DO UPDATE SET version = feature_config_versions.version + 1;
$$;


--
-- Name: content_blobs_guard(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_blobs_guard() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.size IS DISTINCT FROM OLD.size OR NEW.storage_key IS DISTINCT FROM OLD.storage_key THEN
        RAISE EXCEPTION 'content_blobs are immutable: size and storage_key cannot change';
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: content_fingerprint(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_fingerprint(t text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$ SELECT md5(lower(btrim(regexp_replace(t, '\s+', ' ', 'g')))) $$;


--
-- Name: content_release_approval_events_append_only(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_release_approval_events_append_only() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'content_release_approval_events is append-only';
END;
$$;


--
-- Name: content_release_approvals_bind(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_release_approvals_bind() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    rel_digest text;
    rel_org uuid;
BEGIN
    SELECT r.digest, c.org_id INTO rel_digest, rel_org
    FROM content_releases r JOIN courses c ON c.id = r.course_id WHERE r.id = NEW.release_id;
    IF rel_digest IS DISTINCT FROM NEW.digest OR rel_org IS DISTINCT FROM NEW.org_id THEN
        RAISE EXCEPTION 'content_release_approvals: approval must carry the digest and org of release %', NEW.release_id;
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: content_releases_assign_seq(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_releases_assign_seq() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    -- serialise per course so concurrent inserts cannot pick the same seq
    PERFORM 1 FROM courses WHERE id = NEW.course_id FOR UPDATE;
    SELECT coalesce(max(seq), 0) + 1 INTO NEW.seq FROM content_releases WHERE course_id = NEW.course_id;
    RETURN NEW;
END;
$$;


--
-- Name: content_releases_guard(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_releases_guard() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        RAISE EXCEPTION 'content_releases are immutable: delete not allowed (yank instead)';
    END IF;
    IF NEW.digest IS DISTINCT FROM OLD.digest
       OR NEW.manifest IS DISTINCT FROM OLD.manifest
       OR NEW.course_id IS DISTINCT FROM OLD.course_id
       OR NEW.seq IS DISTINCT FROM OLD.seq THEN
        RAISE EXCEPTION 'content_releases are immutable: digest, manifest, course_id and seq cannot change';
    END IF;
    IF NEW.status IS DISTINCT FROM OLD.status THEN
        IF (OLD.status, NEW.status) NOT IN (('draft', 'verified'), ('draft', 'yanked'), ('verified', 'yanked')) THEN
            RAISE EXCEPTION 'content_releases: invalid status transition % -> %', OLD.status, NEW.status;
        END IF;
        IF NEW.status = 'verified' THEN
            NEW.verified_at = now();
        ELSE
            NEW.yanked_at = now();
        END IF;
    ELSIF NEW.verified_at IS DISTINCT FROM OLD.verified_at OR NEW.yanked_at IS DISTINCT FROM OLD.yanked_at THEN
        RAISE EXCEPTION 'content_releases: verified_at/yanked_at are set only by status transitions';
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: content_releases_require_verified(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.content_releases_require_verified() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    rid uuid;
    rel_status text;
    rel_course uuid;
    lab_course uuid;
BEGIN
    IF TG_TABLE_NAME = 'courses' THEN
        rid := NEW.active_release_id;
    ELSE
        rid := NEW.release_id;
    END IF;
    IF rid IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT status, course_id INTO rel_status, rel_course FROM content_releases WHERE id = rid FOR SHARE;
    IF rel_status IS DISTINCT FROM 'verified' THEN
        RAISE EXCEPTION '%: release % is not verified', TG_TABLE_NAME, rid;
    END IF;
    IF TG_TABLE_NAME = 'lab_sessions' THEN
        SELECT course_id INTO lab_course FROM lab_definitions WHERE id = NEW.lab_id;
        IF lab_course IS DISTINCT FROM rel_course THEN
            RAISE EXCEPTION 'lab_sessions: lab % does not belong to the course of release %', NEW.lab_id, rid;
        END IF;
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: course_modules_lock_section(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.course_modules_lock_section() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM pg_advisory_xact_lock(hashtext(NEW.section_id::text));
  IF NEW.position IS NULL THEN
    SELECT COALESCE(MAX(position) + 1, 0) INTO NEW.position
      FROM course_modules WHERE section_id = NEW.section_id AND deleted_at IS NULL;
  END IF;
  RETURN NEW;
END;
$$;


--
-- Name: enforce_last_owner(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.enforce_last_owner() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  IF TG_OP = 'UPDATE' THEN
    IF (OLD.role = 'owner' AND (NEW.status <> 'active' OR NEW.role <> 'owner')) THEN
      IF (SELECT COUNT(*) FROM org_members
          WHERE org_id = OLD.org_id AND role = 'owner' AND status = 'active' AND id <> OLD.id) = 0 THEN
        RAISE EXCEPTION 'cannot remove the last active owner of an organization';
      END IF;
    END IF;
  ELSIF TG_OP = 'DELETE' THEN
    IF OLD.role = 'owner' AND OLD.status = 'active' THEN
      IF (SELECT COUNT(*) FROM org_members
          WHERE org_id = OLD.org_id AND role = 'owner' AND status = 'active' AND id <> OLD.id) = 0 THEN
        RAISE EXCEPTION 'cannot remove the last active owner of an organization';
      END IF;
    END IF;
  END IF;
  RETURN NEW;
END;
$$;


--
-- Name: enforce_slug_immutable(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.enforce_slug_immutable() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  IF OLD.status = 'active' AND NEW.slug <> OLD.slug THEN
    RAISE EXCEPTION 'org slug cannot be changed after activation';
  END IF;
  RETURN NEW;
END;
$$;


--
-- Name: feature_config_bump_global(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.feature_config_bump_global() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    PERFORM bump_feature_config_version('global', '00000000-0000-0000-0000-000000000000');
    RETURN NULL;
END;
$$;


--
-- Name: feature_config_bump_row(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.feature_config_bump_row() RETURNS trigger
    LANGUAGE plpgsql
    AS $_$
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
$_$;


--
-- Name: feature_rollout_bucket(uuid, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.feature_rollout_bucket(p_user uuid, p_key text) RETURNS integer
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$ SELECT ('x' || substr(md5(p_user::text || ':' || p_key), 1, 7))::bit(28)::integer % 100 $$;


--
-- Name: fn_check_user_role_tenant_scope(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.fn_check_user_role_tenant_scope() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
  role_org_id UUID;
BEGIN
  SELECT org_id INTO role_org_id FROM roles WHERE id = NEW.role_id;
  IF role_org_id IS NULL THEN
    RETURN NEW;
  END IF;
  IF role_org_id IS DISTINCT FROM NEW.org_id THEN
    RAISE EXCEPTION
      'Org-scope violation: role % belongs to org % but assignment targets org %.',
      NEW.role_id, role_org_id, NEW.org_id
      USING ERRCODE = 'P0001';
  END IF;
  RETURN NEW;
END;
$$;


--
-- Name: icon_for_topic(text, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.icon_for_topic(t text, fallback text) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $$
  SELECT CASE
    WHEN t ~* 'system design|architecture|distributed|network|protocol' THEN 'network'
    WHEN t ~* 'linked list|link' THEN 'link'
    WHEN t ~* 'graph' THEN 'network'
    WHEN t ~* '\m(tree|trie|heap|git)\M|branch' THEN 'git-branch'
    WHEN t ~* 'dynamic|\mdp\M|memoi' THEN 'brain'
    WHEN t ~* 'array|string|matrix' THEN 'layers'
    WHEN t ~* 'hash|\mmap\M|\mset\M' THEN 'link'
    WHEN t ~* 'pointer|window|binary search|sort' THEN 'target'
    WHEN t ~* 'backtrack|recurs|stack|queue|pipeline|workflow|automation|ci\M' THEN 'workflow'
    WHEN t ~* 'math|bit|number|probab' THEN 'calculator'
    WHEN t ~* 'sql|database|postgres|redis|storage|data' THEN 'database'
    WHEN t ~* 'docker|container|kubernetes|k8s|cloud|aws|deploy|terraform' THEN 'cloud'
    WHEN t ~* 'linux|shell|bash|terminal|command|cli\M' THEN 'terminal'
    WHEN t ~* 'security|auth|crypto|secret' THEN 'shield'
    WHEN t ~* 'server|backend|api\M|devops|infra|sre\M|monitor|observab' THEN 'server'
    WHEN t ~* '\m(ai|ml|llm)\M|machine|python|java|golang|rust|code|dsa|algorithm|leetcode|neetcode|blind|striver|a2z|coding' THEN 'code'
    WHEN t ~* 'interview|career|resume|job|behaviou?ral|hr\M' THEN 'briefcase'
    WHEN t ~* 'review|mock|revision|capstone|project|final|test|debug' THEN 'trophy'
    WHEN t ~* 'design|ui\M|css|frontend|react|web' THEN 'sparkles'
    WHEN t ~* 'setting|config|setup|install|basic|intro|fundamental|foundation|getting started' THEN 'settings'
    ELSE fallback
  END
$$;


--
-- Name: lab_task_versions_default_config(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.lab_task_versions_default_config() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.environment IS NULL THEN
        SELECT l.environment, l.setup_script, l.run_script, l.max_duration, l.max_resets,
               l.preview_port, l.hint_penalty_pct, l.workspace_layout
          INTO NEW.environment, NEW.setup_script, NEW.run_script, NEW.max_duration, NEW.max_resets,
               NEW.preview_port, NEW.hint_penalty_pct, NEW.workspace_layout
          FROM lab_definitions l WHERE l.id = NEW.lab_id;
    END IF;
    RETURN NEW;
END;
$$;


--
-- Name: learn_path_add(uuid, text, text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.learn_path_add(p_user uuid, p_concept text, p_subject text) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
  v_slug text := 'learn-with-ai-' || replace(p_user::text, '-', '');
  v_path uuid;
BEGIN
  IF p_concept IS NULL OR p_concept = '' THEN
    RETURN;
  END IF;
  PERFORM pg_advisory_xact_lock(hashtext(v_slug));
  SELECT id INTO v_path FROM paths WHERE slug = v_slug;
  IF v_path IS NULL THEN
    INSERT INTO paths (name, slug, description, category, is_system, created_by, icon)
    VALUES ('Learn with AI', v_slug, 'Everything you learn with AI, grouped by subject.', 'learn-with-ai', false, p_user, 'sparkles')
    RETURNING id INTO v_path;
  END IF;
  INSERT INTO user_paths (user_id, path_id, role) VALUES (p_user, v_path, 'owner') ON CONFLICT DO NOTHING;
  INSERT INTO path_items (path_id, title, topic_tag, group_path, order_index)
  SELECT v_path, p_concept, p_concept, ARRAY[left(COALESCE(NULLIF(p_subject, ''), 'General'), 200)],
         COALESCE((SELECT max(order_index) + 1 FROM path_items WHERE path_id = v_path), 0)
   WHERE NOT EXISTS (SELECT 1 FROM path_items WHERE path_id = v_path AND topic_tag = p_concept);
END
$$;


--
-- Name: learn_path_from_point(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.learn_path_from_point() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM learn_path_add(NEW.user_id, NEW.concept_key, NEW.cluster_key);
  RETURN NEW;
END
$$;


--
-- Name: learn_path_from_section(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.learn_path_from_section() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM learn_path_add(NEW.user_id, NEW.concept_key, NEW.subject);
  RETURN NEW;
END
$$;


--
-- Name: set_updated_at(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.set_updated_at() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$;


--
-- Name: title_duration_days(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.title_duration_days(t text) RETURNS integer
    LANGUAGE sql IMMUTABLE
    AS $_$
  SELECT LEAST(1095, (hit)[1]::int * CASE lower((hit)[2]) WHEN 'day' THEN 1 WHEN 'week' THEN 7 ELSE 30 END)
    FROM (SELECT COALESCE(
            regexp_match(t, '[\s(\-–—:]*\m(\d+)[\s-]*(day|week|month)s?\M(?=[\s)\-–—:]*(roadmap|plan|path|track|sprint|bootcamp|programme?|challenge|schedule|crash course|course)?[\s)]*$)', 'i'),
            regexp_match(t, '^(\d+)[\s-]*(day|week|month)s?\M(?![\s]*of\M)', 'i')) AS hit) x
   WHERE hit IS NOT NULL
$_$;


--
-- Name: title_without_duration(text); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.title_without_duration(t text) RETURNS text
    LANGUAGE sql IMMUTABLE
    AS $_$
  SELECT CASE WHEN regexp_match(t, '[\s(\-–—:]*\m(\d+)[\s-]*(day|week|month)s?\M(?=[\s)\-–—:]*(roadmap|plan|path|track|sprint|bootcamp|programme?|challenge|schedule|crash course|course)?[\s)]*$)', 'i') IS NOT NULL
           THEN btrim(regexp_replace(regexp_replace(t, '[\s(\-–—:]*\m(\d+)[\s-]*(day|week|month)s?\M(?=[\s)\-–—:]*(roadmap|plan|path|track|sprint|bootcamp|programme?|challenge|schedule|crash course|course)?[\s)]*$)[\s)\-–—:]*', ' ', 'i'), '\s{2,}', ' ', 'g'))
         WHEN regexp_match(t, '^(\d+)[\s-]*(day|week|month)s?\M(?![\s]*of\M)', 'i') IS NOT NULL
           THEN btrim(regexp_replace(t, '^(\d+)[\s-]*(day|week|month)s?\M(?![\s]*of\M)[\s:\-–—]*', '', 'i'))
         ELSE t
    END
$_$;


--
-- Name: update_active_member_count(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.update_active_member_count() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
  affected_org_id UUID;
BEGIN
  IF TG_OP = 'DELETE' THEN
    affected_org_id := OLD.org_id;
  ELSE
    affected_org_id := NEW.org_id;
  END IF;
  UPDATE organizations SET active_member_count = (
    SELECT COUNT(*) FROM org_members WHERE org_id = affected_org_id AND status = 'active'
  ) WHERE id = affected_org_id;
  RETURN NULL;
END;
$$;


--
-- Name: update_user_stats_completion(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.update_user_stats_completion() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  IF NEW.completed_at IS NOT NULL AND OLD.completed_at IS NULL THEN
    INSERT INTO user_stats (user_id, courses_completed, updated_at)
      VALUES (NEW.user_id, 1, now())
    ON CONFLICT (user_id) DO UPDATE
      SET courses_completed = user_stats.courses_completed + 1,
          updated_at = now();
  END IF;
  RETURN NEW;
END;
$$;


--
-- Name: update_user_stats_enrollment(); Type: FUNCTION; Schema: public; Owner: -
--

CREATE FUNCTION public.update_user_stats_enrollment() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  INSERT INTO user_stats (user_id, courses_enrolled, updated_at)
    VALUES (NEW.user_id, 1, now())
  ON CONFLICT (user_id) DO UPDATE
    SET courses_enrolled = user_stats.courses_enrolled + 1,
        updated_at = now();
  RETURN NEW;
END;
$$;




--
-- Name: access_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.access_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email public.citext NOT NULL,
    name text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    reviewed_at timestamp with time zone,
    reviewed_by uuid,
    CONSTRAINT access_requests_name_check CHECK (((char_length(name) >= 2) AND (char_length(name) <= 80))),
    CONSTRAINT access_requests_reason_check CHECK ((char_length(reason) <= 1000)),
    CONSTRAINT access_requests_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'declined'::text])))
);


--
-- Name: account_tier_changes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.account_tier_changes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    account_kind text NOT NULL,
    account_id uuid NOT NULL,
    old_tier_id text NOT NULL,
    new_tier_id text NOT NULL,
    reason text DEFAULT ''::text NOT NULL,
    changed_by uuid,
    changed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT account_tier_changes_kind_check CHECK ((account_kind = ANY (ARRAY['user'::text, 'org'::text])))
);


--
-- Name: ai_org_budgets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_org_budgets (
    org_id uuid NOT NULL,
    monthly_budget_micros bigint NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ai_org_budgets_monthly_budget_micros_check CHECK ((monthly_budget_micros > 0))
);


--
-- Name: ai_org_month_spend; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_org_month_spend (
    org_id uuid NOT NULL,
    month date NOT NULL,
    cost_micros bigint DEFAULT 0 NOT NULL,
    calls integer DEFAULT 0 NOT NULL
);


--
-- Name: ai_usage_daily; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_usage_daily (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    day date NOT NULL,
    org_id uuid,
    model text NOT NULL,
    feature text NOT NULL,
    calls integer DEFAULT 0 NOT NULL,
    failures integer DEFAULT 0 NOT NULL,
    quota_hits integer DEFAULT 0 NOT NULL,
    budget_hits integer DEFAULT 0 NOT NULL,
    input_tokens bigint DEFAULT 0 NOT NULL,
    output_tokens bigint DEFAULT 0 NOT NULL,
    cost_micros bigint DEFAULT 0 NOT NULL,
    latency_ms_total bigint DEFAULT 0 NOT NULL
);


--
-- Name: ai_usage_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ai_usage_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    org_id uuid,
    user_id uuid,
    provider text NOT NULL,
    model text NOT NULL,
    feature text NOT NULL,
    input_tokens integer DEFAULT 0 NOT NULL,
    output_tokens integer DEFAULT 0 NOT NULL,
    cost_micros bigint DEFAULT 0 NOT NULL,
    latency_ms integer DEFAULT 0 NOT NULL,
    outcome text NOT NULL,
    CONSTRAINT ai_usage_events_outcome_check CHECK ((outcome = ANY (ARRAY['ok'::text, 'error'::text, 'quota'::text, 'budget'::text])))
);


--
-- Name: assessment_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.assessment_attempts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    assessment_id uuid NOT NULL,
    user_id uuid,
    org_id uuid NOT NULL,
    attempt_number integer DEFAULT 1 NOT NULL,
    status text DEFAULT 'created'::text NOT NULL,
    started_at timestamp with time zone,
    submitted_at timestamp with time zone,
    evaluated_at timestamp with time zone,
    expires_at timestamp with time zone,
    duration_seconds integer DEFAULT 0 NOT NULL,
    score numeric(9,2),
    max_score numeric(9,2),
    percentage numeric(5,2),
    passed boolean,
    auto_submitted boolean DEFAULT false NOT NULL,
    snapshot jsonb DEFAULT '{}'::jsonb NOT NULL,
    proctoring_summary jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    reward_result jsonb,
    active_session_token text,
    anonymous_identity jsonb,
    overridden_by uuid,
    override_note text,
    overridden_at timestamp with time zone,
    answers jsonb,
    CONSTRAINT assessment_attempts_status_check CHECK ((status = ANY (ARRAY['created'::text, 'in_progress'::text, 'submitted'::text, 'evaluating'::text, 'evaluated'::text, 'eval_failed'::text, 'expired'::text])))
);


--
-- Name: assessment_questions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.assessment_questions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    assessment_id uuid NOT NULL,
    question_id uuid NOT NULL,
    version_id uuid NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    points numeric(7,2) DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT assessment_questions_points_check CHECK ((points >= (0)::numeric))
);


--
-- Name: assessments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.assessments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    title text NOT NULL,
    slug text NOT NULL,
    description text,
    type text DEFAULT 'mcq'::text NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    parent_type text DEFAULT 'standalone'::text NOT NULL,
    parent_id uuid,
    duration_minutes integer DEFAULT 30 NOT NULL,
    pass_percentage numeric(5,2) DEFAULT 40 NOT NULL,
    max_attempts integer DEFAULT 1 NOT NULL,
    total_points numeric(9,2) DEFAULT 0 NOT NULL,
    shuffle_questions boolean DEFAULT false NOT NULL,
    shuffle_options boolean DEFAULT false NOT NULL,
    allow_backtrack boolean DEFAULT true NOT NULL,
    show_results boolean DEFAULT true NOT NULL,
    mock_mode boolean DEFAULT false NOT NULL,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    proctoring jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_by uuid NOT NULL,
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    short_code text,
    test_template_id uuid,
    CONSTRAINT assessments_check CHECK (((ends_at IS NULL) OR (starts_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT assessments_duration_minutes_check CHECK (((duration_minutes >= 1) AND (duration_minutes <= 1440))),
    CONSTRAINT assessments_max_attempts_check CHECK (((max_attempts >= 1) AND (max_attempts <= 100))),
    CONSTRAINT assessments_parent_type_check CHECK ((parent_type = ANY (ARRAY['standalone'::text, 'course'::text, 'module'::text, 'roadmap'::text, 'group'::text, 'bootcamp'::text, 'hiring'::text]))),
    CONSTRAINT assessments_pass_percentage_check CHECK (((pass_percentage >= (0)::numeric) AND (pass_percentage <= (100)::numeric))),
    CONSTRAINT assessments_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'published'::text, 'scheduled'::text, 'active'::text, 'completed'::text, 'archived'::text]))),
    CONSTRAINT assessments_type_check CHECK ((type = ANY (ARRAY['mcq'::text, 'coding'::text, 'mixed'::text, 'final_test'::text, 'offline'::text, 'practice'::text, 'knowledge_check'::text])))
);


--
-- Name: attempt_answers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attempt_answers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    attempt_id uuid NOT NULL,
    assessment_question_id uuid NOT NULL,
    question_id uuid NOT NULL,
    answer jsonb DEFAULT '{}'::jsonb NOT NULL,
    ai_feedback jsonb,
    transcript text,
    is_correct boolean,
    points_awarded numeric(7,2) DEFAULT 0 NOT NULL,
    max_points numeric(7,2) DEFAULT 0 NOT NULL,
    time_spent_seconds integer DEFAULT 0 NOT NULL,
    evaluated_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    override_note text,
    overridden_by uuid,
    overridden_at timestamp with time zone,
    version_id uuid NOT NULL,
    CONSTRAINT attempt_answers_transcript_check CHECK (((transcript IS NULL) OR (length(transcript) <= 50000)))
);


--
-- Name: attempt_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.attempt_events (
    id bigint NOT NULL,
    attempt_id uuid NOT NULL,
    user_id uuid NOT NULL,
    event_type text NOT NULL,
    severity text DEFAULT 'info'::text NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    client_ts timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT attempt_events_event_type_check CHECK ((event_type = ANY (ARRAY['tab_switch'::text, 'focus_loss'::text, 'focus_gain'::text, 'fullscreen_exit'::text, 'fullscreen_enter'::text, 'copy'::text, 'paste'::text, 'cut'::text, 'right_click'::text, 'devtools_open'::text, 'visibility_hidden'::text, 'visibility_visible'::text, 'window_resize'::text, 'network_offline'::text, 'heartbeat'::text]))),
    CONSTRAINT attempt_events_severity_check CHECK ((severity = ANY (ARRAY['info'::text, 'warning'::text, 'critical'::text])))
);


--
-- Name: TABLE attempt_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.attempt_events IS 'Partitioning candidate — monthly range on created_at. See docs/schema-refactor-plan.md Phase 5.';


--
-- Name: attempt_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.attempt_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.attempt_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.audit_logs (
    id bigint NOT NULL,
    org_id uuid NOT NULL,
    actor_user_id uuid,
    action text NOT NULL,
    target_type text,
    target_id uuid,
    before_state jsonb,
    after_state jsonb,
    ip_address inet,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    source text DEFAULT 'web'::text NOT NULL,
    connection_id uuid,
    revertible boolean DEFAULT false NOT NULL,
    reverted_at timestamp with time zone,
    reverted_by uuid,
    args jsonb
);


--
-- Name: TABLE audit_logs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.audit_logs IS 'Partitioning candidate — monthly range on created_at.';


--
-- Name: audit_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.audit_logs ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.audit_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: auth_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.auth_events (
    id bigint NOT NULL,
    user_id uuid,
    event text NOT NULL,
    ip text,
    ua_hash text,
    ts timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: auth_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.auth_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: auth_events_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.auth_events_id_seq OWNED BY public.auth_events.id;


--
-- Name: auth_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.auth_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    purpose text NOT NULL,
    token_hash text NOT NULL,
    user_id uuid,
    org_id uuid,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    consumed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT auth_tokens_purpose_check CHECK ((purpose = ANY (ARRAY['email_verify'::text, 'password_reset'::text, 'oauth_exchange'::text, 'calendar_feed'::text, 'mcp_auth_code'::text, 'mcp_access_token'::text, 'gitlab_oauth_state'::text, 'calendar_invite'::text])))
);


--
-- Name: backup_runs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.backup_runs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    kind text NOT NULL,
    status text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    finished_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT backup_runs_kind_check CHECK ((kind = ANY (ARRAY['backup'::text, 'drill'::text]))),
    CONSTRAINT backup_runs_status_check CHECK ((status = ANY (ARRAY['ok'::text, 'failed'::text])))
);


--
-- Name: brief_approvals; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.brief_approvals (
    project_id uuid NOT NULL,
    requirement_version integer NOT NULL,
    approver_id uuid NOT NULL,
    approver_role text NOT NULL,
    wiki_version integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT brief_approvals_approver_role_check CHECK ((approver_role = ANY (ARRAY['owner'::text, 'manager'::text, 'track_lead'::text]))),
    CONSTRAINT brief_approvals_wiki_version_check CHECK ((wiki_version >= 1))
);


--
-- Name: calendar_event_attendees; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.calendar_event_attendees (
    event_id uuid NOT NULL,
    user_id uuid,
    role text DEFAULT 'viewer'::text NOT NULL,
    rsvp_status text DEFAULT 'pending'::text NOT NULL,
    email text,
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT calendar_event_attendees_role_check CHECK ((role = ANY (ARRAY['owner'::text, 'editor'::text, 'viewer'::text]))),
    CONSTRAINT calendar_event_attendees_rsvp_status_check CHECK ((rsvp_status = ANY (ARRAY['pending'::text, 'accepted'::text, 'declined'::text]))),
    CONSTRAINT calendar_event_attendees_subject_chk CHECK (((user_id IS NOT NULL) <> (email IS NOT NULL)))
);


--
-- Name: calendar_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.calendar_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    created_by uuid NOT NULL,
    event_type text NOT NULL,
    title text NOT NULL,
    notes text,
    meeting_url text,
    starts_at timestamp with time zone NOT NULL,
    ends_at timestamp with time zone,
    all_day boolean DEFAULT false NOT NULL,
    visibility text DEFAULT 'private'::text NOT NULL,
    group_id uuid,
    course_id uuid,
    entity_type text,
    entity_id uuid,
    recurrence_rule text,
    recurrence_parent_id uuid,
    excluded_occurrences timestamp with time zone[] DEFAULT '{}'::timestamp with time zone[] NOT NULL,
    status text DEFAULT 'scheduled'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    priority text,
    kind text DEFAULT 'other'::text NOT NULL,
    company text,
    round text,
    CONSTRAINT calendar_events_check CHECK (((ends_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT calendar_events_company_check CHECK (((company IS NULL) OR (length(company) <= 120))),
    CONSTRAINT calendar_events_event_type_check CHECK ((event_type = ANY (ARRAY['mentor_session'::text, 'live_class'::text, 'deadline'::text, 'custom'::text, 'task'::text]))),
    CONSTRAINT calendar_events_kind_check CHECK ((kind = ANY (ARRAY['interview'::text, 'deadline'::text, 'study'::text, 'other'::text]))),
    CONSTRAINT calendar_events_notes_check CHECK (((notes IS NULL) OR (length(notes) <= 20000))),
    CONSTRAINT calendar_events_priority_check CHECK (((priority IS NULL) OR (priority = ANY (ARRAY['low'::text, 'medium'::text, 'high'::text, 'urgent'::text])))),
    CONSTRAINT calendar_events_round_check CHECK (((round IS NULL) OR (length(round) <= 120))),
    CONSTRAINT calendar_events_status_check CHECK ((status = ANY (ARRAY['scheduled'::text, 'done'::text, 'passed'::text, 'rejected'::text, 'offer'::text, 'cancelled'::text]))),
    CONSTRAINT calendar_events_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT calendar_events_visibility_check CHECK ((visibility = ANY (ARRAY['private'::text, 'shared'::text, 'public'::text])))
);


--
-- Name: captures; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.captures (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    type text NOT NULL,
    storage_key text,
    source_url text,
    status text DEFAULT 'pending'::text NOT NULL,
    extracted_text text,
    kind text,
    category text,
    subcategory text,
    title text,
    content text,
    journal_entry_id uuid,
    srs_card_id uuid,
    error_message text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    processed_at timestamp with time zone,
    size_bytes bigint DEFAULT 0 NOT NULL,
    claimed_at timestamp with time zone,
    CONSTRAINT captures_content_len_check CHECK (((content IS NULL) OR ((char_length(content) >= 1) AND (char_length(content) <= 20000)))),
    CONSTRAINT captures_kind_check CHECK (((kind IS NULL) OR (kind = ANY (ARRAY['note'::text, 'question'::text])))),
    CONSTRAINT captures_size_bytes_check CHECK ((size_bytes >= 0)),
    CONSTRAINT captures_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'processing'::text, 'ready'::text, 'failed'::text, 'promoted'::text, 'dismissed'::text]))),
    CONSTRAINT captures_title_len_check CHECK (((title IS NULL) OR ((char_length(title) >= 1) AND (char_length(title) <= 200)))),
    CONSTRAINT captures_type_check CHECK ((type = ANY (ARRAY['image'::text, 'pdf'::text, 'link'::text, 'html'::text])))
);


--
-- Name: certificates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.certificates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    course_id uuid,
    final_test_attempt_id uuid,
    issued_at timestamp with time zone DEFAULT now() NOT NULL,
    cert_uuid uuid DEFAULT gen_random_uuid() NOT NULL,
    issue_type text DEFAULT 'final_test'::text NOT NULL,
    issued_by uuid,
    assessment_attempt_id uuid,
    project_id uuid,
    note text,
    revoked_at timestamp with time zone,
    revoked_by uuid,
    revoked_reason text,
    CONSTRAINT certificates_course_xor_project CHECK (((course_id IS NOT NULL) <> (project_id IS NOT NULL))),
    CONSTRAINT certificates_issue_type_check CHECK ((issue_type = ANY (ARRAY['final_test'::text, 'manual'::text, 'threshold'::text, 'project_completion'::text]))),
    CONSTRAINT certificates_note_check CHECK (((note IS NULL) OR (char_length(note) <= 2000))),
    CONSTRAINT certificates_revocation_check CHECK ((((revoked_at IS NULL) AND (revoked_reason IS NULL)) OR ((revoked_at IS NOT NULL) AND ((char_length(revoked_reason) >= 1) AND (char_length(revoked_reason) <= 500)))))
);


--
-- Name: change_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.change_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    kind text NOT NULL,
    requester_id uuid NOT NULL,
    subject_type text,
    subject_id uuid,
    requested_change jsonb NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    review_note text,
    reviewed_by uuid,
    reviewed_at timestamp with time zone,
    result_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT change_requests_kind_check CHECK ((kind = ANY (ARRAY['mentor_reassignment'::text, 'course_content_proposal'::text])))
);


--
-- Name: code_fingerprints; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.code_fingerprints (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    question_id uuid NOT NULL,
    user_id uuid NOT NULL,
    practice_submission_id uuid,
    contest_submission_id uuid,
    coding_submission_id uuid,
    shingles bigint[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT code_fingerprints_one_source CHECK ((num_nonnulls(practice_submission_id, contest_submission_id, coding_submission_id) = 1))
);


--
-- Name: coding_problem_submissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coding_problem_submissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    language text NOT NULL,
    source_code text NOT NULL,
    status text NOT NULL,
    tests_passed integer NOT NULL,
    tests_total integer NOT NULL,
    runtime_ms integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    memory_kb integer,
    CONSTRAINT coding_problem_submissions_status_check CHECK ((status = ANY (ARRAY['accepted'::text, 'wrong_answer'::text, 'runtime_error'::text, 'compile_error'::text, 'tle'::text])))
);


--
-- Name: coding_problems; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coding_problems (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    module_id uuid NOT NULL,
    "position" integer NOT NULL,
    title text NOT NULL,
    difficulty text NOT NULL,
    content jsonb NOT NULL,
    retired_at timestamp with time zone
);


--
-- Name: coding_submissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coding_submissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    attempt_answer_id uuid NOT NULL,
    language text NOT NULL,
    source_code text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    tests_total integer DEFAULT 0 NOT NULL,
    tests_passed integer DEFAULT 0 NOT NULL,
    runtime_ms integer,
    memory_kb integer,
    compile_output text,
    result jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    evaluated_at timestamp with time zone,
    CONSTRAINT coding_submissions_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'running'::text, 'passed'::text, 'failed'::text, 'error'::text])))
);


--
-- Name: contest_submissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.contest_submissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    contest_id uuid NOT NULL,
    user_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    language text NOT NULL,
    source_code text NOT NULL,
    status text NOT NULL,
    tests_passed integer NOT NULL,
    tests_total integer NOT NULL,
    runtime_ms integer NOT NULL,
    created_at timestamp with time zone NOT NULL,
    CONSTRAINT contest_submissions_status_check CHECK ((status = ANY (ARRAY['accepted'::text, 'wrong_answer'::text, 'runtime_error'::text, 'compile_error'::text, 'tle'::text])))
);


--
-- Name: contests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.contests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    title text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    starts_at timestamp with time zone NOT NULL,
    ends_at timestamp with time zone NOT NULL,
    scoring text DEFAULT 'icpc'::text NOT NULL,
    freeze_minutes integer DEFAULT 0 NOT NULL,
    late_join boolean DEFAULT false NOT NULL,
    published_at timestamp with time zone,
    finalized_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT contests_check CHECK ((ends_at > starts_at)),
    CONSTRAINT contests_description_check CHECK ((char_length(description) <= 5000)),
    CONSTRAINT contests_freeze_minutes_check CHECK ((freeze_minutes >= 0)),
    CONSTRAINT contests_scoring_check CHECK ((scoring = ANY (ARRAY['icpc'::text, 'points'::text]))),
    CONSTRAINT contests_title_check CHECK (((char_length(title) >= 1) AND (char_length(title) <= 200)))
);


--
-- Name: course_modules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_modules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    course_id uuid NOT NULL,
    section_id uuid NOT NULL,
    title text NOT NULL,
    type text NOT NULL,
    "position" integer NOT NULL,
    is_free_preview boolean DEFAULT false NOT NULL,
    storage_key text,
    duration_seconds integer,
    content_body text,
    assessment_id uuid,
    estimated_minutes integer,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    deleted_at timestamp with time zone,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    knowledge_check jsonb DEFAULT '[]'::jsonb NOT NULL,
    lab_id uuid,
    lab_is_required boolean DEFAULT false NOT NULL,
    copied_from_module_id uuid,
    CONSTRAINT course_modules_duration_seconds_check CHECK ((duration_seconds > 0)),
    CONSTRAINT course_modules_estimated_minutes_check CHECK ((estimated_minutes > 0)),
    CONSTRAINT course_modules_schedule_chk CHECK (((starts_at IS NULL) OR (ends_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT course_modules_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT course_modules_type_check CHECK ((type = ANY (ARRAY['video'::text, 'pdf'::text, 'notes'::text, 'assessment'::text, 'lab'::text, 'system_design'::text, 'coding'::text]))),
    CONSTRAINT lab_module_has_lab CHECK (((type <> 'lab'::text) OR (lab_id IS NOT NULL)))
);


--
-- Name: courses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.courses (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    creator_id uuid NOT NULL,
    title text NOT NULL,
    slug text NOT NULL,
    description text,
    cover_url text,
    difficulty text DEFAULT 'beginner'::text NOT NULL,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    forked_from_id uuid,
    price_cents integer DEFAULT 0 NOT NULL,
    is_free boolean DEFAULT true NOT NULL,
    estimated_hours numeric(6,2),
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    is_public boolean DEFAULT false NOT NULL,
    certificate_threshold_percent numeric,
    disable_code_run boolean DEFAULT false NOT NULL,
    disable_reflection boolean DEFAULT false NOT NULL,
    disable_knowledge_check boolean DEFAULT false NOT NULL,
    enforce_sequential boolean DEFAULT false NOT NULL,
    duration_days integer,
    source text DEFAULT 'legacy'::text NOT NULL,
    active_release_id uuid,
    ppp_enabled boolean DEFAULT true NOT NULL,
    CONSTRAINT courses_description_check CHECK ((length(description) <= 2000)),
    CONSTRAINT courses_difficulty_check CHECK ((difficulty = ANY (ARRAY['beginner'::text, 'intermediate'::text, 'advanced'::text, 'expert'::text]))),
    CONSTRAINT courses_duration_days_check CHECK (((duration_days >= 1) AND (duration_days <= 1095))),
    CONSTRAINT courses_estimated_hours_check CHECK ((estimated_hours > (0)::numeric)),
    CONSTRAINT courses_price_cents_check CHECK ((price_cents >= 0)),
    CONSTRAINT courses_schedule_chk CHECK (((starts_at IS NULL) OR (ends_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT courses_source_check CHECK ((source = ANY (ARRAY['legacy'::text, 'bundle'::text]))),
    CONSTRAINT courses_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'review'::text, 'published'::text, 'archived'::text]))),
    CONSTRAINT courses_title_check CHECK (((length(title) >= 3) AND (length(title) <= 200)))
);


--
-- Name: questions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.questions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    category_id uuid,
    type text NOT NULL,
    title text NOT NULL,
    difficulty text DEFAULT 'intermediate'::text NOT NULL,
    default_points numeric(7,2) DEFAULT 1 NOT NULL,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    current_version integer DEFAULT 1 NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT questions_default_points_check CHECK ((default_points >= (0)::numeric)),
    CONSTRAINT questions_difficulty_check CHECK ((difficulty = ANY (ARRAY['beginner'::text, 'intermediate'::text, 'advanced'::text, 'expert'::text]))),
    CONSTRAINT questions_status_check CHECK ((status = ANY (ARRAY['active'::text, 'archived'::text]))),
    CONSTRAINT questions_type_check CHECK ((type = ANY (ARRAY['mcq'::text, 'coding'::text, 'interview_prep'::text, 'subjective'::text])))
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    email public.citext NOT NULL,
    name text NOT NULL,
    password_hash text,
    avatar_url text,
    platform_role text DEFAULT 'user'::text NOT NULL,
    email_verified boolean DEFAULT false NOT NULL,
    session_version integer DEFAULT 1 NOT NULL,
    max_sessions integer,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    status text DEFAULT 'active'::text NOT NULL,
    status_reason text,
    status_changed_at timestamp with time zone,
    last_active_at timestamp with time zone,
    tier_id text DEFAULT 'individual_free'::text NOT NULL,
    age_declared_at timestamp with time zone,
    active_org_id uuid,
    CONSTRAINT users_max_sessions_check CHECK (((max_sessions >= 1) AND (max_sessions <= 100))),
    CONSTRAINT users_platform_role_check CHECK ((platform_role = ANY (ARRAY['user'::text, 'platform_admin'::text, 'super_admin'::text]))),
    CONSTRAINT users_status_check CHECK ((status = ANY (ARRAY['active'::text, 'suspended'::text, 'deactivated'::text])))
);


--
-- Name: code_fingerprint_details; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.code_fingerprint_details AS
 SELECT fp.id,
    fp.org_id,
    fp.user_id,
    u.name AS user_name,
    fp.shingles,
    fp.created_at,
        CASE
            WHEN (fp.practice_submission_id IS NOT NULL) THEN 'practice'::text
            WHEN (fp.contest_submission_id IS NOT NULL) THEN 'contest'::text
            ELSE 'assessment'::text
        END AS source,
    COALESCE(cp.title, q.title, ''::text) AS question_title,
    COALESCE(co.title, ct.title, a.title, ''::text) AS context_title,
    COALESCE(ps.language, cs.language, sub.language) AS language,
    COALESCE(ps.source_code, cs.source_code, sub.source_code) AS source_code
   FROM ((((((((((((public.code_fingerprints fp
     JOIN public.users u ON ((u.id = fp.user_id)))
     LEFT JOIN public.coding_problem_submissions ps ON ((ps.id = fp.practice_submission_id)))
     LEFT JOIN public.contest_submissions cs ON ((cs.id = fp.contest_submission_id)))
     LEFT JOIN public.coding_submissions sub ON ((sub.id = fp.coding_submission_id)))
     LEFT JOIN public.coding_problems cp ON ((cp.id = COALESCE(ps.problem_id, cs.problem_id))))
     LEFT JOIN public.course_modules cm ON ((cm.id = cp.module_id)))
     LEFT JOIN public.courses co ON (((co.id = cm.course_id) AND (ps.id IS NOT NULL))))
     LEFT JOIN public.contests ct ON ((ct.id = cs.contest_id)))
     LEFT JOIN public.attempt_answers aa ON ((aa.id = sub.attempt_answer_id)))
     LEFT JOIN public.questions q ON ((q.id = aa.question_id)))
     LEFT JOIN public.assessment_attempts att ON ((att.id = aa.attempt_id)))
     LEFT JOIN public.assessments a ON ((a.id = att.assessment_id)));


--
-- Name: coding_problem_bookmarks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coding_problem_bookmarks (
    user_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    org_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: comments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.comments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    subject_type text NOT NULL,
    subject_id uuid NOT NULL,
    parent_id uuid,
    author_id uuid,
    content text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT comments_subject_type_check CHECK ((subject_type = ANY (ARRAY['wiki_page'::text, 'interview_exp_qna'::text, 'requirement_question'::text, 'work_item'::text])))
);


--
-- Name: completions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.completions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    subject_type text NOT NULL,
    subject_id text NOT NULL,
    occurred_on date NOT NULL,
    seq integer,
    count integer DEFAULT 1 NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT completions_count_check CHECK ((count > 0)),
    CONSTRAINT completions_subject_type_check CHECK ((subject_type = ANY (ARRAY['habit'::text, 'problem'::text, 'srs_item'::text])))
);


--
-- Name: concept_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.concept_attempts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    concept_key text NOT NULL,
    point_key text NOT NULL,
    outcome text NOT NULL,
    level smallint DEFAULT 0 NOT NULL,
    quality smallint DEFAULT 0 NOT NULL,
    source text NOT NULL,
    conn_id text,
    idem_key text,
    q_fp text,
    err_type text,
    err_sig character varying(120),
    occurred_at timestamp with time zone NOT NULL,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    voided_at timestamp with time zone,
    CONSTRAINT concept_attempts_err_type_check CHECK (((err_type IS NULL) OR (err_type = ANY (ARRAY['misconception'::text, 'forgot'::text, 'confused'::text, 'syntax'::text, 'edge_case'::text, 'other'::text])))),
    CONSTRAINT concept_attempts_level_check CHECK (((level >= 0) AND (level <= 4))),
    CONSTRAINT concept_attempts_outcome_check CHECK ((outcome = ANY (ARRAY['hit'::text, 'miss'::text, 'taught'::text, 'known'::text, 'reset'::text, 'suppress'::text]))),
    CONSTRAINT concept_attempts_quality_check CHECK (((quality >= 0) AND (quality <= 3))),
    CONSTRAINT concept_attempts_source_check CHECK ((source = ANY (ARRAY['mcp'::text, 'practice'::text, 'round'::text, 'coding'::text, 'revision'::text, 'mistake'::text, 'manual'::text, 'backfill'::text])))
);


--
-- Name: concept_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.concept_links (
    user_id uuid NOT NULL,
    concept_key text NOT NULL,
    ref_type text NOT NULL,
    ref_id uuid NOT NULL,
    source text DEFAULT 'mcp'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT concept_links_ref_type_check CHECK ((ref_type = ANY (ARRAY['module'::text, 'question'::text, 'annotation'::text, 'path_item'::text]))),
    CONSTRAINT concept_links_source_check CHECK ((source = ANY (ARRAY['mcp'::text, 'manual'::text, 'backfill'::text])))
);


--
-- Name: concept_sections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.concept_sections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    subject text NOT NULL,
    concept_key text NOT NULL,
    kind text NOT NULL,
    title text NOT NULL,
    body text NOT NULL,
    fingerprint text NOT NULL,
    source text DEFAULT 'mcp'::text NOT NULL,
    conn_id text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    entry_date date,
    path_id uuid,
    ai_analysis jsonb,
    analyzed_hash text,
    analyzed_at timestamp with time zone,
    CONSTRAINT concept_sections_kind_check CHECK ((kind = ANY (ARRAY['explanation'::text, 'example'::text, 'gotcha'::text, 'qa'::text, 'problem'::text, 'session'::text])))
);


--
-- Name: content_assignments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_assignments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    content_type text NOT NULL,
    content_id uuid NOT NULL,
    assignee_type text NOT NULL,
    assignee_id uuid NOT NULL,
    due_at timestamp with time zone,
    available_from timestamp with time zone,
    assigned_by uuid,
    assigned_at timestamp with time zone DEFAULT now() NOT NULL,
    org_id uuid,
    remind_days_before smallint DEFAULT 3 NOT NULL,
    CONSTRAINT content_assignments_assignee_type_check CHECK ((assignee_type = ANY (ARRAY['user'::text, 'group'::text, 'org'::text]))),
    CONSTRAINT content_assignments_content_type_check CHECK ((content_type = ANY (ARRAY['assessment'::text, 'course'::text, 'lab'::text, 'path'::text]))),
    CONSTRAINT content_assignments_remind_days_check CHECK (((remind_days_before >= 0) AND (remind_days_before <= 30)))
);


--
-- Name: content_blob_refs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_blob_refs (
    release_id uuid NOT NULL,
    digest text NOT NULL
);


--
-- Name: content_blobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_blobs (
    digest text NOT NULL,
    size bigint NOT NULL,
    storage_key text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_pinned_at timestamp with time zone,
    gc_marked_at timestamp with time zone,
    CONSTRAINT content_blobs_digest_check CHECK ((digest ~ '^sha256:[0-9a-f]{64}$'::text)),
    CONSTRAINT content_blobs_size_check CHECK ((size >= 0))
);


--
-- Name: content_embeddings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_embeddings (
    source_type text NOT NULL,
    source_id uuid NOT NULL,
    model text NOT NULL,
    content_hash text NOT NULL,
    embedding real[] NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: content_reactions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_reactions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    target_type text NOT NULL,
    target_id uuid NOT NULL,
    reaction text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT content_reactions_target_type_check CHECK ((target_type = ANY (ARRAY['group_message'::text, 'interview_exp_qna'::text])))
);


--
-- Name: content_release_approval_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_release_approval_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    release_id uuid NOT NULL,
    org_id uuid NOT NULL,
    digest text NOT NULL,
    actor_id uuid,
    action text NOT NULL,
    comment text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT content_release_approval_events_action_check CHECK ((action = ANY (ARRAY['submit'::text, 'approve'::text, 'reject'::text])))
);


--
-- Name: content_release_approvals; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_release_approvals (
    release_id uuid NOT NULL,
    org_id uuid NOT NULL,
    digest text NOT NULL,
    state text DEFAULT 'pending'::text NOT NULL,
    submitted_by uuid,
    submitted_at timestamp with time zone DEFAULT now() NOT NULL,
    decided_by uuid,
    decided_at timestamp with time zone,
    comment text DEFAULT ''::text NOT NULL,
    CONSTRAINT content_release_approvals_decided_check CHECK (((state = 'pending'::text) = (decided_at IS NULL))),
    CONSTRAINT content_release_approvals_state_check CHECK ((state = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text])))
);


--
-- Name: content_releases; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_releases (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    course_id uuid NOT NULL,
    seq integer NOT NULL,
    digest text NOT NULL,
    manifest jsonb NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    verified_at timestamp with time zone,
    yanked_at timestamp with time zone,
    yank_reason text,
    CONSTRAINT content_releases_digest_check CHECK ((digest ~ '^sha256:[0-9a-f]{64}$'::text)),
    CONSTRAINT content_releases_manifest_check CHECK ((jsonb_typeof(manifest) = 'object'::text)),
    CONSTRAINT content_releases_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'verified'::text, 'yanked'::text])))
);


--
-- Name: content_reports; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_reports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    reporter_id uuid NOT NULL,
    content_type text NOT NULL,
    content_id uuid NOT NULL,
    reason text NOT NULL,
    description text,
    status text DEFAULT 'pending'::text NOT NULL,
    resolved_by uuid,
    resolution_note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    resolved_at timestamp with time zone,
    CONSTRAINT content_reports_content_type_check CHECK ((content_type = ANY (ARRAY['wiki_page'::text, 'course_module'::text, 'mentor'::text, 'user'::text]))),
    CONSTRAINT content_reports_reason_check CHECK ((reason = ANY (ARRAY['illegal'::text, 'copyright'::text, 'spam'::text, 'harassment'::text, 'unresponsive'::text, 'inappropriate_behavior'::text, 'unqualified'::text, 'other'::text]))),
    CONSTRAINT content_reports_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'reviewing'::text, 'removed'::text, 'dismissed'::text])))
);


--
-- Name: content_verify_jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_verify_jobs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    release_id uuid NOT NULL,
    state text DEFAULT 'queued'::text NOT NULL,
    error text,
    result jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    claimed_at timestamp with time zone,
    finished_at timestamp with time zone,
    CONSTRAINT content_verify_jobs_state_check CHECK ((state = ANY (ARRAY['queued'::text, 'running'::text, 'done'::text, 'failed'::text])))
);


--
-- Name: content_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.content_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    content_type text NOT NULL,
    content_id uuid NOT NULL,
    version integer NOT NULL,
    title text,
    content jsonb NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT content_versions_content_type_check CHECK ((content_type = ANY (ARRAY['question'::text, 'wiki_page'::text])))
);


--
-- Name: contest_participants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.contest_participants (
    contest_id uuid NOT NULL,
    user_id uuid NOT NULL,
    registered_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: contest_problems; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.contest_problems (
    contest_id uuid NOT NULL,
    problem_id uuid NOT NULL,
    "position" integer NOT NULL,
    points integer DEFAULT 100 NOT NULL,
    CONSTRAINT contest_problems_points_check CHECK (((points >= 1) AND (points <= 10000)))
);


--
-- Name: contest_results; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.contest_results (
    contest_id uuid NOT NULL,
    user_id uuid NOT NULL,
    rank integer NOT NULL,
    solved integer NOT NULL,
    score integer NOT NULL,
    penalty_minutes integer NOT NULL
);


--
-- Name: conversations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.conversations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    kind text NOT NULL,
    requester_id uuid NOT NULL,
    counterpart_id uuid,
    course_id uuid,
    purchase_id uuid,
    subject text,
    category text,
    priority text,
    status text DEFAULT 'open'::text NOT NULL,
    assigned_to uuid,
    escalation_level integer DEFAULT 0 NOT NULL,
    resolved_at timestamp with time zone,
    closed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT conversations_kind_check CHECK ((kind = ANY (ARRAY['mentorship'::text, 'support'::text, 'direct'::text])))
);


--
-- Name: coupon_courses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupon_courses (
    coupon_id uuid NOT NULL,
    course_id uuid NOT NULL
);


--
-- Name: coupon_redemptions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupon_redemptions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    coupon_id uuid NOT NULL,
    user_id uuid NOT NULL,
    purchase_id uuid NOT NULL,
    discount_cents integer NOT NULL,
    redeemed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT coupon_redemptions_discount_cents_check CHECK ((discount_cents >= 0))
);


--
-- Name: coupons; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.coupons (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    code text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    discount_type text NOT NULL,
    discount_value integer NOT NULL,
    max_redemptions integer,
    redeemed_count integer DEFAULT 0 NOT NULL,
    starts_at timestamp with time zone,
    expires_at timestamp with time zone,
    is_active boolean DEFAULT true NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    max_discount_cents integer,
    min_purchase_cents integer DEFAULT 0 NOT NULL,
    max_per_user integer DEFAULT 1 NOT NULL,
    CONSTRAINT coupons_discount_type_check CHECK ((discount_type = ANY (ARRAY['percent'::text, 'fixed'::text]))),
    CONSTRAINT coupons_discount_value_check CHECK ((((discount_type = 'percent'::text) AND ((discount_value >= 1) AND (discount_value <= 100))) OR ((discount_type = 'fixed'::text) AND (discount_value > 0)))),
    CONSTRAINT coupons_max_discount_cents_check CHECK (((max_discount_cents IS NULL) OR (max_discount_cents > 0))),
    CONSTRAINT coupons_max_per_user_check CHECK ((max_per_user >= 1)),
    CONSTRAINT coupons_max_redemptions_check CHECK (((max_redemptions IS NULL) OR (max_redemptions > 0))),
    CONSTRAINT coupons_min_purchase_check CHECK ((min_purchase_cents >= 0)),
    CONSTRAINT coupons_redeemed_count_check CHECK (((redeemed_count >= 0) AND ((max_redemptions IS NULL) OR (redeemed_count <= max_redemptions)))),
    CONSTRAINT coupons_window_check CHECK (((starts_at IS NULL) OR (expires_at IS NULL) OR (expires_at > starts_at)))
);


--
-- Name: course_assets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_assets (
    org_id uuid NOT NULL,
    storage_key text NOT NULL,
    size_bytes bigint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT course_assets_size_bytes_check CHECK ((size_bytes >= 0))
);


--
-- Name: course_bundle_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_bundle_items (
    bundle_id uuid NOT NULL,
    course_id uuid NOT NULL,
    "position" integer NOT NULL,
    CONSTRAINT course_bundle_items_position_check CHECK (("position" >= 0))
);


--
-- Name: course_bundles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_bundles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    creator_id uuid NOT NULL,
    title text NOT NULL,
    slug text NOT NULL,
    description text,
    cover_url text,
    status text DEFAULT 'draft'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT course_bundles_description_check CHECK (((description IS NULL) OR (char_length(description) <= 2000))),
    CONSTRAINT course_bundles_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'published'::text]))),
    CONSTRAINT course_bundles_title_check CHECK (((char_length(title) >= 3) AND (char_length(title) <= 200)))
);


--
-- Name: course_faqs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_faqs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    course_id uuid NOT NULL,
    org_id uuid NOT NULL,
    question text NOT NULL,
    answer text NOT NULL,
    ai_generated boolean DEFAULT false NOT NULL,
    source_message_id uuid,
    created_by uuid,
    "position" integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT course_faqs_answer_check CHECK (((length(answer) >= 10) AND (length(answer) <= 5000))),
    CONSTRAINT course_faqs_question_check CHECK (((length(question) >= 10) AND (length(question) <= 500)))
);


--
-- Name: course_geo_rules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_geo_rules (
    course_id uuid NOT NULL,
    country_code character(2) NOT NULL,
    kind text NOT NULL,
    CONSTRAINT course_geo_rules_country_code_check CHECK ((country_code ~ '^[A-Z]{2}$'::text)),
    CONSTRAINT course_geo_rules_kind_check CHECK ((kind = ANY (ARRAY['allow'::text, 'block'::text])))
);


--
-- Name: course_revision_content; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_revision_content (
    course_id uuid NOT NULL,
    org_id uuid NOT NULL,
    content jsonb NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT course_revision_content_object CHECK ((jsonb_typeof(content) = 'object'::text))
);


--
-- Name: course_sections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.course_sections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    course_id uuid NOT NULL,
    title text NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    group_title text,
    CONSTRAINT course_sections_group_title_check CHECK (((group_title IS NULL) OR ((length(group_title) >= 1) AND (length(group_title) <= 200)))),
    CONSTRAINT course_sections_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200)))
);


--
-- Name: device_accounts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.device_accounts (
    device_hash text NOT NULL,
    user_id uuid NOT NULL,
    family_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_used_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: org_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_members (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text DEFAULT 'learner'::text NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    joined_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    scim_external_id text,
    title text,
    CONSTRAINT org_members_role_check CHECK ((role = ANY (ARRAY['owner'::text, 'admin'::text, 'instructor'::text, 'mentor'::text, 'learner'::text]))),
    CONSTRAINT org_members_scim_external_id_check CHECK (((scim_external_id IS NULL) OR ((length(scim_external_id) >= 1) AND (length(scim_external_id) <= 255)))),
    CONSTRAINT org_members_status_check CHECK ((status = ANY (ARRAY['active'::text, 'suspended'::text, 'removed'::text]))),
    CONSTRAINT org_members_title_len CHECK (((title IS NULL) OR ((char_length(title) >= 1) AND (char_length(title) <= 100))))
);


--
-- Name: permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.permissions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    code text NOT NULL,
    name text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    module text NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    owner_only boolean DEFAULT false NOT NULL
);


--
-- Name: role_permissions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.role_permissions (
    role_id uuid NOT NULL,
    permission_id uuid NOT NULL
);


--
-- Name: roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.roles (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid,
    name text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    is_system boolean DEFAULT false NOT NULL,
    is_editable boolean DEFAULT true NOT NULL,
    is_active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT roles_system_tenant_biconditional CHECK ((((is_system = true) AND (org_id IS NULL)) OR ((is_system = false) AND (org_id IS NOT NULL))))
);


--
-- Name: user_permission_overrides; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_permission_overrides (
    user_id uuid NOT NULL,
    org_id uuid NOT NULL,
    permission_id uuid NOT NULL,
    granted_by uuid,
    granted_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_roles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_roles (
    user_id uuid NOT NULL,
    role_id uuid NOT NULL,
    org_id uuid NOT NULL
);


--
-- Name: effective_permissions; Type: VIEW; Schema: public; Owner: -
--

CREATE VIEW public.effective_permissions AS
 SELECT ur.user_id,
    ur.org_id,
    p.code
   FROM ((((public.user_roles ur
     JOIN public.roles r ON (((r.id = ur.role_id) AND (r.is_active = true))))
     JOIN public.role_permissions rp ON ((rp.role_id = r.id)))
     JOIN public.permissions p ON (((p.id = rp.permission_id) AND (p.is_active = true))))
     JOIN public.org_members om ON (((om.org_id = ur.org_id) AND (om.user_id = ur.user_id) AND (om.status = 'active'::text))))
UNION
 SELECT upo.user_id,
    upo.org_id,
    p.code
   FROM ((public.user_permission_overrides upo
     JOIN public.permissions p ON (((p.id = upo.permission_id) AND (p.is_active = true))))
     JOIN public.org_members om ON (((om.org_id = upo.org_id) AND (om.user_id = upo.user_id) AND (om.status = 'active'::text))));


--
-- Name: email_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.email_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider text NOT NULL,
    event_id text NOT NULL,
    event_type text NOT NULL,
    email public.citext NOT NULL,
    message_id text,
    email_log_id uuid,
    received_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: email_log; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.email_log (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid,
    job_id text,
    to_email public.citext NOT NULL,
    category text NOT NULL,
    template_key text NOT NULL,
    subject text DEFAULT ''::text NOT NULL,
    provider text,
    provider_message_id text,
    status text DEFAULT 'queued'::text NOT NULL,
    error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    sent_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT email_log_category_check CHECK ((category = ANY (ARRAY['transactional'::text, 'marketing'::text, 'broadcast'::text]))),
    CONSTRAINT email_log_status_check CHECK ((status = ANY (ARRAY['queued'::text, 'sent'::text, 'delivered'::text, 'bounced'::text, 'complained'::text, 'failed'::text, 'suppressed'::text])))
);


--
-- Name: email_suppressions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.email_suppressions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid,
    email public.citext NOT NULL,
    reason text NOT NULL,
    source_event_id uuid,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT email_suppressions_reason_check CHECK ((reason = ANY (ARRAY['hard_bounce'::text, 'complaint'::text, 'manual'::text, 'unsubscribe'::text])))
);


--
-- Name: enrollments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.enrollments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    course_id uuid NOT NULL,
    group_id uuid,
    enrolled_by uuid,
    enrolled_at timestamp with time zone DEFAULT now(),
    completed_at timestamp with time zone,
    archived_at timestamp with time zone,
    release_id uuid
);


--
-- Name: entries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.entries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    entry_date date DEFAULT CURRENT_DATE NOT NULL,
    content text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    entry_type text NOT NULL,
    ai_analysis jsonb,
    analyzed_hash text,
    analyzed_at timestamp with time zone,
    CONSTRAINT entries_content_len_check CHECK ((char_length(content) <= 20000)),
    CONSTRAINT entries_type_check CHECK ((entry_type = 'diary'::text))
);


--
-- Name: feature_config_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feature_config_versions (
    scope text NOT NULL,
    scope_id uuid NOT NULL,
    version bigint DEFAULT 1 NOT NULL,
    CONSTRAINT feature_config_versions_scope_check CHECK ((scope = ANY (ARRAY['global'::text, 'org'::text, 'user'::text])))
);


--
-- Name: feature_group_features; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feature_group_features (
    group_slug text NOT NULL,
    feature_key text NOT NULL,
    rollout_pct smallint DEFAULT 0 NOT NULL,
    CONSTRAINT feature_group_features_rollout_pct CHECK (((rollout_pct >= 0) AND (rollout_pct <= 100)))
);


--
-- Name: feature_group_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feature_group_members (
    group_slug text NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: feature_groups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feature_groups (
    slug text NOT NULL,
    name text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT feature_groups_slug_check CHECK ((slug ~ '^[a-z][a-z0-9-]{1,31}$'::text))
);


--
-- Name: feedback; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.feedback (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    subject_type text NOT NULL,
    subject_id uuid NOT NULL,
    user_id uuid NOT NULL,
    rating integer,
    comment text,
    skipped_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    kind text DEFAULT 'rating'::text NOT NULL,
    experience text,
    helpful boolean,
    CONSTRAINT feedback_answered_or_skipped CHECK (((skipped_at IS NOT NULL) OR ((kind = 'rating'::text) AND (rating IS NOT NULL)) OR ((kind = 'experience'::text) AND (experience IS NOT NULL)) OR ((kind = 'helpful'::text) AND (helpful IS NOT NULL)))),
    CONSTRAINT feedback_experience_check CHECK ((experience = ANY (ARRAY['smooth'::text, 'issue'::text, 'complaint'::text]))),
    CONSTRAINT feedback_rating_check CHECK (((rating >= 1) AND (rating <= 5))),
    CONSTRAINT feedback_subject_type_check CHECK ((subject_type = ANY (ARRAY['course'::text, 'assessment'::text, 'lab'::text, 'mentor'::text, 'mentor_session'::text, 'module'::text])))
);


--
-- Name: focus_wall_categories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.focus_wall_categories (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    name text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: focus_wall_notes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.focus_wall_notes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    text text NOT NULL,
    color text DEFAULT 'yellow'::text NOT NULL,
    category text DEFAULT 'personal'::text NOT NULL,
    position_x double precision DEFAULT 0 NOT NULL,
    position_y double precision DEFAULT 0 NOT NULL,
    rotation double precision DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT focus_wall_notes_color_check CHECK ((color = ANY (ARRAY['yellow'::text, 'blue'::text, 'pink'::text, 'green'::text])))
);


--
-- Name: gitlab_commit_files; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_commit_files (
    org_id uuid NOT NULL,
    team_id uuid NOT NULL,
    sha text NOT NULL,
    file_path text NOT NULL,
    change_type text NOT NULL,
    author_gitlab_user_id bigint,
    author_user_id uuid,
    committed_at timestamp with time zone,
    CONSTRAINT gitlab_commit_files_change_type_check CHECK ((change_type = ANY (ARRAY['added'::text, 'modified'::text, 'removed'::text])))
);


--
-- Name: gitlab_commits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_commits (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    team_id uuid NOT NULL,
    sha text NOT NULL,
    branch text,
    author_gitlab_user_id bigint,
    user_id uuid,
    author_email text,
    author_name text,
    message text,
    additions integer,
    deletions integer,
    files_changed integer,
    is_merge boolean DEFAULT false NOT NULL,
    committed_at timestamp with time zone,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: gitlab_connections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_connections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    gitlab_user_id bigint NOT NULL,
    gitlab_username text NOT NULL,
    gitlab_email text,
    avatar_url text,
    access_token_enc bytea NOT NULL,
    access_token_expires_at timestamp with time zone,
    refresh_token_enc bytea,
    scopes text[] DEFAULT '{}'::text[] NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    last_used_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    revoked_at timestamp with time zone,
    CONSTRAINT gitlab_connections_status_check CHECK ((status = ANY (ARRAY['active'::text, 'expired'::text, 'revoked'::text])))
);


--
-- Name: gitlab_installations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_installations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    base_url text NOT NULL,
    tier text DEFAULT 'free'::text NOT NULL,
    gitlab_user_id bigint,
    gitlab_username text,
    access_token_enc bytea,
    access_token_expires_at timestamp with time zone,
    refresh_token_enc bytea,
    auth_kind text NOT NULL,
    oauth_client_id text,
    oauth_client_secret_enc bytea,
    root_group_id bigint,
    root_group_path text,
    webhook_secret_enc bytea,
    webhook_mode text DEFAULT 'poll'::text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    last_error text,
    last_verified_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    name text DEFAULT 'Default'::text NOT NULL,
    is_default boolean DEFAULT true NOT NULL,
    CONSTRAINT gitlab_installations_auth_kind_check CHECK ((auth_kind = ANY (ARRAY['oauth'::text, 'pat'::text]))),
    CONSTRAINT gitlab_installations_base_url_not_blank_check CHECK ((btrim(base_url) <> ''::text)),
    CONSTRAINT gitlab_installations_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'active'::text, 'error'::text, 'revoked'::text, 'expired'::text]))),
    CONSTRAINT gitlab_installations_tier_check CHECK ((tier = ANY (ARRAY['free'::text, 'premium'::text, 'ultimate'::text]))),
    CONSTRAINT gitlab_installations_webhook_mode_check CHECK ((webhook_mode = ANY (ARRAY['webhook'::text, 'poll'::text])))
);


--
-- Name: gitlab_merge_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_merge_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    team_id uuid NOT NULL,
    mr_iid bigint NOT NULL,
    mr_id bigint,
    title text NOT NULL,
    description text,
    state text DEFAULT 'opened'::text NOT NULL,
    source_branch text,
    target_branch text,
    author_gitlab_user_id bigint,
    author_user_id uuid,
    web_url text,
    approvals_count integer DEFAULT 0 NOT NULL,
    changes_count integer,
    opened_at timestamp with time zone,
    merged_at timestamp with time zone,
    closed_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    reviews jsonb DEFAULT '[]'::jsonb NOT NULL,
    ai_reviewed_at timestamp with time zone,
    head_pipeline_status text,
    additions integer,
    deletions integer,
    CONSTRAINT gitlab_merge_requests_additions_check CHECK (((additions IS NULL) OR (additions >= 0))),
    CONSTRAINT gitlab_merge_requests_deletions_check CHECK (((deletions IS NULL) OR (deletions >= 0))),
    CONSTRAINT gitlab_merge_requests_head_pipeline_status_check CHECK (((head_pipeline_status IS NULL) OR (head_pipeline_status = ANY (ARRAY['pending'::text, 'running'::text, 'success'::text, 'failed'::text, 'canceled'::text])))),
    CONSTRAINT gitlab_merge_requests_state_check CHECK ((state = ANY (ARRAY['opened'::text, 'merged'::text, 'closed'::text, 'locked'::text])))
);


--
-- Name: gitlab_objects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_objects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    team_id uuid,
    object_type text NOT NULL,
    gitlab_id bigint NOT NULL,
    payload jsonb NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT gitlab_objects_object_type_check CHECK ((object_type = ANY (ARRAY['issue'::text, 'pipeline'::text, 'note'::text])))
);


--
-- Name: gitlab_webhook_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.gitlab_webhook_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    project_id bigint,
    event_type text NOT NULL,
    event_uuid text NOT NULL,
    payload jsonb NOT NULL,
    status text DEFAULT 'received'::text NOT NULL,
    error text,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    processed_at timestamp with time zone,
    CONSTRAINT gitlab_webhook_events_status_check CHECK ((status = ANY (ARRAY['received'::text, 'dispatched'::text, 'ignored'::text, 'failed'::text])))
);


--
-- Name: TABLE gitlab_webhook_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.gitlab_webhook_events IS 'Retention candidate — drop processed rows after 30 days.';


--
-- Name: group_invitations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.group_invitations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    group_id uuid NOT NULL,
    org_id uuid NOT NULL,
    email public.citext NOT NULL,
    invited_by uuid NOT NULL,
    token_hash text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    invited_at timestamp with time zone DEFAULT now(),
    accepted_at timestamp with time zone,
    declined_at timestamp with time zone,
    resent_at timestamp with time zone,
    import_job_id uuid
);


--
-- Name: group_member_details; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.group_member_details (
    group_id uuid NOT NULL,
    email public.citext NOT NULL,
    user_id uuid,
    full_name text NOT NULL,
    roll_number text,
    phone_number text,
    department text,
    other_fields jsonb DEFAULT '{}'::jsonb NOT NULL,
    locked_fields text[] DEFAULT '{}'::text[] NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    error_message text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT group_member_details_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'invited'::text, 'resent'::text, 'enrolled_existing'::text, 'waitlisted'::text, 'failed'::text, 'skipped'::text])))
);


--
-- Name: group_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.group_members (
    group_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text DEFAULT 'student'::text NOT NULL,
    is_lead boolean DEFAULT false NOT NULL,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    added_by uuid,
    CONSTRAINT group_members_lead_is_mentor CHECK (((NOT is_lead) OR (role = 'mentor'::text))),
    CONSTRAINT group_members_role_check CHECK ((role = ANY (ARRAY['student'::text, 'mentor'::text])))
);


--
-- Name: group_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.group_messages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    group_id uuid NOT NULL,
    sender_id uuid NOT NULL,
    parent_id uuid,
    body text NOT NULL,
    type text DEFAULT 'question'::text NOT NULL,
    is_pinned boolean DEFAULT false NOT NULL,
    is_resolved boolean DEFAULT false NOT NULL,
    edited_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    deleted_at timestamp with time zone,
    CONSTRAINT group_messages_body_check CHECK (((length(body) >= 1) AND (length(body) <= 5000))),
    CONSTRAINT group_messages_type_check CHECK ((type = ANY (ARRAY['question'::text, 'answer'::text, 'announcement'::text, 'resource'::text])))
);


--
-- Name: group_waitlist; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.group_waitlist (
    group_id uuid NOT NULL,
    user_id uuid NOT NULL,
    added_at timestamp with time zone DEFAULT clock_timestamp() NOT NULL,
    added_by uuid
);


--
-- Name: groups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.groups (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    parent_id uuid,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    level_label text,
    image_url text,
    starts_at timestamp with time zone,
    ends_at timestamp with time zone,
    status text DEFAULT 'active'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    scim_external_id text,
    max_members integer,
    CONSTRAINT groups_max_members_check CHECK (((max_members IS NULL) OR (max_members >= 1))),
    CONSTRAINT groups_no_self_parent CHECK (((parent_id IS NULL) OR (parent_id <> id))),
    CONSTRAINT groups_schedule_chk CHECK (((starts_at IS NULL) OR (ends_at IS NULL) OR (ends_at > starts_at))),
    CONSTRAINT groups_scim_external_id_check CHECK (((scim_external_id IS NULL) OR ((length(scim_external_id) >= 1) AND (length(scim_external_id) <= 255)))),
    CONSTRAINT groups_status_check CHECK ((status = ANY (ARRAY['active'::text, 'archived'::text])))
);


--
-- Name: habits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.habits (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    name text NOT NULL,
    cadence text NOT NULL,
    sort_order integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    color text DEFAULT 'blue'::text NOT NULL,
    target_count integer DEFAULT 1 NOT NULL,
    weekdays integer[] DEFAULT '{}'::integer[] NOT NULL,
    type text DEFAULT 'generic'::text NOT NULL,
    custom_fields jsonb DEFAULT '[]'::jsonb NOT NULL,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    icon text DEFAULT ''::text NOT NULL,
    CONSTRAINT habits_cadence_check CHECK ((cadence = ANY (ARRAY['daily'::text, 'weekly'::text, 'monthly'::text]))),
    CONSTRAINT habits_color_check CHECK ((color = ANY (ARRAY['blue'::text, 'orange'::text, 'aqua'::text, 'yellow'::text, 'magenta'::text, 'green'::text, 'violet'::text, 'red'::text]))),
    CONSTRAINT habits_icon_check CHECK (((icon = ''::text) OR (icon = ANY (ARRAY['dumbbell'::text, 'moon'::text, 'book-open'::text, 'brain'::text, 'droplet'::text, 'utensils'::text, 'flower'::text, 'footprints'::text, 'phone-off'::text, 'heart'::text, 'music'::text, 'palette'::text, 'code'::text, 'piggy-bank'::text, 'leaf'::text, 'sun'::text, 'coffee'::text, 'pen-tool'::text, 'target'::text, 'users'::text, 'briefcase'::text, 'graduation-cap'::text, 'bike'::text, 'smile'::text])) OR (char_length(icon) <= 8))),
    CONSTRAINT habits_target_count_check CHECK (((target_count >= 1) AND (target_count <= 7))),
    CONSTRAINT habits_type_check CHECK ((type = ANY (ARRAY['generic'::text, 'gym'::text, 'sleep'::text, 'reading'::text, 'custom'::text])))
);


--
-- Name: highlight_explanations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.highlight_explanations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    text_hash text NOT NULL,
    selected_text text NOT NULL,
    source_type text NOT NULL,
    explanation text NOT NULL,
    model_used text NOT NULL,
    serve_count integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    diagram text
);


--
-- Name: idempotency_keys; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.idempotency_keys (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    idem_key text NOT NULL,
    endpoint text NOT NULL,
    user_id uuid,
    request_hash text NOT NULL,
    status_code integer NOT NULL,
    response_body text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: TABLE idempotency_keys; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.idempotency_keys IS 'Retention candidate — drop after 24-48 hours (TTL sweep, no sweep job exists yet).';


--
-- Name: impersonation_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.impersonation_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    actor_user_id uuid NOT NULL,
    target_user_id uuid NOT NULL,
    reason text NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    ended_at timestamp with time zone,
    CONSTRAINT impersonation_expiry_after_start CHECK ((expires_at > started_at)),
    CONSTRAINT impersonation_not_self CHECK ((actor_user_id <> target_user_id)),
    CONSTRAINT impersonation_sessions_reason_check CHECK (((length(btrim(reason)) >= 1) AND (length(btrim(reason)) <= 500)))
);


--
-- Name: interview_evaluations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_evaluations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    attempt_id uuid NOT NULL,
    question_id uuid,
    scope text NOT NULL,
    score_technical_accuracy numeric(5,2),
    score_completeness numeric(5,2),
    score_communication numeric(5,2),
    score_clarity numeric(5,2),
    score_structure numeric(5,2),
    score_confidence numeric(5,2),
    score_seniority_alignment numeric(5,2),
    composite_score numeric(5,2),
    readiness_score numeric(5,2),
    strengths text[] DEFAULT '{}'::text[] NOT NULL,
    weaknesses text[] DEFAULT '{}'::text[] NOT NULL,
    missing_concepts text[] DEFAULT '{}'::text[] NOT NULL,
    incorrect_concepts text[] DEFAULT '{}'::text[] NOT NULL,
    improvements text[] DEFAULT '{}'::text[] NOT NULL,
    better_answer text,
    reference_comparison text,
    injection_detected boolean DEFAULT false NOT NULL,
    injection_score integer DEFAULT 0 NOT NULL,
    review_required boolean DEFAULT false NOT NULL,
    ai_model text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT interview_evaluations_scope_check CHECK ((scope = ANY (ARRAY['question'::text, 'overall'::text])))
);


--
-- Name: interview_exp_entries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_exp_entries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    post_id uuid NOT NULL,
    author_id uuid NOT NULL,
    round_label text NOT NULL,
    content text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT interview_exp_entries_round_label_not_blank_check CHECK ((btrim(round_label) <> ''::text))
);


--
-- Name: interview_exp_posts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_exp_posts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    author_id uuid NOT NULL,
    company text NOT NULL,
    "position" text NOT NULL,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    title text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT interview_exp_posts_company_not_blank_check CHECK ((btrim(company) <> ''::text)),
    CONSTRAINT interview_exp_posts_position_not_blank_check CHECK ((btrim("position") <> ''::text)),
    CONSTRAINT interview_exp_posts_title_not_blank_check CHECK ((btrim(title) <> ''::text))
);


--
-- Name: interview_exp_qna; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_exp_qna (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    post_id uuid NOT NULL,
    entry_id uuid,
    author_id uuid NOT NULL,
    question text NOT NULL,
    answer text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT interview_exp_qna_question_not_blank_check CHECK ((btrim(question) <> ''::text))
);


--
-- Name: interview_exp_qna_progress; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_exp_qna_progress (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    qna_id uuid NOT NULL,
    status text DEFAULT 'todo'::text NOT NULL,
    is_starred boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT interview_exp_qna_progress_status_check CHECK ((status = ANY (ARRAY['todo'::text, 'done'::text, 'revisit'::text])))
);


--
-- Name: interview_prep_plans; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_prep_plans (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    job_title text NOT NULL,
    jd_text text,
    extracted_role text,
    extracted_seniority text,
    extracted_skills text[] DEFAULT '{}'::text[] NOT NULL,
    status text DEFAULT 'ready'::text NOT NULL,
    report jsonb,
    ai_model text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    plan_type text DEFAULT 'targeted'::text NOT NULL,
    technology text,
    difficulty text,
    category text DEFAULT 'technical'::text NOT NULL,
    CONSTRAINT interview_prep_plans_category_check CHECK ((category = ANY (ARRAY['technical'::text, 'behavioral'::text]))),
    CONSTRAINT interview_prep_plans_jd_text_check CHECK (((jd_text IS NULL) OR (length(jd_text) <= 10000))),
    CONSTRAINT interview_prep_plans_job_title_check CHECK (((length(job_title) >= 1) AND (length(job_title) <= 200))),
    CONSTRAINT interview_prep_plans_plan_type_check CHECK ((plan_type = ANY (ARRAY['quick'::text, 'targeted'::text]))),
    CONSTRAINT interview_prep_plans_status_check CHECK ((status = ANY (ARRAY['generating'::text, 'ready'::text, 'in_progress'::text, 'completed'::text, 'failed'::text])))
);


--
-- Name: interview_prep_rounds; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_prep_rounds (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    plan_id uuid NOT NULL,
    round_type text NOT NULL,
    order_index integer DEFAULT 0 NOT NULL,
    practice_session_id uuid,
    items jsonb DEFAULT '[]'::jsonb NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    score numeric(5,2),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT interview_prep_rounds_round_type_check CHECK ((round_type = ANY (ARRAY['conceptual'::text, 'behavioral'::text, 'coding'::text]))),
    CONSTRAINT interview_prep_rounds_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'active'::text, 'completed'::text])))
);


--
-- Name: interview_skill_scores; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.interview_skill_scores (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    attempt_id uuid NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid NOT NULL,
    skill text NOT NULL,
    composite_score numeric(5,2) NOT NULL,
    question_count integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT interview_skill_scores_skill_check CHECK (((length(skill) >= 1) AND (length(skill) <= 100)))
);


--
-- Name: job_runs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.job_runs (
    id bigint NOT NULL,
    job_id uuid NOT NULL,
    status text NOT NULL,
    attempt smallint DEFAULT 1 NOT NULL,
    worker_id text NOT NULL,
    started_at timestamp with time zone,
    finished_at timestamp with time zone,
    duration_ms integer,
    error text,
    heartbeat_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT job_runs_status_check CHECK ((status = ANY (ARRAY['running'::text, 'success'::text, 'failed'::text, 'timeout'::text, 'cancelled'::text])))
);


--
-- Name: TABLE job_runs; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.job_runs IS 'Retention candidate — drop after 90 days.';


--
-- Name: job_runs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.job_runs ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.job_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.jobs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    handler text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    priority smallint DEFAULT 3 NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    job_type text DEFAULT 'one_time'::text NOT NULL,
    schedule text,
    run_at timestamp with time zone DEFAULT now() NOT NULL,
    next_run_at timestamp with time zone,
    last_run_at timestamp with time zone,
    last_duration_ms integer,
    last_error text,
    max_retries smallint DEFAULT 3 NOT NULL,
    retry_count smallint DEFAULT 0 NOT NULL,
    timeout_ms integer DEFAULT 30000 NOT NULL,
    idempotency_key text,
    org_id uuid,
    created_by uuid,
    worker_id text,
    claimed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    CONSTRAINT jobs_job_type_check CHECK ((job_type = ANY (ARRAY['one_time'::text, 'cron'::text]))),
    CONSTRAINT jobs_priority_check CHECK (((priority >= 1) AND (priority <= 5))),
    CONSTRAINT jobs_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'queued'::text, 'running'::text, 'success'::text, 'failed'::text, 'dead'::text, 'cancelled'::text])))
);


--
-- Name: jti_blocklist; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.jti_blocklist (
    jti text NOT NULL,
    user_id uuid NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    reason text
);


--
-- Name: lab_abuse_flags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_abuse_flags (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    session_id uuid NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid NOT NULL,
    reason text NOT NULL,
    cpu_pct numeric(6,1) NOT NULL,
    detected_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT lab_abuse_flags_reason_check CHECK ((reason = 'cpu_abuse'::text))
);


--
-- Name: lab_activity_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_activity_events (
    id bigint NOT NULL,
    session_id uuid NOT NULL,
    event_type text NOT NULL,
    detail text DEFAULT ''::text NOT NULL,
    value integer DEFAULT 0 NOT NULL,
    occurred_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT lab_activity_events_event_type_check CHECK ((event_type = ANY (ARRAY['tab_away'::text, 'paste'::text, 'file_open'::text]))),
    CONSTRAINT lab_activity_events_value_check CHECK ((value >= 0))
);


--
-- Name: lab_activity_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.lab_activity_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.lab_activity_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: lab_ai_drafts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_ai_drafts (
    cache_key text NOT NULL,
    org_id uuid NOT NULL,
    kind text NOT NULL,
    prompt text NOT NULL,
    response text NOT NULL,
    tokens_used integer,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: lab_ai_interactions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_ai_interactions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    session_id uuid NOT NULL,
    task_id uuid,
    interaction_type text NOT NULL,
    hint_level integer,
    cache_key text,
    prompt text NOT NULL,
    response text NOT NULL,
    tokens_used integer,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT lab_ai_interactions_interaction_type_check CHECK ((interaction_type = ANY (ARRAY['hint'::text, 'explain'::text, 'diagnose'::text, 'generate'::text, 'writeup_review'::text])))
);


--
-- Name: lab_block_usages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_block_usages (
    build_id uuid NOT NULL,
    block_version_id uuid NOT NULL
);


--
-- Name: lab_block_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_block_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    block_id uuid NOT NULL,
    version text NOT NULL,
    content_hash text NOT NULL,
    manifest jsonb NOT NULL,
    payload_key text,
    payload_sha256 text,
    changelog text,
    yanked_at timestamp with time zone,
    yanked_reason text,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: lab_blocks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_blocks (
    id uuid NOT NULL,
    org_id uuid,
    block_key text NOT NULL,
    kind text NOT NULL,
    stack text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: lab_build_variants; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_build_variants (
    build_id uuid NOT NULL,
    variant_key text NOT NULL,
    workspace_bundle_key text NOT NULL,
    workspace_bundle_sha256 text NOT NULL,
    grader_bundle_key text NOT NULL,
    grader_bundle_sha256 text NOT NULL,
    brief_md text NOT NULL,
    protected_manifest jsonb NOT NULL,
    app_ports integer[] NOT NULL,
    ide_port integer DEFAULT 3000 NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL
);


--
-- Name: lab_builds; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_builds (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    recipe_id uuid NOT NULL,
    recipe_hash text NOT NULL,
    spec_snapshot jsonb NOT NULL,
    status text NOT NULL,
    job_id uuid,
    report jsonb,
    derived_difficulty text,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    finished_at timestamp with time zone,
    runtime_id text DEFAULT ''::text NOT NULL,
    CONSTRAINT lab_builds_status_check CHECK ((status = ANY (ARRAY['queued'::text, 'rendering'::text, 'verifying'::text, 'verified'::text, 'failed'::text])))
);


--
-- Name: lab_capacity_rejections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_capacity_rejections (
    id bigint NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid NOT NULL,
    rejected_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: lab_capacity_rejections_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.lab_capacity_rejections ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.lab_capacity_rejections_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: lab_catalog_meta; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_catalog_meta (
    lab_id uuid NOT NULL,
    stack text NOT NULL,
    category text NOT NULL,
    difficulty text NOT NULL,
    skills text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT lab_catalog_meta_difficulty_check CHECK ((difficulty = ANY (ARRAY['beginner'::text, 'intermediate'::text, 'advanced'::text, 'expert'::text])))
);


--
-- Name: lab_definitions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_definitions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    course_id uuid,
    module_id uuid,
    scope text DEFAULT 'module'::text NOT NULL,
    title text NOT NULL,
    description text,
    lab_type text NOT NULL,
    environment text NOT NULL,
    setup_script text,
    max_duration integer DEFAULT 60 NOT NULL,
    max_resets integer DEFAULT 3 NOT NULL,
    hint_penalty_pct integer DEFAULT 0 NOT NULL,
    is_required boolean DEFAULT false NOT NULL,
    is_published boolean DEFAULT false NOT NULL,
    published_version_id uuid,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    language text,
    workspace_layout text DEFAULT 'split'::text NOT NULL,
    preview_port integer DEFAULT 0 NOT NULL,
    run_script text,
    library_visibility text DEFAULT 'org'::text NOT NULL,
    build_id uuid,
    CONSTRAINT lab_definitions_code_requires_language CHECK (((lab_type <> 'code'::text) OR (language IS NOT NULL))),
    CONSTRAINT lab_definitions_hint_penalty_pct_check CHECK (((hint_penalty_pct >= 0) AND (hint_penalty_pct <= 100))),
    CONSTRAINT lab_definitions_lab_type_check CHECK ((lab_type = ANY (ARRAY['terminal'::text, 'code'::text, 'playground'::text, 'guided'::text, 'sandbox'::text, 'debug'::text]))),
    CONSTRAINT lab_definitions_language_check CHECK ((language = ANY (ARRAY['javascript'::text, 'typescript'::text, 'python'::text, 'go'::text]))),
    CONSTRAINT lab_definitions_library_visibility_check CHECK ((library_visibility = ANY (ARRAY['private'::text, 'org'::text, 'platform'::text]))),
    CONSTRAINT lab_definitions_preview_port_check CHECK (((preview_port >= 0) AND (preview_port <= 65535))),
    CONSTRAINT lab_definitions_scope_check CHECK ((scope = ANY (ARRAY['module'::text, 'course'::text, 'standalone'::text]))),
    CONSTRAINT lab_definitions_workspace_layout_check CHECK ((workspace_layout = ANY (ARRAY['split'::text, 'console'::text]))),
    CONSTRAINT required_lab_has_module CHECK (((NOT is_required) OR (module_id IS NOT NULL))),
    CONSTRAINT scope_module_consistency CHECK ((((scope = 'standalone'::text) AND (module_id IS NULL)) OR ((scope = 'course'::text) AND (course_id IS NOT NULL)) OR ((scope = 'module'::text) AND (module_id IS NOT NULL))))
);


--
-- Name: lab_image_warmup_stats; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_image_warmup_stats (
    image text NOT NULL,
    ewma_seconds double precision NOT NULL,
    samples bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT lab_image_warmup_stats_ewma_positive CHECK ((ewma_seconds >= (0)::double precision)),
    CONSTRAINT lab_image_warmup_stats_samples_positive CHECK ((samples >= 0))
);


--
-- Name: lab_recipes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_recipes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    lab_kind text NOT NULL,
    title text NOT NULL,
    spec jsonb NOT NULL,
    revision integer DEFAULT 1 NOT NULL,
    lab_id uuid,
    target_placement jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    is_platform boolean DEFAULT false NOT NULL
);


--
-- Name: lab_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    lab_id uuid NOT NULL,
    task_version_id uuid NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid NOT NULL,
    container_id text,
    container_host text,
    status text DEFAULT 'provisioning'::text NOT NULL,
    reset_count integer DEFAULT 0 NOT NULL,
    score integer DEFAULT 0 NOT NULL,
    is_test boolean DEFAULT false NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    paused_seconds integer DEFAULT 0 NOT NULL,
    completed_at timestamp with time zone,
    last_active_at timestamp with time zone DEFAULT now() NOT NULL,
    end_reason text,
    project_team_id uuid,
    repo_clone_status text,
    repo_clone_error text,
    provision_error text,
    paused_at timestamp with time zone,
    module_id uuid,
    variant_key text,
    required_passed_at timestamp with time zone,
    writeup_review jsonb,
    student_diff text,
    mission_started_at timestamp with time zone,
    cpu_strikes smallint DEFAULT 0 NOT NULL,
    running_at timestamp with time zone,
    release_id uuid,
    CONSTRAINT lab_sessions_end_reason_check CHECK ((end_reason = ANY (ARRAY['time_limit'::text, 'idle_timeout'::text, 'provision_timeout'::text, 'provision_failed'::text, 'reset_failed'::text, 'cpu_abuse'::text, 'no_capacity'::text, 'user_ended'::text]))),
    CONSTRAINT lab_sessions_repo_clone_status_check CHECK (((repo_clone_status IS NULL) OR (repo_clone_status = ANY (ARRAY['pending'::text, 'cloned'::text, 'failed'::text, 'skipped'::text])))),
    CONSTRAINT lab_sessions_status_check CHECK ((status = ANY (ARRAY['provisioning'::text, 'running'::text, 'paused'::text, 'completed'::text, 'expired'::text, 'failed'::text, 'terminated_abuse'::text])))
);


--
-- Name: COLUMN lab_sessions.paused_at; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.lab_sessions.paused_at IS 'When the current pause began; NULL whenever status <> ''paused''. Resume adds now() - paused_at into paused_seconds and clears this.';


--
-- Name: lab_task_completions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_task_completions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    session_id uuid NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    hints_used integer DEFAULT 0 NOT NULL,
    completed_at timestamp with time zone,
    task_version_item_id uuid NOT NULL,
    CONSTRAINT lab_task_completions_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'passed'::text, 'skipped'::text])))
);


--
-- Name: lab_task_version_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_task_version_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    task_version_id uuid NOT NULL,
    source_task_id uuid NOT NULL,
    "position" integer NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    verification_script text NOT NULL,
    hint_context text,
    explanation_context text,
    points integer NOT NULL,
    is_optional boolean NOT NULL,
    is_stateful boolean NOT NULL,
    grader text DEFAULT 'script'::text NOT NULL,
    verify_timeout_seconds integer,
    CONSTRAINT lab_task_version_items_grader_check CHECK ((grader = ANY (ARRAY['script'::text, 'writeup_review'::text]))),
    CONSTRAINT lab_task_version_items_verify_timeout_check CHECK (((verify_timeout_seconds >= 1) AND (verify_timeout_seconds <= 120)))
);


--
-- Name: lab_task_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_task_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    lab_id uuid NOT NULL,
    version integer NOT NULL,
    published_by uuid NOT NULL,
    published_at timestamp with time zone DEFAULT now() NOT NULL,
    tasks jsonb DEFAULT '[]'::jsonb NOT NULL,
    build_id uuid,
    environment text NOT NULL,
    setup_script text,
    run_script text,
    max_duration integer NOT NULL,
    max_resets integer NOT NULL,
    preview_port integer NOT NULL,
    hint_penalty_pct integer NOT NULL,
    workspace_layout text NOT NULL
);


--
-- Name: lab_tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_tasks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    lab_id uuid NOT NULL,
    "position" integer NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    verification_script text NOT NULL,
    hint_context text,
    explanation_context text,
    points integer DEFAULT 10 NOT NULL,
    is_optional boolean DEFAULT false NOT NULL,
    is_stateful boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    grader text DEFAULT 'script'::text NOT NULL,
    verify_timeout_seconds integer,
    CONSTRAINT lab_tasks_grader_check CHECK ((grader = ANY (ARRAY['script'::text, 'writeup_review'::text]))),
    CONSTRAINT lab_tasks_verify_timeout_check CHECK (((verify_timeout_seconds >= 1) AND (verify_timeout_seconds <= 120)))
);


--
-- Name: lab_usage_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_usage_events (
    id bigint NOT NULL,
    org_id uuid NOT NULL,
    session_id uuid,
    event_type text NOT NULL,
    quantity bigint NOT NULL,
    image text,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT lab_usage_events_event_type_check CHECK ((event_type = ANY (ARRAY['container_seconds'::text, 'ai_tokens'::text, 'validation_seconds'::text])))
);


--
-- Name: TABLE lab_usage_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.lab_usage_events IS 'Partitioning candidate — monthly range on created_at.';


--
-- Name: lab_usage_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.lab_usage_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.lab_usage_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: lab_warm_containers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_warm_containers (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    image text NOT NULL,
    status text DEFAULT 'warming'::text NOT NULL,
    container_id text,
    container_host text,
    session_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ready_at timestamp with time zone,
    claimed_at timestamp with time zone,
    CONSTRAINT lab_warm_containers_claimed_has_session CHECK (((status <> 'claimed'::text) OR (session_id IS NOT NULL))),
    CONSTRAINT lab_warm_containers_ready_has_container CHECK (((status = 'warming'::text) OR ((container_id IS NOT NULL) AND (container_host IS NOT NULL)))),
    CONSTRAINT lab_warm_containers_status_check CHECK ((status = ANY (ARRAY['warming'::text, 'ready'::text, 'claimed'::text])))
);


--
-- Name: lab_warm_pool_decisions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.lab_warm_pool_decisions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    decided_at timestamp with time zone DEFAULT now() NOT NULL,
    mode text NOT NULL,
    target integer NOT NULL,
    previous_target integer NOT NULL,
    inputs jsonb DEFAULT '{}'::jsonb NOT NULL,
    reason text NOT NULL,
    image text NOT NULL,
    CONSTRAINT lab_warm_pool_decisions_target_check CHECK (((target >= 0) AND (previous_target >= 0)))
);


--
-- Name: learning_annotations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.learning_annotations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid,
    user_id uuid NOT NULL,
    source_type text NOT NULL,
    source_id uuid,
    annotation_type text NOT NULL,
    text text NOT NULL,
    meta jsonb DEFAULT '{}'::jsonb NOT NULL,
    saved_for_revision boolean DEFAULT false NOT NULL,
    resolved_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    text_fp text GENERATED ALWAYS AS (public.content_fingerprint(text)) STORED,
    CONSTRAINT learning_annotations_annotation_type_check CHECK ((annotation_type = ANY (ARRAY['note'::text, 'reflection'::text, 'highlight'::text, 'mistake'::text])))
);


--
-- Name: learning_jd_analyses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.learning_jd_analyses (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    title text NOT NULL,
    company text DEFAULT ''::text NOT NULL,
    jd_text text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT learning_jd_analyses_company_check CHECK ((length(company) <= 120)),
    CONSTRAINT learning_jd_analyses_jd_text_check CHECK ((length(jd_text) <= 10000)),
    CONSTRAINT learning_jd_analyses_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200)))
);


--
-- Name: learning_jd_questions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.learning_jd_questions (
    analysis_id uuid NOT NULL,
    question_id uuid NOT NULL,
    kind text NOT NULL,
    CONSTRAINT learning_jd_questions_kind_check CHECK ((kind = ANY (ARRAY['matched'::text, 'created'::text])))
);


--
-- Name: learning_question_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.learning_question_attempts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    question_id uuid NOT NULL,
    user_id uuid NOT NULL,
    concept_attempt_id uuid,
    answer text DEFAULT ''::text NOT NULL,
    code text,
    score smallint NOT NULL,
    feedback text DEFAULT ''::text NOT NULL,
    gaps text[] DEFAULT '{}'::text[] NOT NULL,
    source text NOT NULL,
    idem_key text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT learning_question_attempts_answer_check CHECK ((length(answer) <= 20000)),
    CONSTRAINT learning_question_attempts_code_check CHECK (((code IS NULL) OR (length(code) <= 50000))),
    CONSTRAINT learning_question_attempts_score_check CHECK (((score >= 0) AND (score <= 100))),
    CONSTRAINT learning_question_attempts_source_check CHECK ((source = ANY (ARRAY['app'::text, 'self'::text, 'claude'::text, 'claude_code'::text])))
);


--
-- Name: learning_questions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.learning_questions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    concept_key text NOT NULL,
    point_key text NOT NULL,
    title text NOT NULL,
    fp text NOT NULL,
    answer text DEFAULT ''::text NOT NULL,
    takeaways text[] DEFAULT '{}'::text[] NOT NULL,
    importance text DEFAULT 'medium'::text NOT NULL,
    starred boolean DEFAULT false NOT NULL,
    notes text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT learning_questions_answer_check CHECK ((length(answer) <= 40000)),
    CONSTRAINT learning_questions_importance_check CHECK ((importance = ANY (ARRAY['low'::text, 'medium'::text, 'high'::text, 'critical'::text]))),
    CONSTRAINT learning_questions_notes_check CHECK ((length(notes) <= 20000)),
    CONSTRAINT learning_questions_title_check CHECK (((length(title) >= 1) AND (length(title) <= 500)))
);


--
-- Name: leetcode_accounts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.leetcode_accounts (
    user_id uuid NOT NULL,
    username text NOT NULL,
    linked_at timestamp with time zone DEFAULT now() NOT NULL,
    last_synced_at timestamp with time zone,
    last_full_import_at timestamp with time zone,
    last_marked integer DEFAULT 0 NOT NULL,
    last_error text,
    CONSTRAINT leetcode_accounts_username_check CHECK ((username ~ '^[A-Za-z0-9._-]{1,40}$'::text))
);


--
-- Name: legal_acceptances; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.legal_acceptances (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    doc_type text NOT NULL,
    version text NOT NULL,
    ip text,
    accepted_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT legal_acceptances_doc_type_check CHECK ((doc_type = ANY (ARRAY['terms'::text, 'privacy'::text])))
);


--
-- Name: mcp_clients; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.mcp_clients (
    client_id text NOT NULL,
    client_name text NOT NULL,
    redirect_uris text[] NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: mcp_connections; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.mcp_connections (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    client_id text NOT NULL,
    scopes text[] DEFAULT '{}'::text[] NOT NULL,
    refresh_token_hash text NOT NULL,
    refresh_token_expires_at timestamp with time zone NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    last_used_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    revoked_at timestamp with time zone,
    previous_refresh_token_hash text,
    refresh_rotated_at timestamp with time zone,
    CONSTRAINT mcp_connections_status_check CHECK ((status = ANY (ARRAY['active'::text, 'revoked'::text])))
);


--
-- Name: meeting_attendance; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.meeting_attendance (
    calendar_event_id uuid NOT NULL,
    occurrence_at timestamp with time zone NOT NULL,
    user_id uuid NOT NULL,
    status text NOT NULL,
    recorded_by uuid,
    recorded_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT meeting_attendance_status_check CHECK ((status = ANY (ARRAY['attended'::text, 'missed'::text])))
);


--
-- Name: mentor_availability_exceptions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.mentor_availability_exceptions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    mentor_id uuid NOT NULL,
    on_date date NOT NULL,
    start_minute integer,
    end_minute integer,
    is_blocked boolean DEFAULT true NOT NULL,
    slot_minutes integer DEFAULT 30 NOT NULL,
    timezone text DEFAULT 'UTC'::text NOT NULL,
    note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT mentor_availability_exc_note_chk CHECK (((note IS NULL) OR (length(note) <= 500))),
    CONSTRAINT mentor_availability_exc_open_needs_window_chk CHECK ((is_blocked OR (start_minute IS NOT NULL))),
    CONSTRAINT mentor_availability_exc_slot_chk CHECK (((slot_minutes >= 5) AND (slot_minutes <= 480))),
    CONSTRAINT mentor_availability_exc_window_chk CHECK ((((start_minute IS NULL) AND (end_minute IS NULL)) OR ((start_minute >= 0) AND (end_minute <= 1440) AND (end_minute > start_minute))))
);


--
-- Name: mentor_availability_rules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.mentor_availability_rules (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    mentor_id uuid NOT NULL,
    weekday smallint NOT NULL,
    start_minute integer NOT NULL,
    end_minute integer NOT NULL,
    slot_minutes integer DEFAULT 30 NOT NULL,
    timezone text DEFAULT 'UTC'::text NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT mentor_availability_slot_chk CHECK (((slot_minutes >= 5) AND (slot_minutes <= 480))),
    CONSTRAINT mentor_availability_tz_chk CHECK (((length(timezone) >= 1) AND (length(timezone) <= 64))),
    CONSTRAINT mentor_availability_weekday_chk CHECK (((weekday >= 0) AND (weekday <= 6))),
    CONSTRAINT mentor_availability_window_chk CHECK (((start_minute >= 0) AND (end_minute <= 1440) AND (end_minute > start_minute)))
);


--
-- Name: mentor_sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.mentor_sessions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    mentor_id uuid NOT NULL,
    student_id uuid,
    group_id uuid,
    title text NOT NULL,
    agenda text,
    starts_at timestamp with time zone NOT NULL,
    ends_at timestamp with time zone NOT NULL,
    status text DEFAULT 'scheduled'::text NOT NULL,
    booked_by uuid NOT NULL,
    meeting_url text,
    calendar_event_id uuid,
    cancelled_by uuid,
    cancelled_at timestamp with time zone,
    cancel_reason text,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    notes text,
    notes_visible_to_student boolean DEFAULT false NOT NULL,
    CONSTRAINT mentor_sessions_agenda_chk CHECK (((agenda IS NULL) OR (length(agenda) <= 5000))),
    CONSTRAINT mentor_sessions_cancel_reason_chk CHECK (((cancel_reason IS NULL) OR (length(cancel_reason) <= 500))),
    CONSTRAINT mentor_sessions_distinct_parties_chk CHECK (((student_id IS NULL) OR (student_id <> mentor_id))),
    CONSTRAINT mentor_sessions_status_chk CHECK ((status = ANY (ARRAY['scheduled'::text, 'completed'::text, 'cancelled'::text, 'no_show'::text]))),
    CONSTRAINT mentor_sessions_subject_chk CHECK ((((student_id IS NOT NULL) AND (group_id IS NULL)) OR ((student_id IS NULL) AND (group_id IS NOT NULL)))),
    CONSTRAINT mentor_sessions_title_chk CHECK (((length(title) >= 1) AND (length(title) <= 200))),
    CONSTRAINT mentor_sessions_window_chk CHECK ((ends_at > starts_at))
);


--
-- Name: messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.messages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    thread_type text NOT NULL,
    thread_id uuid NOT NULL,
    sender_id uuid NOT NULL,
    body text NOT NULL,
    read_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT messages_body_check CHECK (((char_length(body) >= 1) AND (char_length(body) <= 4000))),
    CONSTRAINT messages_thread_type_check CHECK ((thread_type = ANY (ARRAY['mentor_ticket'::text, 'mentor_conversation'::text, 'support_ticket'::text])))
);


--
-- Name: module_progress; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.module_progress (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    module_id uuid NOT NULL,
    course_id uuid NOT NULL,
    status text DEFAULT 'not_started'::text NOT NULL,
    last_position_seconds integer DEFAULT 0,
    completed_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now(),
    CONSTRAINT module_progress_status_check CHECK ((status = ANY (ARRAY['not_started'::text, 'in_progress'::text, 'completed'::text])))
);


--
-- Name: module_translations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.module_translations (
    module_id uuid NOT NULL,
    locale text NOT NULL,
    content_body text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT module_translations_content_body_check CHECK ((length(content_body) > 0)),
    CONSTRAINT module_translations_locale_check CHECK ((locale ~ '^[a-z]{2,3}(-[A-Za-z0-9]{2,8})?$'::text))
);


--
-- Name: notebook_undo; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notebook_undo (
    id bigint NOT NULL,
    user_id uuid NOT NULL,
    label text NOT NULL,
    concepts text[] NOT NULL,
    snapshot jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: notebook_undo_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.notebook_undo_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: notebook_undo_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.notebook_undo_id_seq OWNED BY public.notebook_undo.id;


--
-- Name: notifications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.notifications (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    type text NOT NULL,
    title text NOT NULL,
    body text,
    link_url text,
    entity_type text,
    entity_id uuid,
    actor_user_id uuid,
    priority text DEFAULT 'normal'::text NOT NULL,
    dedupe_key text NOT NULL,
    read_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT notifications_priority_check CHECK ((priority = ANY (ARRAY['low'::text, 'normal'::text, 'high'::text]))),
    CONSTRAINT notifications_title_not_blank_check CHECK ((btrim(title) <> ''::text))
);


--
-- Name: TABLE notifications; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.notifications IS 'Partitioning candidate — monthly range on created_at.';


--
-- Name: onboarding_progress; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.onboarding_progress (
    step_id uuid NOT NULL,
    user_id uuid NOT NULL,
    done_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: onboarding_steps; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.onboarding_steps (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    title text NOT NULL,
    wiki_page_id uuid,
    required boolean DEFAULT true NOT NULL,
    "position" integer NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT onboarding_steps_position_check CHECK (("position" >= 0)),
    CONSTRAINT onboarding_steps_title_check CHECK (((char_length(btrim(title)) >= 1) AND (char_length(btrim(title)) <= 200)))
);


--
-- Name: ops_alert_rules; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ops_alert_rules (
    handler text NOT NULL,
    severity text DEFAULT 'normal'::text NOT NULL,
    dedupe_window_minutes integer DEFAULT 15 NOT NULL,
    storm_threshold integer DEFAULT 10 NOT NULL,
    storm_window_minutes integer DEFAULT 10 NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ops_alert_rules_dedupe_window_minutes_check CHECK (((dedupe_window_minutes >= 1) AND (dedupe_window_minutes <= 1440))),
    CONSTRAINT ops_alert_rules_severity_check CHECK ((severity = ANY (ARRAY['low'::text, 'normal'::text, 'high'::text]))),
    CONSTRAINT ops_alert_rules_storm_threshold_check CHECK (((storm_threshold >= 1) AND (storm_threshold <= 100000))),
    CONSTRAINT ops_alert_rules_storm_window_minutes_check CHECK (((storm_window_minutes >= 1) AND (storm_window_minutes <= 1440)))
);


--
-- Name: org_auth_config; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_auth_config (
    org_id uuid NOT NULL,
    allow_password boolean DEFAULT true,
    allow_google boolean DEFAULT false,
    allow_github boolean DEFAULT false,
    allow_microsoft boolean DEFAULT false,
    allow_magic_link boolean DEFAULT false,
    require_sso boolean DEFAULT false,
    oidc_issuer_url text,
    oidc_client_id text,
    oidc_client_secret text,
    saml_metadata_xml text,
    sso_enabled boolean DEFAULT false NOT NULL,
    sso_provider text,
    password_policy jsonb DEFAULT '{}'::jsonb NOT NULL,
    allowed_domains text[] DEFAULT '{}'::text[] NOT NULL,
    updated_at timestamp with time zone DEFAULT now(),
    oidc_client_secret_enc bytea,
    require_mfa boolean DEFAULT false NOT NULL,
    mfa_grace_days smallint DEFAULT 7 NOT NULL,
    mfa_required_since timestamp with time zone,
    session_max_minutes integer,
    session_idle_minutes integer,
    ip_allowlist text[] DEFAULT '{}'::text[] NOT NULL,
    CONSTRAINT org_auth_ip_allowlist_size CHECK ((cardinality(ip_allowlist) <= 100)),
    CONSTRAINT org_auth_mfa_grace_check CHECK (((mfa_grace_days >= 0) AND (mfa_grace_days <= 90))),
    CONSTRAINT org_auth_session_idle_check CHECK (((session_idle_minutes >= 5) AND (session_idle_minutes <= 10080))),
    CONSTRAINT org_auth_session_max_check CHECK (((session_max_minutes >= 15) AND (session_max_minutes <= 43200))),
    CONSTRAINT org_auth_sso_provider_check CHECK ((sso_provider = ANY (ARRAY['google'::text, 'azure_ad'::text, 'okta'::text, 'saml'::text, 'oidc'::text])))
);


--
-- Name: COLUMN org_auth_config.oidc_client_secret; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON COLUMN public.org_auth_config.oidc_client_secret IS 'DEPRECATED — plaintext. Encrypt into oidc_client_secret_enc via the secrets package, then drop this column in a follow-up migration.';


--
-- Name: org_change_requests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_change_requests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    kind text NOT NULL,
    payload jsonb DEFAULT '{}'::jsonb NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    requested_by uuid NOT NULL,
    decided_by uuid,
    decision_note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    decided_at timestamp with time zone,
    CONSTRAINT org_change_requests_kind_check CHECK ((kind = ANY (ARRAY['auth_config'::text, 'ai_connector_config'::text, 'domain_add'::text, 'domain_auto_join'::text, 'domain_remove'::text, 'org_activate'::text]))),
    CONSTRAINT org_change_requests_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text, 'cancelled'::text])))
);


--
-- Name: org_course_pins; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_course_pins (
    org_id uuid NOT NULL,
    course_id uuid NOT NULL,
    release_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: org_data_exports; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_data_exports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    requested_by uuid,
    status text DEFAULT 'queued'::text NOT NULL,
    storage_key text,
    size_bytes bigint,
    error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    expires_at timestamp with time zone,
    CONSTRAINT org_data_exports_ready_check CHECK (((status <> 'ready'::text) OR ((storage_key IS NOT NULL) AND (expires_at IS NOT NULL)))),
    CONSTRAINT org_data_exports_size_check CHECK ((size_bytes >= 0)),
    CONSTRAINT org_data_exports_status_check CHECK ((status = ANY (ARRAY['queued'::text, 'running'::text, 'ready'::text, 'failed'::text, 'expired'::text])))
);


--
-- Name: org_domains; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_domains (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    domain text NOT NULL,
    verified boolean DEFAULT false NOT NULL,
    verification_method text,
    verification_token text NOT NULL,
    verified_at timestamp with time zone,
    auto_join_enabled boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT org_domains_verification_method_check CHECK ((verification_method = ANY (ARRAY['dns_txt'::text, 'email'::text])))
);


--
-- Name: org_feature_flags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_feature_flags (
    org_id uuid NOT NULL,
    feature_key text NOT NULL,
    enabled boolean NOT NULL,
    updated_by uuid NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: org_invites; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_invites (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    email public.citext NOT NULL,
    role text NOT NULL,
    invited_by_user_id uuid NOT NULL,
    token_hash text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    accepted_at timestamp with time zone,
    accepted_by_user_id uuid,
    revoked_at timestamp with time zone,
    revoke_reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    email_status text DEFAULT 'pending'::text NOT NULL,
    email_error text,
    CONSTRAINT org_invites_email_status_check CHECK ((email_status = ANY (ARRAY['pending'::text, 'sent'::text, 'failed'::text]))),
    CONSTRAINT org_invites_role_check CHECK ((role = ANY (ARRAY['admin'::text, 'mentor'::text, 'instructor'::text, 'learner'::text])))
);


--
-- Name: org_retention; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_retention (
    org_id uuid NOT NULL,
    history_days integer,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT org_retention_days_check CHECK (((history_days >= 30) AND (history_days <= 3650)))
);


--
-- Name: org_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.org_settings (
    org_id uuid NOT NULL,
    auth jsonb DEFAULT '{}'::jsonb NOT NULL,
    ai_connector jsonb DEFAULT '{}'::jsonb NOT NULL,
    jobs jsonb DEFAULT '{}'::jsonb NOT NULL,
    gitlab jsonb DEFAULT '{}'::jsonb NOT NULL,
    labs jsonb DEFAULT '{}'::jsonb NOT NULL,
    session_booking jsonb DEFAULT '{}'::jsonb NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    content_approval text DEFAULT 'required'::text NOT NULL,
    ppp jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT org_settings_content_approval_check CHECK ((content_approval = ANY (ARRAY['required'::text, 'off'::text])))
);


--
-- Name: organizations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.organizations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    slug text NOT NULL,
    name text NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    logo_url text,
    description text,
    seat_limit integer,
    active_member_count integer DEFAULT 0 NOT NULL,
    onboarding_step integer DEFAULT 4 NOT NULL,
    onboarding_completed_at timestamp with time zone,
    activated_at timestamp with time zone DEFAULT now(),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now(),
    org_type text,
    tier_id text DEFAULT 'org_starter'::text NOT NULL,
    status_reason text,
    status_changed_at timestamp with time zone,
    status_before text,
    delete_after timestamp with time zone,
    CONSTRAINT organizations_org_type_check CHECK (((org_type IS NULL) OR (org_type = ANY (ARRAY['school'::text, 'college'::text, 'university'::text, 'bootcamp'::text, 'corporate'::text])))),
    CONSTRAINT orgs_slug_format CHECK ((slug ~ '^[a-z0-9][a-z0-9\-]{1,61}[a-z0-9]$'::text)),
    CONSTRAINT orgs_status_before_check CHECK (((status_before IS NULL) OR (status_before = ANY (ARRAY['pending_verification'::text, 'onboarding'::text, 'active'::text])))),
    CONSTRAINT orgs_status_check CHECK ((status = ANY (ARRAY['pending_verification'::text, 'onboarding'::text, 'active'::text, 'suspended'::text, 'archived'::text])))
);


--
-- Name: path_buddies; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.path_buddies (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    path_id uuid NOT NULL,
    inviter_id uuid NOT NULL,
    invitee_id uuid,
    status text DEFAULT 'pending'::text NOT NULL,
    inviter_shares_notes boolean DEFAULT false NOT NULL,
    invitee_shares_notes boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    responded_at timestamp with time zone,
    CONSTRAINT path_buddies_accepted_has_invitee CHECK (((status <> 'accepted'::text) OR (invitee_id IS NOT NULL))),
    CONSTRAINT path_buddies_distinct_check CHECK ((inviter_id <> invitee_id)),
    CONSTRAINT path_buddies_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'accepted'::text, 'declined'::text, 'cancelled'::text, 'revoked'::text])))
);


--
-- Name: path_buddy_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.path_buddy_links (
    path_id uuid NOT NULL,
    owner_id uuid NOT NULL,
    org_id uuid NOT NULL,
    token text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: path_item_acks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.path_item_acks (
    user_id uuid NOT NULL,
    path_id uuid NOT NULL,
    topic_tag text NOT NULL,
    acked_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: path_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.path_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    path_id uuid NOT NULL,
    title text NOT NULL,
    topic_tag text NOT NULL,
    category text,
    difficulty text,
    external_url text,
    order_index integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    metadata jsonb DEFAULT '{}'::jsonb NOT NULL,
    group_path text[] DEFAULT '{}'::text[] NOT NULL,
    description text,
    item_type text,
    resource_type text,
    resource_id uuid,
    estimated_minutes integer,
    day_offset integer,
    cue_text text,
    CONSTRAINT path_items_cue_text_check CHECK ((char_length(cue_text) <= 200)),
    CONSTRAINT path_items_day_offset_check CHECK (((day_offset >= 0) AND (day_offset <= 1095))),
    CONSTRAINT path_items_difficulty_check CHECK ((difficulty = ANY (ARRAY['easy'::text, 'medium'::text, 'hard'::text]))),
    CONSTRAINT path_items_estimated_minutes_check CHECK ((estimated_minutes > 0)),
    CONSTRAINT path_items_group_depth_check CHECK ((cardinality(group_path) <= 2)),
    CONSTRAINT path_items_item_type_check CHECK ((item_type = ANY (ARRAY['course'::text, 'lab'::text, 'dsa_problem'::text, 'project'::text, 'reading'::text, 'quiz'::text]))),
    CONSTRAINT path_items_resource_type_check CHECK ((resource_type = ANY (ARRAY['course'::text, 'lab'::text, 'question'::text])))
);


--
-- Name: path_pauses; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.path_pauses (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    path_id uuid NOT NULL,
    day_offset integer NOT NULL,
    paused_on date NOT NULL,
    resumed_on date NOT NULL,
    items_open integer NOT NULL,
    how text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT path_pauses_check CHECK ((resumed_on > paused_on)),
    CONSTRAINT path_pauses_how_check CHECK ((how = ANY (ARRAY['completed'::text, 'moved_on'::text, 'restarted'::text, 'backfill'::text]))),
    CONSTRAINT path_pauses_items_open_check CHECK ((items_open >= 0))
);


--
-- Name: paths; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.paths (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    category text,
    is_system boolean DEFAULT false NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source_path_ids text[],
    org_id uuid,
    is_public boolean DEFAULT false NOT NULL,
    mode text,
    status text DEFAULT 'active'::text NOT NULL,
    goal_description text,
    target_role text,
    skill_level text,
    timeframe_weeks integer,
    focus_areas jsonb DEFAULT '[]'::jsonb NOT NULL,
    generation_error text,
    generated_at timestamp with time zone,
    deleted_at timestamp with time zone,
    group_meta jsonb DEFAULT '{}'::jsonb NOT NULL,
    icon text,
    duration_days integer,
    forked_from uuid,
    CONSTRAINT paths_duration_days_check CHECK (((duration_days >= 1) AND (duration_days <= 1095))),
    CONSTRAINT paths_generated_columns_check CHECK (((goal_description IS NOT NULL) = (mode IS NOT NULL))),
    CONSTRAINT paths_goal_description_check CHECK (((length(goal_description) >= 1) AND (length(goal_description) <= 2000))),
    CONSTRAINT paths_icon_check CHECK ((icon ~ '^[a-z0-9-]{1,40}$'::text)),
    CONSTRAINT paths_mode_check CHECK ((mode = ANY (ARRAY['generated'::text, 'defined'::text]))),
    CONSTRAINT paths_status_check CHECK ((status = ANY (ARRAY['generating'::text, 'active'::text, 'completed'::text, 'archived'::text, 'failed'::text]))),
    CONSTRAINT paths_timeframe_weeks_check CHECK (((timeframe_weeks >= 1) AND (timeframe_weeks <= 104)))
);


--
-- Name: payment_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.payment_events (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    provider text NOT NULL,
    event_id text NOT NULL,
    event_type text NOT NULL,
    provider_ref text,
    purchase_id uuid,
    payload jsonb NOT NULL,
    received_at timestamp with time zone DEFAULT now() NOT NULL,
    processed_at timestamp with time zone,
    error text,
    delivery_count integer DEFAULT 1 NOT NULL,
    CONSTRAINT payment_events_provider_check CHECK ((provider = ANY (ARRAY['stub'::text, 'stripe'::text, 'razorpay'::text])))
);


--
-- Name: peer_feedback; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.peer_feedback (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    from_user uuid,
    to_user uuid,
    rating smallint NOT NULL,
    comment text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT peer_feedback_check CHECK ((from_user <> to_user)),
    CONSTRAINT peer_feedback_comment_check CHECK (((comment IS NULL) OR (char_length(comment) <= 2000))),
    CONSTRAINT peer_feedback_rating_check CHECK (((rating >= 1) AND (rating <= 5)))
);


--
-- Name: plan_limits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.plan_limits (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    tier_id text NOT NULL,
    feature_key text NOT NULL,
    kind text NOT NULL,
    bool_value boolean,
    numeric_value bigint,
    period text,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT plan_limits_check CHECK ((((kind = 'gate'::text) AND (bool_value IS NOT NULL) AND (numeric_value IS NULL) AND (period IS NULL)) OR ((kind = 'quota'::text) AND (numeric_value IS NOT NULL) AND (period IS NOT NULL) AND (bool_value IS NULL)) OR ((kind = 'unlimited'::text) AND (bool_value IS NULL) AND (numeric_value IS NULL)))),
    CONSTRAINT plan_limits_kind_check CHECK ((kind = ANY (ARRAY['gate'::text, 'quota'::text, 'unlimited'::text]))),
    CONSTRAINT plan_limits_period_check CHECK ((period = ANY (ARRAY['day'::text, 'month'::text, 'concurrent'::text, 'total'::text])))
);


--
-- Name: platform_admin_prefs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_admin_prefs (
    user_id uuid NOT NULL,
    notify_access_requests boolean DEFAULT true NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: platform_audit_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_audit_logs (
    id bigint NOT NULL,
    actor_user_id uuid NOT NULL,
    action text NOT NULL,
    target_user_id uuid,
    before_state jsonb,
    after_state jsonb,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    target_type text,
    target_id text
);


--
-- Name: platform_audit_logs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.platform_audit_logs ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.platform_audit_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: platform_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.platform_settings (
    key text NOT NULL,
    value text NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT platform_settings_signup_mode_check CHECK (((key <> 'signup_mode'::text) OR (value = ANY (ARRAY['open'::text, 'closed'::text]))))
);


--
-- Name: ppp_factors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.ppp_factors (
    country_code text NOT NULL,
    factor numeric(4,2) NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT ppp_factors_country_code_check CHECK ((country_code ~ '^[A-Z]{2}$'::text)),
    CONSTRAINT ppp_factors_factor_check CHECK (((factor > (0)::numeric) AND (factor <= (1)::numeric)))
);


--
-- Name: practice_question_bank; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.practice_question_bank (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    technology text NOT NULL,
    difficulty text NOT NULL,
    category text DEFAULT 'technical'::text NOT NULL,
    questions text[] NOT NULL,
    ai_model text,
    use_count integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    tags jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT practice_question_bank_category_check CHECK ((category = ANY (ARRAY['technical'::text, 'behavioral'::text]))),
    CONSTRAINT practice_question_bank_questions_check CHECK ((cardinality(questions) > 0))
);


--
-- Name: presence_learners; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.presence_learners (
    kind text NOT NULL,
    subject_id text NOT NULL,
    visitor_key text NOT NULL,
    bucket smallint NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    percent smallint,
    CONSTRAINT presence_learners_bucket_check CHECK (((bucket >= 1) AND (bucket <= 5))),
    CONSTRAINT presence_learners_percent_check CHECK (((percent >= 1) AND (percent <= 100)))
);


--
-- Name: presence_stats; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.presence_stats (
    kind text NOT NULL,
    subject_id text NOT NULL,
    visitors_month integer NOT NULL,
    learners integer NOT NULL,
    active_7d integer NOT NULL,
    median_progress integer NOT NULL,
    buckets jsonb NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: presence_visitor_history; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.presence_visitor_history (
    kind text NOT NULL,
    subject_id text NOT NULL,
    period text NOT NULL,
    period_start date NOT NULL,
    visitors integer NOT NULL,
    CONSTRAINT presence_visitor_history_period_check CHECK ((period = ANY (ARRAY['day'::text, 'month'::text])))
);


--
-- Name: pricing_tiers; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.pricing_tiers (
    id text NOT NULL,
    audience text NOT NULL,
    "position" smallint NOT NULL,
    name text NOT NULL,
    price text NOT NULL,
    billing_note text NOT NULL,
    tagline text NOT NULL,
    features jsonb DEFAULT '[]'::jsonb NOT NULL,
    cta_label text NOT NULL,
    cta_disabled boolean DEFAULT true NOT NULL,
    cta_href text,
    highlighted boolean DEFAULT false NOT NULL,
    updated_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT pricing_tiers_audience_check CHECK ((audience = ANY (ARRAY['individual'::text, 'org'::text])))
);


--
-- Name: project_applications; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_applications (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    requirement_id uuid NOT NULL,
    user_id uuid NOT NULL,
    motivation text,
    status text DEFAULT 'submitted'::text NOT NULL,
    reviewed_by uuid,
    reviewed_at timestamp with time zone,
    applied_at timestamp with time zone DEFAULT now() NOT NULL,
    resume_text text,
    ai_score double precision,
    ai_rationale text,
    ai_scored_at timestamp with time zone,
    CONSTRAINT project_applications_ai_score_check CHECK (((ai_score IS NULL) OR ((ai_score >= (0)::double precision) AND (ai_score <= (100)::double precision)))),
    CONSTRAINT project_applications_status_check CHECK ((status = ANY (ARRAY['submitted'::text, 'shortlisted'::text, 'selected'::text, 'rejected'::text])))
);


--
-- Name: project_assignments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_assignments (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    group_id uuid,
    course_id uuid,
    lab_id uuid,
    title text NOT NULL,
    slug text NOT NULL,
    description text,
    template_project_id bigint,
    template_project_path text,
    gitlab_group_id bigint,
    gitlab_group_path text,
    visibility text DEFAULT 'private'::text NOT NULL,
    required_approvals integer DEFAULT 1 NOT NULL,
    protect_default_branch boolean DEFAULT true NOT NULL,
    default_branch text DEFAULT 'main'::text NOT NULL,
    starts_at timestamp with time zone,
    due_at timestamp with time zone,
    status text DEFAULT 'draft'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    installation_id uuid,
    CONSTRAINT project_assignments_required_approvals_check CHECK ((required_approvals >= 0)),
    CONSTRAINT project_assignments_schedule_chk CHECK (((starts_at IS NULL) OR (due_at IS NULL) OR (due_at > starts_at))),
    CONSTRAINT project_assignments_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'active'::text, 'archived'::text]))),
    CONSTRAINT project_assignments_title_not_blank_check CHECK ((btrim(title) <> ''::text)),
    CONSTRAINT project_assignments_visibility_check CHECK ((visibility = ANY (ARRAY['private'::text, 'internal'::text])))
);


--
-- Name: project_checkpoints; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_checkpoints (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    assignment_id uuid NOT NULL,
    title text NOT NULL,
    description text,
    "position" integer NOT NULL,
    due_at timestamp with time zone,
    weight integer DEFAULT 100 NOT NULL,
    requires_mr boolean DEFAULT true NOT NULL,
    requires_ci_pass boolean DEFAULT true NOT NULL,
    gitlab_milestone_id bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    kind text DEFAULT 'milestone'::text NOT NULL,
    allow_late boolean DEFAULT true NOT NULL,
    late_penalty_percent integer DEFAULT 0 NOT NULL,
    CONSTRAINT project_checkpoints_kind_check CHECK ((kind = ANY (ARRAY['requirement_doc'::text, 'design_review'::text, 'architecture_review'::text, 'mr_review'::text, 'milestone'::text]))),
    CONSTRAINT project_checkpoints_late_penalty_check CHECK (((late_penalty_percent >= 0) AND (late_penalty_percent <= 100))),
    CONSTRAINT project_checkpoints_title_not_blank_check CHECK ((btrim(title) <> ''::text)),
    CONSTRAINT project_checkpoints_weight_check CHECK ((weight >= 0))
);


--
-- Name: project_design_proposals; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_design_proposals (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    checkpoint_id uuid NOT NULL,
    team_id uuid NOT NULL,
    submitted_by uuid NOT NULL,
    title text NOT NULL,
    description text,
    link text,
    is_accepted boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: project_design_votes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_design_votes (
    proposal_id uuid NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: project_interests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_interests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    email public.citext NOT NULL,
    skills text[] DEFAULT '{}'::text[] NOT NULL,
    portfolio_url text,
    message text,
    status text DEFAULT 'new'::text NOT NULL,
    invite_id uuid,
    user_id uuid,
    ai_score double precision,
    ai_rationale text,
    ai_scored_at timestamp with time zone,
    reviewed_by uuid,
    reviewed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_interests_ai_score_check CHECK (((ai_score IS NULL) OR ((ai_score >= (0)::double precision) AND (ai_score <= (100)::double precision)))),
    CONSTRAINT project_interests_check CHECK (((status = 'new'::text) OR (reviewed_at IS NOT NULL))),
    CONSTRAINT project_interests_email_check CHECK (((char_length((email)::text) >= 3) AND (char_length((email)::text) <= 254))),
    CONSTRAINT project_interests_message_check CHECK (((message IS NULL) OR (char_length(message) <= 4000))),
    CONSTRAINT project_interests_name_check CHECK (((char_length(btrim(name)) >= 1) AND (char_length(btrim(name)) <= 120))),
    CONSTRAINT project_interests_portfolio_url_check CHECK (((portfolio_url IS NULL) OR (char_length(portfolio_url) <= 500))),
    CONSTRAINT project_interests_skills_check CHECK ((cardinality(skills) <= 30)),
    CONSTRAINT project_interests_status_check CHECK ((status = ANY (ARRAY['new'::text, 'accepted'::text, 'rejected'::text, 'invite_expired'::text, 'joined'::text])))
);


--
-- Name: project_meetings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_meetings (
    calendar_event_id uuid NOT NULL,
    project_id uuid NOT NULL,
    kind text NOT NULL,
    item_id uuid,
    notes_wiki_page_id uuid,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_meetings_kind_check CHECK ((kind = ANY (ARRAY['kickoff'::text, 'sprint_planning'::text, 'standup'::text, 'design_review'::text, 'retro'::text, 'demo'::text])))
);


--
-- Name: project_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_members (
    project_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text NOT NULL,
    status text DEFAULT 'active'::text NOT NULL,
    added_by uuid,
    joined_at timestamp with time zone DEFAULT now() NOT NULL,
    left_at timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    showcase_opt_in boolean DEFAULT false NOT NULL,
    CONSTRAINT project_members_check CHECK (((status = ANY (ARRAY['left'::text, 'removed'::text])) = (left_at IS NOT NULL))),
    CONSTRAINT project_members_check1 CHECK (((role <> 'owner'::text) OR (status = 'active'::text))),
    CONSTRAINT project_members_role_check CHECK ((role = ANY (ARRAY['owner'::text, 'manager'::text, 'member'::text, 'viewer'::text]))),
    CONSTRAINT project_members_status_check CHECK ((status = ANY (ARRAY['invited'::text, 'active'::text, 'left'::text, 'removed'::text])))
);


--
-- Name: project_originality_matches; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_originality_matches (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    report_id uuid NOT NULL,
    team_a_id uuid NOT NULL,
    team_b_id uuid,
    file_path_a text NOT NULL,
    file_path_b text NOT NULL,
    similarity numeric(5,4) NOT NULL,
    matched_lines integer,
    sample text,
    CONSTRAINT project_originality_matches_similarity_check CHECK (((similarity >= (0)::numeric) AND (similarity <= (1)::numeric)))
);


--
-- Name: project_originality_reports; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_originality_reports (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    assignment_id uuid NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    teams_scanned integer DEFAULT 0 NOT NULL,
    files_scanned integer DEFAULT 0 NOT NULL,
    error text,
    requested_by uuid,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT project_originality_reports_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'running'::text, 'complete'::text, 'failed'::text])))
);


--
-- Name: project_requirements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_requirements (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    title text NOT NULL,
    brief text NOT NULL,
    required_skills text[] DEFAULT '{}'::text[] NOT NULL,
    team_size_min integer DEFAULT 1 NOT NULL,
    team_size_max integer DEFAULT 1 NOT NULL,
    application_deadline timestamp with time zone NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_requirements_check CHECK ((team_size_max >= team_size_min)),
    CONSTRAINT project_requirements_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'open'::text, 'closed'::text, 'archived'::text])))
);


--
-- Name: project_team_checkpoints; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_team_checkpoints (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    team_id uuid NOT NULL,
    checkpoint_id uuid NOT NULL,
    mr_iid bigint,
    mr_id bigint,
    mr_web_url text,
    mr_state text,
    approvals_count integer DEFAULT 0 NOT NULL,
    ci_status text DEFAULT 'none'::text NOT NULL,
    ci_pipeline_id bigint,
    snapshot_sha text,
    snapshot_at timestamp with time zone,
    is_late boolean DEFAULT false NOT NULL,
    late_commit_count integer DEFAULT 0 NOT NULL,
    score numeric(6,2),
    feedback text,
    graded_by uuid,
    graded_at timestamp with time zone,
    status text DEFAULT 'open'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    raw_score numeric(6,2),
    late_penalty_applied_percent integer DEFAULT 0 NOT NULL,
    CONSTRAINT project_team_checkpoints_ci_status_check CHECK ((ci_status = ANY (ARRAY['none'::text, 'pending'::text, 'running'::text, 'success'::text, 'failed'::text, 'canceled'::text]))),
    CONSTRAINT project_team_checkpoints_mr_state_check CHECK (((mr_state IS NULL) OR (mr_state = ANY (ARRAY['opened'::text, 'merged'::text, 'closed'::text, 'locked'::text])))),
    CONSTRAINT project_team_checkpoints_penalty_applied_check CHECK (((late_penalty_applied_percent >= 0) AND (late_penalty_applied_percent <= 100))),
    CONSTRAINT project_team_checkpoints_raw_score_check CHECK (((raw_score IS NULL) OR ((raw_score >= (0)::numeric) AND (raw_score <= (100)::numeric)))),
    CONSTRAINT project_team_checkpoints_score_check CHECK (((score IS NULL) OR ((score >= (0)::numeric) AND (score <= (100)::numeric)))),
    CONSTRAINT project_team_checkpoints_status_check CHECK ((status = ANY (ARRAY['open'::text, 'submitted'::text, 'approved'::text, 'merged'::text, 'graded'::text])))
);


--
-- Name: project_team_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_team_members (
    team_id uuid NOT NULL,
    user_id uuid NOT NULL,
    assignment_id uuid NOT NULL,
    role text DEFAULT 'member'::text NOT NULL,
    gitlab_access_level integer DEFAULT 30 NOT NULL,
    sync_status text DEFAULT 'pending'::text NOT NULL,
    sync_error text,
    synced_at timestamp with time zone,
    added_by uuid,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_team_members_access_level_check CHECK ((gitlab_access_level = ANY (ARRAY[20, 30, 40]))),
    CONSTRAINT project_team_members_role_check CHECK ((role = ANY (ARRAY['lead'::text, 'member'::text]))),
    CONSTRAINT project_team_members_sync_status_check CHECK ((sync_status = ANY (ARRAY['pending'::text, 'synced'::text, 'failed'::text, 'removing'::text])))
);


--
-- Name: project_teams; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_teams (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    assignment_id uuid NOT NULL,
    name text NOT NULL,
    slug text NOT NULL,
    gitlab_project_id bigint,
    gitlab_project_path text,
    gitlab_web_url text,
    gitlab_hook_id bigint,
    pages_url text,
    provision_status text DEFAULT 'pending'::text NOT NULL,
    provision_error text,
    provisioned_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_teams_provision_status_check CHECK ((provision_status = ANY (ARRAY['pending'::text, 'provisioning'::text, 'ready'::text, 'failed'::text])))
);


--
-- Name: project_track_members; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_track_members (
    track_id uuid NOT NULL,
    project_id uuid NOT NULL,
    user_id uuid NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    approved_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_track_members_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text])))
);


--
-- Name: project_tracks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.project_tracks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    lead_user_id uuid,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT project_tracks_name_check CHECK (((char_length(btrim(name)) >= 1) AND (char_length(btrim(name)) <= 60)))
);


--
-- Name: projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.projects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    name text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT projects_name_len_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 120)))
);


--
-- Name: purchases; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.purchases (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    course_id uuid,
    amount_cents integer NOT NULL,
    currency text NOT NULL,
    provider text DEFAULT 'stub'::text NOT NULL,
    provider_ref text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    purchased_at timestamp with time zone DEFAULT now() NOT NULL,
    coupon_id uuid,
    discount_cents integer DEFAULT 0 NOT NULL,
    payment_ref text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    receipt_number text,
    product_type text DEFAULT 'course'::text NOT NULL,
    pack_id uuid,
    granted jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    refunded_at timestamp with time zone,
    country text,
    applied_ppp_percent smallint DEFAULT 0 NOT NULL,
    original_amount_cents integer,
    discount_type text,
    failure_reason text,
    CONSTRAINT course_purchases_amount_cents_check CHECK ((amount_cents >= 0)),
    CONSTRAINT course_purchases_discount_cents_check CHECK ((discount_cents >= 0)),
    CONSTRAINT course_purchases_provider_check CHECK ((provider = ANY (ARRAY['stub'::text, 'stripe'::text, 'razorpay'::text]))),
    CONSTRAINT course_purchases_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'completed'::text, 'failed'::text, 'refunding'::text, 'refunded'::text]))),
    CONSTRAINT purchases_applied_ppp_percent_check CHECK (((applied_ppp_percent >= 0) AND (applied_ppp_percent <= 100))),
    CONSTRAINT purchases_country_check CHECK ((country ~ '^[A-Z]{2}$'::text)),
    CONSTRAINT purchases_discount_type_check CHECK ((discount_type = ANY (ARRAY['coupon'::text, 'ppp'::text]))),
    CONSTRAINT purchases_original_amount_cents_check CHECK ((original_amount_cents >= 0))
);


--
-- Name: push_subscriptions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.push_subscriptions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    endpoint text NOT NULL,
    p256dh text NOT NULL,
    auth text NOT NULL,
    user_agent text DEFAULT ''::text NOT NULL,
    active boolean DEFAULT true NOT NULL,
    last_error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT push_subscriptions_auth_check CHECK ((length(auth) <= 100)),
    CONSTRAINT push_subscriptions_endpoint_check CHECK (((endpoint ~~ 'https://%'::text) AND (length(endpoint) <= 2048))),
    CONSTRAINT push_subscriptions_p256dh_check CHECK ((length(p256dh) <= 200)),
    CONSTRAINT push_subscriptions_user_agent_check CHECK ((length(user_agent) <= 500))
);


--
-- Name: question_categories; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.question_categories (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    parent_id uuid,
    name text NOT NULL,
    slug text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: question_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.question_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    question_id uuid NOT NULL,
    version integer NOT NULL,
    content jsonb NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: receipt_number_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.receipt_number_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.refresh_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    token_hash text NOT NULL,
    device_hint text,
    ip text,
    expires_at timestamp with time zone NOT NULL,
    revoked_at timestamp with time zone,
    rotated_at timestamp with time zone,
    family_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now()
);


--
-- Name: release_snapshots; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.release_snapshots (
    release_id uuid NOT NULL,
    item_id uuid NOT NULL,
    doc_version integer,
    status text NOT NULL
);


--
-- Name: releases; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.releases (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    version text NOT NULL,
    status text DEFAULT 'planned'::text NOT NULL,
    target_at timestamp with time zone,
    frozen_at timestamp with time zone,
    released_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT releases_check CHECK (((status = 'released'::text) = (released_at IS NOT NULL))),
    CONSTRAINT releases_check1 CHECK (((status = 'planned'::text) OR (frozen_at IS NOT NULL))),
    CONSTRAINT releases_status_check CHECK ((status = ANY (ARRAY['planned'::text, 'frozen'::text, 'released'::text]))),
    CONSTRAINT releases_version_check CHECK (((char_length(btrim(version)) >= 1) AND (char_length(btrim(version)) <= 40)))
);


--
-- Name: requirement_questions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.requirement_questions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    requirement_version integer NOT NULL,
    asked_by uuid,
    question text NOT NULL,
    answer text,
    answered_by uuid,
    answered_at timestamp with time zone,
    is_assumption boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT requirement_questions_answer_check CHECK (((answer IS NULL) OR (char_length(answer) <= 10000))),
    CONSTRAINT requirement_questions_check CHECK (((answer IS NULL) = (answered_at IS NULL))),
    CONSTRAINT requirement_questions_check1 CHECK (((NOT is_assumption) OR (answer IS NOT NULL))),
    CONSTRAINT requirement_questions_question_check CHECK (((char_length(btrim(question)) >= 5) AND (char_length(btrim(question)) <= 2000)))
);


--
-- Name: requirement_versions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.requirement_versions (
    project_id uuid NOT NULL,
    version integer NOT NULL,
    raw_requirement text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT requirement_versions_raw_requirement_check CHECK (((char_length(raw_requirement) >= 50) AND (char_length(raw_requirement) <= 20000))),
    CONSTRAINT requirement_versions_version_check CHECK ((version >= 1))
);


--
-- Name: revision_digests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.revision_digests (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid NOT NULL,
    digest_date date NOT NULL,
    cadences text[] NOT NULL,
    window_start timestamp with time zone NOT NULL,
    window_end timestamp with time zone NOT NULL,
    ai_status text NOT NULL,
    model text,
    input_tokens integer DEFAULT 0 NOT NULL,
    output_tokens integer DEFAULT 0 NOT NULL,
    cost_usd numeric(10,6) DEFAULT 0 NOT NULL,
    subject text NOT NULL,
    body text NOT NULL,
    email_job_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    recall_card_id uuid,
    CONSTRAINT revision_digests_ai_status_check CHECK ((ai_status = ANY (ARRAY['generated'::text, 'skipped_budget'::text, 'skipped_unavailable'::text, 'skipped_no_consent'::text, 'failed'::text]))),
    CONSTRAINT revision_digests_cadences_check CHECK ((cardinality(cadences) > 0))
);


--
-- Name: revision_plan_topics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.revision_plan_topics (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    revision_plan_id uuid NOT NULL,
    module_id uuid,
    title text NOT NULL,
    reason text NOT NULL,
    recommendation text NOT NULL,
    priority integer DEFAULT 3 NOT NULL,
    "position" integer DEFAULT 0 NOT NULL,
    CONSTRAINT revision_plan_topics_priority_check CHECK (((priority >= 1) AND (priority <= 5))),
    CONSTRAINT revision_plan_topics_title_check CHECK (((length(title) >= 1) AND (length(title) <= 200)))
);


--
-- Name: revision_plans; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.revision_plans (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    course_id uuid NOT NULL,
    org_id uuid NOT NULL,
    status text DEFAULT 'generating'::text NOT NULL,
    generation_error text,
    generated_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT revision_plans_status_check CHECK ((status = ANY (ARRAY['generating'::text, 'ready'::text, 'failed'::text])))
);


--
-- Name: reward_definitions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.reward_definitions (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    slug text NOT NULL,
    name text NOT NULL,
    description text NOT NULL,
    icon text NOT NULL,
    badge_tier text NOT NULL,
    xp_value integer DEFAULT 0 NOT NULL,
    trigger_event text NOT NULL,
    trigger_threshold integer DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT reward_definitions_badge_tier_check CHECK ((badge_tier = ANY (ARRAY['bronze'::text, 'silver'::text, 'gold'::text, 'platinum'::text])))
);


--
-- Name: scim_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scim_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    token_hash text NOT NULL,
    token_prefix text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_used_at timestamp with time zone,
    revoked_at timestamp with time zone
);


--
-- Name: session_credit_ledger; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.session_credit_ledger (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    delta integer NOT NULL,
    reason text NOT NULL,
    session_id uuid,
    purchase_id uuid,
    note text,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT session_credit_ledger_delta_chk CHECK ((delta <> 0)),
    CONSTRAINT session_credit_ledger_note_chk CHECK (((note IS NULL) OR (length(note) <= 500))),
    CONSTRAINT session_credit_ledger_reason_chk CHECK ((reason = ANY (ARRAY['purchase'::text, 'admin_grant'::text, 'admin_revoke'::text, 'booking'::text, 'cancellation_refund'::text, 'purchase_reversal'::text])))
);


--
-- Name: session_credit_packs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.session_credit_packs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    name text NOT NULL,
    description text,
    sessions integer NOT NULL,
    price_cents integer NOT NULL,
    currency text NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT session_credit_packs_desc_chk CHECK (((description IS NULL) OR (length(description) <= 1000))),
    CONSTRAINT session_credit_packs_name_chk CHECK (((length(name) >= 1) AND (length(name) <= 120))),
    CONSTRAINT session_credit_packs_price_chk CHECK ((price_cents >= 0)),
    CONSTRAINT session_credit_packs_sessions_chk CHECK (((sessions >= 1) AND (sessions <= 1000)))
);


--
-- Name: similarity_flags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.similarity_flags (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    fingerprint_id uuid NOT NULL,
    matched_fingerprint_ids uuid[] NOT NULL,
    score real NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    reviewed_by uuid,
    reviewed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT similarity_flags_score_check CHECK (((score > (0)::double precision) AND (score <= (1)::double precision))),
    CONSTRAINT similarity_flags_status_check CHECK ((status = ANY (ARRAY['open'::text, 'dismissed'::text, 'confirmed'::text])))
);


--
-- Name: skill_targets; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.skill_targets (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid,
    goal text NOT NULL,
    skill text NOT NULL,
    target_level smallint NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT skill_targets_goal_check CHECK ((goal ~ '^[a-z0-9_]{1,64}$'::text)),
    CONSTRAINT skill_targets_skill_check CHECK (((skill = lower(skill)) AND ((length(skill) >= 1) AND (length(skill) <= 100)))),
    CONSTRAINT skill_targets_target_level_check CHECK (((target_level >= 1) AND (target_level <= 4)))
);


--
-- Name: social_accounts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.social_accounts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    provider text NOT NULL,
    provider_uid text NOT NULL,
    email text,
    created_at timestamp with time zone DEFAULT now(),
    CONSTRAINT social_accounts_provider_check CHECK ((provider = ANY (ARRAY['google'::text, 'github'::text, 'microsoft'::text, 'linkedin'::text])))
);


--
-- Name: sprint_commitments; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sprint_commitments (
    sprint_id uuid NOT NULL,
    item_id uuid NOT NULL,
    committed_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: sprints; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sprints (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    status text DEFAULT 'planned'::text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT sprints_check CHECK (((ends_on > starts_on) AND ((ends_on - starts_on) <= 28))),
    CONSTRAINT sprints_name_check CHECK (((char_length(btrim(name)) >= 1) AND (char_length(btrim(name)) <= 80))),
    CONSTRAINT sprints_status_check CHECK ((status = ANY (ARRAY['planned'::text, 'active'::text, 'completed'::text])))
);


--
-- Name: srs_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.srs_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    question_id uuid,
    front text DEFAULT ''::text NOT NULL,
    back text DEFAULT ''::text NOT NULL,
    source_type text DEFAULT 'assessment'::text NOT NULL,
    interval_days integer DEFAULT 1 NOT NULL,
    repetitions integer DEFAULT 0 NOT NULL,
    ease_factor double precision DEFAULT 2.5 NOT NULL,
    last_reviewed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    annotation_id uuid,
    subject_type text DEFAULT 'card'::text NOT NULL,
    subject_id text,
    due_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT srs_items_subject_type_check CHECK ((subject_type = ANY (ARRAY['card'::text, 'problem'::text, 'point'::text])))
);


--
-- Name: standup_updates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.standup_updates (
    project_id uuid NOT NULL,
    user_id uuid NOT NULL,
    standup_on date NOT NULL,
    yesterday text NOT NULL,
    today text NOT NULL,
    blockers text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT standup_updates_blockers_check CHECK (((blockers IS NULL) OR (char_length(blockers) <= 2000))),
    CONSTRAINT standup_updates_today_check CHECK ((char_length(today) <= 2000)),
    CONSTRAINT standup_updates_yesterday_check CHECK ((char_length(yesterday) <= 2000))
);


--
-- Name: system_design_attempts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_design_attempts (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    module_id uuid NOT NULL,
    user_id uuid NOT NULL,
    attempt_number integer NOT NULL,
    scene jsonb DEFAULT '{"appState": {}, "elements": []}'::jsonb NOT NULL,
    feedback text,
    feedback_model text,
    feedback_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT system_design_attempts_attempt_number_check CHECK ((attempt_number >= 1))
);


--
-- Name: system_design_chat_messages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.system_design_chat_messages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    module_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text NOT NULL,
    content text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT system_design_chat_messages_content_check CHECK ((char_length(content) <= 4000)),
    CONSTRAINT system_design_chat_messages_role_check CHECK ((role = ANY (ARRAY['user'::text, 'assistant'::text])))
);


--
-- Name: task_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.task_links (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    source_task_id uuid NOT NULL,
    target_type text NOT NULL,
    target_id uuid NOT NULL,
    target_label text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT task_links_target_type_check CHECK ((target_type = ANY (ARRAY['task'::text, 'diary_entry'::text, 'journal_entry'::text, 'project'::text])))
);


--
-- Name: task_templates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.task_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    name text NOT NULL,
    fields jsonb DEFAULT '[]'::jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT task_templates_name_len_check CHECK (((char_length(name) >= 1) AND (char_length(name) <= 120)))
);


--
-- Name: tasks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tasks (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    title text NOT NULL,
    status text DEFAULT 'inbox'::text NOT NULL,
    duration_min integer,
    deadline date,
    category text,
    vague boolean DEFAULT false NOT NULL,
    chips jsonb DEFAULT '[]'::jsonb NOT NULL,
    task_trigger text,
    resume_note text,
    depends_on uuid[] DEFAULT '{}'::uuid[] NOT NULL,
    plan_position integer,
    pinned_until timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    touched_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    revived_at timestamp with time zone,
    decayed_at timestamp with time zone,
    scheduled_start timestamp with time zone,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    body text,
    urgency text,
    importance text,
    kind text DEFAULT 'todo'::text NOT NULL,
    source_entry_id uuid,
    source_section_id uuid,
    CONSTRAINT tasks_importance_check CHECK (((importance IS NULL) OR (importance = ANY (ARRAY['important'::text, 'not_important'::text])))),
    CONSTRAINT tasks_kind_check CHECK ((kind = ANY (ARRAY['todo'::text, 'buy'::text]))),
    CONSTRAINT tasks_status_check CHECK ((status = ANY (ARRAY['inbox'::text, 'planned'::text, 'active'::text, 'paused'::text, 'done'::text, 'decayed'::text]))),
    CONSTRAINT tasks_urgency_check CHECK (((urgency IS NULL) OR (urgency = ANY (ARRAY['urgent'::text, 'not_urgent'::text]))))
);


--
-- Name: test_templates; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.test_templates (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    name text NOT NULL,
    max_score numeric(9,2) NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT test_templates_max_score_check CHECK ((max_score > (0)::numeric))
);


--
-- Name: tutor_memory; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.tutor_memory (
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    summary text DEFAULT ''::text NOT NULL,
    weak_topics text[] DEFAULT '{}'::text[] NOT NULL,
    merged_until timestamp with time zone,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT tutor_memory_summary_check CHECK ((char_length(summary) <= 2000)),
    CONSTRAINT tutor_memory_weak_topics_check CHECK ((cardinality(weak_topics) <= 10))
);


--
-- Name: usage_counters; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.usage_counters (
    account_id uuid NOT NULL,
    feature_key text NOT NULL,
    period_start date NOT NULL,
    period_end date NOT NULL,
    used_count bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_achievements; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_achievements (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    reward_definition_id uuid NOT NULL,
    org_id uuid,
    earned_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_concept_state; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_concept_state (
    user_id uuid NOT NULL,
    concept_key text NOT NULL,
    point_key text NOT NULL,
    label text NOT NULL,
    cluster_key text NOT NULL,
    ref integer NOT NULL,
    level smallint DEFAULT 0 NOT NULL,
    status text DEFAULT 'new'::text NOT NULL,
    miss_streak integer DEFAULT 0 NOT NULL,
    hits integer DEFAULT 0 NOT NULL,
    misses integer DEFAULT 0 NOT NULL,
    last_err_type text,
    last_err_sig character varying(120),
    rollup character varying(200) DEFAULT ''::character varying NOT NULL,
    last_seen_at timestamp with time zone,
    version integer DEFAULT 1 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_concept_state_level_check CHECK (((level >= 0) AND (level <= 4))),
    CONSTRAINT user_concept_state_status_check CHECK ((status = ANY (ARRAY['new'::text, 'learning'::text, 'gap'::text, 'stuck'::text, 'taught'::text, 'fixed'::text, 'mastered'::text, 'known'::text, 'suppressed'::text])))
);


--
-- Name: user_feature_flags; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_feature_flags (
    org_id uuid NOT NULL,
    user_id uuid NOT NULL,
    feature_key text NOT NULL,
    enabled boolean NOT NULL,
    updated_by uuid NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_learning_patterns; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_learning_patterns (
    user_id uuid NOT NULL,
    patterns jsonb DEFAULT '{}'::jsonb NOT NULL,
    computed_at timestamp with time zone DEFAULT now() NOT NULL,
    notes jsonb DEFAULT '[]'::jsonb NOT NULL
);


--
-- Name: user_mfa; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_mfa (
    user_id uuid NOT NULL,
    secret_enc bytea NOT NULL,
    enabled_at timestamp with time zone,
    last_step bigint DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_mfa_recovery_codes; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_mfa_recovery_codes (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    code_hash text NOT NULL,
    used_at timestamp with time zone
);


--
-- Name: user_page_visits; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_page_visits (
    user_id uuid NOT NULL,
    path text NOT NULL,
    visit_count integer DEFAULT 0 NOT NULL,
    last_visited_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: user_path_preferences; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_path_preferences (
    user_id uuid NOT NULL,
    view text,
    group_by text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    index_view text,
    dismissed_notices text[] DEFAULT '{}'::text[] NOT NULL,
    show_buddies boolean,
    CONSTRAINT user_path_preferences_dismissed_notices_check CHECK ((cardinality(dismissed_notices) <= 20)),
    CONSTRAINT user_path_preferences_group_by_check CHECK ((group_by ~ '^(none|topic|difficulty|meta:[a-z][a-z0-9_]{0,31})$'::text)),
    CONSTRAINT user_path_preferences_index_view_check CHECK ((index_view = ANY (ARRAY['cards'::text, 'sheet'::text]))),
    CONSTRAINT user_path_preferences_view_check CHECK ((view = ANY (ARRAY['list'::text, 'table'::text])))
);


--
-- Name: user_paths; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_paths (
    user_id uuid NOT NULL,
    path_id uuid NOT NULL,
    role text DEFAULT 'subscriber'::text NOT NULL,
    added_at timestamp with time zone DEFAULT now() NOT NULL,
    revision_intervals integer[],
    started_on date,
    remind_time time without time zone,
    current_day_offset integer DEFAULT 0 NOT NULL,
    current_day_since date,
    goal_date date,
    importance smallint DEFAULT 2 NOT NULL,
    CONSTRAINT user_paths_current_day_offset_check CHECK (((current_day_offset >= 0) AND (current_day_offset <= 1096))),
    CONSTRAINT user_paths_importance_check CHECK (((importance >= 1) AND (importance <= 3))),
    CONSTRAINT user_paths_revision_intervals_check CHECK (((cardinality(revision_intervals) >= 1) AND (cardinality(revision_intervals) <= 10) AND (1 <= ALL (revision_intervals)) AND (365 >= ALL (revision_intervals)))),
    CONSTRAINT user_paths_role_check CHECK ((role = ANY (ARRAY['owner'::text, 'subscriber'::text])))
);


--
-- Name: user_privacy_settings; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_privacy_settings (
    user_id uuid NOT NULL,
    ai_consent_at timestamp with time zone,
    nominee_name text,
    nominee_relationship text,
    nominee_contact text,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT user_privacy_settings_nominee_all_or_none CHECK ((((nominee_name IS NULL) AND (nominee_relationship IS NULL) AND (nominee_contact IS NULL)) OR ((nominee_name IS NOT NULL) AND (nominee_relationship IS NOT NULL) AND (nominee_contact IS NOT NULL))))
);


--
-- Name: user_problem_progress; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_problem_progress (
    user_id uuid NOT NULL,
    topic_tag text NOT NULL,
    status text DEFAULT 'todo'::text NOT NULL,
    solved_at timestamp with time zone,
    notes jsonb DEFAULT '{}'::jsonb NOT NULL,
    is_starred boolean DEFAULT false NOT NULL,
    no_revision boolean DEFAULT false NOT NULL,
    CONSTRAINT user_problem_progress_status_check CHECK ((status = ANY (ARRAY['todo'::text, 'done'::text, 'revisit'::text])))
);


--
-- Name: user_profiles; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_profiles (
    user_id uuid NOT NULL,
    timeline text,
    experience_level text,
    role_intent text,
    completed_at timestamp with time zone,
    learning_goal text,
    job_title text,
    topics_interest text[],
    weekly_time_commitment text,
    skill_level text,
    industry text,
    career_goal text,
    ui_theme text DEFAULT 'system'::text,
    language text DEFAULT 'en'::text,
    timezone text,
    weekly_goal_hrs smallint,
    notifications jsonb DEFAULT '{}'::jsonb,
    meta jsonb DEFAULT '{}'::jsonb,
    display_name text,
    bio text,
    profile_slug text,
    public_enabled boolean DEFAULT false NOT NULL,
    show_skills boolean DEFAULT true NOT NULL,
    show_achievements boolean DEFAULT true NOT NULL,
    show_certificates boolean DEFAULT true NOT NULL,
    show_activity boolean DEFAULT true NOT NULL,
    "current_role" text,
    years_of_experience smallint,
    preferred_learning_style text,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    mentor_verified boolean DEFAULT false NOT NULL,
    mentor_verified_at timestamp with time zone,
    mentor_verified_by uuid,
    linkedin_url text,
    github_url text,
    portfolio_url text,
    whatnow_energy text,
    skills jsonb DEFAULT '[]'::jsonb NOT NULL,
    default_landing_page text,
    last_page text,
    ui_prefs jsonb DEFAULT '{}'::jsonb NOT NULL,
    learning jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT user_profiles_bio_check CHECK ((char_length(bio) <= 500)),
    CONSTRAINT user_profiles_default_landing_page_check CHECK ((default_landing_page = ANY (ARRAY['/dashboard'::text, '/learn'::text, '/calendar'::text, '/mistakes'::text, '/last-visited'::text]))),
    CONSTRAINT user_profiles_last_page_check CHECK (((last_page IS NULL) OR ((last_page ~~ '/%'::text) AND (last_page !~~ '//%'::text) AND (length(last_page) <= 512)))),
    CONSTRAINT user_profiles_preferred_learning_style_check CHECK ((preferred_learning_style = ANY (ARRAY['video'::text, 'reading'::text, 'hands_on'::text, 'mixed'::text]))),
    CONSTRAINT user_profiles_ui_theme_check CHECK ((ui_theme = ANY (ARRAY['light'::text, 'dark'::text, 'system'::text]))),
    CONSTRAINT user_profiles_years_of_experience_check CHECK (((years_of_experience >= 0) AND (years_of_experience <= 50)))
);


--
-- Name: user_stats; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.user_stats (
    user_id uuid NOT NULL,
    courses_enrolled integer DEFAULT 0 NOT NULL,
    courses_completed integer DEFAULT 0 NOT NULL,
    current_streak_days integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now(),
    total_xp integer DEFAULT 0 NOT NULL,
    xp_level integer DEFAULT 1 NOT NULL,
    xp_level_name text DEFAULT 'Apprentice'::text NOT NULL,
    last_active_date date
);


--
-- Name: webauthn_credentials; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.webauthn_credentials (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    credential_id bytea NOT NULL,
    public_key bytea NOT NULL,
    attestation_type text DEFAULT 'none'::text NOT NULL,
    transports text[] DEFAULT '{}'::text[] NOT NULL,
    aaguid bytea DEFAULT '\x'::bytea NOT NULL,
    sign_count bigint DEFAULT 0 NOT NULL,
    clone_warning boolean DEFAULT false NOT NULL,
    backup_eligible boolean DEFAULT false NOT NULL,
    backup_state boolean DEFAULT false NOT NULL,
    nickname text DEFAULT 'Passkey'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    last_used_at timestamp with time zone
);


--
-- Name: whats_new_entries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.whats_new_entries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    icon text DEFAULT 'sparkles'::text NOT NULL,
    cta_label text NOT NULL,
    cta_href text NOT NULL,
    published boolean DEFAULT true NOT NULL,
    published_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by uuid,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT whats_new_entries_cta_label_len_check CHECK (((char_length(cta_label) >= 1) AND (char_length(cta_label) <= 40))),
    CONSTRAINT whats_new_entries_description_len_check CHECK (((char_length(description) >= 1) AND (char_length(description) <= 500))),
    CONSTRAINT whats_new_entries_icon_check CHECK ((icon = ANY (ARRAY['sparkles'::text, 'book-open-check'::text, 'list-checks'::text, 'shield-check'::text, 'rocket'::text, 'megaphone'::text, 'zap'::text, 'star'::text]))),
    CONSTRAINT whats_new_entries_title_len_check CHECK (((char_length(title) >= 1) AND (char_length(title) <= 120)))
);


--
-- Name: wiki_pages; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.wiki_pages (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    space_id uuid,
    parent_id uuid,
    title text NOT NULL,
    slug text NOT NULL,
    content jsonb DEFAULT '{}'::jsonb NOT NULL,
    search_text text DEFAULT ''::text NOT NULL,
    order_index integer DEFAULT 0 NOT NULL,
    status text DEFAULT 'draft'::text NOT NULL,
    emoji text,
    version integer DEFAULT 1 NOT NULL,
    created_by uuid NOT NULL,
    updated_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    deleted_at timestamp with time zone,
    search_vector tsvector GENERATED ALWAYS AS (to_tsvector('english'::regconfig, ((title || ' '::text) || search_text))) STORED,
    is_template boolean DEFAULT false NOT NULL,
    okf_metadata jsonb,
    org_id uuid,
    CONSTRAINT wiki_pages_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'published'::text]))),
    CONSTRAINT wiki_pages_template_org_check CHECK (((NOT (is_template AND (space_id IS NULL))) OR (org_id IS NOT NULL)))
);


--
-- Name: wiki_spaces; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.wiki_spaces (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    course_id uuid,
    name text NOT NULL,
    slug text NOT NULL,
    description text,
    icon text,
    visibility text DEFAULT 'members'::text NOT NULL,
    created_by uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    project_id uuid,
    CONSTRAINT wiki_spaces_visibility_check CHECK ((visibility = ANY (ARRAY['members'::text, 'public'::text])))
);


--
-- Name: work_item_assignees; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_assignees (
    item_id uuid NOT NULL,
    user_id uuid NOT NULL,
    role text NOT NULL,
    assigned_by uuid,
    assigned_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT work_item_assignees_role_check CHECK ((role = ANY (ARRAY['owner'::text, 'developer'::text, 'reviewer'::text, 'tester'::text])))
);


--
-- Name: work_item_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_events (
    id bigint NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    actor_id uuid,
    source text DEFAULT 'user'::text NOT NULL,
    kind text NOT NULL,
    field text,
    from_value text,
    to_value text,
    reason text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT work_item_events_field_check CHECK (((field IS NULL) OR (char_length(field) <= 60))),
    CONSTRAINT work_item_events_from_value_check CHECK (((from_value IS NULL) OR (char_length(from_value) <= 1000))),
    CONSTRAINT work_item_events_kind_check CHECK ((kind = ANY (ARRAY['create'::text, 'status'::text, 'field'::text, 'assign'::text, 'unassign'::text, 'link'::text, 'unlink'::text, 'parent'::text, 'severity'::text, 'doc'::text, 'review'::text, 'sprint'::text, 'release'::text, 'archive'::text]))),
    CONSTRAINT work_item_events_reason_check CHECK (((reason IS NULL) OR (char_length(reason) <= 2000))),
    CONSTRAINT work_item_events_source_check CHECK ((source = ANY (ARRAY['user'::text, 'gitlab'::text, 'system'::text]))),
    CONSTRAINT work_item_events_to_value_check CHECK (((to_value IS NULL) OR (char_length(to_value) <= 1000)))
);


--
-- Name: work_item_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.work_item_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.work_item_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: work_item_gitlab; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_gitlab (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    kind text NOT NULL,
    gitlab_ref text NOT NULL,
    merge_request_id uuid,
    sync_status text DEFAULT 'synced'::text NOT NULL,
    first_seen_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT work_item_gitlab_check CHECK (((kind = 'mr'::text) OR (merge_request_id IS NULL))),
    CONSTRAINT work_item_gitlab_gitlab_ref_check CHECK (((char_length(gitlab_ref) >= 1) AND (char_length(gitlab_ref) <= 255))),
    CONSTRAINT work_item_gitlab_kind_check CHECK ((kind = ANY (ARRAY['branch'::text, 'mr'::text, 'commit'::text]))),
    CONSTRAINT work_item_gitlab_sync_status_check CHECK ((sync_status = ANY (ARRAY['synced'::text, 'pending'::text, 'failed'::text])))
);


--
-- Name: work_item_links; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_links (
    project_id uuid NOT NULL,
    from_id uuid NOT NULL,
    to_id uuid NOT NULL,
    kind text NOT NULL,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT work_item_links_check CHECK ((from_id <> to_id)),
    CONSTRAINT work_item_links_kind_check CHECK ((kind = ANY (ARRAY['blocks'::text, 'relates'::text, 'duplicates'::text])))
);


--
-- Name: work_item_reviews; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_reviews (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    reviewer_id uuid,
    target text NOT NULL,
    verdict text NOT NULL,
    comment text,
    wiki_version integer,
    merge_request_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT work_item_reviews_check CHECK (((target = 'doc'::text) = (wiki_version IS NOT NULL))),
    CONSTRAINT work_item_reviews_check1 CHECK (((target = 'code'::text) OR (merge_request_id IS NULL))),
    CONSTRAINT work_item_reviews_check2 CHECK (((verdict <> 'changes_requested'::text) OR (comment IS NOT NULL))),
    CONSTRAINT work_item_reviews_comment_check CHECK (((comment IS NULL) OR (char_length(comment) <= 10000))),
    CONSTRAINT work_item_reviews_target_check CHECK ((target = ANY (ARRAY['doc'::text, 'code'::text]))),
    CONSTRAINT work_item_reviews_verdict_check CHECK ((verdict = ANY (ARRAY['approved'::text, 'changes_requested'::text, 'commented'::text]))),
    CONSTRAINT work_item_reviews_wiki_version_check CHECK (((wiki_version IS NULL) OR (wiki_version >= 1)))
);


--
-- Name: work_item_time_logs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_item_time_logs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    item_id uuid NOT NULL,
    user_id uuid,
    minutes integer NOT NULL,
    note text,
    logged_on date NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT work_item_time_logs_minutes_check CHECK (((minutes >= 1) AND (minutes <= 720))),
    CONSTRAINT work_item_time_logs_note_check CHECK (((note IS NULL) OR (char_length(note) <= 1000)))
);


--
-- Name: work_items; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.work_items (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    project_id uuid NOT NULL,
    key_num integer NOT NULL,
    type text NOT NULL,
    parent_id uuid,
    epic_id uuid,
    feature_id uuid,
    track_id uuid,
    title text NOT NULL,
    description text,
    status text DEFAULT 'todo'::text NOT NULL,
    priority text DEFAULT 'medium'::text NOT NULL,
    severity text,
    is_regression boolean DEFAULT false NOT NULL,
    estimate_minutes integer,
    doc_wiki_page_id uuid,
    doc_status text,
    approved_doc_version integer,
    spec_changed_at timestamp with time zone,
    blocked_reason text,
    reopen_count integer DEFAULT 0 NOT NULL,
    version integer DEFAULT 1 NOT NULL,
    due_at timestamp with time zone,
    created_by uuid,
    archived_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    release_id uuid,
    sprint_id uuid,
    CONSTRAINT work_items_approved_doc_version_check CHECK (((approved_doc_version IS NULL) OR (approved_doc_version >= 1))),
    CONSTRAINT work_items_blocked_reason_check CHECK (((blocked_reason IS NULL) OR (char_length(blocked_reason) <= 2000))),
    CONSTRAINT work_items_check CHECK (((parent_id IS NULL) OR (parent_id <> id))),
    CONSTRAINT work_items_check1 CHECK (((type <> 'epic'::text) OR ((parent_id IS NULL) AND (epic_id IS NULL) AND (feature_id IS NULL)))),
    CONSTRAINT work_items_check2 CHECK (((type <> 'feature'::text) OR (feature_id IS NULL))),
    CONSTRAINT work_items_check3 CHECK (((type <> 'subtask'::text) OR (parent_id IS NOT NULL))),
    CONSTRAINT work_items_check4 CHECK ((((type = ANY (ARRAY['epic'::text, 'feature'::text])) AND (status = ANY (ARRAY['todo'::text, 'in_progress'::text, 'done'::text, 'wont_do'::text]))) OR ((type <> ALL (ARRAY['epic'::text, 'feature'::text])) AND (status = ANY (ARRAY['todo'::text, 'in_progress'::text, 'in_review'::text, 'testing'::text, 'done'::text, 'blocked'::text, 'reopened'::text, 'wont_do'::text]))))),
    CONSTRAINT work_items_check5 CHECK (((type = 'bug'::text) OR ((severity IS NULL) AND (NOT is_regression)))),
    CONSTRAINT work_items_check6 CHECK (((type = 'feature'::text) OR ((doc_wiki_page_id IS NULL) AND (doc_status IS NULL) AND (approved_doc_version IS NULL)))),
    CONSTRAINT work_items_check7 CHECK (((doc_wiki_page_id IS NULL) = (doc_status IS NULL))),
    CONSTRAINT work_items_check8 CHECK (((status = 'blocked'::text) OR (blocked_reason IS NULL))),
    CONSTRAINT work_items_description_check CHECK (((description IS NULL) OR (char_length(description) <= 50000))),
    CONSTRAINT work_items_doc_status_check CHECK ((doc_status = ANY (ARRAY['draft'::text, 'in_review'::text, 'changes_requested'::text, 'approved'::text]))),
    CONSTRAINT work_items_estimate_minutes_check CHECK (((estimate_minutes IS NULL) OR ((estimate_minutes >= 1) AND (estimate_minutes <= 100000)))),
    CONSTRAINT work_items_key_num_check CHECK ((key_num > 0)),
    CONSTRAINT work_items_priority_check CHECK ((priority = ANY (ARRAY['low'::text, 'medium'::text, 'high'::text, 'urgent'::text]))),
    CONSTRAINT work_items_reopen_count_check CHECK ((reopen_count >= 0)),
    CONSTRAINT work_items_severity_check CHECK ((severity = ANY (ARRAY['S1'::text, 'S2'::text, 'S3'::text, 'S4'::text]))),
    CONSTRAINT work_items_title_check CHECK (((char_length(btrim(title)) >= 1) AND (char_length(btrim(title)) <= 300))),
    CONSTRAINT work_items_type_check CHECK ((type = ANY (ARRAY['epic'::text, 'feature'::text, 'task'::text, 'bug'::text, 'subtask'::text]))),
    CONSTRAINT work_items_version_check CHECK ((version >= 1))
);


--
-- Name: workspace_ai_cache; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.workspace_ai_cache (
    project_id uuid NOT NULL,
    kind text NOT NULL,
    cache_key text NOT NULL,
    output jsonb NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workspace_ai_cache_cache_key_check CHECK (((char_length(cache_key) >= 1) AND (char_length(cache_key) <= 200))),
    CONSTRAINT workspace_ai_cache_kind_check CHECK ((kind = ANY (ARRAY['requirement_gaps'::text, 'epic_suggestions'::text, 'task_breakdown'::text, 'change_impact'::text, 'weekly_summary'::text, 'late_explanation'::text, 'release_notes'::text])))
);


--
-- Name: workspace_digests; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.workspace_digests (
    project_id uuid NOT NULL,
    digest_date date NOT NULL,
    health_color text NOT NULL,
    sent_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT workspace_digests_health_color_check CHECK ((health_color = ANY (ARRAY['green'::text, 'yellow'::text, 'red'::text])))
);


--
-- Name: workspace_projects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.workspace_projects (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    org_id uuid NOT NULL,
    title text NOT NULL,
    requirement text NOT NULL,
    requirement_version integer DEFAULT 1 NOT NULL,
    skills text[] DEFAULT '{}'::text[] NOT NULL,
    team_size_min integer NOT NULL,
    team_size_max integer NOT NULL,
    interest_deadline timestamp with time zone,
    key_prefix text NOT NULL,
    project_status text DEFAULT 'draft'::text NOT NULL,
    brief_status text DEFAULT 'raw'::text NOT NULL,
    share_token text NOT NULL,
    share_token_rotated_at timestamp with time zone,
    accepting_interests boolean DEFAULT true NOT NULL,
    brief_wiki_page_id uuid,
    team_id uuid,
    gitlab_enabled boolean DEFAULT true NOT NULL,
    sprints_enabled boolean DEFAULT false NOT NULL,
    wip_limit integer DEFAULT 3 NOT NULL,
    item_seq integer DEFAULT 0 NOT NULL,
    health_thresholds jsonb DEFAULT '{"s1_open_hours": 24, "blocked_red_pct": 25, "forecast_red_pct": 20, "review_wait_days": 3, "reopen_yellow_pct": 20}'::jsonb NOT NULL,
    activated_at timestamp with time zone,
    brief_agreed_at timestamp with time zone,
    completed_at timestamp with time zone,
    feedback_closes_at timestamp with time zone,
    created_by uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    assignment_id uuid,
    CONSTRAINT workspace_projects_brief_status_check CHECK ((brief_status = ANY (ARRAY['raw'::text, 'clarifying'::text, 'agreed'::text]))),
    CONSTRAINT workspace_projects_check CHECK ((team_size_min <= team_size_max)),
    CONSTRAINT workspace_projects_check1 CHECK ((((project_status = 'completed'::text) = (completed_at IS NOT NULL)) OR (project_status = 'archived'::text))),
    CONSTRAINT workspace_projects_item_seq_check CHECK ((item_seq >= 0)),
    CONSTRAINT workspace_projects_key_prefix_check CHECK ((key_prefix ~ '^[A-Z]{2,6}$'::text)),
    CONSTRAINT workspace_projects_project_status_check CHECK ((project_status = ANY (ARRAY['draft'::text, 'recruiting'::text, 'active'::text, 'paused'::text, 'completed'::text, 'cancelled'::text, 'archived'::text]))),
    CONSTRAINT workspace_projects_requirement_check CHECK (((char_length(requirement) >= 50) AND (char_length(requirement) <= 20000))),
    CONSTRAINT workspace_projects_requirement_version_check CHECK ((requirement_version >= 1)),
    CONSTRAINT workspace_projects_share_token_check CHECK (((char_length(share_token) >= 22) AND (char_length(share_token) <= 64))),
    CONSTRAINT workspace_projects_skills_check CHECK ((cardinality(skills) <= 30)),
    CONSTRAINT workspace_projects_team_size_max_check CHECK ((team_size_max <= 50)),
    CONSTRAINT workspace_projects_team_size_min_check CHECK ((team_size_min >= 2)),
    CONSTRAINT workspace_projects_title_check CHECK (((char_length(btrim(title)) >= 3) AND (char_length(btrim(title)) <= 200))),
    CONSTRAINT workspace_projects_wip_limit_check CHECK (((wip_limit >= 1) AND (wip_limit <= 50)))
);


--
-- Name: xp_events; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.xp_events (
    id bigint NOT NULL,
    user_id uuid NOT NULL,
    org_id uuid,
    group_id uuid,
    course_id uuid,
    xp_amount integer NOT NULL,
    reason text NOT NULL,
    reference_id uuid,
    reference_type text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    ref_key text
);


--
-- Name: TABLE xp_events; Type: COMMENT; Schema: public; Owner: -
--

COMMENT ON TABLE public.xp_events IS 'Partitioning candidate — monthly range on created_at.';


--
-- Name: xp_events_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

ALTER TABLE public.xp_events ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.xp_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);


--
-- Name: auth_events id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_events ALTER COLUMN id SET DEFAULT nextval('public.auth_events_id_seq'::regclass);


--
-- Name: notebook_undo id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notebook_undo ALTER COLUMN id SET DEFAULT nextval('public.notebook_undo_id_seq'::regclass);


--
-- Data for Name: access_requests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: account_tier_changes; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: ai_org_budgets; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: ai_org_month_spend; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: ai_usage_daily; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: ai_usage_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: assessment_attempts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: assessment_questions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: assessments; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: attempt_answers; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: attempt_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: audit_logs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: auth_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: auth_tokens; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: backup_runs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: brief_approvals; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: calendar_event_attendees; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: calendar_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: captures; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: certificates; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: change_requests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: code_fingerprints; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coding_problem_bookmarks; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coding_problem_submissions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coding_problems; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coding_submissions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: comments; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: completions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: concept_attempts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: concept_links; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: concept_sections; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_assignments; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_blob_refs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_blobs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_embeddings; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_reactions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_release_approval_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_release_approvals; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_releases; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_reports; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_verify_jobs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: content_versions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: contest_participants; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: contest_problems; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: contest_results; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: contest_submissions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: contests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: conversations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coupon_courses; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coupon_redemptions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: coupons; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_assets; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_bundle_items; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_bundles; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_faqs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_geo_rules; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_modules; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_revision_content; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: course_sections; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: courses; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: device_accounts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: email_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: email_log; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: email_suppressions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: enrollments; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: entries; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: feature_config_versions; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.feature_config_versions VALUES
	('global', '00000000-0000-0000-0000-000000000000', 25);


--
-- Data for Name: feature_group_features; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.feature_group_features VALUES
	('dev', 'captures', 0),
	('dev', 'practice_ai', 0);


--
-- Data for Name: feature_group_members; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: feature_groups; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.feature_groups VALUES
	('dev', 'Developers', 'Features still being built or tested', '2026-12-17 09:16:17.017867+00');


--
-- Data for Name: feedback; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: focus_wall_categories; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: focus_wall_notes; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_commit_files; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_commits; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_connections; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_installations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_merge_requests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_objects; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: gitlab_webhook_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: group_invitations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: group_member_details; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: group_members; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: group_messages; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: group_waitlist; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: groups; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: habits; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: highlight_explanations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: idempotency_keys; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: impersonation_sessions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_evaluations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_exp_entries; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_exp_posts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_exp_qna; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_exp_qna_progress; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_prep_plans; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_prep_rounds; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: interview_skill_scores; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: job_runs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: jobs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: jti_blocklist; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_abuse_flags; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_activity_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_ai_drafts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_ai_interactions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_block_usages; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_block_versions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_blocks; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_build_variants; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_builds; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_capacity_rejections; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_catalog_meta; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_definitions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_image_warmup_stats; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_recipes; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_sessions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_task_completions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_task_version_items; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_task_versions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_tasks; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_usage_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_warm_containers; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: lab_warm_pool_decisions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: learning_annotations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: learning_jd_analyses; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: learning_jd_questions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: learning_question_attempts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: learning_questions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: leetcode_accounts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: legal_acceptances; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: mcp_clients; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: mcp_connections; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: meeting_attendance; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: mentor_availability_exceptions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: mentor_availability_rules; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: mentor_sessions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: messages; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: module_progress; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: module_translations; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: notebook_undo; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: notifications; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: onboarding_progress; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: onboarding_steps; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: ops_alert_rules; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.ops_alert_rules VALUES
	('*', 'normal', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('email.send', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('invite.bulk', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('payments.reconcile', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('retention.purge', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('gitlab.token_refresh', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('lab.recipe_build', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00'),
	('lab.recipe_verify', 'high', 15, 10, 10, true, '2026-10-09 11:19:37.977255+00');


--
-- Data for Name: org_auth_config; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.org_auth_config VALUES
	('00000000-0000-0000-0000-000000000001', true, true, true, false, false, false, NULL, NULL, NULL, NULL, false, NULL, '{}', '{}', '2026-07-10 02:05:35.851242+00', NULL, false, 7, NULL, NULL, NULL, '{}');


--
-- Data for Name: org_change_requests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_course_pins; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_data_exports; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_domains; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_feature_flags; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_invites; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_members; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_retention; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: org_settings; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.org_settings VALUES
	('00000000-0000-0000-0000-000000000001', '{"sso_enabled": false, "oidc_client_id": null, "oidc_issuer_url": null, "saml_metadata_xml": null}', '{}', '{}', '{}', '{}', '{}', '2026-07-10 02:05:35.851242+00', 'required', '{}');


--
-- Data for Name: organizations; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.organizations VALUES
	('00000000-0000-0000-0000-000000000001', 'default', 'MindForge', 'active', NULL, NULL, NULL, 0, 4, NULL, '2026-07-10 02:05:35.847741+00', '2026-07-10 02:05:35.847741+00', '2026-07-10 02:05:35.847741+00', NULL, 'org_starter', NULL, NULL, NULL, NULL);


--
-- Data for Name: path_buddies; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: path_buddy_links; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: path_item_acks; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: path_items; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.path_items VALUES
	('a8104228-0c41-4f67-8f90-ac82d1f6a29b', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Contains Duplicate', 'contains-duplicate', 'Arrays & Hashing', 'easy', 'https://leetcode.com/problems/contains-duplicate/', 1, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('986bf8e0-802f-45aa-9614-d1a616e3d593', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Valid Anagram', 'valid-anagram', 'Arrays & Hashing', 'easy', 'https://leetcode.com/problems/valid-anagram/', 2, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0ccae9e8-2669-4ed1-896c-02fb5fd4bdd1', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Two Sum', 'two-sum', 'Arrays & Hashing', 'easy', 'https://leetcode.com/problems/two-sum/', 3, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ba78feee-65bc-4e2a-9c79-3b4b5e0255e3', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Group Anagrams', 'group-anagrams', 'Arrays & Hashing', 'medium', 'https://leetcode.com/problems/group-anagrams/', 4, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('537cb085-527e-4f00-930d-44429637ec09', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Top K Frequent Elements', 'top-k-frequent-elements', 'Arrays & Hashing', 'medium', 'https://leetcode.com/problems/top-k-frequent-elements/', 5, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b897642b-0246-456a-ad7e-ead320479359', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Product of Array Except Self', 'product-of-array-except-self', 'Arrays & Hashing', 'medium', 'https://leetcode.com/problems/product-of-array-except-self/', 6, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('480e14c7-c556-4e5b-9f5f-24be29773c4c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Valid Sudoku', 'valid-sudoku', 'Arrays & Hashing', 'medium', 'https://leetcode.com/problems/valid-sudoku/', 7, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ac760520-8b20-406b-be1a-dfedde375696', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Consecutive Sequence', 'longest-consecutive-sequence', 'Arrays & Hashing', 'medium', 'https://leetcode.com/problems/longest-consecutive-sequence/', 8, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6ce72c08-80fd-4dff-b8e9-dd0b807235ac', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Valid Palindrome', 'valid-palindrome', 'Two Pointers', 'easy', 'https://leetcode.com/problems/valid-palindrome/', 9, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9a022dec-0911-49cd-9461-0958408b23c4', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Two Sum II - Input Array Is Sorted', 'two-sum-ii-input-array-is-sorted', 'Two Pointers', 'medium', 'https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/', 10, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('94814afb-4021-467c-94df-61433f3f3b0d', '20b37334-c88c-45c6-b898-ec5d23e37474', '3Sum', '3sum', 'Two Pointers', 'medium', 'https://leetcode.com/problems/3sum/', 11, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('694e327b-f057-47a2-8fcd-c3a5aa159e89', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Container With Most Water', 'container-with-most-water', 'Two Pointers', 'medium', 'https://leetcode.com/problems/container-with-most-water/', 12, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7f0a0a4f-d344-4052-a06d-7b25d8631e74', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Trapping Rain Water', 'trapping-rain-water', 'Two Pointers', 'hard', 'https://leetcode.com/problems/trapping-rain-water/', 13, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('cd95cc0e-ab49-4d1b-9175-9aea4d29c688', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Best Time to Buy and Sell Stock', 'best-time-to-buy-and-sell-stock', 'Sliding Window', 'easy', 'https://leetcode.com/problems/best-time-to-buy-and-sell-stock/', 14, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('991572da-4b46-4854-9476-b7903334a4c1', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Substring Without Repeating Characters', 'longest-substring-without-repeating-characters', 'Sliding Window', 'medium', 'https://leetcode.com/problems/longest-substring-without-repeating-characters/', 15, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('14aa5d24-1dd2-44d7-91be-03421aeab0d7', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Repeating Character Replacement', 'longest-repeating-character-replacement', 'Sliding Window', 'medium', 'https://leetcode.com/problems/longest-repeating-character-replacement/', 16, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5648c9a6-6d3e-463e-80e6-a0cf2c742501', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Permutation in String', 'permutation-in-string', 'Sliding Window', 'medium', 'https://leetcode.com/problems/permutation-in-string/', 17, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1dc4e929-542e-4f5f-955f-05592a02afb4', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Minimum Window Substring', 'minimum-window-substring', 'Sliding Window', 'hard', 'https://leetcode.com/problems/minimum-window-substring/', 18, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('01aa3321-3cdb-48c9-a857-89b43ddfc93c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Sliding Window Maximum', 'sliding-window-maximum', 'Sliding Window', 'hard', 'https://leetcode.com/problems/sliding-window-maximum/', 19, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('172ab3eb-d23c-41a9-9c7d-3f5b30384fc9', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Valid Parentheses', 'valid-parentheses', 'Stack', 'easy', 'https://leetcode.com/problems/valid-parentheses/', 20, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b97920b6-994b-4201-9257-76528da41090', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Min Stack', 'min-stack', 'Stack', 'medium', 'https://leetcode.com/problems/min-stack/', 21, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('34464efb-558e-4ee0-89b6-906a78c77b48', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Evaluate Reverse Polish Notation', 'evaluate-reverse-polish-notation', 'Stack', 'medium', 'https://leetcode.com/problems/evaluate-reverse-polish-notation/', 22, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f82b022a-40b4-4cd1-b231-cb86f658fc3c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Generate Parentheses', 'generate-parentheses', 'Stack', 'medium', 'https://leetcode.com/problems/generate-parentheses/', 23, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4eafe992-6a7d-473c-9a55-d80cde3ff4e6', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Daily Temperatures', 'daily-temperatures', 'Stack', 'medium', 'https://leetcode.com/problems/daily-temperatures/', 24, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d45cbeda-8fae-4b89-a5ee-f08609831129', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Car Fleet', 'car-fleet', 'Stack', 'medium', 'https://leetcode.com/problems/car-fleet/', 25, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('64bf87ad-d7b1-4257-b05d-1019558faf80', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Largest Rectangle in Histogram', 'largest-rectangle-in-histogram', 'Stack', 'hard', 'https://leetcode.com/problems/largest-rectangle-in-histogram/', 26, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('868f8d0b-fc48-49f0-8ea3-2a18f065221f', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Binary Search', 'binary-search', 'Binary Search', 'easy', 'https://leetcode.com/problems/binary-search/', 27, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9e7bf7b8-fdf8-4b2f-b116-be176733a873', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Search a 2D Matrix', 'search-a-2d-matrix', 'Binary Search', 'medium', 'https://leetcode.com/problems/search-a-2d-matrix/', 28, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0e34bf33-6c44-40c9-859f-a2457b727f79', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Koko Eating Bananas', 'koko-eating-bananas', 'Binary Search', 'medium', 'https://leetcode.com/problems/koko-eating-bananas/', 29, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9725214d-9cba-48cb-9d14-01a36921128e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Find Minimum in Rotated Sorted Array', 'find-minimum-in-rotated-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/', 30, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c1b6e40f-3d9c-42cb-adfa-2b12ad52063f', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Search in Rotated Sorted Array', 'search-in-rotated-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/search-in-rotated-sorted-array/', 31, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f8700c51-b638-415e-becc-fd946908cd64', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Time Based Key-Value Store', 'time-based-key-value-store', 'Binary Search', 'medium', 'https://leetcode.com/problems/time-based-key-value-store/', 32, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('70d54744-ff88-42ff-a731-b90da5f471e0', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Median of Two Sorted Arrays', 'median-of-two-sorted-arrays', 'Binary Search', 'hard', 'https://leetcode.com/problems/median-of-two-sorted-arrays/', 33, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('de776f7c-5fb4-4796-ad93-db5343d4a966', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Reverse Linked List', 'reverse-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/reverse-linked-list/', 34, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d17b3a91-8d37-4837-9b27-a14be8e18bb5', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Merge Two Sorted Lists', 'merge-two-sorted-lists', 'Linked List', 'easy', 'https://leetcode.com/problems/merge-two-sorted-lists/', 35, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bd97b32a-c95b-451f-8e85-62d252ca63da', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Reorder List', 'reorder-list', 'Linked List', 'medium', 'https://leetcode.com/problems/reorder-list/', 36, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('62e24ffe-9710-4b4e-852c-a27a97ce613a', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Remove Nth Node From End of List', 'remove-nth-node-from-end-of-list', 'Linked List', 'medium', 'https://leetcode.com/problems/remove-nth-node-from-end-of-list/', 37, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('785a2498-fad3-4678-b54e-275d7480e5a8', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Copy List with Random Pointer', 'copy-list-with-random-pointer', 'Linked List', 'medium', 'https://leetcode.com/problems/copy-list-with-random-pointer/', 38, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d73f63a4-6e16-4f49-87c2-d5609ec0196f', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Add Two Numbers', 'add-two-numbers', 'Linked List', 'medium', 'https://leetcode.com/problems/add-two-numbers/', 39, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7f7d3dfb-8ab8-411b-afd6-8a52a0d1c088', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Linked List Cycle', 'linked-list-cycle', 'Linked List', 'easy', 'https://leetcode.com/problems/linked-list-cycle/', 40, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('851cde43-93c9-41fe-a304-41825c64b01c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Find the Duplicate Number', 'find-the-duplicate-number', 'Linked List', 'medium', 'https://leetcode.com/problems/find-the-duplicate-number/', 41, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ec297789-88e8-4cf3-84fb-4d242f069dd4', '20b37334-c88c-45c6-b898-ec5d23e37474', 'LRU Cache', 'lru-cache', 'Linked List', 'medium', 'https://leetcode.com/problems/lru-cache/', 42, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8b297c37-d394-42c6-aeed-8c19efa654be', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Merge k Sorted Lists', 'merge-k-sorted-lists', 'Linked List', 'hard', 'https://leetcode.com/problems/merge-k-sorted-lists/', 43, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('220da75e-c840-4833-a98b-cb91d2743a37', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Reverse Nodes in k-Group', 'reverse-nodes-in-k-group', 'Linked List', 'hard', 'https://leetcode.com/problems/reverse-nodes-in-k-group/', 44, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('24ff5f07-fddf-4dbf-af52-882d9600b89b', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Invert Binary Tree', 'invert-binary-tree', 'Trees', 'easy', 'https://leetcode.com/problems/invert-binary-tree/', 45, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('93378118-22c8-405a-a727-79b9dad79567', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Maximum Depth of Binary Tree', 'maximum-depth-of-binary-tree', 'Trees', 'easy', 'https://leetcode.com/problems/maximum-depth-of-binary-tree/', 46, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b2ad1af9-2b3e-4365-9e29-98ea2897b434', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Diameter of Binary Tree', 'diameter-of-binary-tree', 'Trees', 'easy', 'https://leetcode.com/problems/diameter-of-binary-tree/', 47, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('586b039b-bf48-4d79-a3c5-567af02f0dff', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Balanced Binary Tree', 'balanced-binary-tree', 'Trees', 'easy', 'https://leetcode.com/problems/balanced-binary-tree/', 48, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8e6862de-9efb-431f-b42a-5ee2d8452e85', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Same Tree', 'same-tree', 'Trees', 'easy', 'https://leetcode.com/problems/same-tree/', 49, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1b18311f-2c03-4317-bfb3-c4e816d954be', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Subtree of Another Tree', 'subtree-of-another-tree', 'Trees', 'easy', 'https://leetcode.com/problems/subtree-of-another-tree/', 50, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d778af1e-71c0-497b-86b6-5619df103891', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Lowest Common Ancestor of a BST', 'lowest-common-ancestor-of-a-binary-search-tree', 'Trees', 'medium', 'https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/', 51, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('cdea8223-c7df-4099-bf14-2561e41e67fa', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Binary Tree Level Order Traversal', 'binary-tree-level-order-traversal', 'Trees', 'medium', 'https://leetcode.com/problems/binary-tree-level-order-traversal/', 52, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9a6d84c9-b5c6-4b60-b312-9b8cc19ee8e7', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Binary Tree Right Side View', 'binary-tree-right-side-view', 'Trees', 'medium', 'https://leetcode.com/problems/binary-tree-right-side-view/', 53, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c9d3cf92-37c2-4a53-a4ad-6f14c72c3484', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Count Good Nodes in Binary Tree', 'count-good-nodes-in-binary-tree', 'Trees', 'medium', 'https://leetcode.com/problems/count-good-nodes-in-binary-tree/', 54, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('33ffa840-2b1f-4027-8504-815c5eb964e1', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Validate Binary Search Tree', 'validate-binary-search-tree', 'Trees', 'medium', 'https://leetcode.com/problems/validate-binary-search-tree/', 55, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5ccef775-5cb5-4db5-ba8d-385ee1f27e19', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Kth Smallest Element in a BST', 'kth-smallest-element-in-a-bst', 'Trees', 'medium', 'https://leetcode.com/problems/kth-smallest-element-in-a-bst/', 56, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7ae5294c-3fcc-4b02-8c14-e0ec25a8679e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Construct Binary Tree from Preorder and Inorder', 'construct-binary-tree-from-preorder-and-inorder-traversal', 'Trees', 'medium', 'https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/', 57, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('110e4f1c-e152-4274-9026-956795d5d611', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Binary Tree Maximum Path Sum', 'binary-tree-maximum-path-sum', 'Trees', 'hard', 'https://leetcode.com/problems/binary-tree-maximum-path-sum/', 58, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a86a35c3-dc97-4e01-995a-f7aa9bc3335b', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Serialize and Deserialize Binary Tree', 'serialize-and-deserialize-binary-tree', 'Trees', 'hard', 'https://leetcode.com/problems/serialize-and-deserialize-binary-tree/', 59, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ec9f16fc-e4f9-46d7-86a1-2a9fef7fbfa9', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Implement Trie (Prefix Tree)', 'implement-trie-prefix-tree', 'Tries', 'medium', 'https://leetcode.com/problems/implement-trie-prefix-tree/', 60, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7747ea45-3134-4d00-8e21-159e82e7dffd', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Design Add and Search Words Data Structure', 'design-add-and-search-words-data-structure', 'Tries', 'medium', 'https://leetcode.com/problems/design-add-and-search-words-data-structure/', 61, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('376f412b-0966-4fb1-b0ad-acc490334f34', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Word Search II', 'word-search-ii', 'Tries', 'hard', 'https://leetcode.com/problems/word-search-ii/', 62, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9d601985-c786-4ff8-b74a-c1148af4594e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Kth Largest Element in a Stream', 'kth-largest-element-in-a-stream', 'Heap / Priority Queue', 'easy', 'https://leetcode.com/problems/kth-largest-element-in-a-stream/', 63, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1256c626-7fb3-4a56-ae54-278e2287dbef', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Last Stone Weight', 'last-stone-weight', 'Heap / Priority Queue', 'easy', 'https://leetcode.com/problems/last-stone-weight/', 64, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2b7f28d6-91ee-4dbc-ae64-9dd3344641bb', '20b37334-c88c-45c6-b898-ec5d23e37474', 'K Closest Points to Origin', 'k-closest-points-to-origin', 'Heap / Priority Queue', 'medium', 'https://leetcode.com/problems/k-closest-points-to-origin/', 65, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b0613080-d6e9-4132-b303-f8b1159322f2', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Kth Largest Element in an Array', 'kth-largest-element-in-an-array', 'Heap / Priority Queue', 'medium', 'https://leetcode.com/problems/kth-largest-element-in-an-array/', 66, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('babdf4fc-9d6b-49d0-ab34-11ad92e3fd86', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Task Scheduler', 'task-scheduler', 'Heap / Priority Queue', 'medium', 'https://leetcode.com/problems/task-scheduler/', 67, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e764c055-1524-4a02-9d6b-cdedf705ea0c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Design Twitter', 'design-twitter', 'Heap / Priority Queue', 'medium', 'https://leetcode.com/problems/design-twitter/', 68, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4065311b-a678-473e-be30-2e0d2c88890c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Find Median from Data Stream', 'find-median-from-data-stream', 'Heap / Priority Queue', 'hard', 'https://leetcode.com/problems/find-median-from-data-stream/', 69, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3f879d3a-f599-49c1-9bd3-8465b00efdd5', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Subsets', 'subsets', 'Backtracking', 'medium', 'https://leetcode.com/problems/subsets/', 70, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b8a4456f-6fdd-478d-801b-e25358874f25', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Combination Sum', 'combination-sum', 'Backtracking', 'medium', 'https://leetcode.com/problems/combination-sum/', 71, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('570a78db-507e-4683-bdbb-31092e82e550', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Permutations', 'permutations', 'Backtracking', 'medium', 'https://leetcode.com/problems/permutations/', 72, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8c8fad00-2fb6-4f75-bc20-b4d80d5b2e29', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Subsets II', 'subsets-ii', 'Backtracking', 'medium', 'https://leetcode.com/problems/subsets-ii/', 73, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f7df80fd-a7aa-43ca-ba93-6efe6d78d655', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Combination Sum II', 'combination-sum-ii', 'Backtracking', 'medium', 'https://leetcode.com/problems/combination-sum-ii/', 74, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('89876b06-f641-4904-935f-a0ae34b13641', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Word Search', 'word-search', 'Backtracking', 'medium', 'https://leetcode.com/problems/word-search/', 75, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('341501cf-0e36-49f2-a9f1-76c4db4bc913', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Palindrome Partitioning', 'palindrome-partitioning', 'Backtracking', 'medium', 'https://leetcode.com/problems/palindrome-partitioning/', 76, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9d0a4cba-0322-4281-bdb5-1d414fc943f7', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Letter Combinations of a Phone Number', 'letter-combinations-of-a-phone-number', 'Backtracking', 'medium', 'https://leetcode.com/problems/letter-combinations-of-a-phone-number/', 77, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8c7946c6-01e6-49aa-94e0-7bdafb458103', '20b37334-c88c-45c6-b898-ec5d23e37474', 'N-Queens', 'n-queens', 'Backtracking', 'hard', 'https://leetcode.com/problems/n-queens/', 78, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c5e95eee-1b87-4753-969d-2fd1de883ffc', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Number of Islands', 'number-of-islands', 'Graphs', 'medium', 'https://leetcode.com/problems/number-of-islands/', 79, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('25903ebd-c0a6-4883-be26-7a54c73424e4', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Clone Graph', 'clone-graph', 'Graphs', 'medium', 'https://leetcode.com/problems/clone-graph/', 80, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('19292ea7-36b4-49c1-aec4-967db90b6a0f', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Max Area of Island', 'max-area-of-island', 'Graphs', 'medium', 'https://leetcode.com/problems/max-area-of-island/', 81, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7564f0af-e1dd-4b77-bcac-4008bde0081c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Pacific Atlantic Water Flow', 'pacific-atlantic-water-flow', 'Graphs', 'medium', 'https://leetcode.com/problems/pacific-atlantic-water-flow/', 82, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('eb6ef0bd-344c-4935-87af-c6a823288203', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Surrounded Regions', 'surrounded-regions', 'Graphs', 'medium', 'https://leetcode.com/problems/surrounded-regions/', 83, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7d9e4651-c5d0-40a2-b9a2-206644a83334', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Course Schedule', 'course-schedule', 'Graph', 'medium', 'https://leetcode.com/problems/course-schedule/', 28, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('45a0ab79-d050-49a5-8ac8-49cc852c3bc6', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Rotting Oranges', 'rotting-oranges', 'Graphs', 'medium', 'https://leetcode.com/problems/rotting-oranges/', 84, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4bbeb4e6-d829-45a7-bf02-9785da095ab6', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Course Schedule', 'course-schedule', 'Graphs', 'medium', 'https://leetcode.com/problems/course-schedule/', 85, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('66f5a7f5-c060-43f2-9e3e-c6e7a7a5976a', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Course Schedule II', 'course-schedule-ii', 'Graphs', 'medium', 'https://leetcode.com/problems/course-schedule-ii/', 86, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9410c859-9312-43ec-a77e-e9bcfc3a3ef2', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Redundant Connection', 'redundant-connection', 'Graphs', 'medium', 'https://leetcode.com/problems/redundant-connection/', 87, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('821fd67a-f2a7-4129-8144-d53608d1c816', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Number of Connected Components in an Undirected Graph', 'number-of-connected-components-in-an-undirected-graph', 'Graphs', 'medium', 'https://leetcode.com/problems/number-of-connected-components-in-an-undirected-graph/', 88, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2d73a6cf-0c69-4027-ac44-09613f6f9f31', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Graph Valid Tree', 'graph-valid-tree', 'Graphs', 'medium', 'https://leetcode.com/problems/graph-valid-tree/', 89, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c4d765ac-901d-422e-9632-d9d1aa04847a', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Word Ladder', 'word-ladder', 'Graphs', 'hard', 'https://leetcode.com/problems/word-ladder/', 90, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8afb472e-bcb0-4d97-a1e6-6a6d1af6682e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Reconstruct Itinerary', 'reconstruct-itinerary', 'Advanced Graphs', 'hard', 'https://leetcode.com/problems/reconstruct-itinerary/', 91, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6a1c85a3-288d-4f44-9a6d-d393f18d06c5', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Min Cost to Connect All Points', 'min-cost-to-connect-all-points', 'Advanced Graphs', 'medium', 'https://leetcode.com/problems/min-cost-to-connect-all-points/', 92, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bb82fc7f-0482-494a-8dcc-9140acfa64f3', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Network Delay Time', 'network-delay-time', 'Advanced Graphs', 'medium', 'https://leetcode.com/problems/network-delay-time/', 93, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c31a96f5-ac03-4cfb-929c-5e2b3daa1b0e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Swim in Rising Water', 'swim-in-rising-water', 'Advanced Graphs', 'hard', 'https://leetcode.com/problems/swim-in-rising-water/', 94, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c8b2d2cb-f8e9-4d3a-8431-f6e9eb0e239b', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Cheapest Flights Within K Stops', 'cheapest-flights-within-k-stops', 'Advanced Graphs', 'medium', 'https://leetcode.com/problems/cheapest-flights-within-k-stops/', 95, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9f241185-992a-4c79-9d6e-29db489ad440', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Climbing Stairs', 'climbing-stairs', '1-D DP', 'easy', 'https://leetcode.com/problems/climbing-stairs/', 96, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f86e15dd-2d55-4f57-a685-3a4d5948923e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Min Cost Climbing Stairs', 'min-cost-climbing-stairs', '1-D DP', 'easy', 'https://leetcode.com/problems/min-cost-climbing-stairs/', 97, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0bd5276c-79ac-4927-a136-257e3384bffc', '20b37334-c88c-45c6-b898-ec5d23e37474', 'House Robber', 'house-robber', '1-D DP', 'medium', 'https://leetcode.com/problems/house-robber/', 98, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1a6ecc7d-6ff6-42db-8968-6368a8f354cd', '20b37334-c88c-45c6-b898-ec5d23e37474', 'House Robber II', 'house-robber-ii', '1-D DP', 'medium', 'https://leetcode.com/problems/house-robber-ii/', 99, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO public.path_items VALUES
	('5e1ef2e6-35d5-4a2a-ab51-5799781d5777', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Palindromic Substring', 'longest-palindromic-substring', '1-D DP', 'medium', 'https://leetcode.com/problems/longest-palindromic-substring/', 100, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bb9d734d-be4a-4d4e-ab63-1a8686b7aadb', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Palindromic Substrings', 'palindromic-substrings', '1-D DP', 'medium', 'https://leetcode.com/problems/palindromic-substrings/', 101, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('368eadd2-d705-437b-ae3e-ad911ccb1535', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Decode Ways', 'decode-ways', '1-D DP', 'medium', 'https://leetcode.com/problems/decode-ways/', 102, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fb92e6dc-a188-4e3e-8141-861e456cfa6e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Coin Change', 'coin-change', '1-D DP', 'medium', 'https://leetcode.com/problems/coin-change/', 103, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('015e6b24-afe2-4ecf-8cc7-4d028d4f3403', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Maximum Product Subarray', 'maximum-product-subarray', '1-D DP', 'medium', 'https://leetcode.com/problems/maximum-product-subarray/', 104, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6d573d77-0c84-44dc-b3b5-f62a82637feb', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Word Break', 'word-break', '1-D DP', 'medium', 'https://leetcode.com/problems/word-break/', 105, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4a805054-f2f7-4900-b44c-ee6af64f76f0', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Increasing Subsequence', 'longest-increasing-subsequence', '1-D DP', 'medium', 'https://leetcode.com/problems/longest-increasing-subsequence/', 106, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f95ee300-2a23-4d1d-b9d5-16371c09bed6', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Partition Equal Subset Sum', 'partition-equal-subset-sum', '1-D DP', 'medium', 'https://leetcode.com/problems/partition-equal-subset-sum/', 107, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('88e365f0-6e79-46e9-91ec-02c592239df8', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Unique Paths', 'unique-paths', '2-D DP', 'medium', 'https://leetcode.com/problems/unique-paths/', 108, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('232663de-a202-4bbc-ba56-965a85b9caab', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Common Subsequence', 'longest-common-subsequence', '2-D DP', 'medium', 'https://leetcode.com/problems/longest-common-subsequence/', 109, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d084ac4b-e532-4577-ba54-b2172b4653a9', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Best Time to Buy and Sell Stock with Cooldown', 'best-time-to-buy-and-sell-stock-with-cooldown', '2-D DP', 'medium', 'https://leetcode.com/problems/best-time-to-buy-and-sell-stock-with-cooldown/', 110, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('90b7a101-1e39-4d29-8efc-a03d8e9c6efb', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Coin Change II', 'coin-change-ii', '2-D DP', 'medium', 'https://leetcode.com/problems/coin-change-ii/', 111, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5a341387-6c51-48df-86bd-fbbaacd37656', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Target Sum', 'target-sum', '2-D DP', 'medium', 'https://leetcode.com/problems/target-sum/', 112, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9537d60c-0f25-49ff-866c-6490cd51eb9f', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Interleaving String', 'interleaving-string', '2-D DP', 'medium', 'https://leetcode.com/problems/interleaving-string/', 113, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1f7b6bd3-15c7-4af9-8b01-87fea69a10d0', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Longest Increasing Path in a Matrix', 'longest-increasing-path-in-a-matrix', '2-D DP', 'hard', 'https://leetcode.com/problems/longest-increasing-path-in-a-matrix/', 114, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a68c232c-221c-49ee-948a-43b647bbe547', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Distinct Subsequences', 'distinct-subsequences', '2-D DP', 'hard', 'https://leetcode.com/problems/distinct-subsequences/', 115, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bf69419f-3ff4-4c85-bb78-9ed355ced814', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Edit Distance', 'edit-distance', '2-D DP', 'medium', 'https://leetcode.com/problems/edit-distance/', 116, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c7affe81-8d85-4ee7-b266-2a1be700004d', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Burst Balloons', 'burst-balloons', '2-D DP', 'hard', 'https://leetcode.com/problems/burst-balloons/', 117, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('92ca1545-b723-4dd9-95de-da944a69eb46', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Regular Expression Matching', 'regular-expression-matching', '2-D DP', 'hard', 'https://leetcode.com/problems/regular-expression-matching/', 118, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('139cfded-46fa-4a71-8af1-53d1f98e56d2', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Maximum Subarray', 'maximum-subarray', 'Greedy', 'medium', 'https://leetcode.com/problems/maximum-subarray/', 119, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('143e2d49-93f4-4777-8aad-a45f67bbdb33', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Jump Game', 'jump-game', 'Greedy', 'medium', 'https://leetcode.com/problems/jump-game/', 120, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e9dc7e55-9347-49bd-aef0-0fcd4591386e', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Jump Game II', 'jump-game-ii', 'Greedy', 'medium', 'https://leetcode.com/problems/jump-game-ii/', 121, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6f3c9636-678a-47dd-bc0e-a4acb2b7c20d', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Gas Station', 'gas-station', 'Greedy', 'medium', 'https://leetcode.com/problems/gas-station/', 122, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ffbe8adf-5084-4b5c-84c2-8ad1096c9339', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Hand of Straights', 'hand-of-straights', 'Greedy', 'medium', 'https://leetcode.com/problems/hand-of-straights/', 123, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('131ff1c5-b09b-4888-a2ff-75d35a21e18d', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Merge Triplets to Form Target Triplet', 'merge-triplets-to-form-target-triplet', 'Greedy', 'medium', 'https://leetcode.com/problems/merge-triplets-to-form-target-triplet/', 124, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('dbc9aca7-81c1-46d1-b3f3-e9de2bac30b4', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Partition Labels', 'partition-labels', 'Greedy', 'medium', 'https://leetcode.com/problems/partition-labels/', 125, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9e21d5c0-3a89-4b07-ab65-b02fb067bea1', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Valid Parenthesis String', 'valid-parenthesis-string', 'Greedy', 'medium', 'https://leetcode.com/problems/valid-parenthesis-string/', 126, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('375e501b-5a8b-4223-98c0-24fdd9df4172', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Insert Interval', 'insert-interval', 'Intervals', 'medium', 'https://leetcode.com/problems/insert-interval/', 127, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d78f2189-7dfd-4b74-993f-5c36ed36d8d2', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Merge Intervals', 'merge-intervals', 'Intervals', 'medium', 'https://leetcode.com/problems/merge-intervals/', 128, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6eda5785-8dbe-403f-bbda-9092bf3ab784', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Non-overlapping Intervals', 'non-overlapping-intervals', 'Intervals', 'medium', 'https://leetcode.com/problems/non-overlapping-intervals/', 129, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ffc51bba-7d08-4d4b-8f41-eb10a1cad0eb', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Minimum Interval to Include Each Query', 'minimum-interval-to-include-each-query', 'Intervals', 'hard', 'https://leetcode.com/problems/minimum-interval-to-include-each-query/', 130, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1c5d61c5-79ca-4046-ba2f-f2c1acb5a9a5', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Rotate Image', 'rotate-image', 'Math & Geometry', 'medium', 'https://leetcode.com/problems/rotate-image/', 131, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0fe991a9-da38-4c51-ac9d-ba4e9bef3891', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Spiral Matrix', 'spiral-matrix', 'Math & Geometry', 'medium', 'https://leetcode.com/problems/spiral-matrix/', 132, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6dbd8719-4dfe-483f-ab84-5501476d99ed', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Set Matrix Zeroes', 'set-matrix-zeroes', 'Math & Geometry', 'medium', 'https://leetcode.com/problems/set-matrix-zeroes/', 133, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b781df09-bafe-4471-a176-72d31fc01958', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Happy Number', 'happy-number', 'Math & Geometry', 'easy', 'https://leetcode.com/problems/happy-number/', 134, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a0358583-0d19-4997-9ec9-a4603bc86c98', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Plus One', 'plus-one', 'Math & Geometry', 'easy', 'https://leetcode.com/problems/plus-one/', 135, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('cd4ee3e6-ddf2-47ff-aa22-729f12afa26c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Pow(x, n)', 'powx-n', 'Math & Geometry', 'medium', 'https://leetcode.com/problems/powx-n/', 136, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('43302d6a-2bb1-4cff-8aed-dde6fe325333', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Multiply Strings', 'multiply-strings', 'Math & Geometry', 'medium', 'https://leetcode.com/problems/multiply-strings/', 137, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('dde5278d-0b4b-4ffd-b5b6-283d74691cb1', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Detect Squares', 'detect-squares', 'Math & Geometry', 'medium', 'https://leetcode.com/problems/detect-squares/', 138, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('641c0a8d-a3af-4f45-92fd-2449cdec362c', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Single Number', 'single-number', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/single-number/', 139, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b5aae654-e99c-48f3-9349-d94b37158bf7', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Number of 1 Bits', 'number-of-1-bits', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/number-of-1-bits/', 140, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('24c424b6-8aa4-4b19-8d17-94e453646cee', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Counting Bits', 'counting-bits', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/counting-bits/', 141, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6dd15929-e8e2-470b-8ca2-465f8ee57420', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Reverse Bits', 'reverse-bits', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/reverse-bits/', 142, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d267f740-5baa-4192-96e8-b48e43a301ba', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Missing Number', 'missing-number', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/missing-number/', 143, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('46c61ae8-5b0a-43b5-b02f-c2673ed97630', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Sum of Two Integers', 'sum-of-two-integers', 'Bit Manipulation', 'medium', 'https://leetcode.com/problems/sum-of-two-integers/', 144, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d80a058f-3b12-4093-826a-e611e24cf272', '20b37334-c88c-45c6-b898-ec5d23e37474', 'Reverse Integer', 'reverse-integer', 'Bit Manipulation', 'medium', 'https://leetcode.com/problems/reverse-integer/', 145, '2026-07-10 02:05:37.890501+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('63f30362-5cd0-4c82-9364-96f6e1381e9e', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Two Sum', 'two-sum', 'Array', 'easy', 'https://leetcode.com/problems/two-sum/', 1, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8ccfb6d5-2ecd-436e-8b3f-414322e873ea', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Best Time to Buy and Sell Stock', 'best-time-to-buy-and-sell-stock', 'Array', 'easy', 'https://leetcode.com/problems/best-time-to-buy-and-sell-stock/', 2, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('908682b4-9a2e-4ea5-b15a-d530f329ccd8', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Contains Duplicate', 'contains-duplicate', 'Array', 'easy', 'https://leetcode.com/problems/contains-duplicate/', 3, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4ff78959-5449-4c67-9d64-66cb7383c945', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Product of Array Except Self', 'product-of-array-except-self', 'Array', 'medium', 'https://leetcode.com/problems/product-of-array-except-self/', 4, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f8c11609-b6b8-4a85-afa0-7ec672a0eae4', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Maximum Subarray', 'maximum-subarray', 'Array', 'medium', 'https://leetcode.com/problems/maximum-subarray/', 5, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('63bacb57-8120-43a3-b2fe-304ccad1f2d5', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Maximum Product Subarray', 'maximum-product-subarray', 'Array', 'medium', 'https://leetcode.com/problems/maximum-product-subarray/', 6, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3ff89989-f1e8-484e-8f93-4f99e79b4642', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Find Minimum in Rotated Sorted Array', 'find-minimum-in-rotated-sorted-array', 'Array', 'medium', 'https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/', 7, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ac6a80e7-cf9f-478b-9274-14078d664504', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Search in Rotated Sorted Array', 'search-in-rotated-sorted-array', 'Array', 'medium', 'https://leetcode.com/problems/search-in-rotated-sorted-array/', 8, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ed663548-75df-40e3-860b-c6bf5edb4366', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', '3Sum', '3sum', 'Array', 'medium', 'https://leetcode.com/problems/3sum/', 9, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3a44210b-e424-4020-ad63-3f9738e25164', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Container With Most Water', 'container-with-most-water', 'Array', 'medium', 'https://leetcode.com/problems/container-with-most-water/', 10, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0749f6c3-da53-41ad-85f9-bb9e65c90d80', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Sum of Two Integers', 'sum-of-two-integers', 'Binary', 'medium', 'https://leetcode.com/problems/sum-of-two-integers/', 11, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3115c8a4-4997-43f9-82dc-65099ffbbcc6', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Number of 1 Bits', 'number-of-1-bits', 'Binary', 'easy', 'https://leetcode.com/problems/number-of-1-bits/', 12, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('42d0c500-6170-459f-a034-d117b556b0ed', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Counting Bits', 'counting-bits', 'Binary', 'easy', 'https://leetcode.com/problems/counting-bits/', 13, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('09889555-a4ec-4350-9500-21d005727b9a', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Missing Number', 'missing-number', 'Binary', 'easy', 'https://leetcode.com/problems/missing-number/', 14, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('59cf0758-bcee-4b84-aeb8-d693cfd48c9e', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Reverse Bits', 'reverse-bits', 'Binary', 'easy', 'https://leetcode.com/problems/reverse-bits/', 15, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4a3bbee6-b21e-4e3a-a02a-036befd4458c', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Climbing Stairs', 'climbing-stairs', 'Dynamic Programming', 'easy', 'https://leetcode.com/problems/climbing-stairs/', 16, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d9a6ed89-282f-4780-8d6d-3763357875fc', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Coin Change', 'coin-change', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/coin-change/', 17, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f640d8f9-4c8c-43d2-91e9-ce2d87c51261', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Longest Increasing Subsequence', 'longest-increasing-subsequence', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/longest-increasing-subsequence/', 18, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8fd7075c-0db3-488c-af5e-a6d2e67554d2', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Longest Common Subsequence', 'longest-common-subsequence', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/longest-common-subsequence/', 19, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0fe03b60-4c60-4d40-ba35-6d7a7c332b1c', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Word Break', 'word-break', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/word-break/', 20, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c166ee97-5d56-49a4-a93d-dd36573acaf3', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Combination Sum', 'combination-sum', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/combination-sum/', 21, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f34e87a7-4d01-4e26-ae34-c2984ef2df64', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'House Robber', 'house-robber', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/house-robber/', 22, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d571b383-de69-48b5-9264-f135e058f8c4', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'House Robber II', 'house-robber-ii', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/house-robber-ii/', 23, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a6db85b6-7685-4c2f-9eef-28bda24d2bf6', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Decode Ways', 'decode-ways', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/decode-ways/', 24, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('92cc57b3-d0c5-4b53-8211-f0b7c69522d7', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Unique Paths', 'unique-paths', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/unique-paths/', 25, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0cd06ee0-dfca-4c6c-995a-032c7490f473', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Jump Game', 'jump-game', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/jump-game/', 26, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('82056808-84ca-433e-bc1f-0bedece231e0', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Clone Graph', 'clone-graph', 'Graph', 'medium', 'https://leetcode.com/problems/clone-graph/', 27, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e1d3abc5-ef9a-4b54-b048-666fe6be9028', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Pacific Atlantic Water Flow', 'pacific-atlantic-water-flow', 'Graph', 'medium', 'https://leetcode.com/problems/pacific-atlantic-water-flow/', 29, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e8a4e28b-6015-4763-80d1-c00d617d0d18', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Number of Islands', 'number-of-islands', 'Graph', 'medium', 'https://leetcode.com/problems/number-of-islands/', 30, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7fd997a0-e215-4914-b657-dabeb9c1218e', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Longest Consecutive Sequence', 'longest-consecutive-sequence', 'Graph', 'medium', 'https://leetcode.com/problems/longest-consecutive-sequence/', 31, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8d145b27-f6f4-4e29-bda0-673b732a5516', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Graph Valid Tree', 'graph-valid-tree', 'Graph', 'medium', 'https://leetcode.com/problems/graph-valid-tree/', 32, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('62fc829c-891d-4101-bca0-c5779304575b', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Number of Connected Components in an Undirected Graph', 'number-of-connected-components-in-an-undirected-graph', 'Graph', 'medium', 'https://leetcode.com/problems/number-of-connected-components-in-an-undirected-graph/', 33, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('83e3ded0-bd6f-45fd-a254-9d0b4fc00a9b', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Insert Interval', 'insert-interval', 'Interval', 'medium', 'https://leetcode.com/problems/insert-interval/', 34, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('707a2394-82c6-44c8-a4cc-50d200dd2902', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Merge Intervals', 'merge-intervals', 'Interval', 'medium', 'https://leetcode.com/problems/merge-intervals/', 35, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d593fd09-40a1-4926-92ac-6d2025e1a4b6', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Non-overlapping Intervals', 'non-overlapping-intervals', 'Interval', 'medium', 'https://leetcode.com/problems/non-overlapping-intervals/', 36, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fceca665-372e-4649-9e72-beb52268c4b4', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Reverse Linked List', 'reverse-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/reverse-linked-list/', 37, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('245adac3-0707-4a92-b5fc-99b19876ca27', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Linked List Cycle', 'linked-list-cycle', 'Linked List', 'easy', 'https://leetcode.com/problems/linked-list-cycle/', 38, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fe3903fb-507c-412e-96dc-657287fe18ef', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Merge Two Sorted Lists', 'merge-two-sorted-lists', 'Linked List', 'easy', 'https://leetcode.com/problems/merge-two-sorted-lists/', 39, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('921ce067-0d84-41f1-99b0-472af365b343', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Merge k Sorted Lists', 'merge-k-sorted-lists', 'Linked List', 'hard', 'https://leetcode.com/problems/merge-k-sorted-lists/', 40, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e339f271-ad32-4375-96f5-bddc8c051ade', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Remove Nth Node From End of List', 'remove-nth-node-from-end-of-list', 'Linked List', 'medium', 'https://leetcode.com/problems/remove-nth-node-from-end-of-list/', 41, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('202d9d3e-e556-47e4-9130-bb414d67bac6', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Reorder List', 'reorder-list', 'Linked List', 'medium', 'https://leetcode.com/problems/reorder-list/', 42, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b40e9fef-845d-41bc-b71a-322e4aa95396', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Set Matrix Zeroes', 'set-matrix-zeroes', 'Matrix', 'medium', 'https://leetcode.com/problems/set-matrix-zeroes/', 43, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('65e2fa33-2c69-4b64-903e-ff68c85b2714', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Spiral Matrix', 'spiral-matrix', 'Matrix', 'medium', 'https://leetcode.com/problems/spiral-matrix/', 44, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1d29bb04-683d-4c9f-be6b-245765df978b', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Rotate Image', 'rotate-image', 'Matrix', 'medium', 'https://leetcode.com/problems/rotate-image/', 45, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('09abd55c-b92c-461e-bdf0-5d8983290fa7', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Word Search', 'word-search', 'Matrix', 'medium', 'https://leetcode.com/problems/word-search/', 46, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0ccba271-1717-4a0e-9b52-fbc10937779c', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Maximum Depth of Binary Tree', 'maximum-depth-of-binary-tree', 'Tree', 'easy', 'https://leetcode.com/problems/maximum-depth-of-binary-tree/', 47, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('78be5fe7-294f-4278-bbdc-5de15e8041e0', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Same Tree', 'same-tree', 'Tree', 'easy', 'https://leetcode.com/problems/same-tree/', 48, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0d0284d9-da85-4227-9ef4-499e946526ed', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Invert Binary Tree', 'invert-binary-tree', 'Tree', 'easy', 'https://leetcode.com/problems/invert-binary-tree/', 49, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f80a3a95-f1b3-4e22-bb12-0a5201855137', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Binary Tree Maximum Path Sum', 'binary-tree-maximum-path-sum', 'Tree', 'hard', 'https://leetcode.com/problems/binary-tree-maximum-path-sum/', 50, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d0c91e64-57b9-4008-8b10-dd6acc0162ea', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Binary Tree Level Order Traversal', 'binary-tree-level-order-traversal', 'Tree', 'medium', 'https://leetcode.com/problems/binary-tree-level-order-traversal/', 51, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('593df722-608b-4d6a-8057-7180c7c1eba8', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Serialize and Deserialize Binary Tree', 'serialize-and-deserialize-binary-tree', 'Tree', 'hard', 'https://leetcode.com/problems/serialize-and-deserialize-binary-tree/', 52, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f80d4f72-15f4-4cbd-85a5-fac52ee4aded', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Subtree of Another Tree', 'subtree-of-another-tree', 'Tree', 'easy', 'https://leetcode.com/problems/subtree-of-another-tree/', 53, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('008941a0-af20-4aed-beb4-350929662376', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Construct Binary Tree from Preorder and Inorder', 'construct-binary-tree-from-preorder-and-inorder-traversal', 'Tree', 'medium', 'https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/', 54, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('39ee00c4-f56e-492f-88db-9e3f1a63c06a', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Validate Binary Search Tree', 'validate-binary-search-tree', 'Tree', 'medium', 'https://leetcode.com/problems/validate-binary-search-tree/', 55, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO public.path_items VALUES
	('72664f33-d668-4367-bdaf-6a6bde091ffe', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Kth Smallest Element in a BST', 'kth-smallest-element-in-a-bst', 'Tree', 'medium', 'https://leetcode.com/problems/kth-smallest-element-in-a-bst/', 56, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('944b3b02-42f1-4eb7-982d-bdaa60f298ed', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Lowest Common Ancestor of a BST', 'lowest-common-ancestor-of-a-binary-search-tree', 'Tree', 'medium', 'https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/', 57, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('22c12eee-62be-403c-9c1c-fc7d9e1a228f', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Implement Trie (Prefix Tree)', 'implement-trie-prefix-tree', 'Tree', 'medium', 'https://leetcode.com/problems/implement-trie-prefix-tree/', 58, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('00db395d-d0ef-40a4-8503-d5c55d5c8c6b', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Design Add and Search Words Data Structure', 'design-add-and-search-words-data-structure', 'Tree', 'medium', 'https://leetcode.com/problems/design-add-and-search-words-data-structure/', 59, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f5f5e844-5933-4573-98ca-b8e42bed01db', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Word Search II', 'word-search-ii', 'Tree', 'hard', 'https://leetcode.com/problems/word-search-ii/', 60, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6e10ac01-231d-4979-97f5-0c6d96e74c2e', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Top K Frequent Elements', 'top-k-frequent-elements', 'Heap', 'medium', 'https://leetcode.com/problems/top-k-frequent-elements/', 61, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0d6650cd-765f-4ab7-8eb6-48b40683d0ed', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Find Median from Data Stream', 'find-median-from-data-stream', 'Heap', 'hard', 'https://leetcode.com/problems/find-median-from-data-stream/', 62, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a371b830-e0cd-4e4b-a5f6-a9f4c20a57c8', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Valid Anagram', 'valid-anagram', 'String', 'easy', 'https://leetcode.com/problems/valid-anagram/', 63, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1def6f02-f042-4355-aad0-a22b782cacb3', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Group Anagrams', 'group-anagrams', 'String', 'medium', 'https://leetcode.com/problems/group-anagrams/', 64, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c3eab4d1-ea70-4c83-b3de-bfc9b55f179b', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Longest Substring Without Repeating Characters', 'longest-substring-without-repeating-characters', 'String', 'medium', 'https://leetcode.com/problems/longest-substring-without-repeating-characters/', 65, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('af47d054-0286-4347-8a2c-c73fe7258e59', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Longest Repeating Character Replacement', 'longest-repeating-character-replacement', 'String', 'medium', 'https://leetcode.com/problems/longest-repeating-character-replacement/', 66, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3af4be8e-bc98-42ec-9654-8aebd3acef16', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Minimum Window Substring', 'minimum-window-substring', 'String', 'hard', 'https://leetcode.com/problems/minimum-window-substring/', 67, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f14bd6f6-de54-4d21-abf3-f86820fe9536', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Valid Parentheses', 'valid-parentheses', 'String', 'easy', 'https://leetcode.com/problems/valid-parentheses/', 68, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('68918b45-3eb5-4fc4-8136-137fc28590d4', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Valid Palindrome', 'valid-palindrome', 'String', 'easy', 'https://leetcode.com/problems/valid-palindrome/', 69, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('81837e11-bbd8-4d0e-aa70-f04b2e47d143', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Longest Palindromic Substring', 'longest-palindromic-substring', 'String', 'medium', 'https://leetcode.com/problems/longest-palindromic-substring/', 70, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a6c1e975-d953-43ef-931e-0623a187e502', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Palindromic Substrings', 'palindromic-substrings', 'String', 'medium', 'https://leetcode.com/problems/palindromic-substrings/', 71, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('843e5075-39b2-4788-ae8c-e0b83a2acd7d', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Encode and Decode Strings', 'encode-and-decode-strings', 'String', 'medium', 'https://leetcode.com/problems/encode-and-decode-strings/', 72, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0b382d44-cc7e-4c9f-9043-babc5f0e2db1', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Meeting Rooms', 'meeting-rooms', 'Interval', 'easy', 'https://leetcode.com/problems/meeting-rooms/', 73, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f5edfd04-1985-498d-837b-eec52fb1c350', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Meeting Rooms II', 'meeting-rooms-ii', 'Interval', 'medium', 'https://leetcode.com/problems/meeting-rooms-ii/', 74, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('85a9374c-e0ed-4f5d-907c-631cae07b39d', '5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Alien Dictionary', 'alien-dictionary', 'Graph', 'hard', 'https://leetcode.com/problems/alien-dictionary/', 75, '2026-07-10 02:05:37.899193+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('280c2a4e-190e-401c-ac3a-949e4b9f4a3d', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Find the Largest Element in an Array', 'find-the-largest-element-in-an-array-a2z', 'Learn the Basics', 'easy', NULL, 1, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d72aab59-aebd-4698-b385-3b6c12b7bab6', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Second Largest Element in an Array', 'second-largest-element-in-an-array-a2z', 'Learn the Basics', 'easy', NULL, 2, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('36318119-9c71-41c2-b216-ce0751bcc6e8', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Check if the Array Is Sorted', 'check-if-array-is-sorted-and-rotated', 'Learn the Basics', 'easy', 'https://leetcode.com/problems/check-if-array-is-sorted-and-rotated/', 3, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('21d8f8fe-285a-4416-ae7b-a417ba46b256', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Remove Duplicates from Sorted Array', 'remove-duplicates-from-sorted-array', 'Learn the Basics', 'easy', 'https://leetcode.com/problems/remove-duplicates-from-sorted-array/', 4, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0b927b42-7f94-4823-b0d9-7f9473a59600', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Rotate Array', 'rotate-array', 'Learn the Basics', 'medium', 'https://leetcode.com/problems/rotate-array/', 5, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('555ca531-ffec-47ed-9bc1-8f1575758186', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Move Zeroes', 'move-zeroes', 'Learn the Basics', 'easy', 'https://leetcode.com/problems/move-zeroes/', 6, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f436c31d-a6f5-4559-88df-0e9076d43f5c', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Union of Two Sorted Arrays', 'union-of-two-sorted-arrays-a2z', 'Learn the Basics', 'easy', NULL, 7, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1a382816-7455-4a52-a795-86ec8034f9ba', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Missing Number', 'missing-number', 'Learn the Basics', 'easy', 'https://leetcode.com/problems/missing-number/', 8, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('53f975cd-21c1-46e7-bb16-c0109228e5b9', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Maximum Consecutive Ones', 'max-consecutive-ones', 'Learn the Basics', 'easy', 'https://leetcode.com/problems/max-consecutive-ones/', 9, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0385f926-1c30-4d4a-9508-34dc9b1ced42', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Single Number', 'single-number', 'Learn the Basics', 'easy', 'https://leetcode.com/problems/single-number/', 10, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2e0c8d66-3a9f-4e9a-a6c2-a679773a65a2', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Selection Sort', 'selection-sort-a2z', 'Sorting Techniques', 'easy', NULL, 11, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fb0eb7a2-4cb1-433e-89d1-7383de9817db', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Bubble Sort', 'bubble-sort-a2z', 'Sorting Techniques', 'easy', NULL, 12, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f2939685-40ff-4500-b24b-7430abcdf9cb', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Insertion Sort', 'insertion-sort-a2z', 'Sorting Techniques', 'easy', NULL, 13, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a6c66e27-6c27-46f5-98e8-d841162c1b9a', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Merge Sort', 'sort-an-array', 'Sorting Techniques', 'medium', 'https://leetcode.com/problems/sort-an-array/', 14, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('61e8edf4-6aaf-49c2-bc28-e941b5dfb212', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Quick Sort', 'quick-sort-a2z', 'Sorting Techniques', 'medium', NULL, 15, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a4e1c85e-ebd8-46bb-9ba9-76a79e3747db', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Sort Colors', 'sort-colors', 'Arrays', 'medium', 'https://leetcode.com/problems/sort-colors/', 16, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6c31793e-5aae-4c98-a41b-be25e7b74fb1', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Majority Element', 'majority-element', 'Arrays', 'easy', 'https://leetcode.com/problems/majority-element/', 17, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d6cb2e99-6f72-46ac-b263-9783f9f4ab06', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Maximum Subarray', 'maximum-subarray', 'Arrays', 'medium', 'https://leetcode.com/problems/maximum-subarray/', 18, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('92490d5d-5bbb-4edc-a129-c6bf7900e3f3', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Best Time to Buy and Sell Stock', 'best-time-to-buy-and-sell-stock', 'Arrays', 'easy', 'https://leetcode.com/problems/best-time-to-buy-and-sell-stock/', 19, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('98e20b64-5bfc-4d81-aba9-5419a65e6ea1', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Rearrange Array Elements by Sign', 'rearrange-array-elements-by-sign', 'Arrays', 'medium', 'https://leetcode.com/problems/rearrange-array-elements-by-sign/', 20, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('44737d80-3b5d-47b0-8b90-1b4ceda150ec', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Next Permutation', 'next-permutation', 'Arrays', 'medium', 'https://leetcode.com/problems/next-permutation/', 21, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f281f327-31cd-44b2-93db-fe4e2d99dd2b', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Longest Consecutive Sequence', 'longest-consecutive-sequence', 'Arrays', 'medium', 'https://leetcode.com/problems/longest-consecutive-sequence/', 22, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7d118b7a-ca84-4bf2-9cf0-fe80017a0afd', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Set Matrix Zeroes', 'set-matrix-zeroes', 'Arrays', 'medium', 'https://leetcode.com/problems/set-matrix-zeroes/', 23, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('238d4608-6040-466c-a158-5421fe655b69', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Rotate Image', 'rotate-image', 'Arrays', 'medium', 'https://leetcode.com/problems/rotate-image/', 24, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6b44d4b8-1b3e-4a4b-80cb-20d9619bb6ea', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Spiral Matrix', 'spiral-matrix', 'Arrays', 'medium', 'https://leetcode.com/problems/spiral-matrix/', 25, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('cfdfe8cc-8287-4bad-9df1-52053b6d0faf', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', '3Sum', '3sum', 'Arrays', 'medium', 'https://leetcode.com/problems/3sum/', 26, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bcf488cc-9283-4164-b7c5-9b948939411c', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', '4Sum', '4sum', 'Arrays', 'medium', 'https://leetcode.com/problems/4sum/', 27, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('14ad4dda-c161-4dd5-86c9-09c9b55db92a', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Trapping Rain Water', 'trapping-rain-water', 'Arrays', 'hard', 'https://leetcode.com/problems/trapping-rain-water/', 28, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('59b5bf06-e87d-4aa2-8db0-8d8650a3dded', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Binary Search', 'binary-search', 'Binary Search', 'easy', 'https://leetcode.com/problems/binary-search/', 29, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('14fb3218-9d40-40af-987d-cffb6d8a9d22', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Lower Bound / Upper Bound', 'find-first-and-last-position-of-element-in-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/', 30, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6ad712ce-c33f-4862-a469-1fc436e9aba2', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Search Insert Position', 'search-insert-position', 'Binary Search', 'easy', 'https://leetcode.com/problems/search-insert-position/', 31, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7512911a-ca84-4536-88ce-3895dde1bfe6', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Search in Rotated Sorted Array', 'search-in-rotated-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/search-in-rotated-sorted-array/', 32, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4d1528f8-da92-4aa7-a190-4db6812b3360', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Find Minimum in Rotated Sorted Array', 'find-minimum-in-rotated-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/', 33, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3acb4785-0999-4f81-9a8d-30e48fdde0f4', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Koko Eating Bananas', 'koko-eating-bananas', 'Binary Search', 'medium', 'https://leetcode.com/problems/koko-eating-bananas/', 34, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('edbd1e5f-53f6-4367-a174-d4ceb06425ee', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Median of Two Sorted Arrays', 'median-of-two-sorted-arrays', 'Binary Search', 'hard', 'https://leetcode.com/problems/median-of-two-sorted-arrays/', 35, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('49f4936b-345e-4710-91f5-55e2ceefa9f5', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Search a 2D Matrix', 'search-a-2d-matrix', 'Binary Search', 'medium', 'https://leetcode.com/problems/search-a-2d-matrix/', 36, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f87db9a8-b304-46a8-877f-85dd06a4c377', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Reverse Words in a String', 'reverse-words-in-a-string', 'Strings', 'medium', 'https://leetcode.com/problems/reverse-words-in-a-string/', 37, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b446783f-3726-433a-a061-634f56f354ed', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Longest Common Prefix', 'longest-common-prefix', 'Strings', 'easy', 'https://leetcode.com/problems/longest-common-prefix/', 38, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('afa38844-dc55-476f-8246-bf44c5eb217a', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Roman to Integer', 'roman-to-integer', 'Strings', 'easy', 'https://leetcode.com/problems/roman-to-integer/', 39, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('697513f3-bc4c-4c27-871d-919f5b52f0bb', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Valid Anagram', 'valid-anagram', 'Strings', 'easy', 'https://leetcode.com/problems/valid-anagram/', 40, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('10cd2aec-c003-48c4-a45d-d1d2e20c7922', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Valid Parentheses', 'valid-parentheses', 'Strings', 'easy', 'https://leetcode.com/problems/valid-parentheses/', 41, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('12aa53e8-11b4-49b9-941e-a6fbef3a0f74', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Reverse Linked List', 'reverse-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/reverse-linked-list/', 42, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c6124ca6-376e-486e-bd1b-d4f4aaa760ee', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Middle of the Linked List', 'middle-of-the-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/middle-of-the-linked-list/', 43, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('dc51cf0f-56d6-4771-8e36-061f892d0971', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Linked List Cycle', 'linked-list-cycle', 'Linked List', 'easy', 'https://leetcode.com/problems/linked-list-cycle/', 44, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6913eb58-6e9f-40c5-a2d8-b83b0905e68b', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Merge Two Sorted Lists', 'merge-two-sorted-lists', 'Linked List', 'easy', 'https://leetcode.com/problems/merge-two-sorted-lists/', 45, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('042a0115-31d9-483d-9f7a-9ac4078cd551', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Remove Nth Node From End of List', 'remove-nth-node-from-end-of-list', 'Linked List', 'medium', 'https://leetcode.com/problems/remove-nth-node-from-end-of-list/', 46, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9758a683-44e5-40d8-ae08-cf3acf0da251', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Add Two Numbers', 'add-two-numbers', 'Linked List', 'medium', 'https://leetcode.com/problems/add-two-numbers/', 47, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a48f5fa1-e382-442a-9052-ba6cfea615bf', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Reverse Nodes in k-Group', 'reverse-nodes-in-k-group', 'Linked List', 'hard', 'https://leetcode.com/problems/reverse-nodes-in-k-group/', 48, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b05829c8-c093-493c-814e-0fd3889d9460', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Copy List with Random Pointer', 'copy-list-with-random-pointer', 'Linked List', 'medium', 'https://leetcode.com/problems/copy-list-with-random-pointer/', 49, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c932b122-d7d4-478e-9d53-556ce589ff69', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Reverse a Linked List (Recursive)', 'reverse-a-linked-list-recursive-a2z', 'Recursion', 'medium', NULL, 50, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c2e0b7ee-e9c2-44b0-90e6-033c67047465', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Subsets', 'subsets', 'Recursion', 'medium', 'https://leetcode.com/problems/subsets/', 51, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b6d13edd-7abd-4c8d-85ef-8031909397df', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Combination Sum', 'combination-sum', 'Recursion', 'medium', 'https://leetcode.com/problems/combination-sum/', 52, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7ec921d2-44b7-4a95-8ba0-ebd3b44a368a', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Permutations', 'permutations', 'Recursion', 'medium', 'https://leetcode.com/problems/permutations/', 53, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('52187496-8733-468c-af72-5028c107f42c', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'N-Queens', 'n-queens', 'Recursion', 'hard', 'https://leetcode.com/problems/n-queens/', 54, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('26764b6f-3637-4fb6-a6c5-301dc5700577', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Sudoku Solver', 'sudoku-solver', 'Recursion', 'hard', 'https://leetcode.com/problems/sudoku-solver/', 55, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('507952d4-0236-4dce-bc39-ccb21a5179f4', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Single Number', 'single-number', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/single-number/', 56, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2ea91cbb-6237-48cf-b7ba-1a51fad53ad7', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Power Set', 'subsets', 'Bit Manipulation', 'medium', 'https://leetcode.com/problems/subsets/', 57, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7ea85630-4f2c-43b0-8c87-a8e087c95970', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Counting Bits', 'counting-bits', 'Bit Manipulation', 'easy', 'https://leetcode.com/problems/counting-bits/', 58, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c352eefa-647c-4c2d-a6c8-81b7ada77961', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Sum of Two Integers', 'sum-of-two-integers', 'Bit Manipulation', 'medium', 'https://leetcode.com/problems/sum-of-two-integers/', 59, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('65314df4-176b-4236-b556-05404336d84d', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Next Greater Element I', 'next-greater-element-i', 'Stack and Queue', 'easy', 'https://leetcode.com/problems/next-greater-element-i/', 60, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('50dbf013-b16d-47ec-9131-c7b37a9e0391', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Daily Temperatures', 'daily-temperatures', 'Stack and Queue', 'medium', 'https://leetcode.com/problems/daily-temperatures/', 61, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('151ab9db-2cf5-44e7-a8d4-fa68de41ae6c', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Min Stack', 'min-stack', 'Stack and Queue', 'medium', 'https://leetcode.com/problems/min-stack/', 62, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d6721288-b05d-4e83-9864-a6c7b41f79fa', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Largest Rectangle in Histogram', 'largest-rectangle-in-histogram', 'Stack and Queue', 'hard', 'https://leetcode.com/problems/largest-rectangle-in-histogram/', 63, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bdc57079-0298-4ac6-b130-1ae5b7988db7', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Sliding Window Maximum', 'sliding-window-maximum', 'Sliding Window & Two Pointer', 'hard', 'https://leetcode.com/problems/sliding-window-maximum/', 64, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b51b69ce-a180-4ad6-8936-6a1a614c1ebf', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Minimum Window Substring', 'minimum-window-substring', 'Sliding Window & Two Pointer', 'hard', 'https://leetcode.com/problems/minimum-window-substring/', 65, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5f2a963f-25bf-45a7-9fbe-0da17729c1c9', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Longest Repeating Character Replacement', 'longest-repeating-character-replacement', 'Sliding Window & Two Pointer', 'medium', 'https://leetcode.com/problems/longest-repeating-character-replacement/', 66, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3debfb18-a36c-4d14-9054-042f4baf42c5', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Kth Largest Element in an Array', 'kth-largest-element-in-an-array', 'Heaps', 'medium', 'https://leetcode.com/problems/kth-largest-element-in-an-array/', 67, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('4b05c3a9-4092-4290-8ba6-593b0936be8a', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Top K Frequent Elements', 'top-k-frequent-elements', 'Heaps', 'medium', 'https://leetcode.com/problems/top-k-frequent-elements/', 68, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('48e1a20c-c229-4802-be89-95ca24d761df', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Find Median from Data Stream', 'find-median-from-data-stream', 'Heaps', 'hard', 'https://leetcode.com/problems/find-median-from-data-stream/', 69, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9a2fc03d-7ae3-4409-857e-e867e7d4a9d3', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Task Scheduler', 'task-scheduler', 'Greedy', 'medium', 'https://leetcode.com/problems/task-scheduler/', 70, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('aeaa7a93-2a3d-43cf-845c-8a63768c783e', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'N Meeting in One Room', 'meeting-rooms', 'Greedy', 'easy', 'https://leetcode.com/problems/meeting-rooms/', 71, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('92508ca8-445c-4ede-a2d2-a61fdeed3581', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Jump Game', 'jump-game', 'Greedy', 'medium', 'https://leetcode.com/problems/jump-game/', 72, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b79368c8-efaf-4f20-a7af-06032ad80d59', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Insert Interval', 'insert-interval', 'Greedy', 'medium', 'https://leetcode.com/problems/insert-interval/', 73, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b272a33b-bf55-47ed-919e-c0034c830347', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Maximum Depth of Binary Tree', 'maximum-depth-of-binary-tree', 'Binary Trees', 'easy', 'https://leetcode.com/problems/maximum-depth-of-binary-tree/', 74, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('78b1bc66-3e1f-4734-93d0-2cf3f1827ac2', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Binary Tree Level Order Traversal', 'binary-tree-level-order-traversal', 'Binary Trees', 'medium', 'https://leetcode.com/problems/binary-tree-level-order-traversal/', 75, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('481a008f-41fe-4875-a667-4a22088df708', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Diameter of Binary Tree', 'diameter-of-binary-tree', 'Binary Trees', 'easy', 'https://leetcode.com/problems/diameter-of-binary-tree/', 76, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('23d75511-b7bb-4913-9911-448ca010289e', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Balanced Binary Tree', 'balanced-binary-tree', 'Binary Trees', 'easy', 'https://leetcode.com/problems/balanced-binary-tree/', 77, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7459890c-868e-4e9a-92c8-943813a05bd7', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Binary Tree Maximum Path Sum', 'binary-tree-maximum-path-sum', 'Binary Trees', 'hard', 'https://leetcode.com/problems/binary-tree-maximum-path-sum/', 78, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9ae7547c-64b8-4baf-a42b-948e63236271', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Construct Binary Tree from Preorder and Inorder', 'construct-binary-tree-from-preorder-and-inorder-traversal', 'Binary Trees', 'medium', 'https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/', 79, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('04977a13-6e37-42c0-8c2b-356f823e2560', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Serialize and Deserialize Binary Tree', 'serialize-and-deserialize-binary-tree', 'Binary Trees', 'hard', 'https://leetcode.com/problems/serialize-and-deserialize-binary-tree/', 80, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO public.path_items VALUES
	('e9c20939-64fd-4d67-a4f0-f234fb17318f', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Validate Binary Search Tree', 'validate-binary-search-tree', 'Binary Search Trees', 'medium', 'https://leetcode.com/problems/validate-binary-search-tree/', 81, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('40c59eff-abb7-4a8b-b48d-acda5e9db67f', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Kth Smallest Element in a BST', 'kth-smallest-element-in-a-bst', 'Binary Search Trees', 'medium', 'https://leetcode.com/problems/kth-smallest-element-in-a-bst/', 82, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1709159e-8a09-4925-ae89-8c636d3bdcf2', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Lowest Common Ancestor of a BST', 'lowest-common-ancestor-of-a-binary-search-tree', 'Binary Search Trees', 'medium', 'https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/', 83, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3f54b463-96bd-43e1-a642-381a7037bc99', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Number of Islands', 'number-of-islands', 'Graphs', 'medium', 'https://leetcode.com/problems/number-of-islands/', 84, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('adb14715-8ed3-4b58-a6fd-5fc18d6b3b1c', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Rotting Oranges', 'rotting-oranges', 'Graphs', 'medium', 'https://leetcode.com/problems/rotting-oranges/', 85, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e8d059c3-98b1-4168-99a0-48563b114924', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Course Schedule', 'course-schedule', 'Graphs', 'medium', 'https://leetcode.com/problems/course-schedule/', 86, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f84483b1-dbd9-4475-b20b-8b8365203555', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Clone Graph', 'clone-graph', 'Graphs', 'medium', 'https://leetcode.com/problems/clone-graph/', 87, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ce6c680a-871e-456e-9a83-e60691e13b6c', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Word Ladder', 'word-ladder', 'Graphs', 'hard', 'https://leetcode.com/problems/word-ladder/', 88, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c9fd8e68-b781-4e6c-b425-07f4fa28da32', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Climbing Stairs', 'climbing-stairs', 'Dynamic Programming', 'easy', 'https://leetcode.com/problems/climbing-stairs/', 89, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b91d2e57-16e1-459b-a5f8-a9e2b22369f3', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'House Robber', 'house-robber', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/house-robber/', 90, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5956353c-c649-4bca-a991-79067dd1ddb1', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Coin Change', 'coin-change', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/coin-change/', 91, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('458d1c79-d7da-4f81-8ca9-5ecf0d02f6b8', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Longest Increasing Subsequence', 'longest-increasing-subsequence', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/longest-increasing-subsequence/', 92, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5baa6462-7e96-48b1-981f-82ac869d52ff', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Edit Distance', 'edit-distance', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/edit-distance/', 93, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b107b2e4-98c4-4624-81c8-9f240ee64e93', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Unique Paths', 'unique-paths', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/unique-paths/', 94, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('96031b28-cc53-45a6-a616-dcf2ba04b4a4', 'ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Implement Trie (Prefix Tree)', 'implement-trie-prefix-tree', 'Tries', 'medium', 'https://leetcode.com/problems/implement-trie-prefix-tree/', 95, '2026-07-10 02:05:37.903692+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bd1bdca9-2486-4edf-8ba9-dbd250a9fe8d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Two Sum', 'two-sum', 'Array', 'easy', 'https://leetcode.com/problems/two-sum/', 1, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8e467a55-7e23-4b79-8ace-a31902585a75', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Best Time to Buy and Sell Stock', 'best-time-to-buy-and-sell-stock', 'Array', 'easy', 'https://leetcode.com/problems/best-time-to-buy-and-sell-stock/', 2, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('41ec194a-35b8-4be7-9b8c-2539390413a1', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Insert Interval', 'insert-interval', 'Array', 'medium', 'https://leetcode.com/problems/insert-interval/', 3, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c625abde-2c46-4825-a60f-58f83c5dd01c', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', '3Sum', '3sum', 'Array', 'medium', 'https://leetcode.com/problems/3sum/', 4, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b32bbf6d-b407-4692-a599-05b2b826e0d8', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Product of Array Except Self', 'product-of-array-except-self', 'Array', 'medium', 'https://leetcode.com/problems/product-of-array-except-self/', 5, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bf408009-4f4a-4629-b55f-5358c092cef4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Combination Sum', 'combination-sum', 'Array', 'medium', 'https://leetcode.com/problems/combination-sum/', 6, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8c007f64-3cc5-467f-a4e7-ea47b889935d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Merge Intervals', 'merge-intervals', 'Array', 'medium', 'https://leetcode.com/problems/merge-intervals/', 7, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('025d4872-d930-45a8-8bc3-bb064e2401f4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Majority Element', 'majority-element', 'Array', 'easy', 'https://leetcode.com/problems/majority-element/', 8, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9add5f22-71b5-417c-9629-4936438e8550', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Sort Colors', 'sort-colors', 'Array', 'medium', 'https://leetcode.com/problems/sort-colors/', 9, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6645f560-6549-494c-bc6c-9eff4d1adbee', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Contains Duplicate', 'contains-duplicate', 'Array', 'easy', 'https://leetcode.com/problems/contains-duplicate/', 10, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c118e4a5-b5ad-45b1-aabd-622ad37323f2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Container With Most Water', 'container-with-most-water', 'Array', 'medium', 'https://leetcode.com/problems/container-with-most-water/', 11, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f9bdc206-ff70-407d-b55f-e80fc2c485b4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Meeting Rooms', 'meeting-rooms', 'Array', 'easy', 'https://leetcode.com/problems/meeting-rooms/', 12, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7d67c839-7730-4687-88b6-59ae8ade0ead', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Gas Station', 'gas-station', 'Array', 'medium', 'https://leetcode.com/problems/gas-station/', 13, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d8c953ec-9752-40bd-980a-5fc853181855', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Consecutive Sequence', 'longest-consecutive-sequence', 'Array', 'medium', 'https://leetcode.com/problems/longest-consecutive-sequence/', 14, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('798564ce-bf60-48e8-bcaa-539aa56ce832', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Rotate Array', 'rotate-array', 'Array', 'medium', 'https://leetcode.com/problems/rotate-array/', 15, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3edcbbaa-d8a6-47c9-9838-2aa62adb377e', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Contiguous Array', 'contiguous-array', 'Array', 'medium', 'https://leetcode.com/problems/contiguous-array/', 16, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5ae3d292-da4a-4aea-ba03-b83d3b74ff6e', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Subarray Sum Equals K', 'subarray-sum-equals-k', 'Array', 'medium', 'https://leetcode.com/problems/subarray-sum-equals-k/', 17, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3b564cc8-b67d-4379-bba9-a297ece6be5e', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Employee Free Time', 'employee-free-time', 'Array', 'hard', 'https://leetcode.com/problems/employee-free-time/', 18, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d5e45082-2091-409b-99e4-15ff6df7e2b3', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Move Zeroes', 'move-zeroes', 'Array', 'easy', 'https://leetcode.com/problems/move-zeroes/', 19, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f819f023-99ef-4dee-9861-9d71dbb817b9', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Meeting Rooms II', 'meeting-rooms-ii', 'Array', 'medium', 'https://leetcode.com/problems/meeting-rooms-ii/', 20, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('cb175792-67a5-4dd3-81ba-f3a7f4c40c7a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Sliding Window Maximum', 'sliding-window-maximum', 'Array', 'hard', 'https://leetcode.com/problems/sliding-window-maximum/', 21, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3aa04340-39bc-4ab8-992c-9fdfec50ef44', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Squares of a Sorted Array', 'squares-of-a-sorted-array', 'Array', 'easy', 'https://leetcode.com/problems/squares-of-a-sorted-array/', 22, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('feaf0e0d-d98b-47c3-b988-a9f1805536d8', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', '3Sum Closest', '3sum-closest', 'Array', 'medium', 'https://leetcode.com/problems/3sum-closest/', 23, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f2907642-f210-48fc-822e-340dd3b6716a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Non-overlapping Intervals', 'non-overlapping-intervals', 'Array', 'medium', 'https://leetcode.com/problems/non-overlapping-intervals/', 24, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('af06f34c-ca06-4ed2-8dc0-3b541d1ae570', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Valid Parentheses', 'valid-parentheses', 'Stack', 'easy', 'https://leetcode.com/problems/valid-parentheses/', 25, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('099f0836-64b9-4ced-928a-9cb6c61b8e96', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Implement Queue using Stacks', 'implement-queue-using-stacks', 'Stack', 'easy', 'https://leetcode.com/problems/implement-queue-using-stacks/', 26, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2d0094a2-490d-424b-8015-e4936d399204', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Evaluate Reverse Polish Notation', 'evaluate-reverse-polish-notation', 'Stack', 'medium', 'https://leetcode.com/problems/evaluate-reverse-polish-notation/', 27, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6ec006de-3dec-4801-8b13-573efb06e8ac', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Min Stack', 'min-stack', 'Stack', 'medium', 'https://leetcode.com/problems/min-stack/', 28, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ed26443c-79e9-4cae-901d-aeb71cac9fd1', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Trapping Rain Water', 'trapping-rain-water', 'Stack', 'hard', 'https://leetcode.com/problems/trapping-rain-water/', 29, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ffc86e10-ec75-48e2-8ba7-4fec8b321e8b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Basic Calculator', 'basic-calculator', 'Stack', 'hard', 'https://leetcode.com/problems/basic-calculator/', 30, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b4759653-f1a8-46c5-ae2c-4b9d9cf446e8', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Largest Rectangle in Histogram', 'largest-rectangle-in-histogram', 'Stack', 'hard', 'https://leetcode.com/problems/largest-rectangle-in-histogram/', 31, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('375792ff-c25e-40b4-90d3-2b3cf43e7f08', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Daily Temperatures', 'daily-temperatures', 'Stack', 'medium', 'https://leetcode.com/problems/daily-temperatures/', 32, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a5ac135b-85ce-47b5-bb7c-05aef8e6e919', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Backspace String Compare', 'backspace-string-compare', 'Stack', 'easy', 'https://leetcode.com/problems/backspace-string-compare/', 33, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('188047c9-9d8e-483b-8d68-04da4cb2c0eb', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximum Frequency Stack', 'maximum-frequency-stack', 'Stack', 'hard', 'https://leetcode.com/problems/maximum-frequency-stack/', 34, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('03694c1e-401d-41c7-893e-a532406580ca', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Decode String', 'decode-string', 'Stack', 'medium', 'https://leetcode.com/problems/decode-string/', 35, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('19066c09-d718-401e-a7a5-3e3fcf7e8458', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Asteroid Collision', 'asteroid-collision', 'Stack', 'medium', 'https://leetcode.com/problems/asteroid-collision/', 36, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9609a3e2-d805-4f83-980d-9d708fa6afa1', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Valid Parentheses', 'longest-valid-parentheses', 'Stack', 'hard', 'https://leetcode.com/problems/longest-valid-parentheses/', 37, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('151ce774-ba3c-41cc-b4f1-38b1d4cba130', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Basic Calculator II', 'basic-calculator-ii', 'Stack', 'medium', 'https://leetcode.com/problems/basic-calculator-ii/', 38, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6289af99-9155-4a9b-82a7-233fa73cd43d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Merge Two Sorted Lists', 'merge-two-sorted-lists', 'Linked List', 'easy', 'https://leetcode.com/problems/merge-two-sorted-lists/', 39, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3db121fb-7232-4da6-acd7-9304685e9a33', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Linked List Cycle', 'linked-list-cycle', 'Linked List', 'easy', 'https://leetcode.com/problems/linked-list-cycle/', 40, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0f2ee232-2fcc-49a3-bca3-bcb296fb8cca', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Reverse Linked List', 'reverse-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/reverse-linked-list/', 41, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8cf9e5b1-e231-4b5e-b0be-42d7174e32ed', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Middle of the Linked List', 'middle-of-the-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/middle-of-the-linked-list/', 42, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2e488d02-a0d9-4000-a14c-97011aaef569', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'LRU Cache', 'lru-cache', 'Linked List', 'medium', 'https://leetcode.com/problems/lru-cache/', 43, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b521cdf4-2946-4392-94ac-675c3b917f8c', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Remove Nth Node From End of List', 'remove-nth-node-from-end-of-list', 'Linked List', 'medium', 'https://leetcode.com/problems/remove-nth-node-from-end-of-list/', 44, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7701ecee-bbf4-439e-a20f-14e647b5b732', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Swap Nodes in Pairs', 'swap-nodes-in-pairs', 'Linked List', 'medium', 'https://leetcode.com/problems/swap-nodes-in-pairs/', 45, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('58655775-e7ce-43c2-8acc-51be378b7c98', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Odd Even Linked List', 'odd-even-linked-list', 'Linked List', 'medium', 'https://leetcode.com/problems/odd-even-linked-list/', 46, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('bf844b1f-5065-4ace-bacd-1d3cee51e043', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Add Two Numbers', 'add-two-numbers', 'Linked List', 'medium', 'https://leetcode.com/problems/add-two-numbers/', 47, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('da16927e-ff28-44ff-a7cf-962e2baf5ef2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Sort List', 'sort-list', 'Linked List', 'medium', 'https://leetcode.com/problems/sort-list/', 48, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d4eedd6e-28ab-4e4b-8fc6-6b13b1849b86', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Palindrome Linked List', 'palindrome-linked-list', 'Linked List', 'easy', 'https://leetcode.com/problems/palindrome-linked-list/', 49, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e203f24d-0f50-4d2a-b853-c14827855c95', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Reorder List', 'reorder-list', 'Linked List', 'medium', 'https://leetcode.com/problems/reorder-list/', 50, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f996aeb3-d442-486e-9065-b31aa019d06a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Rotate List', 'rotate-list', 'Linked List', 'medium', 'https://leetcode.com/problems/rotate-list/', 51, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('711b2a1a-3e9d-4b4f-a21a-fb1049b6d186', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Reverse Nodes in k-Group', 'reverse-nodes-in-k-group', 'Linked List', 'hard', 'https://leetcode.com/problems/reverse-nodes-in-k-group/', 52, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3ecd9ed7-3e41-4ecb-9ce8-9616fa64f4ae', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Valid Palindrome', 'valid-palindrome', 'String', 'easy', 'https://leetcode.com/problems/valid-palindrome/', 53, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e30cb3a1-29a3-48e3-9223-b237a9ac4430', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Valid Anagram', 'valid-anagram', 'String', 'easy', 'https://leetcode.com/problems/valid-anagram/', 54, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9cc1314e-3592-4e4e-b3c1-d1f7d31285c3', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Substring Without Repeating Characters', 'longest-substring-without-repeating-characters', 'String', 'medium', 'https://leetcode.com/problems/longest-substring-without-repeating-characters/', 55, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('87adccdd-9f62-4a61-bb62-f8ced987a3c2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Palindrome', 'longest-palindrome', 'String', 'easy', 'https://leetcode.com/problems/longest-palindrome/', 56, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6b7e0830-a739-48af-8fd2-abe5f5d65449', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Minimum Window Substring', 'minimum-window-substring', 'String', 'hard', 'https://leetcode.com/problems/minimum-window-substring/', 57, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fe95328a-79cb-4b05-8635-c9af84a17d7d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'String to Integer (atoi)', 'string-to-integer-atoi', 'String', 'medium', 'https://leetcode.com/problems/string-to-integer-atoi/', 58, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('ac9605b4-80fb-4273-8d9f-347e8a2bd1d5', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Palindromic Substring', 'longest-palindromic-substring', 'String', 'medium', 'https://leetcode.com/problems/longest-palindromic-substring/', 59, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f2e3adbd-b089-4d73-bf8e-910168311ce2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Find All Anagrams in a String', 'find-all-anagrams-in-a-string', 'String', 'medium', 'https://leetcode.com/problems/find-all-anagrams-in-a-string/', 60, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f9af5068-57c5-4067-ba7e-f28fdc106a6b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Group Anagrams', 'group-anagrams', 'String', 'medium', 'https://leetcode.com/problems/group-anagrams/', 61, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fb971fcf-1220-46e3-9f09-244104416213', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Repeating Character Replacement', 'longest-repeating-character-replacement', 'String', 'medium', 'https://leetcode.com/problems/longest-repeating-character-replacement/', 62, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2999a550-1c75-4d0e-8e45-513616af2c46', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Common Prefix', 'longest-common-prefix', 'String', 'easy', 'https://leetcode.com/problems/longest-common-prefix/', 63, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1b50f023-bc20-42fc-9e57-86c2b29c0494', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Largest Number', 'largest-number', 'String', 'medium', 'https://leetcode.com/problems/largest-number/', 64, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('82d132f0-ec21-4e5c-b389-9744a04eedfa', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Encode and Decode Strings', 'encode-and-decode-strings', 'String', 'medium', 'https://leetcode.com/problems/encode-and-decode-strings/', 65, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('28f58d29-8f39-44ba-bea4-e221258bf102', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Palindrome Pairs', 'palindrome-pairs', 'String', 'hard', 'https://leetcode.com/problems/palindrome-pairs/', 66, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('44e0c4a3-8116-4c77-91c7-db3d5ca97cd1', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Invert Binary Tree', 'invert-binary-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/invert-binary-tree/', 67, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('23833cc8-5ebb-42dd-b015-02ee6ec88702', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Balanced Binary Tree', 'balanced-binary-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/balanced-binary-tree/', 68, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('84c5c032-121a-4b09-8edc-d85b041cda63', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Binary Tree Level Order Traversal', 'binary-tree-level-order-traversal', 'Binary Tree', 'medium', 'https://leetcode.com/problems/binary-tree-level-order-traversal/', 69, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7051edad-0883-47ac-acc3-bcd14f2dc20e', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Lowest Common Ancestor of a Binary Tree', 'lowest-common-ancestor-of-a-binary-tree', 'Binary Tree', 'medium', 'https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-tree/', 70, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3ceaf8c8-34b0-47f2-a6b2-b0396bd7e866', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Serialize and Deserialize Binary Tree', 'serialize-and-deserialize-binary-tree', 'Binary Tree', 'hard', 'https://leetcode.com/problems/serialize-and-deserialize-binary-tree/', 71, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d12d77a9-7d4b-4688-a997-a430513bc941', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Diameter of Binary Tree', 'diameter-of-binary-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/diameter-of-binary-tree/', 72, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d832e4f1-acfc-4240-8347-1e2ac2b7a59b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Binary Tree Right Side View', 'binary-tree-right-side-view', 'Binary Tree', 'medium', 'https://leetcode.com/problems/binary-tree-right-side-view/', 73, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('016d2e9d-4b80-42e1-b97c-09577d2db0df', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximum Depth of Binary Tree', 'maximum-depth-of-binary-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/maximum-depth-of-binary-tree/', 74, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('da8983ec-a3ef-4a60-9149-17cc44f431e2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Construct Binary Tree from Preorder and Inorder Traversal', 'construct-binary-tree-from-preorder-and-inorder-traversal', 'Binary Tree', 'medium', 'https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/', 75, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a475e5a0-54e6-4a64-90bb-6d4c9701f596', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Binary Tree Maximum Path Sum', 'binary-tree-maximum-path-sum', 'Binary Tree', 'hard', 'https://leetcode.com/problems/binary-tree-maximum-path-sum/', 76, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('92b86719-975f-4d4f-b807-bf2021e36085', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Path Sum II', 'path-sum-ii', 'Binary Tree', 'medium', 'https://leetcode.com/problems/path-sum-ii/', 77, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6bfc1046-10fe-430d-a2e9-d7ad6a25275f', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximum Width of Binary Tree', 'maximum-width-of-binary-tree', 'Binary Tree', 'medium', 'https://leetcode.com/problems/maximum-width-of-binary-tree/', 78, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a9f779b9-f3f0-4a31-b899-44f066c31335', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Same Tree', 'same-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/same-tree/', 79, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8a30cd7b-afcb-41fc-ae21-b9c2526ab2ac', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Binary Tree Zigzag Level Order Traversal', 'binary-tree-zigzag-level-order-traversal', 'Binary Tree', 'medium', 'https://leetcode.com/problems/binary-tree-zigzag-level-order-traversal/', 80, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1c1ba3fd-74ca-4aad-9d36-4b3648007754', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Path Sum III', 'path-sum-iii', 'Binary Tree', 'medium', 'https://leetcode.com/problems/path-sum-iii/', 81, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2bee0f48-f8a1-473f-8b74-7581d772f8f5', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Symmetric Tree', 'symmetric-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/symmetric-tree/', 82, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d0ddb707-5295-458a-a0b5-0ddd3d767d68', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'All Nodes Distance K in Binary Tree', 'all-nodes-distance-k-in-binary-tree', 'Binary Tree', 'medium', 'https://leetcode.com/problems/all-nodes-distance-k-in-binary-tree/', 83, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f0609403-3ea1-4fd5-9a92-aef58212b36c', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Subtree of Another Tree', 'subtree-of-another-tree', 'Binary Tree', 'easy', 'https://leetcode.com/problems/subtree-of-another-tree/', 84, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('67d82f1f-6d02-40f5-823b-38800df638f5', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Binary Search', 'binary-search', 'Binary Search', 'easy', 'https://leetcode.com/problems/binary-search/', 85, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL);
INSERT INTO public.path_items VALUES
	('75e95f8b-fb43-4906-a9b2-2f702e53015b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'First Bad Version', 'first-bad-version', 'Binary Search', 'easy', 'https://leetcode.com/problems/first-bad-version/', 86, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('40cbe4e9-9f0a-4d55-baeb-5af266ca3520', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Search in Rotated Sorted Array', 'search-in-rotated-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/search-in-rotated-sorted-array/', 87, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('63bc4b75-b52d-4e23-8bad-01ac2decc9dc', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Time Based Key-Value Store', 'time-based-key-value-store', 'Binary Search', 'medium', 'https://leetcode.com/problems/time-based-key-value-store/', 88, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('75e8e15f-de41-48cc-b0e5-8772c05aea54', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximum Profit in Job Scheduling', 'maximum-profit-in-job-scheduling', 'Binary Search', 'hard', 'https://leetcode.com/problems/maximum-profit-in-job-scheduling/', 89, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('113a1fbd-63ed-485f-a0e5-4354e84d97e3', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Median of Two Sorted Arrays', 'median-of-two-sorted-arrays', 'Binary Search', 'hard', 'https://leetcode.com/problems/median-of-two-sorted-arrays/', 90, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('138fe167-e2ba-49a4-bd6a-a5e6bce2f212', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Search a 2D Matrix', 'search-a-2d-matrix', 'Binary Search', 'medium', 'https://leetcode.com/problems/search-a-2d-matrix/', 91, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('245f5730-9d1e-4fcd-bff6-69881b63d93d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Find Minimum in Rotated Sorted Array', 'find-minimum-in-rotated-sorted-array', 'Binary Search', 'medium', 'https://leetcode.com/problems/find-minimum-in-rotated-sorted-array/', 92, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('99675e56-d2cf-44c6-bcb9-615db14491d4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Flood Fill', 'flood-fill', 'Graph', 'easy', 'https://leetcode.com/problems/flood-fill/', 93, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('de819835-f418-458c-94dc-728e5cfa7281', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', '01 Matrix', '01-matrix', 'Graph', 'medium', 'https://leetcode.com/problems/01-matrix/', 94, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0ce5d222-e6e4-4aed-9c12-f6c49d94695e', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Clone Graph', 'clone-graph', 'Graph', 'medium', 'https://leetcode.com/problems/clone-graph/', 95, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c4738fcf-c3cf-4e32-b69a-87db32eecf09', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Course Schedule', 'course-schedule', 'Graph', 'medium', 'https://leetcode.com/problems/course-schedule/', 96, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7aa87cb2-f883-4d95-a9e7-6b8e71b23b4b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Number of Islands', 'number-of-islands', 'Graph', 'medium', 'https://leetcode.com/problems/number-of-islands/', 97, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('34519cfb-4114-4732-87e2-fb832a0b2332', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Rotting Oranges', 'rotting-oranges', 'Graph', 'medium', 'https://leetcode.com/problems/rotting-oranges/', 98, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('80feca5b-7437-41a2-bcc0-67897d6b020a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Accounts Merge', 'accounts-merge', 'Graph', 'medium', 'https://leetcode.com/problems/accounts-merge/', 99, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c833c28a-c39c-48b0-8d2a-77d4e864d367', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Word Ladder', 'word-ladder', 'Graph', 'hard', 'https://leetcode.com/problems/word-ladder/', 100, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7682c465-e911-4df0-aee7-623f1ab51e37', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Word Search', 'word-search', 'Graph', 'medium', 'https://leetcode.com/problems/word-search/', 101, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('338f2d26-3ad7-47ee-b189-9869e91b40d4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Minimum Height Trees', 'minimum-height-trees', 'Graph', 'medium', 'https://leetcode.com/problems/minimum-height-trees/', 102, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5b0552ef-a6e5-4685-a4ba-507685e9ce6a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Pacific Atlantic Water Flow', 'pacific-atlantic-water-flow', 'Graph', 'medium', 'https://leetcode.com/problems/pacific-atlantic-water-flow/', 103, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b67193e7-1be7-4bbe-ae7d-c87d4083c637', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Shortest Path to Get Food', 'shortest-path-to-get-food', 'Graph', 'medium', 'https://leetcode.com/problems/shortest-path-to-get-food/', 104, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a7a545c8-00b3-4f67-9c70-9bfa9df13001', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Graph Valid Tree', 'graph-valid-tree', 'Graph', 'medium', 'https://leetcode.com/problems/graph-valid-tree/', 105, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0997133e-761c-4c6c-b18b-941b180df17a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Course Schedule II', 'course-schedule-ii', 'Graph', 'medium', 'https://leetcode.com/problems/course-schedule-ii/', 106, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5a576c93-73c1-4401-a9dd-f187cc8dd812', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Number of Connected Components in an Undirected Graph', 'number-of-connected-components-in-an-undirected-graph', 'Graph', 'medium', 'https://leetcode.com/problems/number-of-connected-components-in-an-undirected-graph/', 107, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('154734d6-98d6-4f39-8275-68544cad8cfc', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Minimum Knight Moves', 'minimum-knight-moves', 'Graph', 'medium', 'https://leetcode.com/problems/minimum-knight-moves/', 108, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e98a5898-2e5e-4423-834b-c29d0af20a49', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Increasing Path in a Matrix', 'longest-increasing-path-in-a-matrix', 'Graph', 'hard', 'https://leetcode.com/problems/longest-increasing-path-in-a-matrix/', 109, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6b482a0a-dd33-4a60-aa9a-d92b02daeb96', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Word Search II', 'word-search-ii', 'Graph', 'hard', 'https://leetcode.com/problems/word-search-ii/', 110, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('006d418d-600d-42df-9846-1e34e6a04ae0', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Alien Dictionary', 'alien-dictionary', 'Graph', 'hard', 'https://leetcode.com/problems/alien-dictionary/', 111, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6177c261-18da-43dd-a5a8-2a0ce5317124', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Bus Routes', 'bus-routes', 'Graph', 'hard', 'https://leetcode.com/problems/bus-routes/', 112, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9b5c80a3-8158-4b46-b817-6613d5729c35', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Cheapest Flights Within K Stops', 'cheapest-flights-within-k-stops', 'Graph', 'medium', 'https://leetcode.com/problems/cheapest-flights-within-k-stops/', 113, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9e363309-a26b-44b9-bcce-c6af7d11bdd9', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximum Subarray', 'maximum-subarray', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/maximum-subarray/', 114, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5bb8fb18-8fd1-47f9-ad2c-1dd3959f6116', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Coin Change', 'coin-change', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/coin-change/', 115, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('90b7b711-97d0-49a8-858b-3bca6b8f3a25', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Climbing Stairs', 'climbing-stairs', 'Dynamic Programming', 'easy', 'https://leetcode.com/problems/climbing-stairs/', 116, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('665ffd8e-166b-4cb0-a7a3-759930d6dbfc', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Partition Equal Subset Sum', 'partition-equal-subset-sum', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/partition-equal-subset-sum/', 117, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('b1c8e06a-4d26-4f01-b77e-eb72358a9568', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Unique Paths', 'unique-paths', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/unique-paths/', 118, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c8901e6c-02e3-47f2-8e24-2895bfbeb03d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'House Robber', 'house-robber', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/house-robber/', 119, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e0e7192b-7294-419d-9cb5-b72e2d152717', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximum Product Subarray', 'maximum-product-subarray', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/maximum-product-subarray/', 120, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7a2ad0d2-abd6-480f-8fc5-7fe35ca36642', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Longest Increasing Subsequence', 'longest-increasing-subsequence', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/longest-increasing-subsequence/', 121, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('796c526a-a144-493b-a06c-9f9d7f9d1da4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Jump Game', 'jump-game', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/jump-game/', 122, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8b5a3bff-c227-4666-bd1d-386ed63c7eae', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Maximal Square', 'maximal-square', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/maximal-square/', 123, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d75b8e8e-4fb8-4b17-88bb-d42abbb24591', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Decode Ways', 'decode-ways', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/decode-ways/', 124, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e4e46b96-4a9a-4af5-af0b-6a139743a651', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Combination Sum IV', 'combination-sum-iv', 'Dynamic Programming', 'medium', 'https://leetcode.com/problems/combination-sum-iv/', 125, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c4f4601f-2114-4660-a4ea-021a6d57261f', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Lowest Common Ancestor of a Binary Search Tree', 'lowest-common-ancestor-of-a-binary-search-tree', 'Binary Search Tree', 'easy', 'https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-search-tree/', 126, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a31f3e36-371e-4dda-90e8-bee45d02e8e8', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Validate Binary Search Tree', 'validate-binary-search-tree', 'Binary Search Tree', 'medium', 'https://leetcode.com/problems/validate-binary-search-tree/', 127, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('00348056-9c37-4755-afc4-2b6868e833a5', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Kth Smallest Element in a BST', 'kth-smallest-element-in-a-bst', 'Binary Search Tree', 'medium', 'https://leetcode.com/problems/kth-smallest-element-in-a-bst/', 128, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('9bfeeb3f-e162-4d9b-a386-714be446a5b1', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Inorder Successor in BST', 'inorder-successor-in-bst', 'Binary Search Tree', 'medium', 'https://leetcode.com/problems/inorder-successor-in-bst/', 129, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('43a4a74c-1c22-49f0-a394-5df82f1b0636', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Convert Sorted Array to Binary Search Tree', 'convert-sorted-array-to-binary-search-tree', 'Binary Search Tree', 'easy', 'https://leetcode.com/problems/convert-sorted-array-to-binary-search-tree/', 130, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('7bfe1b7c-7cf3-4c6a-8f0e-bfd0d4145e9b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'K Closest Points to Origin', 'k-closest-points-to-origin', 'Heap', 'medium', 'https://leetcode.com/problems/k-closest-points-to-origin/', 131, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('78742704-1890-4734-9c1e-3df37fb98cd2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Find Median from Data Stream', 'find-median-from-data-stream', 'Heap', 'hard', 'https://leetcode.com/problems/find-median-from-data-stream/', 132, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2cd7ff5f-59fb-4719-a4b1-6be1f1b3bc60', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Merge k Sorted Lists', 'merge-k-sorted-lists', 'Heap', 'hard', 'https://leetcode.com/problems/merge-k-sorted-lists/', 133, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('990bd64e-65c0-451d-a1fd-ceae0b6981ad', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Task Scheduler', 'task-scheduler', 'Heap', 'medium', 'https://leetcode.com/problems/task-scheduler/', 134, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5146b797-22d0-4589-a1b9-ca3d39dd6c53', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Top K Frequent Words', 'top-k-frequent-words', 'Heap', 'medium', 'https://leetcode.com/problems/top-k-frequent-words/', 135, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e602d638-1c7c-48f9-99a8-58fff1373b6d', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Find K Closest Elements', 'find-k-closest-elements', 'Heap', 'medium', 'https://leetcode.com/problems/find-k-closest-elements/', 136, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('f346aa23-1dab-4f97-a25c-b46f8d9290ee', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Kth Largest Element in an Array', 'kth-largest-element-in-an-array', 'Heap', 'medium', 'https://leetcode.com/problems/kth-largest-element-in-an-array/', 137, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('38dde2db-0d34-4f33-a74b-92a0a6d662ad', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Smallest Range Covering Elements from K Lists', 'smallest-range-covering-elements-from-k-lists', 'Heap', 'hard', 'https://leetcode.com/problems/smallest-range-covering-elements-from-k-lists/', 138, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('617da547-60a3-4fca-b083-fb778a43e8bf', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Ransom Note', 'ransom-note', 'Hash Table', 'easy', 'https://leetcode.com/problems/ransom-note/', 139, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('48aafa53-71d6-4ec7-87fb-81590fd98d99', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Insert Delete GetRandom O(1)', 'insert-delete-getrandom-o1', 'Hash Table', 'medium', 'https://leetcode.com/problems/insert-delete-getrandom-o1/', 140, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('df8840d6-6782-4de0-8e4e-138efd91d567', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'First Missing Positive', 'first-missing-positive', 'Hash Table', 'hard', 'https://leetcode.com/problems/first-missing-positive/', 141, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c1c5059c-8cd9-41c0-b004-01f5823ef4d6', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Implement Trie (Prefix Tree)', 'implement-trie-prefix-tree', 'Trie', 'medium', 'https://leetcode.com/problems/implement-trie-prefix-tree/', 142, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c7e3ab60-b305-46f2-a0d0-7b6a922b15a3', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Word Break', 'word-break', 'Trie', 'medium', 'https://leetcode.com/problems/word-break/', 143, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('64adaa8b-b2e3-4112-9a55-150d2f17bd9b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Design Add and Search Words Data Structure', 'design-add-and-search-words-data-structure', 'Trie', 'medium', 'https://leetcode.com/problems/design-add-and-search-words-data-structure/', 144, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a6cd928b-0432-41f4-99bb-069cfb5d0fe2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Design In-Memory File System', 'design-in-memory-file-system', 'Trie', 'hard', 'https://leetcode.com/problems/design-in-memory-file-system/', 145, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d0d76d73-3474-4001-9c32-7ea0760f8dde', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Permutations', 'permutations', 'Recursion', 'medium', 'https://leetcode.com/problems/permutations/', 146, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('2967b707-7efc-4e8a-be31-3c5b17c86b22', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Subsets', 'subsets', 'Recursion', 'medium', 'https://leetcode.com/problems/subsets/', 147, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8c8500cd-87e2-4b11-965c-5f5e878f9f43', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Letter Combinations of a Phone Number', 'letter-combinations-of-a-phone-number', 'Recursion', 'medium', 'https://leetcode.com/problems/letter-combinations-of-a-phone-number/', 148, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('843ae434-7780-4e7f-9631-fd7b5e8bf75f', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Next Permutation', 'next-permutation', 'Recursion', 'medium', 'https://leetcode.com/problems/next-permutation/', 149, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('6db36c4c-959d-4647-97a8-0e25ce863b06', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Generate Parentheses', 'generate-parentheses', 'Recursion', 'medium', 'https://leetcode.com/problems/generate-parentheses/', 150, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fa227dac-47bf-4012-b980-d5a964fe0404', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'N-Queens', 'n-queens', 'Recursion', 'hard', 'https://leetcode.com/problems/n-queens/', 151, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('1c6762af-e245-46c7-8822-408f299ffb96', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Add Binary', 'add-binary', 'Binary', 'easy', 'https://leetcode.com/problems/add-binary/', 152, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('d61a4060-0c2e-4e31-92b4-9c56fd48ae52', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Find the Duplicate Number', 'find-the-duplicate-number', 'Binary', 'medium', 'https://leetcode.com/problems/find-the-duplicate-number/', 153, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('0273200d-5c1f-4b34-b618-566d6f0be9d6', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Counting Bits', 'counting-bits', 'Binary', 'easy', 'https://leetcode.com/problems/counting-bits/', 154, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('dde51c13-e81e-4463-befa-bd9f772341b9', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Number of 1 Bits', 'number-of-1-bits', 'Binary', 'easy', 'https://leetcode.com/problems/number-of-1-bits/', 155, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5eb7df04-c9bb-48a3-925e-deed9bd1ede7', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Single Number', 'single-number', 'Binary', 'easy', 'https://leetcode.com/problems/single-number/', 156, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('dc25fd44-fbfc-4cc4-b110-1938d0edc937', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Missing Number', 'missing-number', 'Binary', 'easy', 'https://leetcode.com/problems/missing-number/', 157, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('52f02718-8bdd-4357-b738-d048af88888b', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Reverse Bits', 'reverse-bits', 'Binary', 'easy', 'https://leetcode.com/problems/reverse-bits/', 158, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('8ef9d29e-b756-479c-ae11-785b9c87c5f1', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Spiral Matrix', 'spiral-matrix', 'Matrix', 'medium', 'https://leetcode.com/problems/spiral-matrix/', 159, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('88599169-f6b2-4804-aee0-26ba53478c72', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Valid Sudoku', 'valid-sudoku', 'Matrix', 'medium', 'https://leetcode.com/problems/valid-sudoku/', 160, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('c9af9731-32fa-492c-a8c8-8eb905c533ee', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Rotate Image', 'rotate-image', 'Matrix', 'medium', 'https://leetcode.com/problems/rotate-image/', 161, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('a350bb79-b9f8-40a1-b257-41a9331e5bb5', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Set Matrix Zeroes', 'set-matrix-zeroes', 'Matrix', 'medium', 'https://leetcode.com/problems/set-matrix-zeroes/', 162, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('3c8ad8bb-9e3e-4afc-95d4-671f604553f7', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Sudoku Solver', 'sudoku-solver', 'Matrix', 'hard', 'https://leetcode.com/problems/sudoku-solver/', 163, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('fec3052b-5f14-4a03-b689-dcb3f098437a', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Roman to Integer', 'roman-to-integer', 'Math', 'easy', 'https://leetcode.com/problems/roman-to-integer/', 164, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('37107a91-ba71-4e52-a06e-16ad69974d79', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Random Pick with Weight', 'random-pick-with-weight', 'Math', 'medium', 'https://leetcode.com/problems/random-pick-with-weight/', 165, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('e61014e7-e7ee-4729-9091-957d22496cb3', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Pow(x, n)', 'powx-n', 'Math', 'medium', 'https://leetcode.com/problems/powx-n/', 166, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5d6314c7-f0c1-4a28-9c7f-fbe2eb2440d5', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Reverse Integer', 'reverse-integer', 'Math', 'medium', 'https://leetcode.com/problems/reverse-integer/', 167, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('38418916-cb08-4339-a74e-0ba32a36ffd2', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Palindrome Number', 'palindrome-number', 'Math', 'easy', 'https://leetcode.com/problems/palindrome-number/', 168, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL),
	('5b05288b-6eb5-4254-a8a0-1b1a157c44d4', '5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Design Hit Counter', 'design-hit-counter', 'Queue', 'medium', 'https://leetcode.com/problems/design-hit-counter/', 169, '2026-10-25 14:20:05.192915+00', '{}', '{}', NULL, NULL, NULL, NULL, NULL, NULL, NULL);


--
-- Data for Name: path_pauses; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: paths; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.paths VALUES
	('5ff3c7a5-0a47-4a3b-970c-5477c7d25bae', 'Blind 75', 'blind-75', 'The original 75-problem interview prep list.', 'DSA', true, NULL, '2026-07-10 02:05:37.88717+00', '2026-07-10 02:05:37.88717+00', NULL, NULL, true, NULL, 'active', NULL, NULL, NULL, NULL, '[]', NULL, NULL, NULL, '{"Heap": {"icon": "git-branch"}, "Tree": {"icon": "git-branch"}, "Array": {"icon": "layers"}, "Graph": {"icon": "network"}, "Binary": {"icon": "book-open"}, "Matrix": {"icon": "layers"}, "String": {"icon": "layers"}, "Interval": {"icon": "book-open"}, "Linked List": {"icon": "link"}, "Dynamic Programming": {"icon": "brain"}}', 'code', NULL, NULL),
	('5a15074f-2a50-477e-82d0-c6a6af75a5ee', 'Grind 169', 'grind-169', 'TechInterviewHandbook''s Grind 169 problem list.', 'DSA', true, NULL, '2026-07-10 02:05:37.88717+00', '2026-07-10 02:05:37.88717+00', NULL, NULL, true, NULL, 'active', NULL, NULL, NULL, NULL, '[]', NULL, NULL, NULL, '{"Heap": {"icon": "git-branch"}, "Math": {"icon": "calculator"}, "Tree": {"icon": "git-branch"}, "Trie": {"icon": "git-branch"}, "Array": {"icon": "layers"}, "Graph": {"icon": "network"}, "Queue": {"icon": "workflow"}, "Stack": {"icon": "workflow"}, "Binary": {"icon": "book-open"}, "Greedy": {"icon": "book-open"}, "Matrix": {"icon": "layers"}, "String": {"icon": "layers"}, "Recursion": {"icon": "workflow"}, "Hash Table": {"icon": "link"}, "Binary Tree": {"icon": "git-branch"}, "Linked List": {"icon": "link"}, "Backtracking": {"icon": "workflow"}, "Binary Search": {"icon": "target"}, "Sliding Window": {"icon": "target"}, "Bit Manipulation": {"icon": "calculator"}, "Binary Search Tree": {"icon": "git-branch"}, "Dynamic Programming": {"icon": "brain"}}', 'code', NULL, NULL),
	('ca8eff2b-c1f5-4548-8799-c10d0e80e638', 'Striver''s A2Z DSA', 'striver-a2z', 'A 95-problem selection from Striver''s A2Z DSA sheet (takeuforward), step by step from basics to advanced.', 'DSA', true, NULL, '2026-07-10 02:05:37.88717+00', '2026-12-17 09:16:22.007125+00', NULL, NULL, true, NULL, 'active', NULL, NULL, NULL, NULL, '[]', NULL, NULL, NULL, '{"Heaps": {"icon": "book-open"}, "Tries": {"icon": "book-open"}, "Arrays": {"icon": "layers"}, "Graphs": {"icon": "network"}, "Greedy": {"icon": "book-open"}, "Strings": {"icon": "layers"}, "Recursion": {"icon": "workflow"}, "Linked List": {"icon": "link"}, "Binary Trees": {"icon": "book-open"}, "Binary Search": {"icon": "target"}, "Stack and Queue": {"icon": "workflow"}, "Bit Manipulation": {"icon": "calculator"}, "Learn the Basics": {"icon": "settings"}, "Sorting Techniques": {"icon": "target"}, "Binary Search Trees": {"icon": "target"}, "Dynamic Programming": {"icon": "brain"}, "Sliding Window & Two Pointer": {"icon": "target"}}', 'code', NULL, NULL),
	('20b37334-c88c-45c6-b898-ec5d23e37474', 'NeetCode 150', 'neetcode-150', 'NeetCode''s list of the 150 most important interview problems: 145 of them are available here, grouped by pattern.', 'DSA', true, NULL, '2026-07-10 02:05:37.88717+00', '2026-12-17 09:16:22.007125+00', NULL, NULL, true, NULL, 'active', NULL, NULL, NULL, NULL, '[]', NULL, NULL, NULL, '{"Stack": {"icon": "workflow"}, "Trees": {"icon": "book-open"}, "Tries": {"icon": "book-open"}, "1-D DP": {"icon": "brain"}, "2-D DP": {"icon": "brain"}, "Graphs": {"icon": "network"}, "Greedy": {"icon": "book-open"}, "Intervals": {"icon": "book-open"}, "Linked List": {"icon": "link"}, "Backtracking": {"icon": "workflow"}, "Two Pointers": {"icon": "target"}, "Binary Search": {"icon": "target"}, "Sliding Window": {"icon": "target"}, "Advanced Graphs": {"icon": "network"}, "Math & Geometry": {"icon": "calculator"}, "Arrays & Hashing": {"icon": "layers"}, "Bit Manipulation": {"icon": "calculator"}, "Heap / Priority Queue": {"icon": "git-branch"}}', 'code', NULL, NULL);


--
-- Data for Name: payment_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: peer_feedback; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: permissions; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.permissions VALUES
	('6f649ce6-a417-45e2-9bc7-f3d9638bcd41', 'courses.view', 'View Courses', 'Browse and read published course content', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('1ed1ac19-b663-4f5f-88ba-f412f1174b4f', 'courses.enroll', 'Enroll in Courses', 'Enroll in available courses', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('8e9dd6c3-5fb8-4603-8c2e-cce45ebd2a46', 'courses.create', 'Create Courses', 'Create new draft courses', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('90fbd19a-fe62-467b-8599-f029374167c6', 'courses.edit', 'Edit Courses', 'Edit course content and settings', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('165a09bc-39d3-4238-830f-ad8bdccefabf', 'courses.publish', 'Publish Courses', 'Publish or unpublish courses to learners', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('2513bd10-4338-46eb-b94c-46f257575759', 'courses.delete', 'Delete Courses', 'Archive or permanently delete courses', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('3f070164-7bcb-4f3f-acb2-7ca6ce269c50', 'courses.view_analytics', 'Course Analytics', 'View engagement and completion analytics', 'courses', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('1f73d8a4-428b-4933-b872-7ac1d2df398d', 'assessments.take', 'Take Assessments', 'Attempt assigned assessments', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('4900f2d4-376c-43dd-bd59-79c0054fc25a', 'assessments.view_assigned', 'View Assigned Tests', 'See which assessments are assigned to the user', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('cb0354e5-2ba7-4b40-8c97-715bc9c11509', 'assessments.create', 'Create Assessments', 'Create new assessments', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('4c84291a-f13b-4484-ab39-84959639452f', 'assessments.edit', 'Edit Assessments', 'Edit assessment questions and settings', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('6324637c-94cb-423a-9b1c-76a54b1cf0a9', 'assessments.publish', 'Publish Assessments', 'Publish or unpublish assessments', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('3f2ca5c4-27e6-4426-a424-8c10ca5f0cb6', 'assessments.delete', 'Delete Assessments', 'Archive or delete assessments', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('b772eb01-88e7-4cc6-a0bf-5bc47369288f', 'assessments.view_results', 'View Results', 'See learner scores and attempt analytics', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('e2b247f1-cc49-4b9e-96f9-5a8da4588879', 'assessments.manage_questions', 'Manage Question Bank', 'Add, edit, and tag questions in the bank', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('580ebb98-1c7c-43c3-b9e1-98be0630e515', 'assessments.manage_batches', 'Manage Batches', 'Create and assign learner batches', 'assessments', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('2f948a72-57ad-4262-9716-96a92101a630', 'practice.use', 'Use AI Practice', 'Access AI-powered coding practice and hints', 'practice', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('f0869ea2-5f6f-4d08-9e16-dfbb0acdfbd8', 'mentoring.chat', 'Mentor Chat', 'Send and receive messages with a mentor', 'mentoring', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('369b2409-0dcc-4f64-8dd7-92a67d6441b3', 'mentoring.manage_batches', 'Manage Mentor Batches', 'Create and supervise mentoring batches', 'mentoring', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('6a8cff4a-426b-4802-b58f-6af1fb84b490', 'mentoring.view_students', 'View Student Progress', 'View students'' progress in mentor batches', 'mentoring', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('a2bc6bd0-7ade-4776-a19c-e29915259075', 'content.wiki', 'Wiki', 'Access org wiki spaces and pages', 'content', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('1867bde5-0e63-4845-8b67-119f0a715a50', 'content.system_design', 'System Design', 'Use the system design canvas tool', 'content', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('87c8bb5f-75b8-48d1-8a34-18e7e3611c28', 'content.srs', 'Review Cards', 'Use spaced-repetition flashcard system', 'content', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('feafdb7c-4afa-4017-b0c5-2e05babfff8e', 'content.certificates', 'Certificates', 'View and download earned certificates', 'content', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('cf158a23-057e-4025-99e7-e973250028f3', 'admin.view_members', 'View Members', 'List org members and their roles', 'admin', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('8166a09f-7fe2-4731-a1af-aa71d6c8200f', 'admin.view_audit_log', 'View Audit Log', 'Read the RBAC audit trail', 'admin', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('89757c35-a068-41d4-a19b-9454b1ed16af', 'mentoring.assign_tickets', 'Assign Mentor Tickets', 'Hand-assign a specific mentor to a student ticket', 'mentoring', true, '2026-07-10 02:05:37.709301+00', '2026-07-10 02:05:37.709301+00', false),
	('57f2f5ab-91ae-459d-923e-8ebe6cec2f01', 'mentoring.manage_reports', 'Manage Mentor Reports', 'Review and resolve mentor complaint reports', 'mentoring', true, '2026-07-10 02:05:37.709301+00', '2026-07-10 02:05:37.709301+00', false),
	('7c38cbff-81b7-46b6-96dd-f350a362eef8', 'calendar.events.manage', 'Manage Calendar Events', 'Mutate any calendar event in the organization', 'calendar', true, '2026-07-10 02:05:38.015352+00', '2026-07-10 02:05:38.015352+00', false),
	('6d5fc0a0-7824-4c30-bc00-aacb659be29c', 'content.interview_exp', 'Interview Experiences', 'Post, answer, and vote on interview experiences', 'content', true, '2026-07-30 12:04:43.215797+00', '2026-07-30 12:04:43.215797+00', false),
	('66b84856-e05c-4698-8f98-400ccf7f7344', 'projects.view', 'View Projects', 'View GitLab-backed project assignments, teams, and checkpoints', 'projects', true, '2026-07-30 12:04:48.802747+00', '2026-07-30 12:04:48.802747+00', false),
	('fffb3d38-82f4-4f72-bded-dea80dc48b24', 'projects.manage', 'Manage Projects', 'Create and manage GitLab-backed project assignments, teams, and the org''s GitLab installation', 'projects', true, '2026-07-30 12:04:48.802747+00', '2026-07-30 12:04:48.802747+00', false),
	('b49ef960-0276-4ed3-81f9-48563f1771e2', 'payments.manage_coupons', 'Manage Coupons', 'Create, edit, and deactivate course discount coupons', 'payments', true, '2026-08-04 12:30:51.640606+00', '2026-08-04 12:30:51.640606+00', false),
	('f026a66a-2eb5-4828-9a83-292c4998b8f4', 'mentoring.verify_mentors', 'Verify Mentors', 'Toggle the verified-expert badge on a mentor profile', 'mentoring', true, '2026-08-04 12:30:53.198688+00', '2026-08-04 12:30:53.198688+00', false),
	('7f57e00f-37d1-45f3-8bd2-4cac9685218b', 'mentoring.manage_session_booking', 'Manage Session Booking', 'Configure the session booking policy, credit packs, credit grants, and batch sessions', 'mentoring', true, '2026-08-04 12:30:58.778398+00', '2026-08-04 12:30:58.778398+00', false),
	('0bbf117d-6a58-40f9-b8bc-86a76a0c25b4', 'support.manage', 'Manage Support Tickets', 'View every support ticket in the org, reply, and change ticket status', 'support', true, '2026-08-04 12:31:05.454937+00', '2026-08-04 12:31:05.454937+00', false),
	('3b6aaa56-76c5-41a4-bad8-19013ac0b25a', 'content.moderate', 'Moderate Content Reports', 'View and resolve reports of illegal or infringing content', 'moderation', true, '2026-08-04 12:31:06.983445+00', '2026-08-04 12:31:06.983445+00', false),
	('947822e6-5667-478c-8170-43cec4b809e7', 'payments.manage_refunds', 'Issue Refunds', 'Trigger a refund against a completed purchase', 'payments', true, '2026-08-04 12:31:07.711863+00', '2026-08-04 12:31:07.711863+00', false),
	('29496c25-c189-42b0-804e-fcae46f260e6', 'features.revision_digest', 'Revision Digest (beta)', '', 'features', true, '2026-10-09 11:19:09.003557+00', '2026-10-09 11:19:09.003557+00', false),
	('a1c9c9c1-6b8b-4b6a-9b0f-2f9c8f2d7e11', 'mentoring.view_tickets', 'View Mentor Ticket Queue', 'See the mentor ticket queue (open and assigned requests)', 'mentoring', true, '2026-10-09 11:19:09.448927+00', '2026-10-09 11:19:09.448927+00', false),
	('fc5b2cdd-d1e8-471d-985f-83ab4ba361ad', 'features.what_now', 'What Now? (beta)', '', 'features', true, '2026-10-09 11:19:09.8754+00', '2026-10-09 11:19:09.8754+00', false),
	('db60237b-04d8-4efc-aa4f-7713972fadc9', 'content.captures', 'Knowledge Captures', 'Capture and organize screenshots/PDFs/links into the journal or SRS cards', 'content', true, '2026-10-09 11:19:23.576632+00', '2026-10-09 11:19:23.576632+00', false),
	('9978592a-93f1-4369-8c7a-2a98ae1eef29', 'projects.create', 'Create Project Workspaces', 'Create a project workspace (share link, team, work items) and become its owner', 'projects', true, '2026-10-09 11:19:24.919141+00', '2026-10-09 11:19:24.919141+00', false),
	('cdd5a972-bcda-42e0-b2fa-9e49696ca26e', 'projects.oversee', 'Oversee Project Workspaces', 'Act as owner on every project workspace in the organization', 'projects', true, '2026-10-09 11:19:24.919141+00', '2026-10-09 11:19:24.919141+00', false),
	('a9483194-34af-4db5-86b0-ef24defc12ea', 'content.paths', 'Learning Paths', 'Access learning paths: problem lists and AI roadmaps', 'content', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', false),
	('1aacbbf4-3dde-4720-8ee5-1d47f7ca1edb', 'labauthor.compose', 'Compose Lab Recipes', 'Browse the lab block library and compose, validate and build lab recipes', 'labs', true, '2026-10-09 11:19:30.706146+00', '2026-10-09 11:19:30.706146+00', false),
	('167da66d-436c-48b1-b819-274ac10ad126', 'admin.manage_roles', 'Manage Roles', 'Create and edit tenant-owned roles', 'admin', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', true),
	('9e3536d0-ff47-4457-ad5b-bda8dd10eac1', 'labauthor.manage_blocks', 'Manage Lab Text Blocks', 'Create, edit and delete organization-owned lab text blocks (ticket, hints, rubric, presets)', 'labs', true, '2026-10-09 11:19:30.706146+00', '2026-10-09 11:19:30.706146+00', false),
	('b452c544-ff11-4e5c-af2d-ae9c8b9874d1', 'messaging.moderate', 'Moderate Messaging', 'Resolve, pin, promote and delete batch messages, reorder FAQs, and read every batch conversation in the org', 'messaging', true, '2026-10-25 14:19:55.57931+00', '2026-10-25 14:19:55.57931+00', false),
	('5bd4326e-2d6e-431e-afd1-411486b1da53', 'wiki.manage_spaces', 'Manage Wiki Content', 'Read every course wiki space, see drafts, create pages and templates, edit own pages', 'content', true, '2026-10-25 14:19:55.57931+00', '2026-10-25 14:19:55.57931+00', false),
	('473ca95e-c9ae-4858-9dec-c5acdd3d1f83', 'wiki.create_spaces', 'Create Wiki Spaces', 'Create org-wide and course-linked wiki spaces', 'content', true, '2026-10-25 14:19:55.57931+00', '2026-10-25 14:19:55.57931+00', false),
	('aac97b45-8806-4836-9b99-b78cd91846c2', 'mentoring.claim_tickets', 'Claim Mentor Tickets', 'Claim open mentor tickets from the org queue', 'mentoring', true, '2026-10-25 14:19:55.57931+00', '2026-10-25 14:19:55.57931+00', false),
	('f5a553a1-3fc7-46df-a8a0-a566c4ec3e0c', 'groups.manage', 'Manage Groups', 'Create, organise and staff groups; lifts mentor scoping across the org', 'groups', true, '2026-12-17 09:16:07.441153+00', '2026-12-17 09:16:07.441153+00', false),
	('405c0f42-86e3-4aa4-89d0-584c60629504', 'admin.manage_security', 'Manage Organisation Security', 'Domains, sign-in and AI connector settings, and organisation activation; owners only', 'admin', true, '2026-12-17 09:16:07.933896+00', '2026-12-17 09:16:07.933896+00', true),
	('4001f3f1-1a57-4654-a730-001edb294c94', 'admin.manage_members', 'Manage Members', 'Invite, remove, and update org members', 'admin', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', true),
	('ff117d7a-08a5-4aa1-b5af-720e5889e9e8', 'admin.manage_permissions', 'Manage Permissions', 'Assign permissions to roles', 'admin', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', true),
	('667590df-e8cd-4d73-b2e0-f959f912fca3', 'admin.manage_org', 'Manage Organisation', 'Update org settings, seat limits, and status', 'admin', true, '2026-07-10 02:05:37.104946+00', '2026-07-10 02:05:37.104946+00', true),
	('0e0a6c46-051e-4165-8da6-b2fb1874aa28', 'content.tasks', 'Tasks', 'Access the personal task store (What Now?, Plan Day, board, diary checklist)', 'content', true, '2026-12-17 09:16:10.689992+00', '2026-12-17 09:16:10.689992+00', false),
	('8eb13a99-bf2e-422d-9582-f1cc34580cb8', 'content.entries', 'Entries', 'Access the personal learning journal and diary', 'content', true, '2026-12-17 09:16:10.890004+00', '2026-12-17 09:16:10.890004+00', false),
	('b9796c68-a5b9-45d4-a45d-aade0f4a7236', 'content.import', 'Import Content Bundles', 'Upload, verify, pin and yank course content releases', 'content', true, '2026-12-17 09:16:13.937512+00', '2026-12-17 09:16:13.937512+00', false),
	('ebced9a0-be6d-4c57-8dff-4e13be87a14d', 'content.read', 'View Content Releases', 'List the content releases of the organisation', 'content', true, '2026-12-17 09:16:13.937512+00', '2026-12-17 09:16:13.937512+00', false),
	('9fb8ec21-8982-40f5-96d5-da5cf45e9731', 'content.approve', 'Approve Content Releases', 'Approve or reject verified course content releases before they are served', 'content', true, '2026-12-17 09:16:15.122097+00', '2026-12-17 09:16:15.122097+00', false),
	('c1f41a2f-c500-4075-ac85-298051e0c1b5', 'admin.view_reports', 'View Learner Reports', 'View and export learner progress reports for the organisation', 'admin', true, '2026-12-17 09:16:19.431502+00', '2026-12-17 09:16:19.431502+00', false),
	('e1934747-4142-414b-8b85-9db80eaaf266', 'admin.manage_assignments', 'Manage Assignments', 'Assign courses and paths to groups or people with due dates and track completion', 'admin', true, '2026-12-17 09:16:19.591479+00', '2026-12-17 09:16:19.591479+00', false),
	('a39c9b10-4e01-4cce-ba6a-820883600734', 'payments.manage_regional_pricing', 'Manage Regional Pricing', 'Turn on purchasing-power pricing and set per-country discounts', 'payments', true, '2026-12-17 09:16:24.702046+00', '2026-12-17 09:16:24.702046+00', false),
	('e0618531-2cff-4fc0-a268-de7d36618a5a', 'contests.manage', 'Manage Contests', 'Create, schedule and publish coding contests and see the live scoreboard during a freeze', 'contests', true, '2026-12-17 09:16:24.890066+00', '2026-12-17 09:16:24.890066+00', false),
	('1989d918-35cc-464a-aa36-aefcac294ba0', 'integrity.review', 'Review Code Similarity', 'See and resolve code-similarity flags on accepted practice, contest and assessment answers', 'integrity', true, '2026-12-17 09:16:25.094059+00', '2026-12-17 09:16:25.094059+00', false);


--
-- Data for Name: plan_limits; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.plan_limits VALUES
	('702b1127-b411-4cd6-9ab3-b70c49facbcc', 'org_starter', 'assessments', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('6b164b2b-4f91-4428-82af-2d4d6efdd7b9', 'org_growth', 'assessments', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('da88658e-9b5a-4ff8-8a3e-3711144e32f2', 'org_enterprise', 'assessments', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('dc3baf23-c2fe-42b3-a5ee-4a9c40c6a571', 'org_starter', 'gitlab_integration', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('d7ac994f-93a2-4025-9b93-518ccaf28666', 'org_growth', 'gitlab_integration', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('4783b579-a368-4c4a-9b67-225532a951b8', 'org_enterprise', 'gitlab_integration', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('b272bc1f-ce3b-4123-8bc6-468d87bdfd20', 'individual_free', 'system_design', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('f7082f60-3f00-4f80-860d-ed6529c2e663', 'individual_plus', 'system_design', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('f2dfeac8-080c-482c-bc1c-a4357fddbafe', 'individual_pro', 'system_design', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('da6e8cb6-1d29-4db8-95b8-e014c8d7540c', 'individual_free', 'interview_board', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('15a70866-9fde-4895-9b32-9a435426ad3d', 'individual_plus', 'interview_board', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('eb740263-ff15-4d1c-aa59-e3dd71e5e4c5', 'individual_pro', 'interview_board', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('1a997a10-3d2f-4974-8130-fe739c4fd4af', 'individual_free', 'load_test', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('c32b34f3-02a1-46f5-b19c-34ba6843ae61', 'individual_plus', 'load_test', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('c70002ca-6284-402d-82f7-b678b46935d0', 'individual_pro', 'load_test', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('dbbb029f-b19e-4cba-ad79-dafad50797db', 'individual_free', 'certificates', 'gate', false, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('82544882-8e8d-4b18-ba76-153e3ac7b798', 'individual_plus', 'certificates', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('ee12387f-c910-41e1-b33a-7aa21926e212', 'individual_pro', 'certificates', 'gate', true, NULL, NULL, NULL, '2026-10-09 11:19:17.211959+00'),
	('0e9f7b0e-b3d6-4529-8996-a3d5b7a7e4cf', 'individual_free', 'lab_sessions_concurrent', 'quota', NULL, 1, 'concurrent', NULL, '2026-10-09 11:19:17.211959+00'),
	('f1ed3512-290c-4bc1-a9ec-6cec4a4f6099', 'individual_plus', 'lab_sessions_concurrent', 'quota', NULL, 2, 'concurrent', NULL, '2026-10-09 11:19:17.211959+00'),
	('80e5edc4-87ef-4a65-a759-faa81781522d', 'individual_pro', 'lab_sessions_concurrent', 'quota', NULL, 3, 'concurrent', NULL, '2026-10-09 11:19:17.211959+00'),
	('d91102d6-08a7-4955-b304-72fa3c981c6c', 'individual_free', 'lab_hours', 'quota', NULL, 3, 'month', NULL, '2026-10-09 11:19:17.211959+00'),
	('b7cf20a1-1705-4948-9aad-71c4b8329d0b', 'individual_plus', 'lab_hours', 'quota', NULL, 15, 'month', NULL, '2026-10-09 11:19:17.211959+00'),
	('3004ec6c-4870-427f-8c0d-9c510754b0c2', 'individual_pro', 'lab_hours', 'quota', NULL, 40, 'month', NULL, '2026-10-09 11:19:17.211959+00'),
	('feabc69c-8cb0-4baf-a80c-070ad6717684', 'individual_free', 'login_sessions', 'quota', NULL, 2, 'concurrent', NULL, '2026-12-17 09:16:17.201937+00'),
	('4b10b7a9-bb34-44b2-a585-e8c6611ff68e', 'individual_plus', 'login_sessions', 'quota', NULL, 2, 'concurrent', NULL, '2026-12-17 09:16:17.201937+00'),
	('5ea695c3-6758-4900-bc62-4faf25afd9d3', 'individual_pro', 'login_sessions', 'quota', NULL, 2, 'concurrent', NULL, '2026-12-17 09:16:17.201937+00'),
	('8545bbe1-3281-4b62-ac99-62304557eca7', 'org_starter', 'storage_bytes', 'quota', NULL, 5368709120, 'total', NULL, '2026-12-17 09:16:19.25143+00'),
	('4b86e224-fb3d-4530-8106-e3a9e4828bfa', 'org_growth', 'storage_bytes', 'quota', NULL, 53687091200, 'total', NULL, '2026-12-17 09:16:19.25143+00');


--
-- Data for Name: platform_admin_prefs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: platform_audit_logs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: platform_settings; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: ppp_factors; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.ppp_factors VALUES
	('US', 1.00, '2026-12-17 09:16:24.702046+00'),
	('CA', 0.95, '2026-12-17 09:16:24.702046+00'),
	('GB', 0.92, '2026-12-17 09:16:24.702046+00'),
	('AU', 0.90, '2026-12-17 09:16:24.702046+00'),
	('DE', 0.88, '2026-12-17 09:16:24.702046+00'),
	('FR', 0.88, '2026-12-17 09:16:24.702046+00'),
	('JP', 0.85, '2026-12-17 09:16:24.702046+00'),
	('CH', 0.80, '2026-12-17 09:16:24.702046+00'),
	('SE', 0.85, '2026-12-17 09:16:24.702046+00'),
	('NO', 0.75, '2026-12-17 09:16:24.702046+00'),
	('BR', 0.50, '2026-12-17 09:16:24.702046+00'),
	('MX', 0.55, '2026-12-17 09:16:24.702046+00'),
	('RU', 0.45, '2026-12-17 09:16:24.702046+00'),
	('CN', 0.60, '2026-12-17 09:16:24.702046+00'),
	('TR', 0.50, '2026-12-17 09:16:24.702046+00'),
	('AR', 0.40, '2026-12-17 09:16:24.702046+00'),
	('ZA', 0.45, '2026-12-17 09:16:24.702046+00'),
	('TH', 0.55, '2026-12-17 09:16:24.702046+00'),
	('MY', 0.60, '2026-12-17 09:16:24.702046+00'),
	('PL', 0.65, '2026-12-17 09:16:24.702046+00'),
	('IN', 0.30, '2026-12-17 09:16:24.702046+00'),
	('PK', 0.25, '2026-12-17 09:16:24.702046+00'),
	('BD', 0.20, '2026-12-17 09:16:24.702046+00'),
	('NG', 0.25, '2026-12-17 09:16:24.702046+00'),
	('EG', 0.35, '2026-12-17 09:16:24.702046+00'),
	('ID', 0.40, '2026-12-17 09:16:24.702046+00'),
	('PH', 0.40, '2026-12-17 09:16:24.702046+00'),
	('VN', 0.35, '2026-12-17 09:16:24.702046+00'),
	('KE', 0.30, '2026-12-17 09:16:24.702046+00'),
	('GH', 0.25, '2026-12-17 09:16:24.702046+00'),
	('UA', 0.35, '2026-12-17 09:16:24.702046+00'),
	('RO', 0.55, '2026-12-17 09:16:24.702046+00'),
	('BG', 0.50, '2026-12-17 09:16:24.702046+00'),
	('RS', 0.45, '2026-12-17 09:16:24.702046+00'),
	('CO', 0.45, '2026-12-17 09:16:24.702046+00'),
	('PE', 0.45, '2026-12-17 09:16:24.702046+00'),
	('CL', 0.60, '2026-12-17 09:16:24.702046+00'),
	('VE', 0.20, '2026-12-17 09:16:24.702046+00'),
	('MA', 0.40, '2026-12-17 09:16:24.702046+00'),
	('TN', 0.40, '2026-12-17 09:16:24.702046+00'),
	('ET', 0.15, '2026-12-17 09:16:24.702046+00'),
	('TZ', 0.20, '2026-12-17 09:16:24.702046+00'),
	('LK', 0.30, '2026-12-17 09:16:24.702046+00'),
	('NP', 0.20, '2026-12-17 09:16:24.702046+00'),
	('MM', 0.25, '2026-12-17 09:16:24.702046+00'),
	('KH', 0.25, '2026-12-17 09:16:24.702046+00');


--
-- Data for Name: practice_question_bank; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: presence_learners; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: presence_stats; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: presence_visitor_history; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: pricing_tiers; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.pricing_tiers VALUES
	('individual_free', 'individual', 1, 'Free', '₹0', 'forever', 'Enough to actually learn something.', '["Enroll in free courses, no limit", "Coding problems, quizzes, and spaced-repetition flashcards", "3 lab-hours a month, 1 lab session at a time", "Public practice tests — no account needed to try them"]', 'Start learning free', false, '/register', false, NULL, '2026-12-17 09:16:21.842961+00'),
	('individual_plus', 'individual', 2, 'Plus', '₹299', '/month', 'For steady, self-paced study.', '["Everything in Free", "15 lab-hours a month, 2 lab sessions at a time", "Verifiable completion certificates"]', 'Coming soon', true, NULL, false, NULL, '2026-12-17 09:16:21.842961+00'),
	('org_starter', 'org', 1, 'Starter', '₹0', 'up to 10 seats', 'Everything you need to run one cohort.', '["Up to 10 members", "Admin, instructor, mentor, and student roles", "Shared course library and wiki", "Batch chat for each cohort", "Mentor session booking", "Audit log for admins"]', 'Set up your organization', false, '/org/create', false, NULL, '2026-12-17 09:16:21.842961+00'),
	('org_enterprise', 'org', 3, 'Enterprise', 'Custom', 'priced per program', 'For large programs with custom requirements.', '["Everything in Growth", "SSO and custom domain", "Dedicated support and a custom AI token budget"]', 'Coming soon', true, NULL, false, NULL, '2026-12-17 09:16:21.842961+00'),
	('org_growth', 'org', 2, 'Growth', '₹499', '/seat/month', 'For programs that need proof of learning.', '["Everything in Starter", "Unlimited seats", "Proctored assessments with auto-grading and analytics", "Anonymous public tests for candidate screening", "GitLab integration for graded submissions"]', 'Coming soon', true, NULL, false, NULL, '2026-12-17 09:16:21.842961+00'),
	('individual_pro', 'individual', 3, 'Pro', '₹799', '/month', 'For interview prep on a deadline.', '["Everything in Free", "40 lab-hours a month, 3 lab sessions at a time", "System design canvas", "Live interview board", "Load-test simulator"]', 'Coming soon', true, NULL, false, NULL, '2026-12-17 09:16:25.490068+00');


--
-- Data for Name: project_applications; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_assignments; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_checkpoints; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_design_proposals; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_design_votes; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_interests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_meetings; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_members; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_originality_matches; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_originality_reports; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_requirements; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_team_checkpoints; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_team_members; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_teams; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_track_members; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: project_tracks; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: projects; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: purchases; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: push_subscriptions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: question_categories; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: question_versions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: questions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: refresh_tokens; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: release_snapshots; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: releases; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: requirement_questions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: requirement_versions; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: revision_digests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: revision_plan_topics; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: revision_plans; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: reward_definitions; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.reward_definitions VALUES
	('0a1071a3-1997-4328-8ae9-b7f2677e1e76', 'first_problem', 'First Blood', 'Solved your first problem.', '🩸', 'bronze', 100, 'problem_solved', 1, '2026-07-10 02:05:37.255488+00'),
	('bb4d39ff-2b2e-40ce-9e37-0cfb1368516a', 'problem_10', 'Problem Solver', 'Solved 10 problems.', '⚡', 'bronze', 200, 'problem_solved', 10, '2026-07-10 02:05:37.255488+00'),
	('9447bd2b-154b-4ddb-9d4f-9e4c2a1891d6', 'problem_100', 'Century', 'Solved 100 problems.', '💯', 'silver', 1000, 'problem_solved', 100, '2026-07-10 02:05:37.255488+00'),
	('a98bdc93-f40d-4b1b-a8d2-b48a334862b1', 'streak_7', 'Week Warrior', 'Maintained a 7-day learning streak.', '🔥', 'bronze', 0, 'streak_milestone', 7, '2026-07-10 02:05:37.255488+00'),
	('c8847c56-c29b-48af-9a32-742411ecbf18', 'streak_30', 'Month Master', 'Maintained a 30-day learning streak.', '🌟', 'silver', 0, 'streak_milestone', 30, '2026-07-10 02:05:37.255488+00'),
	('cf816350-bf76-45d7-99db-59a538f9cacd', 'streak_100', 'Centurion', 'Maintained a 100-day learning streak.', '🏆', 'gold', 0, 'streak_milestone', 100, '2026-07-10 02:05:37.255488+00'),
	('0f82c110-4b86-477f-b52a-c00ec6917deb', 'first_course', 'Course Starter', 'Completed your first course.', '📚', 'bronze', 0, 'course_completed', 1, '2026-07-10 02:05:37.255488+00'),
	('dbd14050-037b-4fcf-8687-b423c78fada9', 'course_5', 'Curriculum Champion', 'Completed 5 courses.', '🎓', 'silver', 0, 'course_completed', 5, '2026-07-10 02:05:37.255488+00'),
	('ac25dbaf-6211-4c09-9a06-ca1da597e20e', 'first_cert', 'Certified', 'Earned your first certificate.', '📜', 'silver', 0, 'certificate_earned', 1, '2026-07-10 02:05:37.255488+00'),
	('4753f34c-23fd-4d95-9e7b-56d9f4544f6d', 'cert_5', 'Credential Collector', 'Earned 5 certificates.', '🏅', 'gold', 0, 'certificate_earned', 5, '2026-07-10 02:05:37.255488+00'),
	('98166ecc-2100-4b4c-b1c7-fd84d61e423f', 'level_5', 'Halfway There', 'Reached level 5 (Proficient).', '⚔️', 'silver', 0, 'level_reached', 5, '2026-07-10 02:05:37.255488+00'),
	('9b87d539-e4ba-4ccf-b926-dda7f16b72ef', 'level_10', 'Legend Status', 'Reached the maximum level.', '👑', 'platinum', 0, 'level_reached', 10, '2026-07-10 02:05:37.255488+00'),
	('2970852d-780b-4038-b45d-250f0cd735b2', 'perfect_quiz', 'Perfect Score', 'Achieved a perfect score on an assessment.', '✨', 'bronze', 150, 'quiz_perfect', 1, '2026-07-10 02:05:37.255488+00'),
	('18fe312c-4d98-4e87-8102-5c4503ea6957', 'problem_500', 'Problem Master', 'Solved 500 problems.', '🧠', 'gold', 2500, 'problem_solved', 500, '2026-12-17 09:16:23.002565+00'),
	('b5f4d2cf-dbec-4935-b122-95bbe53e1ade', 'course_10', 'Lifelong Learner', 'Completed 10 courses.', '🏛️', 'gold', 0, 'course_completed', 10, '2026-12-17 09:16:23.002565+00'),
	('4f9bbb60-88e4-49d3-90dc-fb6a672641c2', 'early_bird', 'Early Bird', 'Finished a lesson before 8 AM.', '🌅', 'bronze', 0, 'early_bird', 1, '2026-12-17 09:16:23.002565+00'),
	('dc9c2c4e-8fd4-4cae-8400-c35bd68bccec', 'speed_demon', 'Speed Demon', 'Solved a problem faster than 85% of other solvers.', '🏎️', 'silver', 0, 'speed_demon', 1, '2026-12-17 09:16:23.002565+00'),
	('9285775b-1eb7-4c6c-bf99-6c12f380a9cf', 'contest_winner', 'Contest Winner', 'Finished first in a coding contest.', '👑', 'gold', 500, 'contest_winner', 1, '2026-12-17 09:16:24.890066+00');


--
-- Data for Name: role_permissions; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.role_permissions VALUES
	('11111111-1111-1111-1111-000000000001', '6f649ce6-a417-45e2-9bc7-f3d9638bcd41'),
	('11111111-1111-1111-1111-000000000002', '6f649ce6-a417-45e2-9bc7-f3d9638bcd41'),
	('11111111-1111-1111-1111-000000000002', '1ed1ac19-b663-4f5f-88ba-f412f1174b4f'),
	('11111111-1111-1111-1111-000000000002', '1f73d8a4-428b-4933-b872-7ac1d2df398d'),
	('11111111-1111-1111-1111-000000000002', '4900f2d4-376c-43dd-bd59-79c0054fc25a'),
	('11111111-1111-1111-1111-000000000002', '2f948a72-57ad-4262-9716-96a92101a630'),
	('11111111-1111-1111-1111-000000000002', 'f0869ea2-5f6f-4d08-9e16-dfbb0acdfbd8'),
	('11111111-1111-1111-1111-000000000002', '1867bde5-0e63-4845-8b67-119f0a715a50'),
	('11111111-1111-1111-1111-000000000002', 'a9483194-34af-4db5-86b0-ef24defc12ea'),
	('11111111-1111-1111-1111-000000000002', '87c8bb5f-75b8-48d1-8a34-18e7e3611c28'),
	('11111111-1111-1111-1111-000000000002', 'feafdb7c-4afa-4017-b0c5-2e05babfff8e'),
	('11111111-1111-1111-1111-000000000003', '6f649ce6-a417-45e2-9bc7-f3d9638bcd41'),
	('11111111-1111-1111-1111-000000000003', '1ed1ac19-b663-4f5f-88ba-f412f1174b4f'),
	('11111111-1111-1111-1111-000000000003', '8e9dd6c3-5fb8-4603-8c2e-cce45ebd2a46'),
	('11111111-1111-1111-1111-000000000003', '90fbd19a-fe62-467b-8599-f029374167c6'),
	('11111111-1111-1111-1111-000000000003', '165a09bc-39d3-4238-830f-ad8bdccefabf'),
	('11111111-1111-1111-1111-000000000003', '2513bd10-4338-46eb-b94c-46f257575759'),
	('11111111-1111-1111-1111-000000000003', '3f070164-7bcb-4f3f-acb2-7ca6ce269c50'),
	('11111111-1111-1111-1111-000000000003', '1f73d8a4-428b-4933-b872-7ac1d2df398d'),
	('11111111-1111-1111-1111-000000000003', '4900f2d4-376c-43dd-bd59-79c0054fc25a'),
	('11111111-1111-1111-1111-000000000003', 'cb0354e5-2ba7-4b40-8c97-715bc9c11509'),
	('11111111-1111-1111-1111-000000000003', '4c84291a-f13b-4484-ab39-84959639452f'),
	('11111111-1111-1111-1111-000000000003', '6324637c-94cb-423a-9b1c-76a54b1cf0a9'),
	('11111111-1111-1111-1111-000000000003', '3f2ca5c4-27e6-4426-a424-8c10ca5f0cb6'),
	('11111111-1111-1111-1111-000000000003', 'b772eb01-88e7-4cc6-a0bf-5bc47369288f'),
	('11111111-1111-1111-1111-000000000003', 'e2b247f1-cc49-4b9e-96f9-5a8da4588879'),
	('11111111-1111-1111-1111-000000000003', '580ebb98-1c7c-43c3-b9e1-98be0630e515'),
	('11111111-1111-1111-1111-000000000003', '2f948a72-57ad-4262-9716-96a92101a630'),
	('11111111-1111-1111-1111-000000000003', 'f0869ea2-5f6f-4d08-9e16-dfbb0acdfbd8'),
	('11111111-1111-1111-1111-000000000003', 'a2bc6bd0-7ade-4776-a19c-e29915259075'),
	('11111111-1111-1111-1111-000000000003', '1867bde5-0e63-4845-8b67-119f0a715a50'),
	('11111111-1111-1111-1111-000000000003', 'a9483194-34af-4db5-86b0-ef24defc12ea'),
	('11111111-1111-1111-1111-000000000003', '87c8bb5f-75b8-48d1-8a34-18e7e3611c28'),
	('11111111-1111-1111-1111-000000000003', 'feafdb7c-4afa-4017-b0c5-2e05babfff8e'),
	('11111111-1111-1111-1111-000000000003', 'cf158a23-057e-4025-99e7-e973250028f3'),
	('11111111-1111-1111-1111-000000000004', '6f649ce6-a417-45e2-9bc7-f3d9638bcd41'),
	('11111111-1111-1111-1111-000000000004', '1ed1ac19-b663-4f5f-88ba-f412f1174b4f'),
	('11111111-1111-1111-1111-000000000004', '1f73d8a4-428b-4933-b872-7ac1d2df398d'),
	('11111111-1111-1111-1111-000000000004', '4900f2d4-376c-43dd-bd59-79c0054fc25a'),
	('11111111-1111-1111-1111-000000000004', 'b772eb01-88e7-4cc6-a0bf-5bc47369288f'),
	('11111111-1111-1111-1111-000000000004', '2f948a72-57ad-4262-9716-96a92101a630'),
	('11111111-1111-1111-1111-000000000004', 'f0869ea2-5f6f-4d08-9e16-dfbb0acdfbd8'),
	('11111111-1111-1111-1111-000000000004', '369b2409-0dcc-4f64-8dd7-92a67d6441b3'),
	('11111111-1111-1111-1111-000000000004', '6a8cff4a-426b-4802-b58f-6af1fb84b490'),
	('11111111-1111-1111-1111-000000000004', 'a2bc6bd0-7ade-4776-a19c-e29915259075'),
	('11111111-1111-1111-1111-000000000004', '1867bde5-0e63-4845-8b67-119f0a715a50'),
	('11111111-1111-1111-1111-000000000004', 'a9483194-34af-4db5-86b0-ef24defc12ea'),
	('11111111-1111-1111-1111-000000000004', '87c8bb5f-75b8-48d1-8a34-18e7e3611c28'),
	('11111111-1111-1111-1111-000000000004', 'feafdb7c-4afa-4017-b0c5-2e05babfff8e'),
	('11111111-1111-1111-1111-000000000004', 'cf158a23-057e-4025-99e7-e973250028f3'),
	('11111111-1111-1111-1111-000000000005', '6f649ce6-a417-45e2-9bc7-f3d9638bcd41'),
	('11111111-1111-1111-1111-000000000005', '1ed1ac19-b663-4f5f-88ba-f412f1174b4f'),
	('11111111-1111-1111-1111-000000000005', '8e9dd6c3-5fb8-4603-8c2e-cce45ebd2a46'),
	('11111111-1111-1111-1111-000000000005', '90fbd19a-fe62-467b-8599-f029374167c6'),
	('11111111-1111-1111-1111-000000000005', '165a09bc-39d3-4238-830f-ad8bdccefabf'),
	('11111111-1111-1111-1111-000000000005', '2513bd10-4338-46eb-b94c-46f257575759'),
	('11111111-1111-1111-1111-000000000005', '3f070164-7bcb-4f3f-acb2-7ca6ce269c50'),
	('11111111-1111-1111-1111-000000000005', '1f73d8a4-428b-4933-b872-7ac1d2df398d'),
	('11111111-1111-1111-1111-000000000005', '4900f2d4-376c-43dd-bd59-79c0054fc25a'),
	('11111111-1111-1111-1111-000000000005', 'cb0354e5-2ba7-4b40-8c97-715bc9c11509'),
	('11111111-1111-1111-1111-000000000005', '4c84291a-f13b-4484-ab39-84959639452f'),
	('11111111-1111-1111-1111-000000000005', '6324637c-94cb-423a-9b1c-76a54b1cf0a9'),
	('11111111-1111-1111-1111-000000000005', '3f2ca5c4-27e6-4426-a424-8c10ca5f0cb6'),
	('11111111-1111-1111-1111-000000000005', 'b772eb01-88e7-4cc6-a0bf-5bc47369288f'),
	('11111111-1111-1111-1111-000000000005', 'e2b247f1-cc49-4b9e-96f9-5a8da4588879'),
	('11111111-1111-1111-1111-000000000005', '580ebb98-1c7c-43c3-b9e1-98be0630e515'),
	('11111111-1111-1111-1111-000000000005', 'f0869ea2-5f6f-4d08-9e16-dfbb0acdfbd8'),
	('11111111-1111-1111-1111-000000000005', '369b2409-0dcc-4f64-8dd7-92a67d6441b3'),
	('11111111-1111-1111-1111-000000000005', '6a8cff4a-426b-4802-b58f-6af1fb84b490'),
	('11111111-1111-1111-1111-000000000005', 'a2bc6bd0-7ade-4776-a19c-e29915259075'),
	('11111111-1111-1111-1111-000000000005', '1867bde5-0e63-4845-8b67-119f0a715a50'),
	('11111111-1111-1111-1111-000000000005', 'cf158a23-057e-4025-99e7-e973250028f3'),
	('11111111-1111-1111-1111-000000000005', '4001f3f1-1a57-4654-a730-001edb294c94'),
	('11111111-1111-1111-1111-000000000005', '167da66d-436c-48b1-b819-274ac10ad126'),
	('11111111-1111-1111-1111-000000000005', 'ff117d7a-08a5-4aa1-b5af-720e5889e9e8'),
	('11111111-1111-1111-1111-000000000005', '8166a09f-7fe2-4731-a1af-aa71d6c8200f'),
	('11111111-1111-1111-1111-000000000005', '667590df-e8cd-4d73-b2e0-f959f912fca3'),
	('11111111-1111-1111-1111-000000000003', '89757c35-a068-41d4-a19b-9454b1ed16af'),
	('11111111-1111-1111-1111-000000000005', '89757c35-a068-41d4-a19b-9454b1ed16af'),
	('11111111-1111-1111-1111-000000000005', '57f2f5ab-91ae-459d-923e-8ebe6cec2f01'),
	('11111111-1111-1111-1111-000000000005', '7c38cbff-81b7-46b6-96dd-f350a362eef8'),
	('11111111-1111-1111-1111-000000000002', '6d5fc0a0-7824-4c30-bc00-aacb659be29c'),
	('11111111-1111-1111-1111-000000000003', '66b84856-e05c-4698-8f98-400ccf7f7344'),
	('11111111-1111-1111-1111-000000000004', '66b84856-e05c-4698-8f98-400ccf7f7344'),
	('11111111-1111-1111-1111-000000000005', '66b84856-e05c-4698-8f98-400ccf7f7344'),
	('11111111-1111-1111-1111-000000000003', 'fffb3d38-82f4-4f72-bded-dea80dc48b24'),
	('11111111-1111-1111-1111-000000000005', 'fffb3d38-82f4-4f72-bded-dea80dc48b24'),
	('11111111-1111-1111-1111-000000000005', 'b49ef960-0276-4ed3-81f9-48563f1771e2'),
	('11111111-1111-1111-1111-000000000003', '7f57e00f-37d1-45f3-8bd2-4cac9685218b'),
	('11111111-1111-1111-1111-000000000005', '7f57e00f-37d1-45f3-8bd2-4cac9685218b'),
	('11111111-1111-1111-1111-000000000005', '0bbf117d-6a58-40f9-b8bc-86a76a0c25b4'),
	('11111111-1111-1111-1111-000000000006', '0bbf117d-6a58-40f9-b8bc-86a76a0c25b4'),
	('11111111-1111-1111-1111-000000000005', '3b6aaa56-76c5-41a4-bad8-19013ac0b25a'),
	('11111111-1111-1111-1111-000000000005', '947822e6-5667-478c-8170-43cec4b809e7'),
	('11111111-1111-1111-1111-000000000003', 'a1c9c9c1-6b8b-4b6a-9b0f-2f9c8f2d7e11'),
	('11111111-1111-1111-1111-000000000004', 'a1c9c9c1-6b8b-4b6a-9b0f-2f9c8f2d7e11'),
	('11111111-1111-1111-1111-000000000005', 'a1c9c9c1-6b8b-4b6a-9b0f-2f9c8f2d7e11'),
	('11111111-1111-1111-1111-000000000003', 'f026a66a-2eb5-4828-9a83-292c4998b8f4'),
	('11111111-1111-1111-1111-000000000005', 'f026a66a-2eb5-4828-9a83-292c4998b8f4'),
	('11111111-1111-1111-1111-000000000005', '9978592a-93f1-4369-8c7a-2a98ae1eef29');
INSERT INTO public.role_permissions VALUES
	('11111111-1111-1111-1111-000000000004', '9978592a-93f1-4369-8c7a-2a98ae1eef29'),
	('11111111-1111-1111-1111-000000000003', '9978592a-93f1-4369-8c7a-2a98ae1eef29'),
	('11111111-1111-1111-1111-000000000005', 'cdd5a972-bcda-42e0-b2fa-9e49696ca26e'),
	('11111111-1111-1111-1111-000000000005', '1aacbbf4-3dde-4720-8ee5-1d47f7ca1edb'),
	('11111111-1111-1111-1111-000000000003', '1aacbbf4-3dde-4720-8ee5-1d47f7ca1edb'),
	('11111111-1111-1111-1111-000000000005', '9e3536d0-ff47-4457-ad5b-bda8dd10eac1'),
	('11111111-1111-1111-1111-000000000003', '9e3536d0-ff47-4457-ad5b-bda8dd10eac1'),
	('11111111-1111-1111-1111-000000000004', '6d5fc0a0-7824-4c30-bc00-aacb659be29c'),
	('11111111-1111-1111-1111-000000000003', '6d5fc0a0-7824-4c30-bc00-aacb659be29c'),
	('11111111-1111-1111-1111-000000000004', 'db60237b-04d8-4efc-aa4f-7713972fadc9'),
	('11111111-1111-1111-1111-000000000003', 'db60237b-04d8-4efc-aa4f-7713972fadc9'),
	('11111111-1111-1111-1111-000000000002', 'db60237b-04d8-4efc-aa4f-7713972fadc9'),
	('11111111-1111-1111-1111-000000000005', 'b452c544-ff11-4e5c-af2d-ae9c8b9874d1'),
	('11111111-1111-1111-1111-000000000004', 'b452c544-ff11-4e5c-af2d-ae9c8b9874d1'),
	('11111111-1111-1111-1111-000000000003', 'b452c544-ff11-4e5c-af2d-ae9c8b9874d1'),
	('11111111-1111-1111-1111-000000000005', '5bd4326e-2d6e-431e-afd1-411486b1da53'),
	('11111111-1111-1111-1111-000000000004', '5bd4326e-2d6e-431e-afd1-411486b1da53'),
	('11111111-1111-1111-1111-000000000003', '5bd4326e-2d6e-431e-afd1-411486b1da53'),
	('11111111-1111-1111-1111-000000000005', '473ca95e-c9ae-4858-9dec-c5acdd3d1f83'),
	('11111111-1111-1111-1111-000000000003', '473ca95e-c9ae-4858-9dec-c5acdd3d1f83'),
	('11111111-1111-1111-1111-000000000004', 'aac97b45-8806-4836-9b99-b78cd91846c2'),
	('11111111-1111-1111-1111-000000000003', 'f5a553a1-3fc7-46df-a8a0-a566c4ec3e0c'),
	('11111111-1111-1111-1111-000000000005', 'f5a553a1-3fc7-46df-a8a0-a566c4ec3e0c'),
	('11f72240-107f-4d08-b318-bc1dc5c69f77', '405c0f42-86e3-4aa4-89d0-584c60629504'),
	('11111111-1111-1111-1111-000000000002', '0e0a6c46-051e-4165-8da6-b2fb1874aa28'),
	('11111111-1111-1111-1111-000000000003', '0e0a6c46-051e-4165-8da6-b2fb1874aa28'),
	('11111111-1111-1111-1111-000000000004', '0e0a6c46-051e-4165-8da6-b2fb1874aa28'),
	('11111111-1111-1111-1111-000000000002', '8eb13a99-bf2e-422d-9582-f1cc34580cb8'),
	('11111111-1111-1111-1111-000000000003', '8eb13a99-bf2e-422d-9582-f1cc34580cb8'),
	('11111111-1111-1111-1111-000000000004', '8eb13a99-bf2e-422d-9582-f1cc34580cb8'),
	('11111111-1111-1111-1111-000000000005', 'b9796c68-a5b9-45d4-a45d-aade0f4a7236'),
	('11111111-1111-1111-1111-000000000005', 'ebced9a0-be6d-4c57-8dff-4e13be87a14d'),
	('11111111-1111-1111-1111-000000000005', '9fb8ec21-8982-40f5-96d5-da5cf45e9731'),
	('11111111-1111-1111-1111-000000000005', 'c1f41a2f-c500-4075-ac85-298051e0c1b5'),
	('11111111-1111-1111-1111-000000000005', 'e1934747-4142-414b-8b85-9db80eaaf266'),
	('11111111-1111-1111-1111-000000000005', 'a39c9b10-4e01-4cce-ba6a-820883600734'),
	('11111111-1111-1111-1111-000000000003', 'e0618531-2cff-4fc0-a268-de7d36618a5a'),
	('11111111-1111-1111-1111-000000000005', 'e0618531-2cff-4fc0-a268-de7d36618a5a'),
	('11111111-1111-1111-1111-000000000003', '1989d918-35cc-464a-aa36-aefcac294ba0'),
	('11111111-1111-1111-1111-000000000005', '1989d918-35cc-464a-aa36-aefcac294ba0');


--
-- Data for Name: roles; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.roles VALUES
	('11111111-1111-1111-1111-000000000001', NULL, 'viewer', 'Read-only access to published content', true, false, true, '2026-07-10 02:05:37.109031+00', '2026-07-10 02:05:37.109031+00'),
	('11111111-1111-1111-1111-000000000002', NULL, 'member', 'Standard learner — courses, practice, tools', true, false, true, '2026-07-10 02:05:37.109031+00', '2026-07-10 02:05:37.109031+00'),
	('11111111-1111-1111-1111-000000000003', NULL, 'instructor', 'Course and assessment author', true, false, true, '2026-07-10 02:05:37.109031+00', '2026-07-10 02:05:37.109031+00'),
	('11111111-1111-1111-1111-000000000004', NULL, 'mentor', 'Mentoring and batch supervision', true, false, true, '2026-07-10 02:05:37.109031+00', '2026-07-10 02:05:37.109031+00'),
	('11111111-1111-1111-1111-000000000005', NULL, 'tenant_admin', 'Full organisation administration', true, false, true, '2026-07-10 02:05:37.109031+00', '2026-07-10 02:05:37.109031+00'),
	('11111111-1111-1111-1111-000000000006', NULL, 'support_agent', 'Support ticket queue — view, reply, triage, and get notified', true, false, true, '2026-08-10 00:00:00+00', '2026-08-10 00:00:00+00'),
	('11f72240-107f-4d08-b318-bc1dc5c69f77', NULL, 'org_owner', 'Organisation owner — security settings on top of tenant_admin', true, false, true, '2026-12-17 09:16:07.933896+00', '2026-12-17 09:16:07.933896+00');


--
-- Data for Name: scim_tokens; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: session_credit_ledger; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: session_credit_packs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: similarity_flags; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: skill_targets; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.skill_targets VALUES
	('1a71c3b5-804b-4c7a-ab39-7b3906a57d30', NULL, 'web_development', 'html/css', 3, '2026-12-17 09:16:14.097463+00'),
	('110d3a97-a86e-46d1-a721-1e060361495f', NULL, 'web_development', 'javascript', 3, '2026-12-17 09:16:14.097463+00'),
	('73af260a-de0a-4f93-bb8e-be1fb9188579', NULL, 'web_development', 'react', 3, '2026-12-17 09:16:14.097463+00'),
	('d9c46fcf-49f2-40c6-bcc7-0ee784347ea6', NULL, 'web_development', 'node.js', 2, '2026-12-17 09:16:14.097463+00'),
	('74a69589-a4bd-45e1-9029-eb8b409cd16b', NULL, 'web_development', 'typescript', 2, '2026-12-17 09:16:14.097463+00'),
	('fe00e687-ac27-4b35-9425-709bfe37bd17', NULL, 'web_development', 'system design', 2, '2026-12-17 09:16:14.097463+00'),
	('85f36aac-4141-45f2-8ed2-0b8351ad47b8', NULL, 'data_science', 'python', 3, '2026-12-17 09:16:14.097463+00'),
	('9a842d69-55fc-46db-9048-f5b09b10e017', NULL, 'data_science', 'statistics', 3, '2026-12-17 09:16:14.097463+00'),
	('634782fb-87f4-4852-b89a-0aa98902c846', NULL, 'data_science', 'pandas', 3, '2026-12-17 09:16:14.097463+00'),
	('92bbce39-8fe7-40a4-9788-bed0087925d2', NULL, 'data_science', 'machine learning', 2, '2026-12-17 09:16:14.097463+00');


--
-- Data for Name: social_accounts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: sprint_commitments; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: sprints; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: srs_items; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: standup_updates; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: system_design_attempts; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: system_design_chat_messages; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: task_links; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: task_templates; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: tasks; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: test_templates; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: tutor_memory; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: usage_counters; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_achievements; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_concept_state; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_feature_flags; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_learning_patterns; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_mfa; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_mfa_recovery_codes; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_page_visits; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_path_preferences; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_paths; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_permission_overrides; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_privacy_settings; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_problem_progress; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_profiles; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_roles; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: user_stats; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: users; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: webauthn_credentials; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: whats_new_entries; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: wiki_pages; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: wiki_spaces; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_item_assignees; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_item_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_item_gitlab; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_item_links; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_item_reviews; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_item_time_logs; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: work_items; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: workspace_ai_cache; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: workspace_digests; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: workspace_projects; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: xp_events; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Name: attempt_events_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.attempt_events_id_seq', 1, false);


--
-- Name: audit_logs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.audit_logs_id_seq', 1, false);


--
-- Name: auth_events_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.auth_events_id_seq', 1, false);


--
-- Name: job_runs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.job_runs_id_seq', 1, false);


--
-- Name: lab_activity_events_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.lab_activity_events_id_seq', 1, false);


--
-- Name: lab_capacity_rejections_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.lab_capacity_rejections_id_seq', 1, false);


--
-- Name: lab_usage_events_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.lab_usage_events_id_seq', 1, false);


--
-- Name: notebook_undo_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.notebook_undo_id_seq', 1, false);


--
-- Name: platform_audit_logs_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.platform_audit_logs_id_seq', 1, false);


--
-- Name: receipt_number_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.receipt_number_seq', 1, false);


--
-- Name: work_item_events_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.work_item_events_id_seq', 1, false);


--
-- Name: xp_events_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.xp_events_id_seq', 1, false);


--
-- Name: access_requests access_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_requests
    ADD CONSTRAINT access_requests_pkey PRIMARY KEY (id);


--
-- Name: account_tier_changes account_tier_changes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.account_tier_changes
    ADD CONSTRAINT account_tier_changes_pkey PRIMARY KEY (id);


--
-- Name: ai_org_budgets ai_org_budgets_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_org_budgets
    ADD CONSTRAINT ai_org_budgets_pkey PRIMARY KEY (org_id);


--
-- Name: ai_org_month_spend ai_org_month_spend_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_org_month_spend
    ADD CONSTRAINT ai_org_month_spend_pkey PRIMARY KEY (org_id, month);


--
-- Name: ai_usage_daily ai_usage_daily_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_usage_daily
    ADD CONSTRAINT ai_usage_daily_pkey PRIMARY KEY (id);


--
-- Name: ai_usage_events ai_usage_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_usage_events
    ADD CONSTRAINT ai_usage_events_pkey PRIMARY KEY (id);


--
-- Name: assessment_attempts assessment_attempts_assessment_id_user_id_attempt_number_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_attempts
    ADD CONSTRAINT assessment_attempts_assessment_id_user_id_attempt_number_key UNIQUE (assessment_id, user_id, attempt_number);


--
-- Name: assessment_attempts assessment_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_attempts
    ADD CONSTRAINT assessment_attempts_pkey PRIMARY KEY (id);


--
-- Name: assessment_questions assessment_questions_assessment_id_question_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_questions
    ADD CONSTRAINT assessment_questions_assessment_id_question_id_key UNIQUE (assessment_id, question_id);


--
-- Name: assessment_questions assessment_questions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_questions
    ADD CONSTRAINT assessment_questions_pkey PRIMARY KEY (id);


--
-- Name: assessments assessments_org_id_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessments
    ADD CONSTRAINT assessments_org_id_slug_key UNIQUE (org_id, slug);


--
-- Name: assessments assessments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessments
    ADD CONSTRAINT assessments_pkey PRIMARY KEY (id);


--
-- Name: assessments assessments_short_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessments
    ADD CONSTRAINT assessments_short_code_key UNIQUE (short_code);


--
-- Name: attempt_answers attempt_answers_attempt_id_assessment_question_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_attempt_id_assessment_question_id_key UNIQUE (attempt_id, assessment_question_id);


--
-- Name: attempt_answers attempt_answers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_pkey PRIMARY KEY (id);


--
-- Name: attempt_events attempt_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_events
    ADD CONSTRAINT attempt_events_pkey PRIMARY KEY (id);


--
-- Name: audit_logs audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_pkey PRIMARY KEY (id);


--
-- Name: auth_events auth_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_events
    ADD CONSTRAINT auth_events_pkey PRIMARY KEY (id);


--
-- Name: auth_tokens auth_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_tokens
    ADD CONSTRAINT auth_tokens_pkey PRIMARY KEY (id);


--
-- Name: backup_runs backup_runs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.backup_runs
    ADD CONSTRAINT backup_runs_pkey PRIMARY KEY (id);


--
-- Name: brief_approvals brief_approvals_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.brief_approvals
    ADD CONSTRAINT brief_approvals_pkey PRIMARY KEY (project_id, requirement_version, approver_id);


--
-- Name: calendar_events calendar_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT calendar_events_pkey PRIMARY KEY (id);


--
-- Name: captures captures_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.captures
    ADD CONSTRAINT captures_pkey PRIMARY KEY (id);


--
-- Name: certificates certificates_attempt_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_attempt_unique UNIQUE (final_test_attempt_id);


--
-- Name: certificates certificates_cert_uuid_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_cert_uuid_unique UNIQUE (cert_uuid);


--
-- Name: certificates certificates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_pkey PRIMARY KEY (id);


--
-- Name: change_requests change_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT change_requests_pkey PRIMARY KEY (id);


--
-- Name: code_fingerprints code_fingerprints_coding_submission_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_coding_submission_id_key UNIQUE (coding_submission_id);


--
-- Name: code_fingerprints code_fingerprints_contest_submission_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_contest_submission_id_key UNIQUE (contest_submission_id);


--
-- Name: code_fingerprints code_fingerprints_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_pkey PRIMARY KEY (id);


--
-- Name: code_fingerprints code_fingerprints_practice_submission_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_practice_submission_id_key UNIQUE (practice_submission_id);


--
-- Name: coding_problem_bookmarks coding_problem_bookmarks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_bookmarks
    ADD CONSTRAINT coding_problem_bookmarks_pkey PRIMARY KEY (user_id, problem_id);


--
-- Name: coding_problem_submissions coding_problem_submissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_submissions
    ADD CONSTRAINT coding_problem_submissions_pkey PRIMARY KEY (id);


--
-- Name: coding_problems coding_problems_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problems
    ADD CONSTRAINT coding_problems_pkey PRIMARY KEY (id);


--
-- Name: coding_submissions coding_submissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_submissions
    ADD CONSTRAINT coding_submissions_pkey PRIMARY KEY (id);


--
-- Name: comments comments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_pkey PRIMARY KEY (id);


--
-- Name: completions completions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.completions
    ADD CONSTRAINT completions_pkey PRIMARY KEY (id);


--
-- Name: concept_attempts concept_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_attempts
    ADD CONSTRAINT concept_attempts_pkey PRIMARY KEY (id);


--
-- Name: concept_links concept_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_links
    ADD CONSTRAINT concept_links_pkey PRIMARY KEY (user_id, concept_key, ref_type, ref_id);


--
-- Name: concept_sections concept_sections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_sections
    ADD CONSTRAINT concept_sections_pkey PRIMARY KEY (id);


--
-- Name: content_assignments content_assignments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_assignments
    ADD CONSTRAINT content_assignments_pkey PRIMARY KEY (id);


--
-- Name: content_blob_refs content_blob_refs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_blob_refs
    ADD CONSTRAINT content_blob_refs_pkey PRIMARY KEY (release_id, digest);


--
-- Name: content_blobs content_blobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_blobs
    ADD CONSTRAINT content_blobs_pkey PRIMARY KEY (digest);


--
-- Name: content_embeddings content_embeddings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_embeddings
    ADD CONSTRAINT content_embeddings_pkey PRIMARY KEY (source_type, source_id, model);


--
-- Name: content_reactions content_reactions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reactions
    ADD CONSTRAINT content_reactions_pkey PRIMARY KEY (id);


--
-- Name: content_reactions content_reactions_user_id_target_type_target_id_reaction_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reactions
    ADD CONSTRAINT content_reactions_user_id_target_type_target_id_reaction_key UNIQUE (user_id, target_type, target_id, reaction);


--
-- Name: content_release_approval_events content_release_approval_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_release_approval_events
    ADD CONSTRAINT content_release_approval_events_pkey PRIMARY KEY (id);


--
-- Name: content_release_approvals content_release_approvals_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_release_approvals
    ADD CONSTRAINT content_release_approvals_pkey PRIMARY KEY (release_id);


--
-- Name: content_releases content_releases_course_digest_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_releases
    ADD CONSTRAINT content_releases_course_digest_key UNIQUE (course_id, digest);


--
-- Name: content_releases content_releases_course_seq_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_releases
    ADD CONSTRAINT content_releases_course_seq_key UNIQUE (course_id, seq);


--
-- Name: content_releases content_releases_id_course_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_releases
    ADD CONSTRAINT content_releases_id_course_key UNIQUE (id, course_id);


--
-- Name: content_releases content_releases_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_releases
    ADD CONSTRAINT content_releases_pkey PRIMARY KEY (id);


--
-- Name: content_reports content_reports_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reports
    ADD CONSTRAINT content_reports_pkey PRIMARY KEY (id);


--
-- Name: content_verify_jobs content_verify_jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_verify_jobs
    ADD CONSTRAINT content_verify_jobs_pkey PRIMARY KEY (id);


--
-- Name: content_versions content_versions_content_type_content_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_versions
    ADD CONSTRAINT content_versions_content_type_content_id_version_key UNIQUE (content_type, content_id, version);


--
-- Name: content_versions content_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_versions
    ADD CONSTRAINT content_versions_pkey PRIMARY KEY (id);


--
-- Name: contest_participants contest_participants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_participants
    ADD CONSTRAINT contest_participants_pkey PRIMARY KEY (contest_id, user_id);


--
-- Name: contest_problems contest_problems_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_problems
    ADD CONSTRAINT contest_problems_pkey PRIMARY KEY (contest_id, problem_id);


--
-- Name: contest_results contest_results_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_results
    ADD CONSTRAINT contest_results_pkey PRIMARY KEY (contest_id, user_id);


--
-- Name: contest_submissions contest_submissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_submissions
    ADD CONSTRAINT contest_submissions_pkey PRIMARY KEY (id);


--
-- Name: contests contests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contests
    ADD CONSTRAINT contests_pkey PRIMARY KEY (id);


--
-- Name: conversations conversations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_pkey PRIMARY KEY (id);


--
-- Name: coupon_courses coupon_courses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_courses
    ADD CONSTRAINT coupon_courses_pkey PRIMARY KEY (coupon_id, course_id);


--
-- Name: coupon_redemptions coupon_redemptions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_pkey PRIMARY KEY (id);


--
-- Name: coupon_redemptions coupon_redemptions_purchase_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_purchase_key UNIQUE (purchase_id);


--
-- Name: coupons coupons_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupons
    ADD CONSTRAINT coupons_pkey PRIMARY KEY (id);


--
-- Name: course_assets course_assets_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_assets
    ADD CONSTRAINT course_assets_pkey PRIMARY KEY (org_id, storage_key);


--
-- Name: course_bundle_items course_bundle_items_bundle_id_position_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundle_items
    ADD CONSTRAINT course_bundle_items_bundle_id_position_key UNIQUE (bundle_id, "position") DEFERRABLE INITIALLY DEFERRED;


--
-- Name: course_bundle_items course_bundle_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundle_items
    ADD CONSTRAINT course_bundle_items_pkey PRIMARY KEY (bundle_id, course_id);


--
-- Name: course_bundles course_bundles_org_id_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundles
    ADD CONSTRAINT course_bundles_org_id_slug_key UNIQUE (org_id, slug);


--
-- Name: course_bundles course_bundles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundles
    ADD CONSTRAINT course_bundles_pkey PRIMARY KEY (id);


--
-- Name: course_faqs course_faqs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_faqs
    ADD CONSTRAINT course_faqs_pkey PRIMARY KEY (id);


--
-- Name: course_geo_rules course_geo_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_geo_rules
    ADD CONSTRAINT course_geo_rules_pkey PRIMARY KEY (course_id, country_code);


--
-- Name: course_modules course_modules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_pkey PRIMARY KEY (id);


--
-- Name: course_modules course_modules_section_id_position_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_section_id_position_key UNIQUE (section_id, "position") DEFERRABLE INITIALLY DEFERRED;


--
-- Name: purchases course_purchases_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchases
    ADD CONSTRAINT course_purchases_pkey PRIMARY KEY (id);


--
-- Name: course_revision_content course_revision_content_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_revision_content
    ADD CONSTRAINT course_revision_content_pkey PRIMARY KEY (course_id);


--
-- Name: course_sections course_sections_course_id_position_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_sections
    ADD CONSTRAINT course_sections_course_id_position_key UNIQUE (course_id, "position") DEFERRABLE INITIALLY DEFERRED;


--
-- Name: course_sections course_sections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_sections
    ADD CONSTRAINT course_sections_pkey PRIMARY KEY (id);


--
-- Name: courses courses_org_id_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courses
    ADD CONSTRAINT courses_org_id_slug_key UNIQUE (org_id, slug);


--
-- Name: courses courses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courses
    ADD CONSTRAINT courses_pkey PRIMARY KEY (id);


--
-- Name: device_accounts device_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.device_accounts
    ADD CONSTRAINT device_accounts_pkey PRIMARY KEY (device_hash, user_id);


--
-- Name: email_events email_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_events
    ADD CONSTRAINT email_events_pkey PRIMARY KEY (id);


--
-- Name: email_events email_events_provider_event_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_events
    ADD CONSTRAINT email_events_provider_event_id_key UNIQUE (provider, event_id);


--
-- Name: email_log email_log_job_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_log
    ADD CONSTRAINT email_log_job_id_key UNIQUE (job_id);


--
-- Name: email_log email_log_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_log
    ADD CONSTRAINT email_log_pkey PRIMARY KEY (id);


--
-- Name: email_suppressions email_suppressions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_suppressions
    ADD CONSTRAINT email_suppressions_pkey PRIMARY KEY (id);


--
-- Name: enrollments enrollments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_pkey PRIMARY KEY (id);


--
-- Name: enrollments enrollments_user_id_course_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_user_id_course_id_key UNIQUE (user_id, course_id);


--
-- Name: entries entries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.entries
    ADD CONSTRAINT entries_pkey PRIMARY KEY (id);


--
-- Name: feature_config_versions feature_config_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_config_versions
    ADD CONSTRAINT feature_config_versions_pkey PRIMARY KEY (scope, scope_id);


--
-- Name: feature_group_features feature_group_features_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_group_features
    ADD CONSTRAINT feature_group_features_pkey PRIMARY KEY (group_slug, feature_key);


--
-- Name: feature_group_members feature_group_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_group_members
    ADD CONSTRAINT feature_group_members_pkey PRIMARY KEY (group_slug, user_id);


--
-- Name: feature_groups feature_groups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_groups
    ADD CONSTRAINT feature_groups_pkey PRIMARY KEY (slug);


--
-- Name: feedback feedback_kind_subject_user_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_kind_subject_user_key UNIQUE (kind, subject_type, subject_id, user_id);


--
-- Name: feedback feedback_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_pkey PRIMARY KEY (id);


--
-- Name: focus_wall_categories focus_wall_categories_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.focus_wall_categories
    ADD CONSTRAINT focus_wall_categories_pkey PRIMARY KEY (id);


--
-- Name: focus_wall_notes focus_wall_notes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.focus_wall_notes
    ADD CONSTRAINT focus_wall_notes_pkey PRIMARY KEY (id);


--
-- Name: gitlab_commit_files gitlab_commit_files_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commit_files
    ADD CONSTRAINT gitlab_commit_files_pkey PRIMARY KEY (team_id, sha, file_path);


--
-- Name: gitlab_commits gitlab_commits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commits
    ADD CONSTRAINT gitlab_commits_pkey PRIMARY KEY (id);


--
-- Name: gitlab_commits gitlab_commits_team_sha_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commits
    ADD CONSTRAINT gitlab_commits_team_sha_key UNIQUE (team_id, sha);


--
-- Name: gitlab_connections gitlab_connections_org_gitlab_user_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_connections
    ADD CONSTRAINT gitlab_connections_org_gitlab_user_key UNIQUE (org_id, gitlab_user_id);


--
-- Name: gitlab_connections gitlab_connections_org_user_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_connections
    ADD CONSTRAINT gitlab_connections_org_user_key UNIQUE (org_id, user_id);


--
-- Name: gitlab_connections gitlab_connections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_connections
    ADD CONSTRAINT gitlab_connections_pkey PRIMARY KEY (id);


--
-- Name: gitlab_installations gitlab_installations_org_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_installations
    ADD CONSTRAINT gitlab_installations_org_name_key UNIQUE (org_id, name);


--
-- Name: gitlab_installations gitlab_installations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_installations
    ADD CONSTRAINT gitlab_installations_pkey PRIMARY KEY (id);


--
-- Name: gitlab_merge_requests gitlab_merge_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_merge_requests
    ADD CONSTRAINT gitlab_merge_requests_pkey PRIMARY KEY (id);


--
-- Name: gitlab_merge_requests gitlab_merge_requests_team_mr_iid_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_merge_requests
    ADD CONSTRAINT gitlab_merge_requests_team_mr_iid_key UNIQUE (team_id, mr_iid);


--
-- Name: gitlab_objects gitlab_objects_org_id_object_type_gitlab_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_objects
    ADD CONSTRAINT gitlab_objects_org_id_object_type_gitlab_id_key UNIQUE (org_id, object_type, gitlab_id);


--
-- Name: gitlab_objects gitlab_objects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_objects
    ADD CONSTRAINT gitlab_objects_pkey PRIMARY KEY (id);


--
-- Name: gitlab_webhook_events gitlab_webhook_events_org_event_uuid_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_webhook_events
    ADD CONSTRAINT gitlab_webhook_events_org_event_uuid_key UNIQUE (org_id, event_uuid);


--
-- Name: gitlab_webhook_events gitlab_webhook_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_webhook_events
    ADD CONSTRAINT gitlab_webhook_events_pkey PRIMARY KEY (id);


--
-- Name: group_invitations group_invitations_group_id_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_group_id_email_key UNIQUE (group_id, email);


--
-- Name: group_invitations group_invitations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_pkey PRIMARY KEY (id);


--
-- Name: group_invitations group_invitations_token_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_token_hash_key UNIQUE (token_hash);


--
-- Name: group_member_details group_member_details_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_member_details
    ADD CONSTRAINT group_member_details_pkey PRIMARY KEY (group_id, email);


--
-- Name: group_members group_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_pkey PRIMARY KEY (group_id, user_id);


--
-- Name: group_messages group_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_messages
    ADD CONSTRAINT group_messages_pkey PRIMARY KEY (id);


--
-- Name: group_waitlist group_waitlist_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_waitlist
    ADD CONSTRAINT group_waitlist_pkey PRIMARY KEY (group_id, user_id);


--
-- Name: groups groups_id_org_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_id_org_key UNIQUE (id, org_id);


--
-- Name: groups groups_org_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_org_slug_key UNIQUE (org_id, slug);


--
-- Name: groups groups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_pkey PRIMARY KEY (id);


--
-- Name: habits habits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.habits
    ADD CONSTRAINT habits_pkey PRIMARY KEY (id);


--
-- Name: highlight_explanations highlight_explanations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.highlight_explanations
    ADD CONSTRAINT highlight_explanations_pkey PRIMARY KEY (id);


--
-- Name: highlight_explanations highlight_explanations_text_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.highlight_explanations
    ADD CONSTRAINT highlight_explanations_text_hash_key UNIQUE (text_hash);


--
-- Name: idempotency_keys idempotency_keys_idem_key_endpoint_user_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.idempotency_keys
    ADD CONSTRAINT idempotency_keys_idem_key_endpoint_user_id_key UNIQUE (idem_key, endpoint, user_id);


--
-- Name: idempotency_keys idempotency_keys_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.idempotency_keys
    ADD CONSTRAINT idempotency_keys_pkey PRIMARY KEY (id);


--
-- Name: impersonation_sessions impersonation_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.impersonation_sessions
    ADD CONSTRAINT impersonation_sessions_pkey PRIMARY KEY (id);


--
-- Name: interview_evaluations interview_evaluations_attempt_id_question_id_scope_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_evaluations
    ADD CONSTRAINT interview_evaluations_attempt_id_question_id_scope_key UNIQUE (attempt_id, question_id, scope);


--
-- Name: interview_evaluations interview_evaluations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_evaluations
    ADD CONSTRAINT interview_evaluations_pkey PRIMARY KEY (id);


--
-- Name: interview_exp_entries interview_exp_entries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_entries
    ADD CONSTRAINT interview_exp_entries_pkey PRIMARY KEY (id);


--
-- Name: interview_exp_posts interview_exp_posts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_posts
    ADD CONSTRAINT interview_exp_posts_pkey PRIMARY KEY (id);


--
-- Name: interview_exp_qna interview_exp_qna_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna
    ADD CONSTRAINT interview_exp_qna_pkey PRIMARY KEY (id);


--
-- Name: interview_exp_qna_progress interview_exp_qna_progress_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna_progress
    ADD CONSTRAINT interview_exp_qna_progress_pkey PRIMARY KEY (id);


--
-- Name: interview_exp_qna_progress interview_exp_qna_progress_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna_progress
    ADD CONSTRAINT interview_exp_qna_progress_unique UNIQUE (user_id, qna_id);


--
-- Name: interview_prep_plans interview_prep_plans_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_plans
    ADD CONSTRAINT interview_prep_plans_pkey PRIMARY KEY (id);


--
-- Name: interview_prep_rounds interview_prep_rounds_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_rounds
    ADD CONSTRAINT interview_prep_rounds_pkey PRIMARY KEY (id);


--
-- Name: interview_prep_rounds interview_prep_rounds_plan_id_order_index_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_rounds
    ADD CONSTRAINT interview_prep_rounds_plan_id_order_index_key UNIQUE (plan_id, order_index);


--
-- Name: interview_skill_scores interview_skill_scores_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_skill_scores
    ADD CONSTRAINT interview_skill_scores_pkey PRIMARY KEY (id);


--
-- Name: job_runs job_runs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job_runs
    ADD CONSTRAINT job_runs_pkey PRIMARY KEY (id);


--
-- Name: jobs jobs_idempotency_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_idempotency_key_key UNIQUE (idempotency_key);


--
-- Name: jobs jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_pkey PRIMARY KEY (id);


--
-- Name: jti_blocklist jti_blocklist_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jti_blocklist
    ADD CONSTRAINT jti_blocklist_pkey PRIMARY KEY (jti);


--
-- Name: lab_abuse_flags lab_abuse_flags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_abuse_flags
    ADD CONSTRAINT lab_abuse_flags_pkey PRIMARY KEY (id);


--
-- Name: lab_abuse_flags lab_abuse_flags_session_reason_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_abuse_flags
    ADD CONSTRAINT lab_abuse_flags_session_reason_key UNIQUE (session_id, reason);


--
-- Name: lab_activity_events lab_activity_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_activity_events
    ADD CONSTRAINT lab_activity_events_pkey PRIMARY KEY (id);


--
-- Name: lab_ai_drafts lab_ai_drafts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_ai_drafts
    ADD CONSTRAINT lab_ai_drafts_pkey PRIMARY KEY (cache_key);


--
-- Name: lab_ai_interactions lab_ai_interactions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_ai_interactions
    ADD CONSTRAINT lab_ai_interactions_pkey PRIMARY KEY (id);


--
-- Name: lab_block_usages lab_block_usages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_usages
    ADD CONSTRAINT lab_block_usages_pkey PRIMARY KEY (build_id, block_version_id);


--
-- Name: lab_block_versions lab_block_versions_block_id_content_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_versions
    ADD CONSTRAINT lab_block_versions_block_id_content_hash_key UNIQUE (block_id, content_hash);


--
-- Name: lab_block_versions lab_block_versions_block_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_versions
    ADD CONSTRAINT lab_block_versions_block_id_version_key UNIQUE (block_id, version);


--
-- Name: lab_block_versions lab_block_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_versions
    ADD CONSTRAINT lab_block_versions_pkey PRIMARY KEY (id);


--
-- Name: lab_blocks lab_blocks_org_id_block_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_blocks
    ADD CONSTRAINT lab_blocks_org_id_block_key_key UNIQUE NULLS NOT DISTINCT (org_id, block_key);


--
-- Name: lab_blocks lab_blocks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_blocks
    ADD CONSTRAINT lab_blocks_pkey PRIMARY KEY (id);


--
-- Name: lab_build_variants lab_build_variants_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_build_variants
    ADD CONSTRAINT lab_build_variants_pkey PRIMARY KEY (build_id, variant_key);


--
-- Name: lab_builds lab_builds_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_builds
    ADD CONSTRAINT lab_builds_pkey PRIMARY KEY (id);


--
-- Name: lab_capacity_rejections lab_capacity_rejections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_capacity_rejections
    ADD CONSTRAINT lab_capacity_rejections_pkey PRIMARY KEY (id);


--
-- Name: lab_catalog_meta lab_catalog_meta_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_catalog_meta
    ADD CONSTRAINT lab_catalog_meta_pkey PRIMARY KEY (lab_id);


--
-- Name: lab_definitions lab_definitions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_pkey PRIMARY KEY (id);


--
-- Name: lab_image_warmup_stats lab_image_warmup_stats_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_image_warmup_stats
    ADD CONSTRAINT lab_image_warmup_stats_pkey PRIMARY KEY (image);


--
-- Name: lab_recipes lab_recipes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_recipes
    ADD CONSTRAINT lab_recipes_pkey PRIMARY KEY (id);


--
-- Name: lab_sessions lab_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_pkey PRIMARY KEY (id);


--
-- Name: lab_task_completions lab_task_completions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_completions
    ADD CONSTRAINT lab_task_completions_pkey PRIMARY KEY (id);


--
-- Name: lab_task_completions lab_task_completions_session_id_task_version_item_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_completions
    ADD CONSTRAINT lab_task_completions_session_id_task_version_item_id_key UNIQUE (session_id, task_version_item_id);


--
-- Name: lab_task_version_items lab_task_version_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_version_items
    ADD CONSTRAINT lab_task_version_items_pkey PRIMARY KEY (id);


--
-- Name: lab_task_version_items lab_task_version_items_task_version_id_position_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_version_items
    ADD CONSTRAINT lab_task_version_items_task_version_id_position_key UNIQUE (task_version_id, "position");


--
-- Name: lab_task_version_items lab_task_version_items_task_version_id_source_task_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_version_items
    ADD CONSTRAINT lab_task_version_items_task_version_id_source_task_id_key UNIQUE (task_version_id, source_task_id);


--
-- Name: lab_task_versions lab_task_versions_lab_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_versions
    ADD CONSTRAINT lab_task_versions_lab_id_version_key UNIQUE (lab_id, version);


--
-- Name: lab_task_versions lab_task_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_versions
    ADD CONSTRAINT lab_task_versions_pkey PRIMARY KEY (id);


--
-- Name: lab_tasks lab_tasks_lab_id_position_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_tasks
    ADD CONSTRAINT lab_tasks_lab_id_position_key UNIQUE (lab_id, "position");


--
-- Name: lab_tasks lab_tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_tasks
    ADD CONSTRAINT lab_tasks_pkey PRIMARY KEY (id);


--
-- Name: lab_usage_events lab_usage_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_usage_events
    ADD CONSTRAINT lab_usage_events_pkey PRIMARY KEY (id);


--
-- Name: lab_warm_containers lab_warm_containers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_warm_containers
    ADD CONSTRAINT lab_warm_containers_pkey PRIMARY KEY (id);


--
-- Name: lab_warm_pool_decisions lab_warm_pool_decisions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_warm_pool_decisions
    ADD CONSTRAINT lab_warm_pool_decisions_pkey PRIMARY KEY (id);


--
-- Name: learning_annotations learning_annotations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_annotations
    ADD CONSTRAINT learning_annotations_pkey PRIMARY KEY (id);


--
-- Name: learning_jd_analyses learning_jd_analyses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_jd_analyses
    ADD CONSTRAINT learning_jd_analyses_pkey PRIMARY KEY (id);


--
-- Name: learning_jd_questions learning_jd_questions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_jd_questions
    ADD CONSTRAINT learning_jd_questions_pkey PRIMARY KEY (analysis_id, question_id);


--
-- Name: learning_question_attempts learning_question_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_question_attempts
    ADD CONSTRAINT learning_question_attempts_pkey PRIMARY KEY (id);


--
-- Name: learning_questions learning_questions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_questions
    ADD CONSTRAINT learning_questions_pkey PRIMARY KEY (id);


--
-- Name: learning_questions learning_questions_user_fp_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_questions
    ADD CONSTRAINT learning_questions_user_fp_key UNIQUE (user_id, fp);


--
-- Name: leetcode_accounts leetcode_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leetcode_accounts
    ADD CONSTRAINT leetcode_accounts_pkey PRIMARY KEY (user_id);


--
-- Name: legal_acceptances legal_acceptances_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.legal_acceptances
    ADD CONSTRAINT legal_acceptances_pkey PRIMARY KEY (id);


--
-- Name: mcp_clients mcp_clients_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mcp_clients
    ADD CONSTRAINT mcp_clients_pkey PRIMARY KEY (client_id);


--
-- Name: mcp_connections mcp_connections_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mcp_connections
    ADD CONSTRAINT mcp_connections_pkey PRIMARY KEY (id);


--
-- Name: meeting_attendance meeting_attendance_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.meeting_attendance
    ADD CONSTRAINT meeting_attendance_pkey PRIMARY KEY (calendar_event_id, occurrence_at, user_id);


--
-- Name: mentor_availability_exceptions mentor_availability_exceptions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_availability_exceptions
    ADD CONSTRAINT mentor_availability_exceptions_pkey PRIMARY KEY (id);


--
-- Name: mentor_availability_rules mentor_availability_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_availability_rules
    ADD CONSTRAINT mentor_availability_rules_pkey PRIMARY KEY (id);


--
-- Name: mentor_sessions mentor_sessions_no_overlap; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_no_overlap EXCLUDE USING gist (mentor_id WITH =, tstzrange(starts_at, ends_at) WITH &&) WHERE ((status = 'scheduled'::text));


--
-- Name: mentor_sessions mentor_sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_pkey PRIMARY KEY (id);


--
-- Name: mentor_sessions mentor_sessions_student_no_overlap; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_student_no_overlap EXCLUDE USING gist (student_id WITH =, tstzrange(starts_at, ends_at) WITH &&) WHERE (((status = 'scheduled'::text) AND (student_id IS NOT NULL)));


--
-- Name: messages messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_pkey PRIMARY KEY (id);


--
-- Name: module_progress module_progress_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_progress
    ADD CONSTRAINT module_progress_pkey PRIMARY KEY (id);


--
-- Name: module_progress module_progress_user_id_module_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_progress
    ADD CONSTRAINT module_progress_user_id_module_id_key UNIQUE (user_id, module_id);


--
-- Name: module_translations module_translations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_translations
    ADD CONSTRAINT module_translations_pkey PRIMARY KEY (module_id, locale);


--
-- Name: notebook_undo notebook_undo_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notebook_undo
    ADD CONSTRAINT notebook_undo_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_pkey PRIMARY KEY (id);


--
-- Name: notifications notifications_user_dedupe_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_dedupe_key_key UNIQUE (user_id, dedupe_key);


--
-- Name: onboarding_progress onboarding_progress_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.onboarding_progress
    ADD CONSTRAINT onboarding_progress_pkey PRIMARY KEY (step_id, user_id);


--
-- Name: onboarding_steps onboarding_steps_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.onboarding_steps
    ADD CONSTRAINT onboarding_steps_pkey PRIMARY KEY (id);


--
-- Name: ops_alert_rules ops_alert_rules_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ops_alert_rules
    ADD CONSTRAINT ops_alert_rules_pkey PRIMARY KEY (handler);


--
-- Name: org_auth_config org_auth_config_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_auth_config
    ADD CONSTRAINT org_auth_config_pkey PRIMARY KEY (org_id);


--
-- Name: org_change_requests org_change_requests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_change_requests
    ADD CONSTRAINT org_change_requests_pkey PRIMARY KEY (id);


--
-- Name: org_course_pins org_course_pins_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_course_pins
    ADD CONSTRAINT org_course_pins_pkey PRIMARY KEY (org_id, course_id);


--
-- Name: org_data_exports org_data_exports_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_data_exports
    ADD CONSTRAINT org_data_exports_pkey PRIMARY KEY (id);


--
-- Name: org_domains org_domains_org_id_domain_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_domains
    ADD CONSTRAINT org_domains_org_id_domain_key UNIQUE (org_id, domain);


--
-- Name: org_domains org_domains_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_domains
    ADD CONSTRAINT org_domains_pkey PRIMARY KEY (id);


--
-- Name: org_feature_flags org_feature_flags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_feature_flags
    ADD CONSTRAINT org_feature_flags_pkey PRIMARY KEY (org_id, feature_key);


--
-- Name: org_invites org_invites_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_invites
    ADD CONSTRAINT org_invites_pkey PRIMARY KEY (id);


--
-- Name: org_invites org_invites_token_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_invites
    ADD CONSTRAINT org_invites_token_hash_key UNIQUE (token_hash);


--
-- Name: org_members org_members_org_id_user_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_members
    ADD CONSTRAINT org_members_org_id_user_id_key UNIQUE (org_id, user_id);


--
-- Name: org_members org_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_members
    ADD CONSTRAINT org_members_pkey PRIMARY KEY (id);


--
-- Name: org_retention org_retention_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_retention
    ADD CONSTRAINT org_retention_pkey PRIMARY KEY (org_id);


--
-- Name: org_settings org_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_settings
    ADD CONSTRAINT org_settings_pkey PRIMARY KEY (org_id);


--
-- Name: organizations organizations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.organizations
    ADD CONSTRAINT organizations_pkey PRIMARY KEY (id);


--
-- Name: organizations organizations_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.organizations
    ADD CONSTRAINT organizations_slug_key UNIQUE (slug);


--
-- Name: path_buddies path_buddies_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddies
    ADD CONSTRAINT path_buddies_pkey PRIMARY KEY (id);


--
-- Name: path_buddy_links path_buddy_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddy_links
    ADD CONSTRAINT path_buddy_links_pkey PRIMARY KEY (path_id, owner_id);


--
-- Name: path_buddy_links path_buddy_links_token_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddy_links
    ADD CONSTRAINT path_buddy_links_token_key UNIQUE (token);


--
-- Name: path_item_acks path_item_acks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_item_acks
    ADD CONSTRAINT path_item_acks_pkey PRIMARY KEY (user_id, path_id, topic_tag);


--
-- Name: path_items path_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_items
    ADD CONSTRAINT path_items_pkey PRIMARY KEY (id);


--
-- Name: path_pauses path_pauses_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_pauses
    ADD CONSTRAINT path_pauses_pkey PRIMARY KEY (id);


--
-- Name: path_pauses path_pauses_user_id_path_id_day_offset_paused_on_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_pauses
    ADD CONSTRAINT path_pauses_user_id_path_id_day_offset_paused_on_key UNIQUE (user_id, path_id, day_offset, paused_on);


--
-- Name: paths paths_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paths
    ADD CONSTRAINT paths_pkey PRIMARY KEY (id);


--
-- Name: paths paths_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paths
    ADD CONSTRAINT paths_slug_key UNIQUE (slug);


--
-- Name: payment_events payment_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_events
    ADD CONSTRAINT payment_events_pkey PRIMARY KEY (id);


--
-- Name: payment_events payment_events_provider_event_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_events
    ADD CONSTRAINT payment_events_provider_event_key UNIQUE (provider, event_id);


--
-- Name: peer_feedback peer_feedback_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.peer_feedback
    ADD CONSTRAINT peer_feedback_pkey PRIMARY KEY (id);


--
-- Name: peer_feedback peer_feedback_project_id_from_user_to_user_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.peer_feedback
    ADD CONSTRAINT peer_feedback_project_id_from_user_to_user_key UNIQUE (project_id, from_user, to_user);


--
-- Name: permissions permissions_code_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_code_key UNIQUE (code);


--
-- Name: permissions permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (id);


--
-- Name: plan_limits plan_limits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plan_limits
    ADD CONSTRAINT plan_limits_pkey PRIMARY KEY (id);


--
-- Name: plan_limits plan_limits_tier_id_feature_key_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plan_limits
    ADD CONSTRAINT plan_limits_tier_id_feature_key_key UNIQUE (tier_id, feature_key);


--
-- Name: platform_admin_prefs platform_admin_prefs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_admin_prefs
    ADD CONSTRAINT platform_admin_prefs_pkey PRIMARY KEY (user_id);


--
-- Name: platform_audit_logs platform_audit_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_audit_logs
    ADD CONSTRAINT platform_audit_logs_pkey PRIMARY KEY (id);


--
-- Name: platform_settings platform_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_settings
    ADD CONSTRAINT platform_settings_pkey PRIMARY KEY (key);


--
-- Name: ppp_factors ppp_factors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ppp_factors
    ADD CONSTRAINT ppp_factors_pkey PRIMARY KEY (country_code);


--
-- Name: practice_question_bank practice_question_bank_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.practice_question_bank
    ADD CONSTRAINT practice_question_bank_pkey PRIMARY KEY (id);


--
-- Name: presence_learners presence_learners_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.presence_learners
    ADD CONSTRAINT presence_learners_pkey PRIMARY KEY (kind, subject_id, visitor_key);


--
-- Name: presence_stats presence_stats_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.presence_stats
    ADD CONSTRAINT presence_stats_pkey PRIMARY KEY (kind, subject_id);


--
-- Name: presence_visitor_history presence_visitor_history_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.presence_visitor_history
    ADD CONSTRAINT presence_visitor_history_pkey PRIMARY KEY (kind, subject_id, period, period_start);


--
-- Name: pricing_tiers pricing_tiers_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.pricing_tiers
    ADD CONSTRAINT pricing_tiers_pkey PRIMARY KEY (id);


--
-- Name: project_applications project_applications_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_applications
    ADD CONSTRAINT project_applications_pkey PRIMARY KEY (id);


--
-- Name: project_applications project_applications_requirement_id_user_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_applications
    ADD CONSTRAINT project_applications_requirement_id_user_id_key UNIQUE (requirement_id, user_id);


--
-- Name: project_assignments project_assignments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_pkey PRIMARY KEY (id);


--
-- Name: project_checkpoints project_checkpoints_assignment_position_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_checkpoints
    ADD CONSTRAINT project_checkpoints_assignment_position_key UNIQUE (assignment_id, "position");


--
-- Name: project_checkpoints project_checkpoints_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_checkpoints
    ADD CONSTRAINT project_checkpoints_pkey PRIMARY KEY (id);


--
-- Name: project_design_proposals project_design_proposals_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_proposals
    ADD CONSTRAINT project_design_proposals_pkey PRIMARY KEY (id);


--
-- Name: project_design_votes project_design_votes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_votes
    ADD CONSTRAINT project_design_votes_pkey PRIMARY KEY (proposal_id, user_id);


--
-- Name: project_interests project_interests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_interests
    ADD CONSTRAINT project_interests_pkey PRIMARY KEY (id);


--
-- Name: project_interests project_interests_project_id_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_interests
    ADD CONSTRAINT project_interests_project_id_email_key UNIQUE (project_id, email);


--
-- Name: project_meetings project_meetings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_meetings
    ADD CONSTRAINT project_meetings_pkey PRIMARY KEY (calendar_event_id);


--
-- Name: project_members project_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_pkey PRIMARY KEY (project_id, user_id);


--
-- Name: project_originality_matches project_originality_matches_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_matches
    ADD CONSTRAINT project_originality_matches_pkey PRIMARY KEY (id);


--
-- Name: project_originality_reports project_originality_reports_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_reports
    ADD CONSTRAINT project_originality_reports_pkey PRIMARY KEY (id);


--
-- Name: project_requirements project_requirements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_requirements
    ADD CONSTRAINT project_requirements_pkey PRIMARY KEY (id);


--
-- Name: project_team_checkpoints project_team_checkpoints_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_checkpoints
    ADD CONSTRAINT project_team_checkpoints_pkey PRIMARY KEY (id);


--
-- Name: project_team_checkpoints project_team_checkpoints_team_checkpoint_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_checkpoints
    ADD CONSTRAINT project_team_checkpoints_team_checkpoint_key UNIQUE (team_id, checkpoint_id);


--
-- Name: project_team_members project_team_members_assignment_user_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_members
    ADD CONSTRAINT project_team_members_assignment_user_key UNIQUE (assignment_id, user_id);


--
-- Name: project_team_members project_team_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_members
    ADD CONSTRAINT project_team_members_pkey PRIMARY KEY (team_id, user_id);


--
-- Name: project_teams project_teams_assignment_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_teams
    ADD CONSTRAINT project_teams_assignment_slug_key UNIQUE (assignment_id, slug);


--
-- Name: project_teams project_teams_id_assignment_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_teams
    ADD CONSTRAINT project_teams_id_assignment_key UNIQUE (id, assignment_id);


--
-- Name: project_teams project_teams_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_teams
    ADD CONSTRAINT project_teams_pkey PRIMARY KEY (id);


--
-- Name: project_track_members project_track_members_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_track_members
    ADD CONSTRAINT project_track_members_pkey PRIMARY KEY (track_id, user_id);


--
-- Name: project_tracks project_tracks_id_project_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_tracks
    ADD CONSTRAINT project_tracks_id_project_id_key UNIQUE (id, project_id);


--
-- Name: project_tracks project_tracks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_tracks
    ADD CONSTRAINT project_tracks_pkey PRIMARY KEY (id);


--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);


--
-- Name: push_subscriptions push_subscriptions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.push_subscriptions
    ADD CONSTRAINT push_subscriptions_pkey PRIMARY KEY (id);


--
-- Name: push_subscriptions push_subscriptions_user_id_endpoint_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.push_subscriptions
    ADD CONSTRAINT push_subscriptions_user_id_endpoint_key UNIQUE (user_id, endpoint);


--
-- Name: question_categories question_categories_org_id_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_categories
    ADD CONSTRAINT question_categories_org_id_slug_key UNIQUE (org_id, slug);


--
-- Name: question_categories question_categories_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_categories
    ADD CONSTRAINT question_categories_pkey PRIMARY KEY (id);


--
-- Name: question_versions question_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_versions
    ADD CONSTRAINT question_versions_pkey PRIMARY KEY (id);


--
-- Name: question_versions question_versions_question_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_versions
    ADD CONSTRAINT question_versions_question_id_version_key UNIQUE (question_id, version);


--
-- Name: questions questions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.questions
    ADD CONSTRAINT questions_pkey PRIMARY KEY (id);


--
-- Name: refresh_tokens refresh_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_pkey PRIMARY KEY (id);


--
-- Name: refresh_tokens refresh_tokens_token_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_token_hash_key UNIQUE (token_hash);


--
-- Name: release_snapshots release_snapshots_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.release_snapshots
    ADD CONSTRAINT release_snapshots_pkey PRIMARY KEY (release_id, item_id);


--
-- Name: releases releases_id_project_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.releases
    ADD CONSTRAINT releases_id_project_id_key UNIQUE (id, project_id);


--
-- Name: releases releases_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.releases
    ADD CONSTRAINT releases_pkey PRIMARY KEY (id);


--
-- Name: releases releases_project_id_version_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.releases
    ADD CONSTRAINT releases_project_id_version_key UNIQUE (project_id, version);


--
-- Name: requirement_questions requirement_questions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_questions
    ADD CONSTRAINT requirement_questions_pkey PRIMARY KEY (id);


--
-- Name: requirement_versions requirement_versions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_versions
    ADD CONSTRAINT requirement_versions_pkey PRIMARY KEY (project_id, version);


--
-- Name: revision_digests revision_digests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_digests
    ADD CONSTRAINT revision_digests_pkey PRIMARY KEY (id);


--
-- Name: revision_digests revision_digests_user_id_digest_date_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_digests
    ADD CONSTRAINT revision_digests_user_id_digest_date_key UNIQUE (user_id, digest_date);


--
-- Name: revision_plan_topics revision_plan_topics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plan_topics
    ADD CONSTRAINT revision_plan_topics_pkey PRIMARY KEY (id);


--
-- Name: revision_plans revision_plans_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plans
    ADD CONSTRAINT revision_plans_pkey PRIMARY KEY (id);


--
-- Name: revision_plans revision_plans_user_course_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plans
    ADD CONSTRAINT revision_plans_user_course_key UNIQUE (user_id, course_id);


--
-- Name: reward_definitions reward_definitions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reward_definitions
    ADD CONSTRAINT reward_definitions_pkey PRIMARY KEY (id);


--
-- Name: reward_definitions reward_definitions_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.reward_definitions
    ADD CONSTRAINT reward_definitions_slug_key UNIQUE (slug);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (role_id, permission_id);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (id);


--
-- Name: roles roles_tenant_id_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_tenant_id_name_key UNIQUE NULLS NOT DISTINCT (org_id, name);


--
-- Name: scim_tokens scim_tokens_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scim_tokens
    ADD CONSTRAINT scim_tokens_hash_key UNIQUE (token_hash);


--
-- Name: scim_tokens scim_tokens_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scim_tokens
    ADD CONSTRAINT scim_tokens_pkey PRIMARY KEY (id);


--
-- Name: session_credit_ledger session_credit_ledger_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_ledger
    ADD CONSTRAINT session_credit_ledger_pkey PRIMARY KEY (id);


--
-- Name: session_credit_packs session_credit_packs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_packs
    ADD CONSTRAINT session_credit_packs_pkey PRIMARY KEY (id);


--
-- Name: similarity_flags similarity_flags_fingerprint_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.similarity_flags
    ADD CONSTRAINT similarity_flags_fingerprint_id_key UNIQUE (fingerprint_id);


--
-- Name: similarity_flags similarity_flags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.similarity_flags
    ADD CONSTRAINT similarity_flags_pkey PRIMARY KEY (id);


--
-- Name: skill_targets skill_targets_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.skill_targets
    ADD CONSTRAINT skill_targets_pkey PRIMARY KEY (id);


--
-- Name: social_accounts social_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.social_accounts
    ADD CONSTRAINT social_accounts_pkey PRIMARY KEY (id);


--
-- Name: social_accounts social_accounts_provider_provider_uid_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.social_accounts
    ADD CONSTRAINT social_accounts_provider_provider_uid_key UNIQUE (provider, provider_uid);


--
-- Name: sprint_commitments sprint_commitments_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprint_commitments
    ADD CONSTRAINT sprint_commitments_pkey PRIMARY KEY (sprint_id, item_id);


--
-- Name: sprints sprints_id_project_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprints
    ADD CONSTRAINT sprints_id_project_id_key UNIQUE (id, project_id);


--
-- Name: sprints sprints_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprints
    ADD CONSTRAINT sprints_pkey PRIMARY KEY (id);


--
-- Name: sprints sprints_project_id_daterange_excl; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprints
    ADD CONSTRAINT sprints_project_id_daterange_excl EXCLUDE USING gist (project_id WITH =, daterange(starts_on, ends_on, '[]'::text) WITH &&);


--
-- Name: srs_items srs_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.srs_items
    ADD CONSTRAINT srs_items_pkey PRIMARY KEY (id);


--
-- Name: standup_updates standup_updates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.standup_updates
    ADD CONSTRAINT standup_updates_pkey PRIMARY KEY (project_id, user_id, standup_on);


--
-- Name: system_design_attempts system_design_attempts_module_user_attempt_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_attempts
    ADD CONSTRAINT system_design_attempts_module_user_attempt_key UNIQUE (module_id, user_id, attempt_number);


--
-- Name: system_design_attempts system_design_attempts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_attempts
    ADD CONSTRAINT system_design_attempts_pkey PRIMARY KEY (id);


--
-- Name: system_design_chat_messages system_design_chat_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_chat_messages
    ADD CONSTRAINT system_design_chat_messages_pkey PRIMARY KEY (id);


--
-- Name: task_links task_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.task_links
    ADD CONSTRAINT task_links_pkey PRIMARY KEY (id);


--
-- Name: task_links task_links_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.task_links
    ADD CONSTRAINT task_links_unique UNIQUE (source_task_id, target_type, target_id);


--
-- Name: task_templates task_templates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.task_templates
    ADD CONSTRAINT task_templates_pkey PRIMARY KEY (id);


--
-- Name: tasks tasks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_pkey PRIMARY KEY (id);


--
-- Name: test_templates test_templates_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.test_templates
    ADD CONSTRAINT test_templates_pkey PRIMARY KEY (id);


--
-- Name: tutor_memory tutor_memory_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tutor_memory
    ADD CONSTRAINT tutor_memory_pkey PRIMARY KEY (org_id, user_id);


--
-- Name: usage_counters usage_counters_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usage_counters
    ADD CONSTRAINT usage_counters_pkey PRIMARY KEY (account_id, feature_key, period_start);


--
-- Name: user_achievements user_achievements_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievements
    ADD CONSTRAINT user_achievements_pkey PRIMARY KEY (id);


--
-- Name: user_concept_state user_concept_state_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_concept_state
    ADD CONSTRAINT user_concept_state_pkey PRIMARY KEY (user_id, concept_key, point_key);


--
-- Name: user_feature_flags user_feature_flags_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_feature_flags
    ADD CONSTRAINT user_feature_flags_pkey PRIMARY KEY (org_id, user_id, feature_key);


--
-- Name: user_learning_patterns user_learning_patterns_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_learning_patterns
    ADD CONSTRAINT user_learning_patterns_pkey PRIMARY KEY (user_id);


--
-- Name: user_mfa user_mfa_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_mfa
    ADD CONSTRAINT user_mfa_pkey PRIMARY KEY (user_id);


--
-- Name: user_mfa_recovery_codes user_mfa_recovery_codes_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_mfa_recovery_codes
    ADD CONSTRAINT user_mfa_recovery_codes_pkey PRIMARY KEY (id);


--
-- Name: user_mfa_recovery_codes user_mfa_recovery_codes_user_id_code_hash_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_mfa_recovery_codes
    ADD CONSTRAINT user_mfa_recovery_codes_user_id_code_hash_key UNIQUE (user_id, code_hash);


--
-- Name: user_page_visits user_page_visits_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_page_visits
    ADD CONSTRAINT user_page_visits_pkey PRIMARY KEY (user_id, path);


--
-- Name: user_path_preferences user_path_preferences_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_path_preferences
    ADD CONSTRAINT user_path_preferences_pkey PRIMARY KEY (user_id);


--
-- Name: user_paths user_paths_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_paths
    ADD CONSTRAINT user_paths_pkey PRIMARY KEY (user_id, path_id);


--
-- Name: user_permission_overrides user_permission_overrides_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_pkey PRIMARY KEY (user_id, org_id, permission_id);


--
-- Name: user_privacy_settings user_privacy_settings_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_privacy_settings
    ADD CONSTRAINT user_privacy_settings_pkey PRIMARY KEY (user_id);


--
-- Name: user_problem_progress user_problem_progress_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_problem_progress
    ADD CONSTRAINT user_problem_progress_pkey PRIMARY KEY (user_id, topic_tag);


--
-- Name: user_profiles user_profiles_display_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_display_name_key UNIQUE (display_name);


--
-- Name: user_profiles user_profiles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_pkey PRIMARY KEY (user_id);


--
-- Name: user_profiles user_profiles_profile_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_profile_slug_key UNIQUE (profile_slug);


--
-- Name: user_roles user_roles_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (user_id, role_id, org_id);


--
-- Name: user_stats user_stats_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_stats
    ADD CONSTRAINT user_stats_pkey PRIMARY KEY (user_id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: webauthn_credentials webauthn_credentials_credential_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.webauthn_credentials
    ADD CONSTRAINT webauthn_credentials_credential_id_key UNIQUE (credential_id);


--
-- Name: webauthn_credentials webauthn_credentials_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.webauthn_credentials
    ADD CONSTRAINT webauthn_credentials_pkey PRIMARY KEY (id);


--
-- Name: whats_new_entries whats_new_entries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.whats_new_entries
    ADD CONSTRAINT whats_new_entries_pkey PRIMARY KEY (id);


--
-- Name: wiki_pages wiki_pages_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_pkey PRIMARY KEY (id);


--
-- Name: wiki_pages wiki_pages_space_id_parent_id_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_space_id_parent_id_slug_key UNIQUE (space_id, parent_id, slug);


--
-- Name: wiki_spaces wiki_spaces_org_id_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_spaces
    ADD CONSTRAINT wiki_spaces_org_id_slug_key UNIQUE (org_id, slug);


--
-- Name: wiki_spaces wiki_spaces_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_spaces
    ADD CONSTRAINT wiki_spaces_pkey PRIMARY KEY (id);


--
-- Name: work_item_assignees work_item_assignees_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_assignees
    ADD CONSTRAINT work_item_assignees_pkey PRIMARY KEY (item_id, user_id, role);


--
-- Name: work_item_events work_item_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_events
    ADD CONSTRAINT work_item_events_pkey PRIMARY KEY (id);


--
-- Name: work_item_gitlab work_item_gitlab_item_id_kind_gitlab_ref_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_gitlab
    ADD CONSTRAINT work_item_gitlab_item_id_kind_gitlab_ref_key UNIQUE (item_id, kind, gitlab_ref);


--
-- Name: work_item_gitlab work_item_gitlab_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_gitlab
    ADD CONSTRAINT work_item_gitlab_pkey PRIMARY KEY (id);


--
-- Name: work_item_links work_item_links_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_links
    ADD CONSTRAINT work_item_links_pkey PRIMARY KEY (from_id, to_id, kind);


--
-- Name: work_item_reviews work_item_reviews_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_reviews
    ADD CONSTRAINT work_item_reviews_pkey PRIMARY KEY (id);


--
-- Name: work_item_time_logs work_item_time_logs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_time_logs
    ADD CONSTRAINT work_item_time_logs_pkey PRIMARY KEY (id);


--
-- Name: work_items work_items_id_project_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_id_project_id_key UNIQUE (id, project_id);


--
-- Name: work_items work_items_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_pkey PRIMARY KEY (id);


--
-- Name: work_items work_items_project_id_key_num_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_key_num_key UNIQUE (project_id, key_num);


--
-- Name: workspace_ai_cache workspace_ai_cache_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_ai_cache
    ADD CONSTRAINT workspace_ai_cache_pkey PRIMARY KEY (project_id, kind, cache_key);


--
-- Name: workspace_digests workspace_digests_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_digests
    ADD CONSTRAINT workspace_digests_pkey PRIMARY KEY (project_id, digest_date);


--
-- Name: workspace_projects workspace_projects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_projects
    ADD CONSTRAINT workspace_projects_pkey PRIMARY KEY (id);


--
-- Name: xp_events xp_events_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.xp_events
    ADD CONSTRAINT xp_events_pkey PRIMARY KEY (id);


--
-- Name: calendar_event_attendees_event_user_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX calendar_event_attendees_event_user_key ON public.calendar_event_attendees USING btree (event_id, user_id);


--
-- Name: calendar_event_attendees_id_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX calendar_event_attendees_id_key ON public.calendar_event_attendees USING btree (id);


--
-- Name: code_fingerprints_question_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX code_fingerprints_question_idx ON public.code_fingerprints USING btree (org_id, question_id, created_at DESC);


--
-- Name: coding_problem_submissions_accepted_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX coding_problem_submissions_accepted_idx ON public.coding_problem_submissions USING btree (problem_id, org_id, language, user_id) WHERE (status = 'accepted'::text);


--
-- Name: coding_problem_submissions_user_problem_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX coding_problem_submissions_user_problem_idx ON public.coding_problem_submissions USING btree (user_id, problem_id, created_at DESC);


--
-- Name: coding_problems_module_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX coding_problems_module_idx ON public.coding_problems USING btree (module_id, "position");


--
-- Name: contest_submissions_board_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX contest_submissions_board_idx ON public.contest_submissions USING btree (contest_id, user_id, problem_id, created_at);


--
-- Name: contests_org_starts_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX contests_org_starts_idx ON public.contests USING btree (org_id, starts_at DESC, id DESC);


--
-- Name: contests_to_finalize_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX contests_to_finalize_idx ON public.contests USING btree (ends_at) WHERE ((finalized_at IS NULL) AND (published_at IS NOT NULL));


--
-- Name: coupons_org_code_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX coupons_org_code_key ON public.coupons USING btree (org_id, upper(code));


--
-- Name: courses_tags_gin; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX courses_tags_gin ON public.courses USING gin (tags) WHERE (status = 'published'::text);


--
-- Name: gitlab_installations_org_default_uq; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX gitlab_installations_org_default_uq ON public.gitlab_installations USING btree (org_id) WHERE is_default;


--
-- Name: groups_scim_external; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX groups_scim_external ON public.groups USING btree (org_id, scim_external_id) WHERE (scim_external_id IS NOT NULL);


--
-- Name: idx_access_requests_status_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_access_requests_status_created ON public.access_requests USING btree (status, created_at DESC);


--
-- Name: idx_account_tier_changes_account; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_account_tier_changes_account ON public.account_tier_changes USING btree (account_kind, account_id, changed_at DESC);


--
-- Name: idx_ai_usage_daily_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_usage_daily_org ON public.ai_usage_daily USING btree (org_id, day DESC) WHERE (org_id IS NOT NULL);


--
-- Name: idx_ai_usage_events_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_usage_events_created ON public.ai_usage_events USING btree (created_at);


--
-- Name: idx_ai_usage_events_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_ai_usage_events_org ON public.ai_usage_events USING btree (org_id, created_at DESC) WHERE (org_id IS NOT NULL);


--
-- Name: idx_assessment_attempts_user_submitted; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_assessment_attempts_user_submitted ON public.assessment_attempts USING btree (user_id, submitted_at DESC) WHERE (submitted_at IS NOT NULL);


--
-- Name: idx_assessment_questions_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_assessment_questions_order ON public.assessment_questions USING btree (assessment_id, "position");


--
-- Name: idx_assessments_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_assessments_org_status ON public.assessments USING btree (org_id, status);


--
-- Name: idx_assessments_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_assessments_parent ON public.assessments USING btree (parent_type, parent_id);


--
-- Name: idx_assessments_short_code; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_assessments_short_code ON public.assessments USING btree (short_code) WHERE (short_code IS NOT NULL);


--
-- Name: idx_attempt_answers_aq; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempt_answers_aq ON public.attempt_answers USING btree (assessment_question_id);


--
-- Name: idx_attempt_answers_attempt; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempt_answers_attempt ON public.attempt_answers USING btree (attempt_id);


--
-- Name: idx_attempt_answers_version; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempt_answers_version ON public.attempt_answers USING btree (version_id);


--
-- Name: idx_attempt_events_attempt; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempt_events_attempt ON public.attempt_events USING btree (attempt_id, created_at);


--
-- Name: idx_attempt_events_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempt_events_type ON public.attempt_events USING btree (attempt_id, event_type);


--
-- Name: idx_attempt_events_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempt_events_user ON public.attempt_events USING btree (user_id);


--
-- Name: idx_attempts_assessment; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempts_assessment ON public.assessment_attempts USING btree (assessment_id, status);


--
-- Name: idx_attempts_assessment_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempts_assessment_created ON public.assessment_attempts USING btree (assessment_id, created_at DESC);


--
-- Name: idx_attempts_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempts_org ON public.assessment_attempts USING btree (org_id);


--
-- Name: idx_attempts_org_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempts_org_user ON public.assessment_attempts USING btree (org_id, user_id);


--
-- Name: idx_attempts_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_attempts_user ON public.assessment_attempts USING btree (user_id, status);


--
-- Name: idx_audit_logs_org_time; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_audit_logs_org_time ON public.audit_logs USING btree (org_id, created_at DESC);


--
-- Name: idx_auth_events_ts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_auth_events_ts ON public.auth_events USING btree (ts);


--
-- Name: idx_auth_events_user_ts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_auth_events_user_ts ON public.auth_events USING btree (user_id, ts DESC);


--
-- Name: idx_auth_tokens_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_auth_tokens_hash ON public.auth_tokens USING btree (token_hash);


--
-- Name: idx_auth_tokens_sweep; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_auth_tokens_sweep ON public.auth_tokens USING btree (expires_at) WHERE (consumed_at IS NULL);


--
-- Name: idx_backup_runs_kind_ok; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_backup_runs_kind_ok ON public.backup_runs USING btree (kind, finished_at DESC) WHERE (status = 'ok'::text);


--
-- Name: idx_calendar_event_attendees_event_user_email; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_calendar_event_attendees_event_user_email ON public.calendar_event_attendees USING btree (event_id, user_id, email);


--
-- Name: idx_calendar_event_attendees_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_event_attendees_user ON public.calendar_event_attendees USING btree (user_id);


--
-- Name: idx_calendar_events_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_events_course ON public.calendar_events USING btree (course_id) WHERE (course_id IS NOT NULL);


--
-- Name: idx_calendar_events_group; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_events_group ON public.calendar_events USING btree (group_id) WHERE (group_id IS NOT NULL);


--
-- Name: idx_calendar_events_org_starts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_events_org_starts ON public.calendar_events USING btree (org_id, starts_at);


--
-- Name: idx_calendar_events_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_calendar_events_parent ON public.calendar_events USING btree (recurrence_parent_id) WHERE (recurrence_parent_id IS NOT NULL);


--
-- Name: idx_captures_user_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_captures_user_status ON public.captures USING btree (user_id, status, created_at DESC);


--
-- Name: idx_certificates_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_certificates_project ON public.certificates USING btree (project_id) WHERE (project_id IS NOT NULL);


--
-- Name: idx_certificates_user_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_certificates_user_course ON public.certificates USING btree (user_id, course_id);


--
-- Name: idx_change_requests_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_change_requests_org_status ON public.change_requests USING btree (org_id, status);


--
-- Name: idx_coding_submissions_answer; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coding_submissions_answer ON public.coding_submissions USING btree (attempt_answer_id);


--
-- Name: idx_coding_submissions_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coding_submissions_status ON public.coding_submissions USING btree (status);


--
-- Name: idx_comments_subject; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_comments_subject ON public.comments USING btree (subject_type, subject_id, created_at);


--
-- Name: idx_completions_habit; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_completions_habit ON public.completions USING btree (user_id, subject_id, occurred_on) WHERE (subject_type = 'habit'::text);


--
-- Name: idx_completions_habit_day; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_completions_habit_day ON public.completions USING btree (user_id, occurred_on) WHERE (subject_type = 'habit'::text);


--
-- Name: idx_completions_problem; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_completions_problem ON public.completions USING btree (user_id, subject_id, seq) WHERE (subject_type = 'problem'::text);


--
-- Name: idx_completions_srs_recent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_completions_srs_recent ON public.completions USING btree (user_id, completed_at DESC) WHERE (subject_type = 'srs_item'::text);


--
-- Name: idx_completions_subject; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_completions_subject ON public.completions USING btree (user_id, subject_type, subject_id);


--
-- Name: idx_concept_attempts_idem; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_concept_attempts_idem ON public.concept_attempts USING btree (user_id, idem_key, concept_key, point_key) WHERE (idem_key IS NOT NULL);


--
-- Name: idx_concept_attempts_point; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_attempts_point ON public.concept_attempts USING btree (user_id, concept_key, point_key, occurred_at);


--
-- Name: idx_concept_attempts_qfp; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_attempts_qfp ON public.concept_attempts USING btree (user_id, q_fp) WHERE (q_fp IS NOT NULL);


--
-- Name: idx_concept_links_ref; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_links_ref ON public.concept_links USING btree (user_id, ref_type, ref_id);


--
-- Name: idx_concept_sections_fp; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_concept_sections_fp ON public.concept_sections USING btree (user_id, concept_key, fingerprint);


--
-- Name: idx_concept_sections_journal_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_sections_journal_date ON public.concept_sections USING btree (user_id, entry_date DESC, created_at DESC) WHERE (source = 'journal'::text);


--
-- Name: idx_concept_sections_journal_path; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_sections_journal_path ON public.concept_sections USING btree (user_id, path_id, entry_date) WHERE (source = 'journal'::text);


--
-- Name: idx_concept_sections_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_sections_order ON public.concept_sections USING btree (user_id, concept_key, "position");


--
-- Name: idx_concept_sections_subject; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_sections_subject ON public.concept_sections USING btree (user_id, subject, concept_key, created_at DESC);


--
-- Name: idx_concept_sections_title_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_concept_sections_title_trgm ON public.concept_sections USING gin (title public.gin_trgm_ops);


--
-- Name: idx_content_assignments_assignee; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_assignments_assignee ON public.content_assignments USING btree (assignee_type, assignee_id);


--
-- Name: idx_content_assignments_content; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_assignments_content ON public.content_assignments USING btree (content_type, content_id);


--
-- Name: idx_content_assignments_due; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_assignments_due ON public.content_assignments USING btree (due_at) WHERE ((due_at IS NOT NULL) AND (content_type = ANY (ARRAY['course'::text, 'path'::text])));


--
-- Name: idx_content_assignments_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_assignments_org ON public.content_assignments USING btree (org_id, assigned_at DESC, id DESC) WHERE (content_type = ANY (ARRAY['course'::text, 'path'::text]));


--
-- Name: idx_content_blob_refs_digest; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_blob_refs_digest ON public.content_blob_refs USING btree (digest);


--
-- Name: idx_content_blobs_gc_marked; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_blobs_gc_marked ON public.content_blobs USING btree (gc_marked_at) WHERE (gc_marked_at IS NOT NULL);


--
-- Name: idx_content_release_approval_events_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_release_approval_events_release ON public.content_release_approval_events USING btree (release_id, created_at);


--
-- Name: idx_content_release_approvals_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_release_approvals_pending ON public.content_release_approvals USING btree (org_id, submitted_at DESC, release_id DESC) WHERE (state = 'pending'::text);


--
-- Name: idx_content_releases_course_verified_seq; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_releases_course_verified_seq ON public.content_releases USING btree (course_id, seq DESC) WHERE (status = 'verified'::text);


--
-- Name: idx_content_reports_content; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_reports_content ON public.content_reports USING btree (content_type, content_id);


--
-- Name: idx_content_reports_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_reports_org_status ON public.content_reports USING btree (org_id, status, created_at DESC);


--
-- Name: idx_content_verify_jobs_claim; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_verify_jobs_claim ON public.content_verify_jobs USING btree (created_at) WHERE (state = 'queued'::text);


--
-- Name: idx_content_verify_jobs_org_state; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_verify_jobs_org_state ON public.content_verify_jobs USING btree (org_id, state);


--
-- Name: idx_content_verify_jobs_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_content_verify_jobs_release ON public.content_verify_jobs USING btree (release_id, created_at DESC);


--
-- Name: idx_conversations_direct_pair; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_conversations_direct_pair ON public.conversations USING btree (org_id, requester_id, counterpart_id) WHERE (kind = 'direct'::text);


--
-- Name: idx_conversations_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_conversations_org_status ON public.conversations USING btree (org_id, status);


--
-- Name: idx_coupon_courses_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coupon_courses_course ON public.coupon_courses USING btree (course_id);


--
-- Name: idx_coupon_redemptions_coupon; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coupon_redemptions_coupon ON public.coupon_redemptions USING btree (coupon_id, redeemed_at DESC);


--
-- Name: idx_coupon_redemptions_coupon_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coupon_redemptions_coupon_user ON public.coupon_redemptions USING btree (coupon_id, user_id);


--
-- Name: idx_coupons_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_coupons_org ON public.coupons USING btree (org_id, created_at DESC);


--
-- Name: idx_course_bundle_items_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_bundle_items_course ON public.course_bundle_items USING btree (course_id);


--
-- Name: idx_course_faqs_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_faqs_course ON public.course_faqs USING btree (course_id, "position");


--
-- Name: idx_course_faqs_course_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_faqs_course_org ON public.course_faqs USING btree (course_id, org_id);


--
-- Name: idx_course_faqs_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_faqs_org ON public.course_faqs USING btree (org_id);


--
-- Name: idx_course_faqs_question_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_faqs_question_trgm ON public.course_faqs USING gin (question public.gin_trgm_ops);


--
-- Name: idx_course_modules_assessment; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_modules_assessment ON public.course_modules USING btree (assessment_id) WHERE (assessment_id IS NOT NULL);


--
-- Name: idx_course_modules_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_modules_course ON public.course_modules USING btree (course_id) WHERE (deleted_at IS NULL);


--
-- Name: idx_course_modules_lab_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_modules_lab_id ON public.course_modules USING btree (lab_id) WHERE (lab_id IS NOT NULL);


--
-- Name: idx_course_modules_schedule; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_modules_schedule ON public.course_modules USING btree (starts_at, ends_at) WHERE ((starts_at IS NOT NULL) AND (deleted_at IS NULL));


--
-- Name: idx_course_modules_section; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_modules_section ON public.course_modules USING btree (section_id, "position") WHERE (deleted_at IS NULL);


--
-- Name: idx_course_purchases_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_purchases_org ON public.purchases USING btree (org_id, purchased_at DESC);


--
-- Name: idx_course_purchases_user_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_purchases_user_course ON public.purchases USING btree (user_id, course_id, purchased_at DESC);


--
-- Name: idx_course_sections_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_course_sections_course ON public.course_sections USING btree (course_id, "position");


--
-- Name: idx_courses_active_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_courses_active_release ON public.courses USING btree (active_release_id) WHERE (active_release_id IS NOT NULL);


--
-- Name: idx_courses_creator; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_courses_creator ON public.courses USING btree (creator_id);


--
-- Name: idx_courses_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_courses_org_status ON public.courses USING btree (org_id, status);


--
-- Name: idx_courses_schedule; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_courses_schedule ON public.courses USING btree (starts_at, ends_at) WHERE (starts_at IS NOT NULL);


--
-- Name: idx_courses_tags; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_courses_tags ON public.courses USING gin (tags);


--
-- Name: idx_device_accounts_family; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_device_accounts_family ON public.device_accounts USING btree (family_id);


--
-- Name: idx_device_accounts_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_device_accounts_user ON public.device_accounts USING btree (user_id);


--
-- Name: idx_email_events_log; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_events_log ON public.email_events USING btree (email_log_id) WHERE (email_log_id IS NOT NULL);


--
-- Name: idx_email_events_soft; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_events_soft ON public.email_events USING btree (email, received_at) WHERE (event_type = 'soft_bounce'::text);


--
-- Name: idx_email_log_listing; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_log_listing ON public.email_log USING btree (created_at DESC, id DESC);


--
-- Name: idx_email_log_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_log_org ON public.email_log USING btree (org_id, created_at DESC) WHERE (org_id IS NOT NULL);


--
-- Name: idx_email_log_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_log_status ON public.email_log USING btree (status, created_at DESC, id DESC);


--
-- Name: idx_email_log_to; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_log_to ON public.email_log USING btree (to_email, created_at DESC);


--
-- Name: idx_email_suppressions_listing; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_email_suppressions_listing ON public.email_suppressions USING btree (created_at DESC, id DESC);


--
-- Name: idx_enrollments_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_enrollments_course ON public.enrollments USING btree (course_id);


--
-- Name: idx_enrollments_group; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_enrollments_group ON public.enrollments USING btree (group_id) WHERE (group_id IS NOT NULL);


--
-- Name: idx_enrollments_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_enrollments_release ON public.enrollments USING btree (release_id) WHERE (release_id IS NOT NULL);


--
-- Name: idx_enrollments_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_enrollments_user ON public.enrollments USING btree (user_id);


--
-- Name: idx_enrollments_user_completed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_enrollments_user_completed ON public.enrollments USING btree (user_id, completed_at DESC) WHERE (completed_at IS NOT NULL);


--
-- Name: idx_entries_user_date; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_entries_user_date ON public.entries USING btree (user_id, entry_date DESC, created_at DESC);


--
-- Name: idx_entries_user_diary_day; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_entries_user_diary_day ON public.entries USING btree (user_id, entry_date) WHERE (entry_type = 'diary'::text);


--
-- Name: idx_feature_group_features_key; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_feature_group_features_key ON public.feature_group_features USING btree (feature_key);


--
-- Name: idx_feature_group_members_page; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_feature_group_members_page ON public.feature_group_members USING btree (group_slug, created_at DESC, user_id DESC);


--
-- Name: idx_feature_group_members_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_feature_group_members_user ON public.feature_group_members USING btree (user_id);


--
-- Name: idx_feedback_helpful_module; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_feedback_helpful_module ON public.feedback USING btree (subject_id) WHERE ((kind = 'helpful'::text) AND (subject_type = 'module'::text));


--
-- Name: idx_feedback_subject; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_feedback_subject ON public.feedback USING btree (subject_type, subject_id);


--
-- Name: idx_focus_wall_categories_user_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_focus_wall_categories_user_name ON public.focus_wall_categories USING btree (user_id, lower(name));


--
-- Name: idx_focus_wall_notes_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_focus_wall_notes_user ON public.focus_wall_notes USING btree (user_id, created_at);


--
-- Name: idx_gitlab_commit_files_ownership; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_commit_files_ownership ON public.gitlab_commit_files USING btree (team_id, file_path);


--
-- Name: idx_gitlab_commits_pending_stats; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_commits_pending_stats ON public.gitlab_commits USING btree (team_id) WHERE (additions IS NULL);


--
-- Name: idx_gitlab_commits_team_committed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_commits_team_committed ON public.gitlab_commits USING btree (team_id, committed_at DESC);


--
-- Name: idx_gitlab_commits_user_committed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_commits_user_committed ON public.gitlab_commits USING btree (user_id, committed_at DESC) WHERE (user_id IS NOT NULL);


--
-- Name: idx_gitlab_connections_active_gitlab_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_connections_active_gitlab_user ON public.gitlab_connections USING btree (org_id, gitlab_user_id) WHERE (status = 'active'::text);


--
-- Name: idx_gitlab_connections_expiring; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_connections_expiring ON public.gitlab_connections USING btree (access_token_expires_at) WHERE (status = 'active'::text);


--
-- Name: idx_gitlab_merge_requests_team; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_merge_requests_team ON public.gitlab_merge_requests USING btree (team_id);


--
-- Name: idx_gitlab_webhook_events_received; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gitlab_webhook_events_received ON public.gitlab_webhook_events USING btree (received_at) WHERE (status = 'received'::text);


--
-- Name: idx_gmd_roll; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_gmd_roll ON public.group_member_details USING btree (group_id, roll_number) WHERE (roll_number IS NOT NULL);


--
-- Name: idx_gmd_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_gmd_user ON public.group_member_details USING btree (user_id) WHERE (user_id IS NOT NULL);


--
-- Name: idx_group_invitations_email; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_invitations_email ON public.group_invitations USING btree (email, accepted_at);


--
-- Name: idx_group_invitations_expires; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_invitations_expires ON public.group_invitations USING btree (expires_at) WHERE ((accepted_at IS NULL) AND (declined_at IS NULL));


--
-- Name: idx_group_invitations_group; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_invitations_group ON public.group_invitations USING btree (group_id, accepted_at, declined_at);


--
-- Name: idx_group_invitations_import_job_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_invitations_import_job_id ON public.group_invitations USING btree (import_job_id);


--
-- Name: idx_group_invitations_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_invitations_org ON public.group_invitations USING btree (org_id);


--
-- Name: idx_group_members_user_role; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_members_user_role ON public.group_members USING btree (user_id, role);


--
-- Name: idx_group_messages_group_ts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_messages_group_ts ON public.group_messages USING btree (group_id, created_at DESC, id) WHERE (deleted_at IS NULL);


--
-- Name: idx_group_messages_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_messages_parent ON public.group_messages USING btree (parent_id) WHERE (parent_id IS NOT NULL);


--
-- Name: idx_group_messages_pinned; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_messages_pinned ON public.group_messages USING btree (group_id, is_pinned) WHERE ((is_pinned = true) AND (deleted_at IS NULL));


--
-- Name: idx_group_messages_sender; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_messages_sender ON public.group_messages USING btree (sender_id);


--
-- Name: idx_group_messages_unresolved; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_messages_unresolved ON public.group_messages USING btree (group_id, is_resolved) WHERE ((is_resolved = false) AND (deleted_at IS NULL));


--
-- Name: idx_group_waitlist_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_group_waitlist_order ON public.group_waitlist USING btree (group_id, added_at, user_id);


--
-- Name: idx_groups_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_groups_org_status ON public.groups USING btree (org_id, status);


--
-- Name: idx_groups_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_groups_parent ON public.groups USING btree (parent_id);


--
-- Name: idx_habits_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_habits_user ON public.habits USING btree (user_id, sort_order);


--
-- Name: idx_he_serve_count; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_he_serve_count ON public.highlight_explanations USING btree (serve_count DESC);


--
-- Name: idx_idempotency_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_idempotency_created ON public.idempotency_keys USING btree (created_at);


--
-- Name: idx_impersonation_one_open_per_actor; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_impersonation_one_open_per_actor ON public.impersonation_sessions USING btree (actor_user_id) WHERE (ended_at IS NULL);


--
-- Name: idx_impersonation_target; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_impersonation_target ON public.impersonation_sessions USING btree (target_user_id, started_at DESC, id DESC);


--
-- Name: idx_interview_evals_attempt; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_evals_attempt ON public.interview_evaluations USING btree (attempt_id, scope);


--
-- Name: idx_interview_evals_review; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_evals_review ON public.interview_evaluations USING btree (review_required) WHERE (review_required = true);


--
-- Name: idx_interview_exp_entries_post; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_entries_post ON public.interview_exp_entries USING btree (post_id);


--
-- Name: idx_interview_exp_posts_company_position; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_posts_company_position ON public.interview_exp_posts USING btree (company, "position");


--
-- Name: idx_interview_exp_posts_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_posts_created ON public.interview_exp_posts USING btree (created_at DESC);


--
-- Name: idx_interview_exp_posts_tags; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_posts_tags ON public.interview_exp_posts USING gin (tags);


--
-- Name: idx_interview_exp_qna_entry; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_qna_entry ON public.interview_exp_qna USING btree (entry_id) WHERE (entry_id IS NOT NULL);


--
-- Name: idx_interview_exp_qna_post; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_qna_post ON public.interview_exp_qna USING btree (post_id);


--
-- Name: idx_interview_exp_qna_progress_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_exp_qna_progress_user ON public.interview_exp_qna_progress USING btree (user_id);


--
-- Name: idx_interview_skill_scores_user_skill; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_skill_scores_user_skill ON public.interview_skill_scores USING btree (user_id, org_id, skill, created_at DESC);


--
-- Name: idx_interview_skill_scores_user_ts; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_interview_skill_scores_user_ts ON public.interview_skill_scores USING btree (user_id, created_at DESC);


--
-- Name: idx_jobs_claim; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_claim ON public.jobs USING btree (priority, run_at) WHERE ((status = 'queued'::text) AND (deleted_at IS NULL));


--
-- Name: idx_jobs_cron; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_cron ON public.jobs USING btree (next_run_at) WHERE ((job_type = 'cron'::text) AND (deleted_at IS NULL) AND (status <> 'cancelled'::text));


--
-- Name: idx_jobs_dead_handler_updated; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_dead_handler_updated ON public.jobs USING btree (handler, updated_at) WHERE (status = 'dead'::text);


--
-- Name: idx_jobs_finished; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_finished ON public.jobs USING btree (updated_at) WHERE (status = ANY (ARRAY['success'::text, 'cancelled'::text, 'dead'::text]));


--
-- Name: idx_jobs_org_list; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_org_list ON public.jobs USING btree (org_id, created_at DESC) WHERE (deleted_at IS NULL);


--
-- Name: idx_jobs_orphan; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_orphan ON public.jobs USING btree (claimed_at) WHERE (status = 'running'::text);


--
-- Name: idx_jobs_running_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jobs_running_org ON public.jobs USING btree (org_id) WHERE (status = 'running'::text);


--
-- Name: idx_jti_blocklist_expires; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jti_blocklist_expires ON public.jti_blocklist USING btree (expires_at);


--
-- Name: idx_jti_blocklist_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_jti_blocklist_user ON public.jti_blocklist USING btree (user_id);


--
-- Name: idx_lab_catalog_meta_filter; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_catalog_meta_filter ON public.lab_catalog_meta USING btree (stack, category, difficulty);


--
-- Name: idx_lab_sessions_lab_started; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_sessions_lab_started ON public.lab_sessions USING btree (lab_id, started_at);


--
-- Name: idx_lab_sessions_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_sessions_release ON public.lab_sessions USING btree (release_id) WHERE (release_id IS NOT NULL);


--
-- Name: idx_lab_sessions_user_completed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_sessions_user_completed ON public.lab_sessions USING btree (user_id, completed_at DESC) WHERE (completed_at IS NOT NULL);


--
-- Name: idx_lab_task_version_items_version_position; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_task_version_items_version_position ON public.lab_task_version_items USING btree (task_version_id, "position");


--
-- Name: idx_lab_task_versions_lab; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_task_versions_lab ON public.lab_task_versions USING btree (lab_id);


--
-- Name: idx_lab_tasks_lab_position; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_tasks_lab_position ON public.lab_tasks USING btree (lab_id, "position");


--
-- Name: idx_lab_warm_containers_image_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_warm_containers_image_status ON public.lab_warm_containers USING btree (image, status);


--
-- Name: idx_lab_warm_containers_ready; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_warm_containers_ready ON public.lab_warm_containers USING btree (image, created_at) WHERE (status = 'ready'::text);


--
-- Name: idx_lab_warm_containers_session; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_warm_containers_session ON public.lab_warm_containers USING btree (session_id) WHERE (session_id IS NOT NULL);


--
-- Name: idx_lab_warm_pool_decisions_image_time; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_warm_pool_decisions_image_time ON public.lab_warm_pool_decisions USING btree (image, decided_at DESC);


--
-- Name: idx_lab_warm_pool_decisions_time; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_lab_warm_pool_decisions_time ON public.lab_warm_pool_decisions USING btree (decided_at);


--
-- Name: idx_learning_annotations_highlight_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_learning_annotations_highlight_unique ON public.learning_annotations USING btree (user_id, source_type, COALESCE(source_id, '00000000-0000-0000-0000-000000000000'::uuid), text_fp) WHERE (annotation_type = 'highlight'::text);


--
-- Name: idx_learning_annotations_user_mistakes; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_learning_annotations_user_mistakes ON public.learning_annotations USING btree (user_id, created_at DESC) WHERE (annotation_type = 'mistake'::text);


--
-- Name: idx_learning_annotations_user_source; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_learning_annotations_user_source ON public.learning_annotations USING btree (user_id, source_type, source_id);


--
-- Name: idx_leetcode_accounts_synced; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_leetcode_accounts_synced ON public.leetcode_accounts USING btree (last_synced_at NULLS FIRST);


--
-- Name: idx_legal_acceptances_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_legal_acceptances_user ON public.legal_acceptances USING btree (user_id, doc_type, accepted_at DESC);


--
-- Name: idx_mcp_connections_previous_refresh_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_mcp_connections_previous_refresh_hash ON public.mcp_connections USING btree (previous_refresh_token_hash) WHERE (previous_refresh_token_hash IS NOT NULL);


--
-- Name: idx_mcp_connections_refresh_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_mcp_connections_refresh_hash ON public.mcp_connections USING btree (refresh_token_hash);


--
-- Name: idx_mcp_connections_user_client; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_mcp_connections_user_client ON public.mcp_connections USING btree (user_id, client_id);


--
-- Name: idx_meeting_attendance_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_meeting_attendance_user ON public.meeting_attendance USING btree (user_id, occurrence_at);


--
-- Name: idx_messages_thread; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_messages_thread ON public.messages USING btree (thread_type, thread_id, created_at);


--
-- Name: idx_module_progress_module; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_module_progress_module ON public.module_progress USING btree (module_id);


--
-- Name: idx_module_progress_user_completed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_module_progress_user_completed ON public.module_progress USING btree (user_id, completed_at DESC) WHERE ((status = 'completed'::text) AND (completed_at IS NOT NULL));


--
-- Name: idx_module_progress_user_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_module_progress_user_course ON public.module_progress USING btree (user_id, course_id);


--
-- Name: idx_module_progress_user_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_module_progress_user_status ON public.module_progress USING btree (user_id, status);


--
-- Name: idx_notebook_undo_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notebook_undo_user ON public.notebook_undo USING btree (user_id, created_at DESC);


--
-- Name: idx_notifications_user_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_user_created ON public.notifications USING btree (user_id, created_at DESC);


--
-- Name: idx_notifications_user_unread; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_notifications_user_unread ON public.notifications USING btree (user_id) WHERE (read_at IS NULL);


--
-- Name: idx_onboarding_steps_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_onboarding_steps_project ON public.onboarding_steps USING btree (project_id, "position", id);


--
-- Name: idx_org_change_requests_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_change_requests_status ON public.org_change_requests USING btree (status, created_at DESC);


--
-- Name: idx_org_course_pins_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_course_pins_course ON public.org_course_pins USING btree (course_id);


--
-- Name: idx_org_course_pins_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_course_pins_release ON public.org_course_pins USING btree (release_id) WHERE (release_id IS NOT NULL);


--
-- Name: idx_org_domains_org_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_domains_org_id ON public.org_domains USING btree (org_id);


--
-- Name: idx_org_invites_org_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_invites_org_created ON public.org_invites USING btree (org_id, created_at DESC);


--
-- Name: idx_org_invites_token_hash; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_invites_token_hash ON public.org_invites USING btree (token_hash);


--
-- Name: idx_org_members_org_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_members_org_status ON public.org_members USING btree (org_id, status);


--
-- Name: idx_org_members_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_members_user ON public.org_members USING btree (user_id);


--
-- Name: idx_org_members_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_org_members_user_id ON public.org_members USING btree (user_id);


--
-- Name: idx_organizations_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_organizations_created ON public.organizations USING btree (created_at DESC, id DESC);


--
-- Name: idx_organizations_delete_after; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_organizations_delete_after ON public.organizations USING btree (delete_after) WHERE (delete_after IS NOT NULL);


--
-- Name: idx_organizations_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_organizations_status ON public.organizations USING btree (status);


--
-- Name: idx_path_items_path_order; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_path_items_path_order ON public.path_items USING btree (path_id, order_index);


--
-- Name: idx_path_items_schedule; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_path_items_schedule ON public.path_items USING btree (path_id, day_offset, order_index);


--
-- Name: idx_path_items_topic_tag; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_path_items_topic_tag ON public.path_items USING btree (topic_tag);


--
-- Name: idx_paths_category; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_paths_category ON public.paths USING btree (category);


--
-- Name: idx_paths_forked_from; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_paths_forked_from ON public.paths USING btree (created_by, forked_from) WHERE (forked_from IS NOT NULL);


--
-- Name: idx_payment_events_problem; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_events_problem ON public.payment_events USING btree (received_at DESC, id DESC) WHERE ((processed_at IS NULL) OR (error IS NOT NULL) OR (delivery_count > 1));


--
-- Name: idx_payment_events_provider_ref; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_events_provider_ref ON public.payment_events USING btree (provider, provider_ref) WHERE (provider_ref IS NOT NULL);


--
-- Name: idx_payment_events_purchase; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_events_purchase ON public.payment_events USING btree (purchase_id) WHERE (purchase_id IS NOT NULL);


--
-- Name: idx_payment_events_unprocessed; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_payment_events_unprocessed ON public.payment_events USING btree (received_at) WHERE (processed_at IS NULL);


--
-- Name: idx_peer_feedback_to; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_peer_feedback_to ON public.peer_feedback USING btree (to_user, project_id);


--
-- Name: idx_permissions_module; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_permissions_module ON public.permissions USING btree (module, is_active);


--
-- Name: idx_platform_audit_logs_action; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_platform_audit_logs_action ON public.platform_audit_logs USING btree (action, created_at DESC, id DESC);


--
-- Name: idx_platform_audit_logs_actor; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_platform_audit_logs_actor ON public.platform_audit_logs USING btree (actor_user_id, created_at DESC, id DESC);


--
-- Name: idx_platform_audit_logs_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_platform_audit_logs_created ON public.platform_audit_logs USING btree (created_at DESC, id DESC);


--
-- Name: idx_platform_audit_logs_target; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_platform_audit_logs_target ON public.platform_audit_logs USING btree (target_type, target_id, created_at DESC, id DESC);


--
-- Name: idx_practice_question_bank_lookup; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_practice_question_bank_lookup ON public.practice_question_bank USING btree (technology, difficulty, category, created_at DESC);


--
-- Name: idx_project_applications_requirement; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_applications_requirement ON public.project_applications USING btree (requirement_id, status);


--
-- Name: idx_project_applications_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_applications_user ON public.project_applications USING btree (user_id);


--
-- Name: idx_project_assignments_group_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_assignments_group_status ON public.project_assignments USING btree (group_id, status);


--
-- Name: idx_project_checkpoints_assignment; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_checkpoints_assignment ON public.project_checkpoints USING btree (assignment_id);


--
-- Name: idx_project_design_proposals_lookup; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_design_proposals_lookup ON public.project_design_proposals USING btree (checkpoint_id, team_id);


--
-- Name: idx_project_design_proposals_one_accepted; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_project_design_proposals_one_accepted ON public.project_design_proposals USING btree (checkpoint_id, team_id) WHERE is_accepted;


--
-- Name: idx_project_interests_invite; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_interests_invite ON public.project_interests USING btree (invite_id) WHERE (invite_id IS NOT NULL);


--
-- Name: idx_project_interests_purge; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_interests_purge ON public.project_interests USING btree (updated_at) WHERE (status = ANY (ARRAY['new'::text, 'rejected'::text, 'invite_expired'::text]));


--
-- Name: idx_project_interests_review; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_interests_review ON public.project_interests USING btree (project_id, status, created_at DESC, id);


--
-- Name: idx_project_meetings_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_meetings_project ON public.project_meetings USING btree (project_id, kind, created_at DESC);


--
-- Name: idx_project_members_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_members_user ON public.project_members USING btree (user_id, status);


--
-- Name: idx_project_originality_matches_report_similarity; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_originality_matches_report_similarity ON public.project_originality_matches USING btree (report_id, similarity DESC);


--
-- Name: idx_project_originality_reports_assignment; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_originality_reports_assignment ON public.project_originality_reports USING btree (assignment_id);


--
-- Name: idx_project_requirements_board; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_requirements_board ON public.project_requirements USING btree (org_id, status, application_deadline);


--
-- Name: idx_project_team_checkpoints_checkpoint_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_team_checkpoints_checkpoint_status ON public.project_team_checkpoints USING btree (checkpoint_id, status);


--
-- Name: idx_project_team_members_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_team_members_user ON public.project_team_members USING btree (user_id);


--
-- Name: idx_project_teams_assignment; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_teams_assignment ON public.project_teams USING btree (assignment_id);


--
-- Name: idx_project_track_members_member; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_project_track_members_member ON public.project_track_members USING btree (project_id, user_id);


--
-- Name: idx_projects_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_projects_user ON public.projects USING btree (user_id, created_at DESC);


--
-- Name: idx_purchases_coupon_user_open; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchases_coupon_user_open ON public.purchases USING btree (coupon_id, user_id) WHERE ((coupon_id IS NOT NULL) AND (status = ANY (ARRAY['pending'::text, 'completed'::text])));


--
-- Name: idx_purchases_listing; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchases_listing ON public.purchases USING btree (created_at DESC, id DESC);


--
-- Name: idx_purchases_payment_ref; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchases_payment_ref ON public.purchases USING btree (provider, payment_ref) WHERE (payment_ref IS NOT NULL);


--
-- Name: idx_purchases_refunded_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchases_refunded_at ON public.purchases USING btree (refunded_at) WHERE (refunded_at IS NOT NULL);


--
-- Name: idx_purchases_revenue; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_purchases_revenue ON public.purchases USING btree (purchased_at) WHERE (status = ANY (ARRAY['completed'::text, 'refunding'::text, 'refunded'::text]));


--
-- Name: idx_purchases_user_course_completed; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_purchases_user_course_completed ON public.purchases USING btree (user_id, course_id) WHERE ((status = 'completed'::text) AND (product_type = 'course'::text));


--
-- Name: idx_question_categories_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_question_categories_org ON public.question_categories USING btree (org_id);


--
-- Name: idx_question_categories_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_question_categories_parent ON public.question_categories USING btree (parent_id);


--
-- Name: idx_question_versions_question; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_question_versions_question ON public.question_versions USING btree (question_id, version DESC);


--
-- Name: idx_questions_category; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_questions_category ON public.questions USING btree (category_id);


--
-- Name: idx_questions_org_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_questions_org_type ON public.questions USING btree (org_id, type, status);


--
-- Name: idx_questions_tags; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_questions_tags ON public.questions USING gin (tags);


--
-- Name: idx_refresh_tokens_family; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_refresh_tokens_family ON public.refresh_tokens USING btree (family_id);


--
-- Name: idx_refresh_tokens_user_revoked; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_refresh_tokens_user_revoked ON public.refresh_tokens USING btree (user_id, revoked_at);


--
-- Name: idx_releases_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_releases_project ON public.releases USING btree (project_id, created_at DESC, id);


--
-- Name: idx_requirement_questions_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_requirement_questions_project ON public.requirement_questions USING btree (project_id, created_at DESC, id);


--
-- Name: idx_requirement_questions_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_requirement_questions_trgm ON public.requirement_questions USING gin (question public.gin_trgm_ops);


--
-- Name: idx_requirement_questions_unanswered; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_requirement_questions_unanswered ON public.requirement_questions USING btree (created_at) WHERE (answered_at IS NULL);


--
-- Name: idx_revision_plan_topics_plan; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_revision_plan_topics_plan ON public.revision_plan_topics USING btree (revision_plan_id);


--
-- Name: idx_role_permissions_perm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_role_permissions_perm ON public.role_permissions USING btree (permission_id);


--
-- Name: idx_roles_tenant_active; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_roles_tenant_active ON public.roles USING btree (org_id, is_active);


--
-- Name: idx_runs_heartbeat; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_runs_heartbeat ON public.job_runs USING btree (heartbeat_at) WHERE (status = 'running'::text);


--
-- Name: idx_runs_job; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_runs_job ON public.job_runs USING btree (job_id, created_at DESC);


--
-- Name: idx_social_accounts_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_social_accounts_user ON public.social_accounts USING btree (user_id);


--
-- Name: idx_srs_items_annotation; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_srs_items_annotation ON public.srs_items USING btree (annotation_id) WHERE (annotation_id IS NOT NULL);


--
-- Name: idx_srs_items_front_trgm_capture; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_srs_items_front_trgm_capture ON public.srs_items USING gin (front public.gin_trgm_ops) WHERE (source_type = 'capture'::text);


--
-- Name: idx_srs_items_point; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_srs_items_point ON public.srs_items USING btree (user_id, subject_id) WHERE (subject_type = 'point'::text);


--
-- Name: idx_srs_items_problem; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_srs_items_problem ON public.srs_items USING btree (user_id, subject_id) WHERE (subject_type = 'problem'::text);


--
-- Name: idx_srs_items_question; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_srs_items_question ON public.srs_items USING btree (user_id, question_id) WHERE (question_id IS NOT NULL);


--
-- Name: idx_srs_items_user_due; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_srs_items_user_due ON public.srs_items USING btree (user_id, due_at);


--
-- Name: idx_standup_updates_day; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_standup_updates_day ON public.standup_updates USING btree (project_id, standup_on);


--
-- Name: idx_system_design_attempts_module_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_design_attempts_module_user ON public.system_design_attempts USING btree (module_id, user_id, attempt_number);


--
-- Name: idx_system_design_chat_module_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_system_design_chat_module_user ON public.system_design_chat_messages USING btree (module_id, user_id, created_at);


--
-- Name: idx_task_links_source; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_task_links_source ON public.task_links USING btree (source_task_id);


--
-- Name: idx_tasks_scheduled_start; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tasks_scheduled_start ON public.tasks USING btree (user_id, scheduled_start) WHERE (scheduled_start IS NOT NULL);


--
-- Name: idx_tasks_source_entry; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tasks_source_entry ON public.tasks USING btree (source_entry_id) WHERE (source_entry_id IS NOT NULL);


--
-- Name: idx_tasks_tags; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tasks_tags ON public.tasks USING gin (tags);


--
-- Name: idx_tasks_user_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tasks_user_status ON public.tasks USING btree (user_id, status);


--
-- Name: idx_tutor_memory_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_tutor_memory_user ON public.tutor_memory USING btree (user_id);


--
-- Name: idx_user_achievements_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_achievements_org ON public.user_achievements USING btree (org_id) WHERE (org_id IS NOT NULL);


--
-- Name: idx_user_achievements_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_achievements_user ON public.user_achievements USING btree (user_id);


--
-- Name: idx_user_concept_state_cluster; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_concept_state_cluster ON public.user_concept_state USING btree (user_id, cluster_key);


--
-- Name: idx_user_concept_state_label_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_concept_state_label_trgm ON public.user_concept_state USING gin (label public.gin_trgm_ops);


--
-- Name: idx_user_concept_state_ref; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_user_concept_state_ref ON public.user_concept_state USING btree (user_id, ref);


--
-- Name: idx_user_concept_state_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_concept_state_status ON public.user_concept_state USING btree (user_id, status);


--
-- Name: idx_user_page_visits_recent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_page_visits_recent ON public.user_page_visits USING btree (user_id, last_visited_at DESC);


--
-- Name: idx_user_paths_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_paths_user ON public.user_paths USING btree (user_id);


--
-- Name: idx_user_permission_overrides_user_tenant; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_permission_overrides_user_tenant ON public.user_permission_overrides USING btree (user_id, org_id);


--
-- Name: idx_user_problem_progress_user_solved; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_problem_progress_user_solved ON public.user_problem_progress USING btree (user_id, solved_at DESC) WHERE (solved_at IS NOT NULL);


--
-- Name: idx_user_profiles_skills_gin; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_profiles_skills_gin ON public.user_profiles USING gin (skills);


--
-- Name: idx_user_profiles_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_profiles_slug ON public.user_profiles USING btree (profile_slug) WHERE (profile_slug IS NOT NULL);


--
-- Name: idx_user_roles_role; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_roles_role ON public.user_roles USING btree (role_id);


--
-- Name: idx_user_roles_user_tenant; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_user_roles_user_tenant ON public.user_roles USING btree (user_id, org_id);


--
-- Name: idx_webauthn_credentials_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_webauthn_credentials_user_id ON public.webauthn_credentials USING btree (user_id);


--
-- Name: idx_whats_new_entries_published; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_whats_new_entries_published ON public.whats_new_entries USING btree (published, published_at DESC);


--
-- Name: idx_wiki_pages_search_text_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_wiki_pages_search_text_trgm ON public.wiki_pages USING gin (search_text public.gin_trgm_ops);


--
-- Name: idx_wiki_pages_search_vector; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_wiki_pages_search_vector ON public.wiki_pages USING gin (search_vector);


--
-- Name: idx_wiki_pages_space_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_wiki_pages_space_parent ON public.wiki_pages USING btree (space_id, parent_id, order_index) WHERE (deleted_at IS NULL);


--
-- Name: idx_wiki_spaces_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_wiki_spaces_course ON public.wiki_spaces USING btree (course_id) WHERE (course_id IS NOT NULL);


--
-- Name: idx_wiki_spaces_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_wiki_spaces_org ON public.wiki_spaces USING btree (org_id);


--
-- Name: idx_work_item_assignees_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_assignees_user ON public.work_item_assignees USING btree (user_id, role);


--
-- Name: idx_work_item_events_item; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_events_item ON public.work_item_events USING btree (item_id, id);


--
-- Name: idx_work_item_events_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_events_project ON public.work_item_events USING btree (project_id, kind, created_at);


--
-- Name: idx_work_item_events_project_time; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_events_project_time ON public.work_item_events USING btree (project_id, created_at);


--
-- Name: idx_work_item_gitlab_mr; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_gitlab_mr ON public.work_item_gitlab USING btree (merge_request_id) WHERE (merge_request_id IS NOT NULL);


--
-- Name: idx_work_item_gitlab_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_gitlab_pending ON public.work_item_gitlab USING btree (updated_at) WHERE (sync_status = 'pending'::text);


--
-- Name: idx_work_item_gitlab_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_gitlab_project ON public.work_item_gitlab USING btree (project_id, kind);


--
-- Name: idx_work_item_links_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_links_project ON public.work_item_links USING btree (project_id, kind);


--
-- Name: idx_work_item_links_to; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_links_to ON public.work_item_links USING btree (to_id, kind);


--
-- Name: idx_work_item_reviews_item; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_reviews_item ON public.work_item_reviews USING btree (item_id, target, created_at);


--
-- Name: idx_work_item_reviews_project; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_reviews_project ON public.work_item_reviews USING btree (project_id, target, created_at);


--
-- Name: idx_work_item_reviews_reviewer; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_reviews_reviewer ON public.work_item_reviews USING btree (reviewer_id, created_at);


--
-- Name: idx_work_item_time_logs_item; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_time_logs_item ON public.work_item_time_logs USING btree (item_id, created_at DESC, id);


--
-- Name: idx_work_item_time_logs_project_day; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_time_logs_project_day ON public.work_item_time_logs USING btree (project_id, logged_on);


--
-- Name: idx_work_item_time_logs_user_day; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_item_time_logs_user_day ON public.work_item_time_logs USING btree (user_id, logged_on);


--
-- Name: idx_work_items_epic; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_epic ON public.work_items USING btree (epic_id) WHERE (epic_id IS NOT NULL);


--
-- Name: idx_work_items_feature; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_feature ON public.work_items USING btree (feature_id) WHERE (feature_id IS NOT NULL);


--
-- Name: idx_work_items_list; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_list ON public.work_items USING btree (project_id, created_at DESC, id) WHERE (archived_at IS NULL);


--
-- Name: idx_work_items_open_bugs; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_open_bugs ON public.work_items USING btree (project_id, severity, created_at) WHERE ((type = 'bug'::text) AND (status <> ALL (ARRAY['done'::text, 'wont_do'::text])));


--
-- Name: idx_work_items_overdue; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_overdue ON public.work_items USING btree (project_id, due_at) WHERE ((due_at IS NOT NULL) AND (archived_at IS NULL) AND (status <> ALL (ARRAY['done'::text, 'wont_do'::text])));


--
-- Name: idx_work_items_parent; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_parent ON public.work_items USING btree (parent_id) WHERE (parent_id IS NOT NULL);


--
-- Name: idx_work_items_project_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_project_status ON public.work_items USING btree (project_id, status) WHERE (archived_at IS NULL);


--
-- Name: idx_work_items_project_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_project_type ON public.work_items USING btree (project_id, type, status) WHERE (archived_at IS NULL);


--
-- Name: idx_work_items_release; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_release ON public.work_items USING btree (release_id, status) WHERE (release_id IS NOT NULL);


--
-- Name: idx_work_items_sprint; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_sprint ON public.work_items USING btree (sprint_id, status) WHERE (sprint_id IS NOT NULL);


--
-- Name: idx_work_items_title_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_title_trgm ON public.work_items USING gin (title public.gin_trgm_ops) WHERE (archived_at IS NULL);


--
-- Name: idx_work_items_track; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_work_items_track ON public.work_items USING btree (track_id, status) WHERE (track_id IS NOT NULL);


--
-- Name: idx_workspace_projects_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_workspace_projects_org ON public.workspace_projects USING btree (org_id, project_status, created_at DESC, id);


--
-- Name: idx_xp_events_course; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_xp_events_course ON public.xp_events USING btree (course_id, user_id) WHERE (course_id IS NOT NULL);


--
-- Name: idx_xp_events_group; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_xp_events_group ON public.xp_events USING btree (group_id, user_id) WHERE (group_id IS NOT NULL);


--
-- Name: idx_xp_events_org; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_xp_events_org ON public.xp_events USING btree (org_id, user_id) WHERE (org_id IS NOT NULL);


--
-- Name: idx_xp_events_org_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_xp_events_org_created ON public.xp_events USING btree (org_id, created_at) WHERE (org_id IS NOT NULL);


--
-- Name: idx_xp_events_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_xp_events_user ON public.xp_events USING btree (user_id, created_at DESC);


--
-- Name: interview_prep_plans_user_id_created_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX interview_prep_plans_user_id_created_at_idx ON public.interview_prep_plans USING btree (user_id, created_at DESC);


--
-- Name: interview_prep_rounds_plan_id_order_index_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX interview_prep_rounds_plan_id_order_index_idx ON public.interview_prep_rounds USING btree (plan_id, order_index);


--
-- Name: lab_abuse_flags_detected_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_abuse_flags_detected_at_idx ON public.lab_abuse_flags USING btree (detected_at DESC);


--
-- Name: lab_activity_events_session_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_activity_events_session_idx ON public.lab_activity_events USING btree (session_id, occurred_at);


--
-- Name: lab_ai_interactions_cache_key_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX lab_ai_interactions_cache_key_idx ON public.lab_ai_interactions USING btree (cache_key) WHERE (cache_key IS NOT NULL);


--
-- Name: lab_builds_gc_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_builds_gc_idx ON public.lab_builds USING btree (created_at) WHERE (status = ANY (ARRAY['failed'::text, 'verified'::text]));


--
-- Name: lab_builds_inflight_recipe_hash_runtime_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX lab_builds_inflight_recipe_hash_runtime_idx ON public.lab_builds USING btree (recipe_id, recipe_hash, runtime_id) WHERE (status = ANY (ARRAY['queued'::text, 'rendering'::text, 'verifying'::text]));


--
-- Name: lab_builds_recipe_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_builds_recipe_idx ON public.lab_builds USING btree (recipe_id, created_at DESC);


--
-- Name: lab_builds_verified_recipe_hash_runtime_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX lab_builds_verified_recipe_hash_runtime_idx ON public.lab_builds USING btree (recipe_id, recipe_hash, runtime_id) WHERE (status = 'verified'::text);


--
-- Name: lab_capacity_rejections_user_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_capacity_rejections_user_idx ON public.lab_capacity_rejections USING btree (user_id, rejected_at DESC);


--
-- Name: lab_definitions_course_id_module_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_definitions_course_id_module_id_idx ON public.lab_definitions USING btree (course_id, module_id) WHERE is_published;


--
-- Name: lab_sessions_one_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX lab_sessions_one_active ON public.lab_sessions USING btree (user_id, lab_id) WHERE (status = ANY (ARRAY['provisioning'::text, 'running'::text, 'paused'::text]));


--
-- Name: lab_sessions_org_id_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_sessions_org_id_status_idx ON public.lab_sessions USING btree (org_id, status);


--
-- Name: lab_sessions_status_expires_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_sessions_status_expires_at_idx ON public.lab_sessions USING btree (status, expires_at);


--
-- Name: lab_sessions_user_id_lab_id_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_sessions_user_id_lab_id_status_idx ON public.lab_sessions USING btree (user_id, lab_id, status);


--
-- Name: lab_task_completions_session_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_task_completions_session_id_idx ON public.lab_task_completions USING btree (session_id);


--
-- Name: lab_usage_events_container_seconds_uq; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX lab_usage_events_container_seconds_uq ON public.lab_usage_events USING btree (session_id) WHERE ((event_type = 'container_seconds'::text) AND (session_id IS NOT NULL));


--
-- Name: lab_usage_events_org_id_recorded_at_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_usage_events_org_id_recorded_at_idx ON public.lab_usage_events USING btree (org_id, recorded_at);


--
-- Name: lab_usage_events_org_type_recorded_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_usage_events_org_type_recorded_idx ON public.lab_usage_events USING btree (org_id, event_type, recorded_at DESC);


--
-- Name: lab_usage_events_session_id_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX lab_usage_events_session_id_idx ON public.lab_usage_events USING btree (session_id) WHERE (session_id IS NOT NULL);


--
-- Name: learning_jd_analyses_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX learning_jd_analyses_user ON public.learning_jd_analyses USING btree (user_id, created_at DESC);


--
-- Name: learning_jd_questions_question; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX learning_jd_questions_question ON public.learning_jd_questions USING btree (question_id);


--
-- Name: learning_question_attempts_idem; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX learning_question_attempts_idem ON public.learning_question_attempts USING btree (user_id, idem_key) WHERE (idem_key IS NOT NULL);


--
-- Name: learning_question_attempts_question; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX learning_question_attempts_question ON public.learning_question_attempts USING btree (question_id, created_at DESC);


--
-- Name: learning_questions_point; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX learning_questions_point ON public.learning_questions USING btree (user_id, concept_key, point_key);


--
-- Name: learning_questions_title_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX learning_questions_title_trgm ON public.learning_questions USING gin (title public.gin_trgm_ops);


--
-- Name: mentor_availability_exceptions_lookup_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mentor_availability_exceptions_lookup_idx ON public.mentor_availability_exceptions USING btree (mentor_id, on_date);


--
-- Name: mentor_availability_rules_mentor_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mentor_availability_rules_mentor_idx ON public.mentor_availability_rules USING btree (mentor_id, org_id) WHERE active;


--
-- Name: mentor_sessions_group_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mentor_sessions_group_idx ON public.mentor_sessions USING btree (group_id, starts_at DESC) WHERE (group_id IS NOT NULL);


--
-- Name: mentor_sessions_mentor_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mentor_sessions_mentor_idx ON public.mentor_sessions USING btree (mentor_id, starts_at DESC);


--
-- Name: mentor_sessions_org_upcoming_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mentor_sessions_org_upcoming_idx ON public.mentor_sessions USING btree (org_id, starts_at) WHERE (status = 'scheduled'::text);


--
-- Name: mentor_sessions_student_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX mentor_sessions_student_idx ON public.mentor_sessions USING btree (student_id, starts_at DESC) WHERE (student_id IS NOT NULL);


--
-- Name: org_data_exports_expiry; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX org_data_exports_expiry ON public.org_data_exports USING btree (expires_at) WHERE (status = 'ready'::text);


--
-- Name: org_data_exports_one_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX org_data_exports_one_active ON public.org_data_exports USING btree (org_id) WHERE (status = ANY (ARRAY['queued'::text, 'running'::text]));


--
-- Name: org_data_exports_org_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX org_data_exports_org_created ON public.org_data_exports USING btree (org_id, created_at DESC);


--
-- Name: org_domains_verified_domain_uniq; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX org_domains_verified_domain_uniq ON public.org_domains USING btree (lower(domain)) WHERE verified;


--
-- Name: org_members_scim_external; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX org_members_scim_external ON public.org_members USING btree (org_id, scim_external_id) WHERE (scim_external_id IS NOT NULL);


--
-- Name: path_buddies_invitee_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX path_buddies_invitee_idx ON public.path_buddies USING btree (invitee_id, path_id) WHERE (invitee_id IS NOT NULL);


--
-- Name: path_buddies_inviter_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX path_buddies_inviter_idx ON public.path_buddies USING btree (inviter_id, path_id);


--
-- Name: path_buddies_live_pair_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX path_buddies_live_pair_idx ON public.path_buddies USING btree (path_id, LEAST(inviter_id, invitee_id), GREATEST(inviter_id, invitee_id)) WHERE ((status = ANY (ARRAY['pending'::text, 'accepted'::text])) AND (invitee_id IS NOT NULL));


--
-- Name: path_items_roadmap_tag_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX path_items_roadmap_tag_idx ON public.path_items USING btree (topic_tag) WHERE (topic_tag ~~ 'rm:%'::text);


--
-- Name: paths_owner_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX paths_owner_status_idx ON public.paths USING btree (created_by, status) WHERE (deleted_at IS NULL);


--
-- Name: paths_public_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX paths_public_idx ON public.paths USING btree (created_at DESC) WHERE (is_public AND (deleted_at IS NULL));


--
-- Name: presence_learners_updated_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX presence_learners_updated_idx ON public.presence_learners USING btree (updated_at);


--
-- Name: pricing_tiers_audience_position_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX pricing_tiers_audience_position_idx ON public.pricing_tiers USING btree (audience, "position");


--
-- Name: project_teams_org_gitlab_project_key; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX project_teams_org_gitlab_project_key ON public.project_teams USING btree (org_id, gitlab_project_id) WHERE (gitlab_project_id IS NOT NULL);


--
-- Name: push_subscriptions_active_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX push_subscriptions_active_idx ON public.push_subscriptions USING btree (user_id) WHERE active;


--
-- Name: revision_digests_digest_date_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX revision_digests_digest_date_idx ON public.revision_digests USING btree (digest_date);


--
-- Name: revision_digests_user_id_digest_date_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX revision_digests_user_id_digest_date_idx ON public.revision_digests USING btree (user_id, digest_date DESC);


--
-- Name: revision_plan_topics_plan_position_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX revision_plan_topics_plan_position_idx ON public.revision_plan_topics USING btree (revision_plan_id, "position");


--
-- Name: revision_plans_user_course_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX revision_plans_user_course_idx ON public.revision_plans USING btree (user_id, course_id);


--
-- Name: scim_tokens_one_live; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX scim_tokens_one_live ON public.scim_tokens USING btree (org_id) WHERE (revoked_at IS NULL);


--
-- Name: session_credit_ledger_balance_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX session_credit_ledger_balance_idx ON public.session_credit_ledger USING btree (user_id, org_id);


--
-- Name: session_credit_ledger_booking_uq; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX session_credit_ledger_booking_uq ON public.session_credit_ledger USING btree (session_id) WHERE ((reason = 'booking'::text) AND (session_id IS NOT NULL));


--
-- Name: session_credit_ledger_refund_uq; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX session_credit_ledger_refund_uq ON public.session_credit_ledger USING btree (session_id) WHERE ((reason = 'cancellation_refund'::text) AND (session_id IS NOT NULL));


--
-- Name: session_credit_packs_org_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX session_credit_packs_org_idx ON public.session_credit_packs USING btree (org_id) WHERE active;


--
-- Name: similarity_flags_org_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX similarity_flags_org_status_idx ON public.similarity_flags USING btree (org_id, status, created_at DESC, id DESC);


--
-- Name: skill_targets_unique; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX skill_targets_unique ON public.skill_targets USING btree (COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), goal, skill);


--
-- Name: test_templates_org_id_name_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX test_templates_org_id_name_idx ON public.test_templates USING btree (org_id, name);


--
-- Name: ua_user_def_org_uniq; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ua_user_def_org_uniq ON public.user_achievements USING btree (user_id, reward_definition_id, COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid));


--
-- Name: uq_access_requests_pending_email; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_access_requests_pending_email ON public.access_requests USING btree (email) WHERE (status = 'pending'::text);


--
-- Name: uq_ai_usage_daily; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_ai_usage_daily ON public.ai_usage_daily USING btree (day, COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), model, feature);


--
-- Name: uq_certificates_project_user; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_certificates_project_user ON public.certificates USING btree (project_id, user_id) WHERE (project_id IS NOT NULL);


--
-- Name: uq_certificates_user_course; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_certificates_user_course ON public.certificates USING btree (user_id, course_id) WHERE (course_id IS NOT NULL);


--
-- Name: uq_content_assignments_target; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_content_assignments_target ON public.content_assignments USING btree (content_type, content_id, assignee_type, assignee_id);


--
-- Name: uq_content_verify_jobs_active_release; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_content_verify_jobs_active_release ON public.content_verify_jobs USING btree (release_id) WHERE (state = ANY (ARRAY['queued'::text, 'running'::text]));


--
-- Name: uq_email_log_provider_msg; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_email_log_provider_msg ON public.email_log USING btree (provider, provider_message_id) WHERE (provider_message_id IS NOT NULL);


--
-- Name: uq_email_suppressions; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_email_suppressions ON public.email_suppressions USING btree (COALESCE(org_id, '00000000-0000-0000-0000-000000000000'::uuid), email);


--
-- Name: uq_group_members_lead; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_group_members_lead ON public.group_members USING btree (group_id) WHERE is_lead;


--
-- Name: uq_org_change_requests_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_org_change_requests_pending ON public.org_change_requests USING btree (org_id, kind, COALESCE((payload ->> 'target'::text), ''::text)) WHERE (status = 'pending'::text);


--
-- Name: uq_org_invite_pending; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_org_invite_pending ON public.org_invites USING btree (org_id, email) WHERE ((accepted_at IS NULL) AND (revoked_at IS NULL));


--
-- Name: uq_project_assignments_group_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_project_assignments_group_slug ON public.project_assignments USING btree (group_id, slug) WHERE (group_id IS NOT NULL);


--
-- Name: uq_project_assignments_org_slug_ungrouped; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_project_assignments_org_slug_ungrouped ON public.project_assignments USING btree (org_id, slug) WHERE (group_id IS NULL);


--
-- Name: uq_project_members_one_owner; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_project_members_one_owner ON public.project_members USING btree (project_id) WHERE (role = 'owner'::text);


--
-- Name: uq_project_tracks_name; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_project_tracks_name ON public.project_tracks USING btree (project_id, lower(name));


--
-- Name: uq_sprints_one_active; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_sprints_one_active ON public.sprints USING btree (project_id) WHERE (status = 'active'::text);


--
-- Name: uq_wiki_spaces_project; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_wiki_spaces_project ON public.wiki_spaces USING btree (project_id) WHERE (project_id IS NOT NULL);


--
-- Name: uq_work_item_assignees_one_owner; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_work_item_assignees_one_owner ON public.work_item_assignees USING btree (item_id) WHERE (role = 'owner'::text);


--
-- Name: uq_work_item_links_one_original; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_work_item_links_one_original ON public.work_item_links USING btree (from_id) WHERE (kind = 'duplicates'::text);


--
-- Name: uq_work_item_links_relates; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_work_item_links_relates ON public.work_item_links USING btree (LEAST(from_id, to_id), GREATEST(from_id, to_id)) WHERE (kind = 'relates'::text);


--
-- Name: uq_work_items_doc_page; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_work_items_doc_page ON public.work_items USING btree (doc_wiki_page_id) WHERE (doc_wiki_page_id IS NOT NULL);


--
-- Name: uq_workspace_projects_key_prefix; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_workspace_projects_key_prefix ON public.workspace_projects USING btree (org_id, key_prefix);


--
-- Name: uq_workspace_projects_share_token; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_workspace_projects_share_token ON public.workspace_projects USING btree (share_token);


--
-- Name: uq_workspace_projects_team; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX uq_workspace_projects_team ON public.workspace_projects USING btree (team_id) WHERE (team_id IS NOT NULL);


--
-- Name: user_feature_flags_org_user_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX user_feature_flags_org_user_idx ON public.user_feature_flags USING btree (org_id, user_id);


--
-- Name: users_status_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX users_status_idx ON public.users USING btree (status) WHERE (status <> 'active'::text);


--
-- Name: ux_course_purchases_completed; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ux_course_purchases_completed ON public.purchases USING btree (user_id, course_id) WHERE (status = 'completed'::text);


--
-- Name: ux_course_purchases_provider_ref; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ux_course_purchases_provider_ref ON public.purchases USING btree (provider, provider_ref);


--
-- Name: ux_interview_evals_overall; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ux_interview_evals_overall ON public.interview_evaluations USING btree (attempt_id, scope) WHERE (question_id IS NULL);


--
-- Name: ux_jobs_platform_cron; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX ux_jobs_platform_cron ON public.jobs USING btree (handler) WHERE ((job_type = 'cron'::text) AND (org_id IS NULL) AND (deleted_at IS NULL));


--
-- Name: wiki_pages_template_org_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX wiki_pages_template_org_idx ON public.wiki_pages USING btree (org_id) WHERE ((is_template = true) AND (space_id IS NULL));


--
-- Name: workspace_projects_assignment_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX workspace_projects_assignment_idx ON public.workspace_projects USING btree (assignment_id) WHERE (assignment_id IS NOT NULL);


--
-- Name: xp_events_user_ref_key_uidx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX xp_events_user_ref_key_uidx ON public.xp_events USING btree (user_id, ref_key) WHERE (ref_key IS NOT NULL);


--
-- Name: attempt_answers attempt_answers_pin_version; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER attempt_answers_pin_version BEFORE INSERT ON public.attempt_answers FOR EACH ROW EXECUTE FUNCTION public.attempt_answers_pin_version();


--
-- Name: auth_events auth_events_append_only; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER auth_events_append_only BEFORE DELETE OR UPDATE ON public.auth_events FOR EACH ROW EXECUTE FUNCTION public.auth_events_deny_mutation();


--
-- Name: content_blobs content_blobs_guard; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER content_blobs_guard BEFORE UPDATE ON public.content_blobs FOR EACH ROW EXECUTE FUNCTION public.content_blobs_guard();


--
-- Name: content_release_approval_events content_release_approval_events_append_only; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER content_release_approval_events_append_only BEFORE DELETE OR UPDATE ON public.content_release_approval_events FOR EACH ROW EXECUTE FUNCTION public.content_release_approval_events_append_only();


--
-- Name: content_release_approvals content_release_approvals_bind; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER content_release_approvals_bind BEFORE INSERT OR UPDATE ON public.content_release_approvals FOR EACH ROW EXECUTE FUNCTION public.content_release_approvals_bind();


--
-- Name: content_releases content_releases_assign_seq; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER content_releases_assign_seq BEFORE INSERT ON public.content_releases FOR EACH ROW EXECUTE FUNCTION public.content_releases_assign_seq();


--
-- Name: content_releases content_releases_guard; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER content_releases_guard BEFORE DELETE OR UPDATE ON public.content_releases FOR EACH ROW EXECUTE FUNCTION public.content_releases_guard();


--
-- Name: course_modules course_modules_lock_section_trigger; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER course_modules_lock_section_trigger BEFORE INSERT ON public.course_modules FOR EACH ROW EXECUTE FUNCTION public.course_modules_lock_section();


--
-- Name: courses courses_require_verified_release; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER courses_require_verified_release BEFORE INSERT ON public.courses FOR EACH ROW EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: courses courses_require_verified_release_upd; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER courses_require_verified_release_upd BEFORE UPDATE OF active_release_id ON public.courses FOR EACH ROW WHEN ((new.active_release_id IS DISTINCT FROM old.active_release_id)) EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: enrollments enrollments_require_verified_release; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER enrollments_require_verified_release BEFORE INSERT ON public.enrollments FOR EACH ROW EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: enrollments enrollments_require_verified_release_upd; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER enrollments_require_verified_release_upd BEFORE UPDATE OF release_id ON public.enrollments FOR EACH ROW WHEN ((new.release_id IS DISTINCT FROM old.release_id)) EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: feature_group_features feature_config_feature_group_features; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_feature_group_features AFTER INSERT OR DELETE OR UPDATE OR TRUNCATE ON public.feature_group_features FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();


--
-- Name: feature_group_members feature_config_feature_group_members; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_feature_group_members AFTER INSERT OR DELETE OR UPDATE ON public.feature_group_members FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'user_id');


--
-- Name: org_feature_flags feature_config_org_feature_flags; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_org_feature_flags AFTER INSERT OR DELETE OR UPDATE ON public.org_feature_flags FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('org', 'org_id');


--
-- Name: org_settings feature_config_org_settings; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_org_settings AFTER INSERT OR DELETE OR UPDATE ON public.org_settings FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('org', 'org_id');


--
-- Name: organizations feature_config_organizations_tier; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_organizations_tier AFTER UPDATE OF tier_id ON public.organizations FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('org', 'id');


--
-- Name: permissions feature_config_permissions; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_permissions AFTER INSERT OR DELETE OR UPDATE OR TRUNCATE ON public.permissions FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();


--
-- Name: plan_limits feature_config_plan_limits; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_plan_limits AFTER INSERT OR DELETE OR UPDATE OR TRUNCATE ON public.plan_limits FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();


--
-- Name: pricing_tiers feature_config_pricing_tiers; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_pricing_tiers AFTER INSERT OR DELETE OR UPDATE OR TRUNCATE ON public.pricing_tiers FOR EACH STATEMENT EXECUTE FUNCTION public.feature_config_bump_global();


--
-- Name: user_feature_flags feature_config_user_feature_flags; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_user_feature_flags AFTER INSERT OR DELETE OR UPDATE ON public.user_feature_flags FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'user_id');


--
-- Name: user_permission_overrides feature_config_user_permission_overrides; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_user_permission_overrides AFTER INSERT OR DELETE OR UPDATE ON public.user_permission_overrides FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'user_id');


--
-- Name: users feature_config_users_tier; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER feature_config_users_tier AFTER UPDATE OF tier_id ON public.users FOR EACH ROW EXECUTE FUNCTION public.feature_config_bump_row('user', 'id');


--
-- Name: lab_sessions lab_sessions_require_verified_release; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER lab_sessions_require_verified_release BEFORE INSERT ON public.lab_sessions FOR EACH ROW EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: lab_sessions lab_sessions_require_verified_release_upd; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER lab_sessions_require_verified_release_upd BEFORE UPDATE OF release_id ON public.lab_sessions FOR EACH ROW WHEN ((new.release_id IS DISTINCT FROM old.release_id)) EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: lab_task_versions lab_task_versions_default_config; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER lab_task_versions_default_config BEFORE INSERT ON public.lab_task_versions FOR EACH ROW EXECUTE FUNCTION public.lab_task_versions_default_config();


--
-- Name: user_concept_state learn_path_point; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER learn_path_point AFTER INSERT ON public.user_concept_state FOR EACH ROW EXECUTE FUNCTION public.learn_path_from_point();


--
-- Name: concept_sections learn_path_section; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER learn_path_section AFTER INSERT ON public.concept_sections FOR EACH ROW EXECUTE FUNCTION public.learn_path_from_section();


--
-- Name: org_course_pins org_course_pins_require_verified_release; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER org_course_pins_require_verified_release BEFORE INSERT ON public.org_course_pins FOR EACH ROW EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: org_course_pins org_course_pins_require_verified_release_upd; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER org_course_pins_require_verified_release_upd BEFORE UPDATE OF release_id ON public.org_course_pins FOR EACH ROW WHEN ((new.release_id IS DISTINCT FROM old.release_id)) EXECUTE FUNCTION public.content_releases_require_verified();


--
-- Name: lab_definitions set_lab_definitions_updated_at; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER set_lab_definitions_updated_at BEFORE UPDATE ON public.lab_definitions FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();


--
-- Name: enrollments trg_completion_stats; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_completion_stats AFTER UPDATE OF completed_at ON public.enrollments FOR EACH ROW EXECUTE FUNCTION public.update_user_stats_completion();


--
-- Name: enrollments trg_enrollment_stats; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_enrollment_stats AFTER INSERT ON public.enrollments FOR EACH ROW EXECUTE FUNCTION public.update_user_stats_enrollment();


--
-- Name: org_course_pins trg_org_course_pins_updated_at; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_org_course_pins_updated_at BEFORE UPDATE ON public.org_course_pins FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();


--
-- Name: org_members trg_org_last_owner; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_org_last_owner BEFORE DELETE OR UPDATE ON public.org_members FOR EACH ROW EXECUTE FUNCTION public.enforce_last_owner();


--
-- Name: org_members trg_org_member_count; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_org_member_count AFTER INSERT OR DELETE OR UPDATE ON public.org_members FOR EACH ROW EXECUTE FUNCTION public.update_active_member_count();


--
-- Name: organizations trg_org_slug_immutable; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_org_slug_immutable BEFORE UPDATE ON public.organizations FOR EACH ROW EXECUTE FUNCTION public.enforce_slug_immutable();


--
-- Name: user_profiles trg_user_profiles_updated_at; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_user_profiles_updated_at BEFORE UPDATE ON public.user_profiles FOR EACH ROW EXECUTE FUNCTION public.set_updated_at();


--
-- Name: user_roles trg_user_role_tenant_scope; Type: TRIGGER; Schema: public; Owner: -
--

CREATE TRIGGER trg_user_role_tenant_scope BEFORE INSERT OR UPDATE ON public.user_roles FOR EACH ROW EXECUTE FUNCTION public.fn_check_user_role_tenant_scope();


--
-- Name: access_requests access_requests_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.access_requests
    ADD CONSTRAINT access_requests_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: account_tier_changes account_tier_changes_changed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.account_tier_changes
    ADD CONSTRAINT account_tier_changes_changed_by_fkey FOREIGN KEY (changed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: ai_org_budgets ai_org_budgets_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_org_budgets
    ADD CONSTRAINT ai_org_budgets_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: ai_org_budgets ai_org_budgets_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_org_budgets
    ADD CONSTRAINT ai_org_budgets_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: ai_org_month_spend ai_org_month_spend_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_org_month_spend
    ADD CONSTRAINT ai_org_month_spend_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: ai_usage_daily ai_usage_daily_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_usage_daily
    ADD CONSTRAINT ai_usage_daily_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: ai_usage_events ai_usage_events_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_usage_events
    ADD CONSTRAINT ai_usage_events_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: ai_usage_events ai_usage_events_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.ai_usage_events
    ADD CONSTRAINT ai_usage_events_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: assessment_attempts assessment_attempts_assessment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_attempts
    ADD CONSTRAINT assessment_attempts_assessment_id_fkey FOREIGN KEY (assessment_id) REFERENCES public.assessments(id) ON DELETE CASCADE;


--
-- Name: assessment_attempts assessment_attempts_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_attempts
    ADD CONSTRAINT assessment_attempts_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: assessment_attempts assessment_attempts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_attempts
    ADD CONSTRAINT assessment_attempts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: assessment_questions assessment_questions_assessment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_questions
    ADD CONSTRAINT assessment_questions_assessment_id_fkey FOREIGN KEY (assessment_id) REFERENCES public.assessments(id) ON DELETE CASCADE;


--
-- Name: assessment_questions assessment_questions_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_questions
    ADD CONSTRAINT assessment_questions_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.questions(id) ON DELETE RESTRICT;


--
-- Name: assessment_questions assessment_questions_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessment_questions
    ADD CONSTRAINT assessment_questions_version_id_fkey FOREIGN KEY (version_id) REFERENCES public.question_versions(id) ON DELETE RESTRICT;


--
-- Name: assessments assessments_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessments
    ADD CONSTRAINT assessments_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: assessments assessments_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessments
    ADD CONSTRAINT assessments_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: assessments assessments_test_template_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.assessments
    ADD CONSTRAINT assessments_test_template_id_fkey FOREIGN KEY (test_template_id) REFERENCES public.test_templates(id) ON DELETE SET NULL;


--
-- Name: attempt_answers attempt_answers_assessment_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_assessment_question_id_fkey FOREIGN KEY (assessment_question_id) REFERENCES public.assessment_questions(id) ON DELETE CASCADE;


--
-- Name: attempt_answers attempt_answers_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES public.assessment_attempts(id) ON DELETE CASCADE;


--
-- Name: attempt_answers attempt_answers_overridden_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_overridden_by_fkey FOREIGN KEY (overridden_by) REFERENCES public.users(id);


--
-- Name: attempt_answers attempt_answers_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.questions(id) ON DELETE RESTRICT;


--
-- Name: attempt_answers attempt_answers_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_answers
    ADD CONSTRAINT attempt_answers_version_id_fkey FOREIGN KEY (version_id) REFERENCES public.question_versions(id) ON DELETE RESTRICT;


--
-- Name: attempt_events attempt_events_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_events
    ADD CONSTRAINT attempt_events_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES public.assessment_attempts(id) ON DELETE CASCADE;


--
-- Name: attempt_events attempt_events_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.attempt_events
    ADD CONSTRAINT attempt_events_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: audit_logs audit_logs_actor_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: audit_logs audit_logs_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.audit_logs
    ADD CONSTRAINT audit_logs_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: auth_tokens auth_tokens_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_tokens
    ADD CONSTRAINT auth_tokens_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: auth_tokens auth_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.auth_tokens
    ADD CONSTRAINT auth_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: brief_approvals brief_approvals_approver_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.brief_approvals
    ADD CONSTRAINT brief_approvals_approver_id_fkey FOREIGN KEY (approver_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: brief_approvals brief_approvals_project_id_requirement_version_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.brief_approvals
    ADD CONSTRAINT brief_approvals_project_id_requirement_version_fkey FOREIGN KEY (project_id, requirement_version) REFERENCES public.requirement_versions(project_id, version) ON DELETE CASCADE;


--
-- Name: calendar_event_attendees calendar_event_attendees_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_event_attendees
    ADD CONSTRAINT calendar_event_attendees_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.calendar_events(id) ON DELETE CASCADE;


--
-- Name: calendar_event_attendees calendar_event_attendees_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_event_attendees
    ADD CONSTRAINT calendar_event_attendees_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: calendar_events calendar_events_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT calendar_events_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: calendar_events calendar_events_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT calendar_events_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: calendar_events calendar_events_group_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT calendar_events_group_fk FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE;


--
-- Name: calendar_events calendar_events_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT calendar_events_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: calendar_events calendar_events_recurrence_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.calendar_events
    ADD CONSTRAINT calendar_events_recurrence_parent_id_fkey FOREIGN KEY (recurrence_parent_id) REFERENCES public.calendar_events(id) ON DELETE CASCADE;


--
-- Name: captures captures_journal_entry_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.captures
    ADD CONSTRAINT captures_journal_entry_id_fkey FOREIGN KEY (journal_entry_id) REFERENCES public.concept_sections(id) ON DELETE SET NULL;


--
-- Name: captures captures_srs_card_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.captures
    ADD CONSTRAINT captures_srs_card_id_fkey FOREIGN KEY (srs_card_id) REFERENCES public.srs_items(id) ON DELETE SET NULL;


--
-- Name: captures captures_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.captures
    ADD CONSTRAINT captures_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: certificates certificates_assessment_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_assessment_attempt_id_fkey FOREIGN KEY (assessment_attempt_id) REFERENCES public.assessment_attempts(id);


--
-- Name: certificates certificates_course_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_course_fk FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: certificates certificates_issued_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_issued_by_fkey FOREIGN KEY (issued_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: certificates certificates_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: certificates certificates_revoked_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_revoked_by_fkey FOREIGN KEY (revoked_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: certificates certificates_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.certificates
    ADD CONSTRAINT certificates_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: change_requests change_requests_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT change_requests_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: change_requests change_requests_requester_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT change_requests_requester_id_fkey FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: change_requests change_requests_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.change_requests
    ADD CONSTRAINT change_requests_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: code_fingerprints code_fingerprints_coding_submission_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_coding_submission_id_fkey FOREIGN KEY (coding_submission_id) REFERENCES public.coding_submissions(id) ON DELETE CASCADE;


--
-- Name: code_fingerprints code_fingerprints_contest_submission_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_contest_submission_id_fkey FOREIGN KEY (contest_submission_id) REFERENCES public.contest_submissions(id) ON DELETE CASCADE;


--
-- Name: code_fingerprints code_fingerprints_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: code_fingerprints code_fingerprints_practice_submission_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_practice_submission_id_fkey FOREIGN KEY (practice_submission_id) REFERENCES public.coding_problem_submissions(id) ON DELETE CASCADE;


--
-- Name: code_fingerprints code_fingerprints_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.code_fingerprints
    ADD CONSTRAINT code_fingerprints_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: coding_problem_bookmarks coding_problem_bookmarks_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_bookmarks
    ADD CONSTRAINT coding_problem_bookmarks_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: coding_problem_bookmarks coding_problem_bookmarks_problem_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_bookmarks
    ADD CONSTRAINT coding_problem_bookmarks_problem_id_fkey FOREIGN KEY (problem_id) REFERENCES public.coding_problems(id) ON DELETE CASCADE;


--
-- Name: coding_problem_bookmarks coding_problem_bookmarks_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_bookmarks
    ADD CONSTRAINT coding_problem_bookmarks_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: coding_problem_submissions coding_problem_submissions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_submissions
    ADD CONSTRAINT coding_problem_submissions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: coding_problem_submissions coding_problem_submissions_problem_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_submissions
    ADD CONSTRAINT coding_problem_submissions_problem_id_fkey FOREIGN KEY (problem_id) REFERENCES public.coding_problems(id) ON DELETE CASCADE;


--
-- Name: coding_problem_submissions coding_problem_submissions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problem_submissions
    ADD CONSTRAINT coding_problem_submissions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: coding_problems coding_problems_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_problems
    ADD CONSTRAINT coding_problems_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id) ON DELETE CASCADE;


--
-- Name: coding_submissions coding_submissions_attempt_answer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coding_submissions
    ADD CONSTRAINT coding_submissions_attempt_answer_id_fkey FOREIGN KEY (attempt_answer_id) REFERENCES public.attempt_answers(id) ON DELETE CASCADE;


--
-- Name: comments comments_author_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_author_id_fkey FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: comments comments_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comments
    ADD CONSTRAINT comments_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES public.comments(id) ON DELETE CASCADE;


--
-- Name: completions completions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.completions
    ADD CONSTRAINT completions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: concept_attempts concept_attempts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_attempts
    ADD CONSTRAINT concept_attempts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: concept_links concept_links_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_links
    ADD CONSTRAINT concept_links_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: concept_sections concept_sections_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_sections
    ADD CONSTRAINT concept_sections_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE SET NULL;


--
-- Name: concept_sections concept_sections_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.concept_sections
    ADD CONSTRAINT concept_sections_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: content_assignments content_assignments_assigned_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_assignments
    ADD CONSTRAINT content_assignments_assigned_by_fkey FOREIGN KEY (assigned_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: content_assignments content_assignments_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_assignments
    ADD CONSTRAINT content_assignments_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: content_blob_refs content_blob_refs_digest_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_blob_refs
    ADD CONSTRAINT content_blob_refs_digest_fkey FOREIGN KEY (digest) REFERENCES public.content_blobs(digest) ON DELETE RESTRICT;


--
-- Name: content_blob_refs content_blob_refs_release_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_blob_refs
    ADD CONSTRAINT content_blob_refs_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.content_releases(id) ON DELETE RESTRICT;


--
-- Name: content_reactions content_reactions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reactions
    ADD CONSTRAINT content_reactions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: content_release_approvals content_release_approvals_decided_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_release_approvals
    ADD CONSTRAINT content_release_approvals_decided_by_fkey FOREIGN KEY (decided_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: content_release_approvals content_release_approvals_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_release_approvals
    ADD CONSTRAINT content_release_approvals_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: content_release_approvals content_release_approvals_release_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_release_approvals
    ADD CONSTRAINT content_release_approvals_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.content_releases(id) ON DELETE RESTRICT;


--
-- Name: content_release_approvals content_release_approvals_submitted_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_release_approvals
    ADD CONSTRAINT content_release_approvals_submitted_by_fkey FOREIGN KEY (submitted_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: content_releases content_releases_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_releases
    ADD CONSTRAINT content_releases_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE RESTRICT;


--
-- Name: content_releases content_releases_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_releases
    ADD CONSTRAINT content_releases_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: content_reports content_reports_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reports
    ADD CONSTRAINT content_reports_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: content_reports content_reports_reporter_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reports
    ADD CONSTRAINT content_reports_reporter_id_fkey FOREIGN KEY (reporter_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: content_reports content_reports_resolved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_reports
    ADD CONSTRAINT content_reports_resolved_by_fkey FOREIGN KEY (resolved_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: content_verify_jobs content_verify_jobs_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_verify_jobs
    ADD CONSTRAINT content_verify_jobs_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: content_verify_jobs content_verify_jobs_release_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_verify_jobs
    ADD CONSTRAINT content_verify_jobs_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.content_releases(id) ON DELETE RESTRICT;


--
-- Name: content_versions content_versions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.content_versions
    ADD CONSTRAINT content_versions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: contest_participants contest_participants_contest_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_participants
    ADD CONSTRAINT contest_participants_contest_id_fkey FOREIGN KEY (contest_id) REFERENCES public.contests(id) ON DELETE CASCADE;


--
-- Name: contest_participants contest_participants_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_participants
    ADD CONSTRAINT contest_participants_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: contest_problems contest_problems_contest_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_problems
    ADD CONSTRAINT contest_problems_contest_id_fkey FOREIGN KEY (contest_id) REFERENCES public.contests(id) ON DELETE CASCADE;


--
-- Name: contest_problems contest_problems_problem_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_problems
    ADD CONSTRAINT contest_problems_problem_id_fkey FOREIGN KEY (problem_id) REFERENCES public.coding_problems(id) ON DELETE CASCADE;


--
-- Name: contest_results contest_results_contest_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_results
    ADD CONSTRAINT contest_results_contest_id_fkey FOREIGN KEY (contest_id) REFERENCES public.contests(id) ON DELETE CASCADE;


--
-- Name: contest_results contest_results_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_results
    ADD CONSTRAINT contest_results_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: contest_submissions contest_submissions_contest_id_problem_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_submissions
    ADD CONSTRAINT contest_submissions_contest_id_problem_id_fkey FOREIGN KEY (contest_id, problem_id) REFERENCES public.contest_problems(contest_id, problem_id) ON DELETE CASCADE;


--
-- Name: contest_submissions contest_submissions_contest_id_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contest_submissions
    ADD CONSTRAINT contest_submissions_contest_id_user_id_fkey FOREIGN KEY (contest_id, user_id) REFERENCES public.contest_participants(contest_id, user_id) ON DELETE CASCADE;


--
-- Name: contests contests_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contests
    ADD CONSTRAINT contests_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: contests contests_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.contests
    ADD CONSTRAINT contests_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: conversations conversations_assigned_to_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_assigned_to_fkey FOREIGN KEY (assigned_to) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: conversations conversations_counterpart_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_counterpart_id_fkey FOREIGN KEY (counterpart_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: conversations conversations_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE SET NULL;


--
-- Name: conversations conversations_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: conversations conversations_requester_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.conversations
    ADD CONSTRAINT conversations_requester_id_fkey FOREIGN KEY (requester_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: coupon_courses coupon_courses_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_courses
    ADD CONSTRAINT coupon_courses_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE CASCADE;


--
-- Name: coupon_courses coupon_courses_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_courses
    ADD CONSTRAINT coupon_courses_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: coupon_redemptions coupon_redemptions_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE CASCADE;


--
-- Name: coupon_redemptions coupon_redemptions_purchase_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_purchase_id_fkey FOREIGN KEY (purchase_id) REFERENCES public.purchases(id) ON DELETE CASCADE;


--
-- Name: coupon_redemptions coupon_redemptions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupon_redemptions
    ADD CONSTRAINT coupon_redemptions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: coupons coupons_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupons
    ADD CONSTRAINT coupons_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: coupons coupons_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.coupons
    ADD CONSTRAINT coupons_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: course_assets course_assets_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_assets
    ADD CONSTRAINT course_assets_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: course_bundle_items course_bundle_items_bundle_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundle_items
    ADD CONSTRAINT course_bundle_items_bundle_id_fkey FOREIGN KEY (bundle_id) REFERENCES public.course_bundles(id) ON DELETE CASCADE;


--
-- Name: course_bundle_items course_bundle_items_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundle_items
    ADD CONSTRAINT course_bundle_items_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: course_bundles course_bundles_creator_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundles
    ADD CONSTRAINT course_bundles_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: course_bundles course_bundles_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_bundles
    ADD CONSTRAINT course_bundles_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: course_faqs course_faqs_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_faqs
    ADD CONSTRAINT course_faqs_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: course_faqs course_faqs_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_faqs
    ADD CONSTRAINT course_faqs_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: course_faqs course_faqs_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_faqs
    ADD CONSTRAINT course_faqs_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: course_faqs course_faqs_source_message_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_faqs
    ADD CONSTRAINT course_faqs_source_message_id_fkey FOREIGN KEY (source_message_id) REFERENCES public.group_messages(id) ON DELETE SET NULL;


--
-- Name: course_geo_rules course_geo_rules_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_geo_rules
    ADD CONSTRAINT course_geo_rules_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: course_modules course_modules_assessment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_assessment_id_fkey FOREIGN KEY (assessment_id) REFERENCES public.assessments(id) ON DELETE SET NULL;


--
-- Name: course_modules course_modules_copied_from_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_copied_from_module_id_fkey FOREIGN KEY (copied_from_module_id) REFERENCES public.course_modules(id) ON DELETE SET NULL;


--
-- Name: course_modules course_modules_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: course_modules course_modules_lab_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_lab_id_fkey FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED;


--
-- Name: course_modules course_modules_section_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_modules
    ADD CONSTRAINT course_modules_section_id_fkey FOREIGN KEY (section_id) REFERENCES public.course_sections(id) ON DELETE CASCADE;


--
-- Name: purchases course_purchases_coupon_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchases
    ADD CONSTRAINT course_purchases_coupon_id_fkey FOREIGN KEY (coupon_id) REFERENCES public.coupons(id) ON DELETE SET NULL;


--
-- Name: purchases course_purchases_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchases
    ADD CONSTRAINT course_purchases_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: purchases course_purchases_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchases
    ADD CONSTRAINT course_purchases_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: purchases course_purchases_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.purchases
    ADD CONSTRAINT course_purchases_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: course_revision_content course_revision_content_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_revision_content
    ADD CONSTRAINT course_revision_content_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: course_revision_content course_revision_content_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_revision_content
    ADD CONSTRAINT course_revision_content_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: course_revision_content course_revision_content_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_revision_content
    ADD CONSTRAINT course_revision_content_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: course_sections course_sections_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.course_sections
    ADD CONSTRAINT course_sections_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: courses courses_active_release_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courses
    ADD CONSTRAINT courses_active_release_fkey FOREIGN KEY (active_release_id, id) REFERENCES public.content_releases(id, course_id) ON DELETE RESTRICT;


--
-- Name: courses courses_creator_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courses
    ADD CONSTRAINT courses_creator_id_fkey FOREIGN KEY (creator_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: courses courses_forked_from_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courses
    ADD CONSTRAINT courses_forked_from_id_fkey FOREIGN KEY (forked_from_id) REFERENCES public.courses(id) ON DELETE SET NULL;


--
-- Name: courses courses_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.courses
    ADD CONSTRAINT courses_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: device_accounts device_accounts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.device_accounts
    ADD CONSTRAINT device_accounts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: email_events email_events_email_log_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_events
    ADD CONSTRAINT email_events_email_log_id_fkey FOREIGN KEY (email_log_id) REFERENCES public.email_log(id) ON DELETE SET NULL;


--
-- Name: email_log email_log_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_log
    ADD CONSTRAINT email_log_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: email_suppressions email_suppressions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_suppressions
    ADD CONSTRAINT email_suppressions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: email_suppressions email_suppressions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.email_suppressions
    ADD CONSTRAINT email_suppressions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: enrollments enrollments_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: enrollments enrollments_enrolled_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_enrolled_by_fkey FOREIGN KEY (enrolled_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: enrollments enrollments_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE SET NULL;


--
-- Name: enrollments enrollments_release_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_release_fkey FOREIGN KEY (release_id, course_id) REFERENCES public.content_releases(id, course_id) ON DELETE RESTRICT;


--
-- Name: enrollments enrollments_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.enrollments
    ADD CONSTRAINT enrollments_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: entries entries_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.entries
    ADD CONSTRAINT entries_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: feature_group_features feature_group_features_group_slug_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_group_features
    ADD CONSTRAINT feature_group_features_group_slug_fkey FOREIGN KEY (group_slug) REFERENCES public.feature_groups(slug) ON DELETE CASCADE;


--
-- Name: feature_group_members feature_group_members_group_slug_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_group_members
    ADD CONSTRAINT feature_group_members_group_slug_fkey FOREIGN KEY (group_slug) REFERENCES public.feature_groups(slug) ON DELETE CASCADE;


--
-- Name: feature_group_members feature_group_members_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feature_group_members
    ADD CONSTRAINT feature_group_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: feedback feedback_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: feedback feedback_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.feedback
    ADD CONSTRAINT feedback_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: focus_wall_categories focus_wall_categories_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.focus_wall_categories
    ADD CONSTRAINT focus_wall_categories_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: focus_wall_notes focus_wall_notes_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.focus_wall_notes
    ADD CONSTRAINT focus_wall_notes_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: gitlab_commit_files gitlab_commit_files_author_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commit_files
    ADD CONSTRAINT gitlab_commit_files_author_user_id_fkey FOREIGN KEY (author_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: gitlab_commit_files gitlab_commit_files_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commit_files
    ADD CONSTRAINT gitlab_commit_files_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: gitlab_commit_files gitlab_commit_files_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commit_files
    ADD CONSTRAINT gitlab_commit_files_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: gitlab_commits gitlab_commits_team_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commits
    ADD CONSTRAINT gitlab_commits_team_fk FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: gitlab_commits gitlab_commits_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_commits
    ADD CONSTRAINT gitlab_commits_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: gitlab_connections gitlab_connections_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_connections
    ADD CONSTRAINT gitlab_connections_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: gitlab_connections gitlab_connections_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_connections
    ADD CONSTRAINT gitlab_connections_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: gitlab_installations gitlab_installations_created_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_installations
    ADD CONSTRAINT gitlab_installations_created_by_fk FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: gitlab_installations gitlab_installations_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_installations
    ADD CONSTRAINT gitlab_installations_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: gitlab_merge_requests gitlab_merge_requests_author_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_merge_requests
    ADD CONSTRAINT gitlab_merge_requests_author_user_fk FOREIGN KEY (author_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: gitlab_merge_requests gitlab_merge_requests_team_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_merge_requests
    ADD CONSTRAINT gitlab_merge_requests_team_fk FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: gitlab_objects gitlab_objects_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_objects
    ADD CONSTRAINT gitlab_objects_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: gitlab_objects gitlab_objects_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_objects
    ADD CONSTRAINT gitlab_objects_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: gitlab_webhook_events gitlab_webhook_events_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.gitlab_webhook_events
    ADD CONSTRAINT gitlab_webhook_events_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: group_invitations group_invitations_group_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_group_fk FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE;


--
-- Name: group_invitations group_invitations_import_job_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_import_job_id_fkey FOREIGN KEY (import_job_id) REFERENCES public.jobs(id) ON DELETE SET NULL;


--
-- Name: group_invitations group_invitations_invited_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_invited_by_fkey FOREIGN KEY (invited_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: group_invitations group_invitations_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_invitations
    ADD CONSTRAINT group_invitations_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: group_member_details group_member_details_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_member_details
    ADD CONSTRAINT group_member_details_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE CASCADE;


--
-- Name: group_member_details group_member_details_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_member_details
    ADD CONSTRAINT group_member_details_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: group_members group_members_added_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_added_by_fk FOREIGN KEY (added_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: group_members group_members_group_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_group_fk FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE CASCADE;


--
-- Name: group_members group_members_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_members
    ADD CONSTRAINT group_members_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: group_messages group_messages_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_messages
    ADD CONSTRAINT group_messages_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE CASCADE;


--
-- Name: group_messages group_messages_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_messages
    ADD CONSTRAINT group_messages_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES public.group_messages(id) ON DELETE CASCADE;


--
-- Name: group_messages group_messages_sender_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_messages
    ADD CONSTRAINT group_messages_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: group_waitlist group_waitlist_added_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_waitlist
    ADD CONSTRAINT group_waitlist_added_by_fk FOREIGN KEY (added_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: group_waitlist group_waitlist_group_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_waitlist
    ADD CONSTRAINT group_waitlist_group_fk FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE CASCADE;


--
-- Name: group_waitlist group_waitlist_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.group_waitlist
    ADD CONSTRAINT group_waitlist_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: groups groups_created_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_created_by_fk FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: groups groups_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: groups groups_parent_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.groups
    ADD CONSTRAINT groups_parent_fk FOREIGN KEY (parent_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE;


--
-- Name: habits habits_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.habits
    ADD CONSTRAINT habits_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: idempotency_keys idempotency_keys_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.idempotency_keys
    ADD CONSTRAINT idempotency_keys_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: impersonation_sessions impersonation_sessions_actor_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.impersonation_sessions
    ADD CONSTRAINT impersonation_sessions_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: impersonation_sessions impersonation_sessions_target_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.impersonation_sessions
    ADD CONSTRAINT impersonation_sessions_target_user_id_fkey FOREIGN KEY (target_user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: interview_evaluations interview_evaluations_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_evaluations
    ADD CONSTRAINT interview_evaluations_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES public.assessment_attempts(id) ON DELETE CASCADE;


--
-- Name: interview_evaluations interview_evaluations_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_evaluations
    ADD CONSTRAINT interview_evaluations_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.question_versions(id);


--
-- Name: interview_exp_entries interview_exp_entries_author_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_entries
    ADD CONSTRAINT interview_exp_entries_author_fk FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: interview_exp_entries interview_exp_entries_post_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_entries
    ADD CONSTRAINT interview_exp_entries_post_fk FOREIGN KEY (post_id) REFERENCES public.interview_exp_posts(id) ON DELETE CASCADE;


--
-- Name: interview_exp_posts interview_exp_posts_author_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_posts
    ADD CONSTRAINT interview_exp_posts_author_fk FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: interview_exp_qna interview_exp_qna_author_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna
    ADD CONSTRAINT interview_exp_qna_author_fk FOREIGN KEY (author_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: interview_exp_qna interview_exp_qna_entry_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna
    ADD CONSTRAINT interview_exp_qna_entry_fk FOREIGN KEY (entry_id) REFERENCES public.interview_exp_entries(id) ON DELETE CASCADE;


--
-- Name: interview_exp_qna interview_exp_qna_post_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna
    ADD CONSTRAINT interview_exp_qna_post_fk FOREIGN KEY (post_id) REFERENCES public.interview_exp_posts(id) ON DELETE CASCADE;


--
-- Name: interview_exp_qna_progress interview_exp_qna_progress_qna_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna_progress
    ADD CONSTRAINT interview_exp_qna_progress_qna_fk FOREIGN KEY (qna_id) REFERENCES public.interview_exp_qna(id) ON DELETE CASCADE;


--
-- Name: interview_exp_qna_progress interview_exp_qna_progress_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_exp_qna_progress
    ADD CONSTRAINT interview_exp_qna_progress_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: interview_prep_plans interview_prep_plans_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_plans
    ADD CONSTRAINT interview_prep_plans_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: interview_prep_plans interview_prep_plans_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_plans
    ADD CONSTRAINT interview_prep_plans_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: interview_prep_rounds interview_prep_rounds_plan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_rounds
    ADD CONSTRAINT interview_prep_rounds_plan_id_fkey FOREIGN KEY (plan_id) REFERENCES public.interview_prep_plans(id) ON DELETE CASCADE;


--
-- Name: interview_prep_rounds interview_prep_rounds_practice_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_prep_rounds
    ADD CONSTRAINT interview_prep_rounds_practice_session_id_fkey FOREIGN KEY (practice_session_id) REFERENCES public.assessment_attempts(id) ON DELETE SET NULL;


--
-- Name: interview_skill_scores interview_skill_scores_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_skill_scores
    ADD CONSTRAINT interview_skill_scores_attempt_id_fkey FOREIGN KEY (attempt_id) REFERENCES public.assessment_attempts(id) ON DELETE CASCADE;


--
-- Name: interview_skill_scores interview_skill_scores_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_skill_scores
    ADD CONSTRAINT interview_skill_scores_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id);


--
-- Name: interview_skill_scores interview_skill_scores_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.interview_skill_scores
    ADD CONSTRAINT interview_skill_scores_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: job_runs job_runs_job_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job_runs
    ADD CONSTRAINT job_runs_job_id_fkey FOREIGN KEY (job_id) REFERENCES public.jobs(id) ON DELETE CASCADE;


--
-- Name: jobs jobs_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: jobs jobs_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: jti_blocklist jti_blocklist_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jti_blocklist
    ADD CONSTRAINT jti_blocklist_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: lab_abuse_flags lab_abuse_flags_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_abuse_flags
    ADD CONSTRAINT lab_abuse_flags_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.lab_sessions(id) ON DELETE CASCADE;


--
-- Name: lab_abuse_flags lab_abuse_flags_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_abuse_flags
    ADD CONSTRAINT lab_abuse_flags_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: lab_activity_events lab_activity_events_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_activity_events
    ADD CONSTRAINT lab_activity_events_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.lab_sessions(id) ON DELETE CASCADE;


--
-- Name: lab_ai_drafts lab_ai_drafts_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_ai_drafts
    ADD CONSTRAINT lab_ai_drafts_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id);


--
-- Name: lab_ai_interactions lab_ai_interactions_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_ai_interactions
    ADD CONSTRAINT lab_ai_interactions_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.lab_sessions(id) ON DELETE CASCADE;


--
-- Name: lab_block_usages lab_block_usages_block_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_usages
    ADD CONSTRAINT lab_block_usages_block_version_id_fkey FOREIGN KEY (block_version_id) REFERENCES public.lab_block_versions(id);


--
-- Name: lab_block_usages lab_block_usages_build_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_usages
    ADD CONSTRAINT lab_block_usages_build_id_fkey FOREIGN KEY (build_id) REFERENCES public.lab_builds(id) ON DELETE CASCADE;


--
-- Name: lab_block_versions lab_block_versions_block_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_versions
    ADD CONSTRAINT lab_block_versions_block_id_fkey FOREIGN KEY (block_id) REFERENCES public.lab_blocks(id) ON DELETE CASCADE;


--
-- Name: lab_block_versions lab_block_versions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_block_versions
    ADD CONSTRAINT lab_block_versions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: lab_blocks lab_blocks_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_blocks
    ADD CONSTRAINT lab_blocks_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id);


--
-- Name: lab_build_variants lab_build_variants_build_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_build_variants
    ADD CONSTRAINT lab_build_variants_build_id_fkey FOREIGN KEY (build_id) REFERENCES public.lab_builds(id) ON DELETE CASCADE;


--
-- Name: lab_builds lab_builds_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_builds
    ADD CONSTRAINT lab_builds_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: lab_builds lab_builds_recipe_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_builds
    ADD CONSTRAINT lab_builds_recipe_id_fkey FOREIGN KEY (recipe_id) REFERENCES public.lab_recipes(id) ON DELETE CASCADE;


--
-- Name: lab_capacity_rejections lab_capacity_rejections_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_capacity_rejections
    ADD CONSTRAINT lab_capacity_rejections_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: lab_catalog_meta lab_catalog_meta_lab_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_catalog_meta
    ADD CONSTRAINT lab_catalog_meta_lab_id_fkey FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id) ON DELETE CASCADE;


--
-- Name: lab_definitions lab_definitions_build_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_build_id_fkey FOREIGN KEY (build_id) REFERENCES public.lab_builds(id);


--
-- Name: lab_definitions lab_definitions_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE SET NULL;


--
-- Name: lab_definitions lab_definitions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);


--
-- Name: lab_definitions lab_definitions_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id);


--
-- Name: lab_definitions lab_definitions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: lab_definitions lab_definitions_published_version_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_definitions
    ADD CONSTRAINT lab_definitions_published_version_fk FOREIGN KEY (published_version_id) REFERENCES public.lab_task_versions(id);


--
-- Name: lab_recipes lab_recipes_lab_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_recipes
    ADD CONSTRAINT lab_recipes_lab_id_fkey FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id);


--
-- Name: lab_recipes lab_recipes_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_recipes
    ADD CONSTRAINT lab_recipes_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id);


--
-- Name: lab_recipes lab_recipes_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_recipes
    ADD CONSTRAINT lab_recipes_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.users(id);


--
-- Name: lab_sessions lab_sessions_lab_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_lab_id_fkey FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id);


--
-- Name: lab_sessions lab_sessions_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id);


--
-- Name: lab_sessions lab_sessions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: lab_sessions lab_sessions_project_team_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_project_team_fk FOREIGN KEY (project_team_id) REFERENCES public.project_teams(id) ON DELETE SET NULL;


--
-- Name: lab_sessions lab_sessions_release_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_release_fkey FOREIGN KEY (release_id) REFERENCES public.content_releases(id) ON DELETE RESTRICT;


--
-- Name: lab_sessions lab_sessions_task_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_task_version_id_fkey FOREIGN KEY (task_version_id) REFERENCES public.lab_task_versions(id);


--
-- Name: lab_sessions lab_sessions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_sessions
    ADD CONSTRAINT lab_sessions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: lab_task_completions lab_task_completions_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_completions
    ADD CONSTRAINT lab_task_completions_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.lab_sessions(id) ON DELETE CASCADE;


--
-- Name: lab_task_completions lab_task_completions_task_version_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_completions
    ADD CONSTRAINT lab_task_completions_task_version_item_id_fkey FOREIGN KEY (task_version_item_id) REFERENCES public.lab_task_version_items(id) ON DELETE CASCADE;


--
-- Name: lab_task_version_items lab_task_version_items_task_version_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_version_items
    ADD CONSTRAINT lab_task_version_items_task_version_id_fkey FOREIGN KEY (task_version_id) REFERENCES public.lab_task_versions(id) ON DELETE CASCADE;


--
-- Name: lab_task_versions lab_task_versions_build_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_versions
    ADD CONSTRAINT lab_task_versions_build_id_fkey FOREIGN KEY (build_id) REFERENCES public.lab_builds(id);


--
-- Name: lab_task_versions lab_task_versions_lab_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_versions
    ADD CONSTRAINT lab_task_versions_lab_id_fkey FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id) ON DELETE CASCADE;


--
-- Name: lab_task_versions lab_task_versions_published_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_task_versions
    ADD CONSTRAINT lab_task_versions_published_by_fkey FOREIGN KEY (published_by) REFERENCES public.users(id);


--
-- Name: lab_tasks lab_tasks_lab_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_tasks
    ADD CONSTRAINT lab_tasks_lab_id_fkey FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id) ON DELETE CASCADE;


--
-- Name: lab_usage_events lab_usage_events_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_usage_events
    ADD CONSTRAINT lab_usage_events_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: lab_usage_events lab_usage_events_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_usage_events
    ADD CONSTRAINT lab_usage_events_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.lab_sessions(id) ON DELETE SET NULL;


--
-- Name: lab_warm_containers lab_warm_containers_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.lab_warm_containers
    ADD CONSTRAINT lab_warm_containers_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.lab_sessions(id) ON DELETE SET NULL;


--
-- Name: learning_annotations learning_annotations_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_annotations
    ADD CONSTRAINT learning_annotations_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: learning_annotations learning_annotations_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_annotations
    ADD CONSTRAINT learning_annotations_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: learning_jd_analyses learning_jd_analyses_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_jd_analyses
    ADD CONSTRAINT learning_jd_analyses_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: learning_jd_analyses learning_jd_analyses_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_jd_analyses
    ADD CONSTRAINT learning_jd_analyses_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: learning_jd_questions learning_jd_questions_analysis_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_jd_questions
    ADD CONSTRAINT learning_jd_questions_analysis_id_fkey FOREIGN KEY (analysis_id) REFERENCES public.learning_jd_analyses(id) ON DELETE CASCADE;


--
-- Name: learning_jd_questions learning_jd_questions_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_jd_questions
    ADD CONSTRAINT learning_jd_questions_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.learning_questions(id) ON DELETE CASCADE;


--
-- Name: learning_question_attempts learning_question_attempts_concept_attempt_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_question_attempts
    ADD CONSTRAINT learning_question_attempts_concept_attempt_id_fkey FOREIGN KEY (concept_attempt_id) REFERENCES public.concept_attempts(id) ON DELETE SET NULL;


--
-- Name: learning_question_attempts learning_question_attempts_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_question_attempts
    ADD CONSTRAINT learning_question_attempts_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.learning_questions(id) ON DELETE CASCADE;


--
-- Name: learning_question_attempts learning_question_attempts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_question_attempts
    ADD CONSTRAINT learning_question_attempts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: learning_questions learning_questions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_questions
    ADD CONSTRAINT learning_questions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: learning_questions learning_questions_point_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_questions
    ADD CONSTRAINT learning_questions_point_fkey FOREIGN KEY (user_id, concept_key, point_key) REFERENCES public.user_concept_state(user_id, concept_key, point_key) ON UPDATE CASCADE;


--
-- Name: learning_questions learning_questions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.learning_questions
    ADD CONSTRAINT learning_questions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: leetcode_accounts leetcode_accounts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.leetcode_accounts
    ADD CONSTRAINT leetcode_accounts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: legal_acceptances legal_acceptances_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.legal_acceptances
    ADD CONSTRAINT legal_acceptances_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: mcp_connections mcp_connections_client_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mcp_connections
    ADD CONSTRAINT mcp_connections_client_fk FOREIGN KEY (client_id) REFERENCES public.mcp_clients(client_id) ON DELETE CASCADE;


--
-- Name: mcp_connections mcp_connections_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mcp_connections
    ADD CONSTRAINT mcp_connections_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: mcp_connections mcp_connections_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mcp_connections
    ADD CONSTRAINT mcp_connections_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: meeting_attendance meeting_attendance_calendar_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.meeting_attendance
    ADD CONSTRAINT meeting_attendance_calendar_event_id_fkey FOREIGN KEY (calendar_event_id) REFERENCES public.project_meetings(calendar_event_id) ON DELETE CASCADE;


--
-- Name: meeting_attendance meeting_attendance_recorded_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.meeting_attendance
    ADD CONSTRAINT meeting_attendance_recorded_by_fkey FOREIGN KEY (recorded_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: meeting_attendance meeting_attendance_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.meeting_attendance
    ADD CONSTRAINT meeting_attendance_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: mentor_availability_exceptions mentor_availability_exceptions_mentor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_availability_exceptions
    ADD CONSTRAINT mentor_availability_exceptions_mentor_id_fkey FOREIGN KEY (mentor_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: mentor_availability_exceptions mentor_availability_exceptions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_availability_exceptions
    ADD CONSTRAINT mentor_availability_exceptions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: mentor_availability_rules mentor_availability_rules_mentor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_availability_rules
    ADD CONSTRAINT mentor_availability_rules_mentor_id_fkey FOREIGN KEY (mentor_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: mentor_availability_rules mentor_availability_rules_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_availability_rules
    ADD CONSTRAINT mentor_availability_rules_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: mentor_sessions mentor_sessions_booked_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_booked_by_fkey FOREIGN KEY (booked_by) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: mentor_sessions mentor_sessions_calendar_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_calendar_event_id_fkey FOREIGN KEY (calendar_event_id) REFERENCES public.calendar_events(id) ON DELETE SET NULL;


--
-- Name: mentor_sessions mentor_sessions_cancelled_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_cancelled_by_fkey FOREIGN KEY (cancelled_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: mentor_sessions mentor_sessions_group_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_group_fk FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE;


--
-- Name: mentor_sessions mentor_sessions_mentor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_mentor_id_fkey FOREIGN KEY (mentor_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: mentor_sessions mentor_sessions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: mentor_sessions mentor_sessions_student_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.mentor_sessions
    ADD CONSTRAINT mentor_sessions_student_id_fkey FOREIGN KEY (student_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: messages messages_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: messages messages_sender_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.messages
    ADD CONSTRAINT messages_sender_id_fkey FOREIGN KEY (sender_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: module_progress module_progress_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_progress
    ADD CONSTRAINT module_progress_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: module_progress module_progress_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_progress
    ADD CONSTRAINT module_progress_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id) ON DELETE CASCADE;


--
-- Name: module_progress module_progress_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_progress
    ADD CONSTRAINT module_progress_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: module_translations module_translations_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.module_translations
    ADD CONSTRAINT module_translations_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id) ON DELETE CASCADE;


--
-- Name: notebook_undo notebook_undo_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notebook_undo
    ADD CONSTRAINT notebook_undo_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: notifications notifications_actor_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_actor_user_fk FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: notifications notifications_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: notifications notifications_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.notifications
    ADD CONSTRAINT notifications_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: onboarding_progress onboarding_progress_step_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.onboarding_progress
    ADD CONSTRAINT onboarding_progress_step_id_fkey FOREIGN KEY (step_id) REFERENCES public.onboarding_steps(id) ON DELETE CASCADE;


--
-- Name: onboarding_progress onboarding_progress_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.onboarding_progress
    ADD CONSTRAINT onboarding_progress_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: onboarding_steps onboarding_steps_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.onboarding_steps
    ADD CONSTRAINT onboarding_steps_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: onboarding_steps onboarding_steps_wiki_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.onboarding_steps
    ADD CONSTRAINT onboarding_steps_wiki_page_id_fkey FOREIGN KEY (wiki_page_id) REFERENCES public.wiki_pages(id) ON DELETE SET NULL;


--
-- Name: org_auth_config org_auth_config_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_auth_config
    ADD CONSTRAINT org_auth_config_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_change_requests org_change_requests_decided_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_change_requests
    ADD CONSTRAINT org_change_requests_decided_by_fkey FOREIGN KEY (decided_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: org_change_requests org_change_requests_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_change_requests
    ADD CONSTRAINT org_change_requests_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_change_requests org_change_requests_requested_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_change_requests
    ADD CONSTRAINT org_change_requests_requested_by_fkey FOREIGN KEY (requested_by) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: org_course_pins org_course_pins_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_course_pins
    ADD CONSTRAINT org_course_pins_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE RESTRICT;


--
-- Name: org_course_pins org_course_pins_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_course_pins
    ADD CONSTRAINT org_course_pins_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_course_pins org_course_pins_release_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_course_pins
    ADD CONSTRAINT org_course_pins_release_fkey FOREIGN KEY (release_id, course_id) REFERENCES public.content_releases(id, course_id) ON DELETE RESTRICT;


--
-- Name: org_data_exports org_data_exports_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_data_exports
    ADD CONSTRAINT org_data_exports_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_data_exports org_data_exports_requested_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_data_exports
    ADD CONSTRAINT org_data_exports_requested_by_fkey FOREIGN KEY (requested_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: org_domains org_domains_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_domains
    ADD CONSTRAINT org_domains_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_feature_flags org_feature_flags_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_feature_flags
    ADD CONSTRAINT org_feature_flags_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_feature_flags org_feature_flags_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_feature_flags
    ADD CONSTRAINT org_feature_flags_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id);


--
-- Name: org_invites org_invites_accepted_by_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_invites
    ADD CONSTRAINT org_invites_accepted_by_user_id_fkey FOREIGN KEY (accepted_by_user_id) REFERENCES public.users(id);


--
-- Name: org_invites org_invites_invited_by_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_invites
    ADD CONSTRAINT org_invites_invited_by_user_id_fkey FOREIGN KEY (invited_by_user_id) REFERENCES public.users(id);


--
-- Name: org_invites org_invites_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_invites
    ADD CONSTRAINT org_invites_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_members org_members_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_members
    ADD CONSTRAINT org_members_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_members org_members_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_members
    ADD CONSTRAINT org_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: org_retention org_retention_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_retention
    ADD CONSTRAINT org_retention_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: org_retention org_retention_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_retention
    ADD CONSTRAINT org_retention_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: org_settings org_settings_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.org_settings
    ADD CONSTRAINT org_settings_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: organizations organizations_tier_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.organizations
    ADD CONSTRAINT organizations_tier_id_fkey FOREIGN KEY (tier_id) REFERENCES public.pricing_tiers(id);


--
-- Name: path_buddies path_buddies_invitee_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddies
    ADD CONSTRAINT path_buddies_invitee_id_fkey FOREIGN KEY (invitee_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: path_buddies path_buddies_inviter_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddies
    ADD CONSTRAINT path_buddies_inviter_id_fkey FOREIGN KEY (inviter_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: path_buddies path_buddies_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddies
    ADD CONSTRAINT path_buddies_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: path_buddies path_buddies_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddies
    ADD CONSTRAINT path_buddies_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE CASCADE;


--
-- Name: path_buddy_links path_buddy_links_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddy_links
    ADD CONSTRAINT path_buddy_links_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: path_buddy_links path_buddy_links_owner_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddy_links
    ADD CONSTRAINT path_buddy_links_owner_id_fkey FOREIGN KEY (owner_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: path_buddy_links path_buddy_links_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_buddy_links
    ADD CONSTRAINT path_buddy_links_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE CASCADE;


--
-- Name: path_item_acks path_item_acks_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_item_acks
    ADD CONSTRAINT path_item_acks_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE CASCADE;


--
-- Name: path_item_acks path_item_acks_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_item_acks
    ADD CONSTRAINT path_item_acks_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: path_items path_items_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_items
    ADD CONSTRAINT path_items_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE CASCADE;


--
-- Name: path_pauses path_pauses_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_pauses
    ADD CONSTRAINT path_pauses_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE CASCADE;


--
-- Name: path_pauses path_pauses_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.path_pauses
    ADD CONSTRAINT path_pauses_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: paths paths_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paths
    ADD CONSTRAINT paths_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: paths paths_forked_from_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paths
    ADD CONSTRAINT paths_forked_from_fkey FOREIGN KEY (forked_from) REFERENCES public.paths(id) ON DELETE SET NULL;


--
-- Name: paths paths_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.paths
    ADD CONSTRAINT paths_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: payment_events payment_events_purchase_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.payment_events
    ADD CONSTRAINT payment_events_purchase_id_fkey FOREIGN KEY (purchase_id) REFERENCES public.purchases(id) ON DELETE SET NULL;


--
-- Name: peer_feedback peer_feedback_from_user_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.peer_feedback
    ADD CONSTRAINT peer_feedback_from_user_fkey FOREIGN KEY (from_user) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: peer_feedback peer_feedback_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.peer_feedback
    ADD CONSTRAINT peer_feedback_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: peer_feedback peer_feedback_to_user_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.peer_feedback
    ADD CONSTRAINT peer_feedback_to_user_fkey FOREIGN KEY (to_user) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: plan_limits plan_limits_tier_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plan_limits
    ADD CONSTRAINT plan_limits_tier_id_fkey FOREIGN KEY (tier_id) REFERENCES public.pricing_tiers(id) ON DELETE CASCADE;


--
-- Name: plan_limits plan_limits_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.plan_limits
    ADD CONSTRAINT plan_limits_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id);


--
-- Name: platform_admin_prefs platform_admin_prefs_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_admin_prefs
    ADD CONSTRAINT platform_admin_prefs_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: platform_audit_logs platform_audit_logs_actor_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_audit_logs
    ADD CONSTRAINT platform_audit_logs_actor_user_id_fkey FOREIGN KEY (actor_user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: platform_audit_logs platform_audit_logs_target_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_audit_logs
    ADD CONSTRAINT platform_audit_logs_target_user_id_fkey FOREIGN KEY (target_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: platform_settings platform_settings_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.platform_settings
    ADD CONSTRAINT platform_settings_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: pricing_tiers pricing_tiers_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.pricing_tiers
    ADD CONSTRAINT pricing_tiers_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id);


--
-- Name: project_applications project_applications_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_applications
    ADD CONSTRAINT project_applications_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: project_applications project_applications_requirement_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_applications
    ADD CONSTRAINT project_applications_requirement_id_fkey FOREIGN KEY (requirement_id) REFERENCES public.project_requirements(id) ON DELETE CASCADE;


--
-- Name: project_applications project_applications_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_applications
    ADD CONSTRAINT project_applications_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_applications project_applications_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_applications
    ADD CONSTRAINT project_applications_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: project_assignments project_assignments_course_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_course_fk FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE SET NULL;


--
-- Name: project_assignments project_assignments_created_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_created_by_fk FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: project_assignments project_assignments_group_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_group_fk FOREIGN KEY (group_id, org_id) REFERENCES public.groups(id, org_id) ON DELETE CASCADE;


--
-- Name: project_assignments project_assignments_installation_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_installation_fk FOREIGN KEY (installation_id) REFERENCES public.gitlab_installations(id) ON DELETE RESTRICT;


--
-- Name: project_assignments project_assignments_lab_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_lab_fk FOREIGN KEY (lab_id) REFERENCES public.lab_definitions(id) ON DELETE SET NULL;


--
-- Name: project_assignments project_assignments_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_assignments
    ADD CONSTRAINT project_assignments_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: project_checkpoints project_checkpoints_assignment_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_checkpoints
    ADD CONSTRAINT project_checkpoints_assignment_fk FOREIGN KEY (assignment_id) REFERENCES public.project_assignments(id) ON DELETE CASCADE;


--
-- Name: project_design_proposals project_design_proposals_checkpoint_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_proposals
    ADD CONSTRAINT project_design_proposals_checkpoint_id_fkey FOREIGN KEY (checkpoint_id) REFERENCES public.project_checkpoints(id) ON DELETE CASCADE;


--
-- Name: project_design_proposals project_design_proposals_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_proposals
    ADD CONSTRAINT project_design_proposals_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: project_design_proposals project_design_proposals_submitted_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_proposals
    ADD CONSTRAINT project_design_proposals_submitted_by_fkey FOREIGN KEY (submitted_by) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: project_design_proposals project_design_proposals_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_proposals
    ADD CONSTRAINT project_design_proposals_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: project_design_votes project_design_votes_proposal_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_votes
    ADD CONSTRAINT project_design_votes_proposal_id_fkey FOREIGN KEY (proposal_id) REFERENCES public.project_design_proposals(id) ON DELETE CASCADE;


--
-- Name: project_design_votes project_design_votes_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_design_votes
    ADD CONSTRAINT project_design_votes_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: project_interests project_interests_invite_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_interests
    ADD CONSTRAINT project_interests_invite_id_fkey FOREIGN KEY (invite_id) REFERENCES public.org_invites(id) ON DELETE SET NULL;


--
-- Name: project_interests project_interests_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_interests
    ADD CONSTRAINT project_interests_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: project_interests project_interests_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_interests
    ADD CONSTRAINT project_interests_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_interests project_interests_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_interests
    ADD CONSTRAINT project_interests_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_meetings project_meetings_calendar_event_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_meetings
    ADD CONSTRAINT project_meetings_calendar_event_id_fkey FOREIGN KEY (calendar_event_id) REFERENCES public.calendar_events(id) ON DELETE CASCADE;


--
-- Name: project_meetings project_meetings_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_meetings
    ADD CONSTRAINT project_meetings_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_meetings project_meetings_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_meetings
    ADD CONSTRAINT project_meetings_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE SET NULL;


--
-- Name: project_meetings project_meetings_notes_wiki_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_meetings
    ADD CONSTRAINT project_meetings_notes_wiki_page_id_fkey FOREIGN KEY (notes_wiki_page_id) REFERENCES public.wiki_pages(id) ON DELETE SET NULL;


--
-- Name: project_meetings project_meetings_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_meetings
    ADD CONSTRAINT project_meetings_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_added_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_added_by_fkey FOREIGN KEY (added_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_members project_members_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: project_members project_members_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_members
    ADD CONSTRAINT project_members_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: project_originality_matches project_originality_matches_report_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_matches
    ADD CONSTRAINT project_originality_matches_report_fk FOREIGN KEY (report_id) REFERENCES public.project_originality_reports(id) ON DELETE CASCADE;


--
-- Name: project_originality_matches project_originality_matches_team_a_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_matches
    ADD CONSTRAINT project_originality_matches_team_a_fk FOREIGN KEY (team_a_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: project_originality_matches project_originality_matches_team_b_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_matches
    ADD CONSTRAINT project_originality_matches_team_b_fk FOREIGN KEY (team_b_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: project_originality_reports project_originality_reports_assignment_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_reports
    ADD CONSTRAINT project_originality_reports_assignment_fk FOREIGN KEY (assignment_id) REFERENCES public.project_assignments(id) ON DELETE CASCADE;


--
-- Name: project_originality_reports project_originality_reports_requested_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_originality_reports
    ADD CONSTRAINT project_originality_reports_requested_by_fk FOREIGN KEY (requested_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_requirements project_requirements_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_requirements
    ADD CONSTRAINT project_requirements_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: project_requirements project_requirements_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_requirements
    ADD CONSTRAINT project_requirements_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: project_team_checkpoints project_team_checkpoints_checkpoint_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_checkpoints
    ADD CONSTRAINT project_team_checkpoints_checkpoint_fk FOREIGN KEY (checkpoint_id) REFERENCES public.project_checkpoints(id) ON DELETE CASCADE;


--
-- Name: project_team_checkpoints project_team_checkpoints_graded_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_checkpoints
    ADD CONSTRAINT project_team_checkpoints_graded_by_fk FOREIGN KEY (graded_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_team_checkpoints project_team_checkpoints_team_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_checkpoints
    ADD CONSTRAINT project_team_checkpoints_team_fk FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE CASCADE;


--
-- Name: project_team_members project_team_members_added_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_members
    ADD CONSTRAINT project_team_members_added_by_fk FOREIGN KEY (added_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_team_members project_team_members_team_assignment_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_members
    ADD CONSTRAINT project_team_members_team_assignment_fk FOREIGN KEY (team_id, assignment_id) REFERENCES public.project_teams(id, assignment_id) ON DELETE CASCADE;


--
-- Name: project_team_members project_team_members_user_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_team_members
    ADD CONSTRAINT project_team_members_user_fk FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: project_teams project_teams_assignment_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_teams
    ADD CONSTRAINT project_teams_assignment_fk FOREIGN KEY (assignment_id) REFERENCES public.project_assignments(id) ON DELETE CASCADE;


--
-- Name: project_teams project_teams_created_by_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_teams
    ADD CONSTRAINT project_teams_created_by_fk FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_teams project_teams_org_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_teams
    ADD CONSTRAINT project_teams_org_fk FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: project_track_members project_track_members_approved_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_track_members
    ADD CONSTRAINT project_track_members_approved_by_fkey FOREIGN KEY (approved_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_track_members project_track_members_project_id_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_track_members
    ADD CONSTRAINT project_track_members_project_id_user_id_fkey FOREIGN KEY (project_id, user_id) REFERENCES public.project_members(project_id, user_id) ON DELETE CASCADE;


--
-- Name: project_track_members project_track_members_track_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_track_members
    ADD CONSTRAINT project_track_members_track_id_project_id_fkey FOREIGN KEY (track_id, project_id) REFERENCES public.project_tracks(id, project_id) ON DELETE CASCADE;


--
-- Name: project_tracks project_tracks_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_tracks
    ADD CONSTRAINT project_tracks_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_tracks project_tracks_lead_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_tracks
    ADD CONSTRAINT project_tracks_lead_user_id_fkey FOREIGN KEY (lead_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: project_tracks project_tracks_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.project_tracks
    ADD CONSTRAINT project_tracks_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: projects projects_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: push_subscriptions push_subscriptions_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.push_subscriptions
    ADD CONSTRAINT push_subscriptions_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: question_categories question_categories_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_categories
    ADD CONSTRAINT question_categories_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: question_categories question_categories_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_categories
    ADD CONSTRAINT question_categories_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES public.question_categories(id) ON DELETE SET NULL;


--
-- Name: question_versions question_versions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_versions
    ADD CONSTRAINT question_versions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: question_versions question_versions_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.question_versions
    ADD CONSTRAINT question_versions_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.questions(id) ON DELETE CASCADE;


--
-- Name: questions questions_category_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.questions
    ADD CONSTRAINT questions_category_id_fkey FOREIGN KEY (category_id) REFERENCES public.question_categories(id) ON DELETE SET NULL;


--
-- Name: questions questions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.questions
    ADD CONSTRAINT questions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE RESTRICT;


--
-- Name: questions questions_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.questions
    ADD CONSTRAINT questions_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: refresh_tokens refresh_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: release_snapshots release_snapshots_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.release_snapshots
    ADD CONSTRAINT release_snapshots_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: release_snapshots release_snapshots_release_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.release_snapshots
    ADD CONSTRAINT release_snapshots_release_id_fkey FOREIGN KEY (release_id) REFERENCES public.releases(id) ON DELETE CASCADE;


--
-- Name: releases releases_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.releases
    ADD CONSTRAINT releases_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: releases releases_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.releases
    ADD CONSTRAINT releases_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: requirement_questions requirement_questions_answered_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_questions
    ADD CONSTRAINT requirement_questions_answered_by_fkey FOREIGN KEY (answered_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: requirement_questions requirement_questions_asked_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_questions
    ADD CONSTRAINT requirement_questions_asked_by_fkey FOREIGN KEY (asked_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: requirement_questions requirement_questions_project_id_requirement_version_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_questions
    ADD CONSTRAINT requirement_questions_project_id_requirement_version_fkey FOREIGN KEY (project_id, requirement_version) REFERENCES public.requirement_versions(project_id, version) ON DELETE CASCADE;


--
-- Name: requirement_versions requirement_versions_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_versions
    ADD CONSTRAINT requirement_versions_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: requirement_versions requirement_versions_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.requirement_versions
    ADD CONSTRAINT requirement_versions_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: revision_digests revision_digests_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_digests
    ADD CONSTRAINT revision_digests_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: revision_digests revision_digests_recall_card_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_digests
    ADD CONSTRAINT revision_digests_recall_card_id_fkey FOREIGN KEY (recall_card_id) REFERENCES public.srs_items(id) ON DELETE SET NULL;


--
-- Name: revision_digests revision_digests_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_digests
    ADD CONSTRAINT revision_digests_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: revision_plan_topics revision_plan_topics_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plan_topics
    ADD CONSTRAINT revision_plan_topics_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id) ON DELETE SET NULL;


--
-- Name: revision_plan_topics revision_plan_topics_revision_plan_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plan_topics
    ADD CONSTRAINT revision_plan_topics_revision_plan_id_fkey FOREIGN KEY (revision_plan_id) REFERENCES public.revision_plans(id) ON DELETE CASCADE;


--
-- Name: revision_plans revision_plans_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plans
    ADD CONSTRAINT revision_plans_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: revision_plans revision_plans_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plans
    ADD CONSTRAINT revision_plans_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: revision_plans revision_plans_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.revision_plans
    ADD CONSTRAINT revision_plans_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: role_permissions role_permissions_permission_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_permission_id_fkey FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE RESTRICT;


--
-- Name: role_permissions role_permissions_role_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.role_permissions
    ADD CONSTRAINT role_permissions_role_id_fkey FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE CASCADE;


--
-- Name: roles roles_tenant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.roles
    ADD CONSTRAINT roles_tenant_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: scim_tokens scim_tokens_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scim_tokens
    ADD CONSTRAINT scim_tokens_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: scim_tokens scim_tokens_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scim_tokens
    ADD CONSTRAINT scim_tokens_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: session_credit_ledger session_credit_ledger_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_ledger
    ADD CONSTRAINT session_credit_ledger_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: session_credit_ledger session_credit_ledger_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_ledger
    ADD CONSTRAINT session_credit_ledger_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: session_credit_ledger session_credit_ledger_session_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_ledger
    ADD CONSTRAINT session_credit_ledger_session_id_fkey FOREIGN KEY (session_id) REFERENCES public.mentor_sessions(id) ON DELETE SET NULL;


--
-- Name: session_credit_ledger session_credit_ledger_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_ledger
    ADD CONSTRAINT session_credit_ledger_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: session_credit_packs session_credit_packs_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_packs
    ADD CONSTRAINT session_credit_packs_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: session_credit_packs session_credit_packs_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.session_credit_packs
    ADD CONSTRAINT session_credit_packs_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: similarity_flags similarity_flags_fingerprint_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.similarity_flags
    ADD CONSTRAINT similarity_flags_fingerprint_id_fkey FOREIGN KEY (fingerprint_id) REFERENCES public.code_fingerprints(id) ON DELETE CASCADE;


--
-- Name: similarity_flags similarity_flags_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.similarity_flags
    ADD CONSTRAINT similarity_flags_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: similarity_flags similarity_flags_reviewed_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.similarity_flags
    ADD CONSTRAINT similarity_flags_reviewed_by_fkey FOREIGN KEY (reviewed_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: skill_targets skill_targets_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.skill_targets
    ADD CONSTRAINT skill_targets_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: social_accounts social_accounts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.social_accounts
    ADD CONSTRAINT social_accounts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: sprint_commitments sprint_commitments_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprint_commitments
    ADD CONSTRAINT sprint_commitments_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: sprint_commitments sprint_commitments_sprint_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprint_commitments
    ADD CONSTRAINT sprint_commitments_sprint_id_fkey FOREIGN KEY (sprint_id) REFERENCES public.sprints(id) ON DELETE CASCADE;


--
-- Name: sprints sprints_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprints
    ADD CONSTRAINT sprints_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: sprints sprints_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sprints
    ADD CONSTRAINT sprints_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: srs_items srs_items_annotation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.srs_items
    ADD CONSTRAINT srs_items_annotation_id_fkey FOREIGN KEY (annotation_id) REFERENCES public.learning_annotations(id) ON DELETE CASCADE;


--
-- Name: srs_items srs_items_question_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.srs_items
    ADD CONSTRAINT srs_items_question_id_fkey FOREIGN KEY (question_id) REFERENCES public.questions(id) ON DELETE SET NULL;


--
-- Name: srs_items srs_items_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.srs_items
    ADD CONSTRAINT srs_items_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: standup_updates standup_updates_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.standup_updates
    ADD CONSTRAINT standup_updates_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: standup_updates standup_updates_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.standup_updates
    ADD CONSTRAINT standup_updates_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: system_design_attempts system_design_attempts_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_attempts
    ADD CONSTRAINT system_design_attempts_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id) ON DELETE CASCADE;


--
-- Name: system_design_attempts system_design_attempts_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_attempts
    ADD CONSTRAINT system_design_attempts_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: system_design_chat_messages system_design_chat_messages_module_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_chat_messages
    ADD CONSTRAINT system_design_chat_messages_module_id_fkey FOREIGN KEY (module_id) REFERENCES public.course_modules(id) ON DELETE CASCADE;


--
-- Name: system_design_chat_messages system_design_chat_messages_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.system_design_chat_messages
    ADD CONSTRAINT system_design_chat_messages_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: task_links task_links_source_task_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.task_links
    ADD CONSTRAINT task_links_source_task_fkey FOREIGN KEY (source_task_id) REFERENCES public.tasks(id) ON DELETE CASCADE;


--
-- Name: task_links task_links_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.task_links
    ADD CONSTRAINT task_links_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: task_templates task_templates_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.task_templates
    ADD CONSTRAINT task_templates_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: tasks tasks_source_entry_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_source_entry_fkey FOREIGN KEY (source_entry_id) REFERENCES public.entries(id) ON DELETE SET NULL;


--
-- Name: tasks tasks_source_section_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_source_section_id_fkey FOREIGN KEY (source_section_id) REFERENCES public.concept_sections(id) ON DELETE SET NULL;


--
-- Name: tasks tasks_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tasks
    ADD CONSTRAINT tasks_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: test_templates test_templates_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.test_templates
    ADD CONSTRAINT test_templates_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: test_templates test_templates_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.test_templates
    ADD CONSTRAINT test_templates_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: tutor_memory tutor_memory_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tutor_memory
    ADD CONSTRAINT tutor_memory_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: tutor_memory tutor_memory_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.tutor_memory
    ADD CONSTRAINT tutor_memory_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_achievements user_achievements_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievements
    ADD CONSTRAINT user_achievements_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: user_achievements user_achievements_reward_definition_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievements
    ADD CONSTRAINT user_achievements_reward_definition_id_fkey FOREIGN KEY (reward_definition_id) REFERENCES public.reward_definitions(id);


--
-- Name: user_achievements user_achievements_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_achievements
    ADD CONSTRAINT user_achievements_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_concept_state user_concept_state_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_concept_state
    ADD CONSTRAINT user_concept_state_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_feature_flags user_feature_flags_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_feature_flags
    ADD CONSTRAINT user_feature_flags_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: user_feature_flags user_feature_flags_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_feature_flags
    ADD CONSTRAINT user_feature_flags_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id);


--
-- Name: user_feature_flags user_feature_flags_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_feature_flags
    ADD CONSTRAINT user_feature_flags_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_learning_patterns user_learning_patterns_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_learning_patterns
    ADD CONSTRAINT user_learning_patterns_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_mfa_recovery_codes user_mfa_recovery_codes_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_mfa_recovery_codes
    ADD CONSTRAINT user_mfa_recovery_codes_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.user_mfa(user_id) ON DELETE CASCADE;


--
-- Name: user_mfa user_mfa_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_mfa
    ADD CONSTRAINT user_mfa_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_page_visits user_page_visits_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_page_visits
    ADD CONSTRAINT user_page_visits_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_path_preferences user_path_preferences_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_path_preferences
    ADD CONSTRAINT user_path_preferences_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_paths user_paths_path_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_paths
    ADD CONSTRAINT user_paths_path_id_fkey FOREIGN KEY (path_id) REFERENCES public.paths(id) ON DELETE CASCADE;


--
-- Name: user_paths user_paths_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_paths
    ADD CONSTRAINT user_paths_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_permission_overrides user_permission_overrides_granted_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_granted_by_fkey FOREIGN KEY (granted_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: user_permission_overrides user_permission_overrides_permission_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_permission_fkey FOREIGN KEY (permission_id) REFERENCES public.permissions(id) ON DELETE RESTRICT;


--
-- Name: user_permission_overrides user_permission_overrides_tenant_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_tenant_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: user_permission_overrides user_permission_overrides_user_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_permission_overrides
    ADD CONSTRAINT user_permission_overrides_user_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_privacy_settings user_privacy_settings_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_privacy_settings
    ADD CONSTRAINT user_privacy_settings_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_problem_progress user_problem_progress_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_problem_progress
    ADD CONSTRAINT user_problem_progress_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_profiles user_profiles_mentor_verified_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_mentor_verified_by_fkey FOREIGN KEY (mentor_verified_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: user_profiles user_profiles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_profiles
    ADD CONSTRAINT user_profiles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_roles user_roles_role_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_role_id_fkey FOREIGN KEY (role_id) REFERENCES public.roles(id) ON DELETE RESTRICT;


--
-- Name: user_roles user_roles_tenant_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_tenant_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: user_roles user_roles_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: user_stats user_stats_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.user_stats
    ADD CONSTRAINT user_stats_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: users users_active_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_active_org_id_fkey FOREIGN KEY (active_org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: users users_tier_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_tier_id_fkey FOREIGN KEY (tier_id) REFERENCES public.pricing_tiers(id);


--
-- Name: webauthn_credentials webauthn_credentials_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.webauthn_credentials
    ADD CONSTRAINT webauthn_credentials_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: whats_new_entries whats_new_entries_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.whats_new_entries
    ADD CONSTRAINT whats_new_entries_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: wiki_pages wiki_pages_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: wiki_pages wiki_pages_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: wiki_pages wiki_pages_parent_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_parent_id_fkey FOREIGN KEY (parent_id) REFERENCES public.wiki_pages(id) ON DELETE SET NULL;


--
-- Name: wiki_pages wiki_pages_space_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_space_id_fkey FOREIGN KEY (space_id) REFERENCES public.wiki_spaces(id) ON DELETE CASCADE;


--
-- Name: wiki_pages wiki_pages_updated_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_pages
    ADD CONSTRAINT wiki_pages_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id);


--
-- Name: wiki_spaces wiki_spaces_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_spaces
    ADD CONSTRAINT wiki_spaces_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE CASCADE;


--
-- Name: wiki_spaces wiki_spaces_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_spaces
    ADD CONSTRAINT wiki_spaces_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: wiki_spaces wiki_spaces_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_spaces
    ADD CONSTRAINT wiki_spaces_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: wiki_spaces wiki_spaces_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.wiki_spaces
    ADD CONSTRAINT wiki_spaces_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: work_item_assignees work_item_assignees_assigned_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_assignees
    ADD CONSTRAINT work_item_assignees_assigned_by_fkey FOREIGN KEY (assigned_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_item_assignees work_item_assignees_item_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_assignees
    ADD CONSTRAINT work_item_assignees_item_id_fkey FOREIGN KEY (item_id) REFERENCES public.work_items(id) ON DELETE CASCADE;


--
-- Name: work_item_assignees work_item_assignees_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_assignees
    ADD CONSTRAINT work_item_assignees_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: work_item_events work_item_events_actor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_events
    ADD CONSTRAINT work_item_events_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_item_events work_item_events_item_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_events
    ADD CONSTRAINT work_item_events_item_id_project_id_fkey FOREIGN KEY (item_id, project_id) REFERENCES public.work_items(id, project_id) ON DELETE CASCADE;


--
-- Name: work_item_gitlab work_item_gitlab_item_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_gitlab
    ADD CONSTRAINT work_item_gitlab_item_id_project_id_fkey FOREIGN KEY (item_id, project_id) REFERENCES public.work_items(id, project_id) ON DELETE CASCADE;


--
-- Name: work_item_gitlab work_item_gitlab_merge_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_gitlab
    ADD CONSTRAINT work_item_gitlab_merge_request_id_fkey FOREIGN KEY (merge_request_id) REFERENCES public.gitlab_merge_requests(id) ON DELETE SET NULL;


--
-- Name: work_item_links work_item_links_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_links
    ADD CONSTRAINT work_item_links_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_item_links work_item_links_from_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_links
    ADD CONSTRAINT work_item_links_from_id_project_id_fkey FOREIGN KEY (from_id, project_id) REFERENCES public.work_items(id, project_id) ON DELETE CASCADE;


--
-- Name: work_item_links work_item_links_to_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_links
    ADD CONSTRAINT work_item_links_to_id_project_id_fkey FOREIGN KEY (to_id, project_id) REFERENCES public.work_items(id, project_id) ON DELETE CASCADE;


--
-- Name: work_item_reviews work_item_reviews_item_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_reviews
    ADD CONSTRAINT work_item_reviews_item_id_project_id_fkey FOREIGN KEY (item_id, project_id) REFERENCES public.work_items(id, project_id) ON DELETE CASCADE;


--
-- Name: work_item_reviews work_item_reviews_merge_request_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_reviews
    ADD CONSTRAINT work_item_reviews_merge_request_id_fkey FOREIGN KEY (merge_request_id) REFERENCES public.gitlab_merge_requests(id) ON DELETE SET NULL;


--
-- Name: work_item_reviews work_item_reviews_reviewer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_reviews
    ADD CONSTRAINT work_item_reviews_reviewer_id_fkey FOREIGN KEY (reviewer_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_item_time_logs work_item_time_logs_item_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_time_logs
    ADD CONSTRAINT work_item_time_logs_item_id_project_id_fkey FOREIGN KEY (item_id, project_id) REFERENCES public.work_items(id, project_id) ON DELETE CASCADE;


--
-- Name: work_item_time_logs work_item_time_logs_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_item_time_logs
    ADD CONSTRAINT work_item_time_logs_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_items work_items_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: work_items work_items_doc_wiki_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_doc_wiki_page_id_fkey FOREIGN KEY (doc_wiki_page_id) REFERENCES public.wiki_pages(id);


--
-- Name: work_items work_items_epic_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_epic_id_project_id_fkey FOREIGN KEY (epic_id, project_id) REFERENCES public.work_items(id, project_id);


--
-- Name: work_items work_items_feature_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_feature_id_project_id_fkey FOREIGN KEY (feature_id, project_id) REFERENCES public.work_items(id, project_id);


--
-- Name: work_items work_items_parent_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_parent_id_project_id_fkey FOREIGN KEY (parent_id, project_id) REFERENCES public.work_items(id, project_id);


--
-- Name: work_items work_items_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: work_items work_items_release_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_release_fk FOREIGN KEY (release_id, project_id) REFERENCES public.releases(id, project_id);


--
-- Name: work_items work_items_sprint_fk; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_sprint_fk FOREIGN KEY (sprint_id, project_id) REFERENCES public.sprints(id, project_id);


--
-- Name: work_items work_items_track_id_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.work_items
    ADD CONSTRAINT work_items_track_id_project_id_fkey FOREIGN KEY (track_id, project_id) REFERENCES public.project_tracks(id, project_id);


--
-- Name: workspace_ai_cache workspace_ai_cache_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_ai_cache
    ADD CONSTRAINT workspace_ai_cache_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: workspace_digests workspace_digests_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_digests
    ADD CONSTRAINT workspace_digests_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.workspace_projects(id) ON DELETE CASCADE;


--
-- Name: workspace_projects workspace_projects_assignment_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_projects
    ADD CONSTRAINT workspace_projects_assignment_id_fkey FOREIGN KEY (assignment_id) REFERENCES public.project_assignments(id) ON DELETE SET NULL;


--
-- Name: workspace_projects workspace_projects_brief_wiki_page_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_projects
    ADD CONSTRAINT workspace_projects_brief_wiki_page_id_fkey FOREIGN KEY (brief_wiki_page_id) REFERENCES public.wiki_pages(id);


--
-- Name: workspace_projects workspace_projects_created_by_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_projects
    ADD CONSTRAINT workspace_projects_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: workspace_projects workspace_projects_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_projects
    ADD CONSTRAINT workspace_projects_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE CASCADE;


--
-- Name: workspace_projects workspace_projects_team_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.workspace_projects
    ADD CONSTRAINT workspace_projects_team_id_fkey FOREIGN KEY (team_id) REFERENCES public.project_teams(id) ON DELETE SET NULL;


--
-- Name: xp_events xp_events_course_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.xp_events
    ADD CONSTRAINT xp_events_course_id_fkey FOREIGN KEY (course_id) REFERENCES public.courses(id) ON DELETE SET NULL;


--
-- Name: xp_events xp_events_group_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.xp_events
    ADD CONSTRAINT xp_events_group_id_fkey FOREIGN KEY (group_id) REFERENCES public.groups(id) ON DELETE SET NULL;


--
-- Name: xp_events xp_events_org_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.xp_events
    ADD CONSTRAINT xp_events_org_id_fkey FOREIGN KEY (org_id) REFERENCES public.organizations(id) ON DELETE SET NULL;


--
-- Name: xp_events xp_events_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.xp_events
    ADD CONSTRAINT xp_events_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: SCHEMA public; Type: ACL; Schema: -; Owner: -
--

GRANT USAGE ON SCHEMA public TO labproxy;


--
-- Name: TABLE lab_build_variants; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT ON TABLE public.lab_build_variants TO labproxy;


--
-- Name: TABLE lab_definitions; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT ON TABLE public.lab_definitions TO labproxy;


--
-- Name: TABLE lab_sessions; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT ON TABLE public.lab_sessions TO labproxy;


--
-- Name: COLUMN lab_sessions.last_active_at; Type: ACL; Schema: public; Owner: -
--

GRANT UPDATE(last_active_at) ON TABLE public.lab_sessions TO labproxy;


--
-- PostgreSQL database dump complete
--


