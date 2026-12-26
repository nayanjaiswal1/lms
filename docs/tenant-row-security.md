# Tenant row security

A second lock on organization data, inside PostgreSQL. The first lock is still the code: every query filters by
`org_id`. If a query forgets that filter, the database itself now hides other organizations' rows on the tables below.

It works only when the backend connects as the restricted role `mindforge_app` (`scripts/harden-datastores.sh`).
Connected as the schema owner, PostgreSQL skips the rules and nothing changes, so this can ship before the role switch.

## How it works

1. Sign-in puts the request's organization in the Go context (`auth.SetClaims`). `RequireOrgMember` replaces it with
   the organization in the URL, after checking membership.
2. When a request takes a database connection, the pool sets `app.org_id` on it (`internal/tenant`, `BindConn`). The
   connection remembers its last value, so the extra round trip happens only when the organization changes.
3. The policy on each table allows a row when `app.org_id` is empty or equals the row's `org_id`.

| Who | `app.org_id` | Sees |
|---|---|---|
| Signed-in request | the organization | that organization's rows |
| Signed-in user without an organization | all-zero id | nothing in these tables |
| Jobs, sign-in, payment and GitLab webhooks, SCIM, MCP | empty | everything |
| Platform staff routes (`RequirePlatformRole`), routes marked `tenant.AllOrgsHandler` | empty | everything |

**No organization means open, on purpose.** Jobs and sign-in need rows of every organization, and hiding rows from
them would fail silently (emails not sent, SSO rules not found). The cost: a code path that loses its context gets no
second lock, only the first one. **Failing to set the value is closed:** the connection is dropped and the query fails.

Routes marked `tenant.AllOrgsHandler` work across a user's organizations: create or join an organization, privacy export and account
deletion, and the MCP action log. The Meet, Zoom and GitLab sign-in callbacks use the organization that started them.

This does not stop SQL injection: injected SQL could change `app.org_id`. It protects against a forgotten filter.

## Protected tables (migration 032)

| Tables | Rule |
|---|---|
| `webhook_endpoints`, `webhook_deliveries`, `scim_tokens`, `org_invites`, `org_change_requests`, `org_data_exports`, `org_retention`, `org_meeting_connections` | read and write own rows only |
| `coupons`, `gifts`, `earnings`, `payouts`, `payout_methods` | read and write own rows only |
| `ai_drafts`, `tutor_memory`, `wiki_spaces` | read and write own rows only |
| `gitlab_installations`, `gitlab_connections`, `gitlab_webhook_events` | read and write own rows only |
| `audit_logs` | read, change and delete own rows only; insert is open, because a certificate for a platform course is logged for the course's organization |
| `org_auth_config`, `org_domains` | write own rows only; read is open, because sign-in and switching organization read the other organization's rules, and a hidden rule would look like "no rule" |

The functions behind the webhook triggers on `enrollments`, `purchases` and `certificates` run as the schema owner:
enrolling in another organization's course must still queue that organization's webhook.

## Tables left out

| Tables | Why |
|---|---|
| `purchases`, `invoices`, `subscriptions`, `affiliates`, `referrals`, `session_credit_ledger`, `session_credit_packs` | a buyer sees their own records from every organization; a repeated checkout can reuse a purchase made in another one |
| `mcp_connections`, `auth_tokens` | belong to a user, not an organization; a password change revokes all of them |
| `org_members`, `roles`, `user_roles`, `user_permission_overrides`, `org_settings`, `org_feature_flags`, `user_feature_flags` | read while switching organization or account, before the new organization is active |
| `courses`, `course_assets`, `course_bundles`, `course_faqs`, `course_output_questions`, `course_revision_content`, `course_wishlist`, `org_course_pins`, `lesson_videos`, `content_assignments`, `content_release_approvals`, `content_release_approval_events`, `content_verify_jobs`, `paths`, `path_buddies`, `path_buddy_links`, `test_templates`, `questions`, `question_categories` | content owned by the platform organization is shown to all organizations |
| `lab_definitions`, `lab_blocks`, `lab_recipes`, `lab_attachments`, `lab_ai_drafts`, `lab_sessions`, `lab_recordings`, `lab_usage_events`, `lab_abuse_flags`, `lab_capacity_rejections` | same, and the lab relay reads sessions with its own role |
| `learning_annotations`, `learning_jd_analyses`, `learning_questions`, `concept_attempts`, `skill_targets`, `interview_prep_plans`, `interview_skill_scores`, `placement_attempts`, `revision_plans`, `revision_digests`, `daily_recommendations`, `user_achievements`, `user_active_days`, `xp_events`, `wiki_pages` | personal learning data or empty `org_id` |
| `email_log`, `email_suppressions`, `jobs`, `ai_usage_events`, `ai_usage_daily`, `ai_org_budgets`, `ai_org_month_spend`, `product_events_daily` | platform and background data, or empty `org_id` |
| `assessments`, `assessment_attempts`, `contests`, `coding_problem_bookmarks`, `coding_problem_help`, `coding_problem_submissions`, `code_fingerprints`, `similarity_flags`, `conversations`, `messages`, `notifications`, `discussion_threads`, `feedback`, `content_reports`, `calendar_events`, `change_requests`, `homework`, `groups`, `group_admissions`, `group_applications`, `group_grading`, `group_invitations`, `mentor_sessions`, `mentor_availability_rules`, `mentor_availability_exceptions`, `workspace_projects`, `project_applications`, `project_assignments`, `project_checkpoints`, `project_design_proposals`, `project_originality_reports`, `project_requirements`, `project_team_checkpoints`, `project_teams`, `gitlab_commits`, `gitlab_commit_files`, `gitlab_merge_requests`, `gitlab_objects` | not proven yet; the application filter is the only lock |

## Add a table

1. Find every use: `grep -rnE '(FROM|JOIN|INTO|UPDATE) <table>' backend/internal` and its triggers in `backend/db/migrations`.
2. For each use, confirm the row's organization is the request's organization, or that the code runs without one.
   A hidden row gives no error, only missing data. If you cannot show it, leave the table out.
3. `org_id` must be `NOT NULL`: a row without one is hidden from every request.
4. In a new migration (and the reverse in its `.down.sql`):

   ```sql
   ALTER TABLE public.my_table ENABLE ROW LEVEL SECURITY;
   CREATE POLICY tenant_isolation ON public.my_table
       USING ((SELECT public.app_org_id()) IS NULL OR org_id = (SELECT public.app_org_id()));
   ```

5. Add it to the table above and run the backend tests as the restricted role: `TESTDB_RESTRICTED=1 go test ./...`.
   Most service tests pass no organization, so they check grants and triggers, not step 2.

## Switch it off in an emergency

Sign: a page is empty or says "not found" for data that exists, or the backend log shows
`new row violates row-level security policy`.

One table, as the schema owner, effective at once and without a restart:

```sql
ALTER TABLE public.org_invites DISABLE ROW LEVEL SECURITY;
```

All tables:

```sql
DO $$ DECLARE t regclass; BEGIN
  FOR t IN SELECT oid FROM pg_class WHERE relrowsecurity AND relnamespace = 'public'::regnamespace LOOP
    EXECUTE format('ALTER TABLE %s DISABLE ROW LEVEL SECURITY', t);
  END LOOP;
END $$;
```

The policies stay; `ENABLE ROW LEVEL SECURITY` turns them on again. No data changes either way.

## Try it on staging

`staging.sh check` uses the owner, so it proves only that the migration applies. On the ideapad, in a checkout of the
commit to try, with its images in k3s:

```bash
bash scripts/staging.sh up
bash scripts/harden-datastores.sh stage users
bash scripts/staging.sh up      # the backend now connects as mindforge_app
bash scripts/staging.sh test    # also fails on "violates row-level security" in the backend log
bash scripts/staging.sh down
```

Before `down`, sign in with the demo accounts and open: organization settings (webhooks, SCIM, meetings, domains, audit
log), invite and join, wiki, coupons, billing and payouts, and the platform staff pages. Compare each with the live site's
behaviour: a wrongly hidden row shows as an empty page, not as an error.

## Limits

- `app.org_id` lives on the database connection. PgBouncer in transaction mode shares connections between requests and
  would mix organizations: do not add it while these policies are on ([database-scaling.md](database-scaling.md)).
- `pg_dump` must run as the schema owner, as the backup scripts do. As `mindforge_app` it stops with an error.
- Cost, measured against a local PostgreSQL 16: nothing measurable when the connection already has the right
  organization, one extra round trip (about 0.09 ms) when it changes. Reading 50 audit rows took 0.13 ms instead of
  0.12 ms; counting 10,000 took 2.1 ms instead of 1.5 ms.
