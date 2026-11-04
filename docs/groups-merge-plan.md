# Groups merge plan: Batches / Cohort groups + Cohorts → one `groups` entity

Status: plan, nothing implemented. Written 2026-10-28 from a read-only code audit (baseline = `backend/db/migrations/001_baseline.sql`; next free migration number is `010`).

## 1. Goal and decisions

Two features overlap and share a name:

| | `/cohort-groups` (nav label **Batches**) | `/workspaces/cohorts` (nav label **Cohorts**) |
|---|---|---|
| What | Rosters: nested groups (Class 10 → Section A) with members, courses, assessments, mentors | Coding assignments: GitLab repos, teams, team workspaces, checkpoints |
| Tables | `cohort_groups` (tree), `batches` (+ `batch_members`, `batch_invitations`, …) | `project_assignments` (+ `project_teams`, `workspace_projects.cohort_id`, …) |
| Gate | Assessments flag, `assessments.manage_batches` / `mentoring.manage_batches` | GitLab flag, `projects.manage` |
| Link | | `project_assignments.batch_id NOT NULL → batches` (one batch per assignment; a batch has many assignments) |

Target: **one core entity, Group** (a tree node with members and roles; identity, hierarchy, membership only). Every other capability is a feature module that owns its own data and points at `group_id`. "Cohort" stops being an entity and becomes the **Projects** feature on a group. One UI area (`/groups`), one authz check, tabs shown per feature flag + permission code.

Decisions made (change in review if wrong):
- **No data to preserve** (stated by the owner). So no views, no dual-write, no expand/contract. One migration reshapes the schema directly and the backend and frontend switch in the same release. Existing rows (if any) keep their ids, so the migration still cannot orphan anything.
- Group leaderboard XP = total XP of the subtree's member students (today's stamped value is always 0, see bug 8).
- Rename columns/tables to `group_*` (no `batch_*` names left behind).
- A mentor of a group also sees its descendants.
- Only new team members are validated against the group subtree; existing team rows are left as they are.

Hard constraint: dev and prod share one Neon DB and migrations run on whichever deploy starts first, so the migration and the new binary must ship together; the old binary breaks after it.

## 2. Inventory (what references batches / cohort groups / cohorts)

**Tables and FKs (001_baseline.sql)**
- `cohort_groups` (213-232): tree via `parent_id`, parent delete CASCADE; only cycle guard is "not its own parent".
- `batches` (234-260): `cohort_group_id` SET NULL, `mentor_id`.
- `batch_members` (3191-3201, has `role`), `batch_member_details` (3169-3189), `batch_invitations` (3142-3167), `batch_messages` (1914-1937).
- `enrollments.batch_id` (2008/2014), `xp_events.batch_id` (937/945), `calendar_events.batch_id` (1277/1297), `mentor_sessions.batch_id` (1313-1348).
- `content_assignments`: polymorphic, no FK; assignee types `'batch'`, `'cohort_group'` (1834). `assessments.parent_type 'batch'` (348).
- Dead trigger function `enroll_batch_members_in_course` (4259), never attached.
- `project_assignments.batch_id uuid NOT NULL` (528), FK → batches ON DELETE CASCADE (556), `UNIQUE(batch_id, slug)` (555). `workspace_projects.cohort_id → project_assignments` SET NULL (625/641), `team_id` unique (649). Project data hanging off the assignment: `project_teams` (565), checkpoints (3791), originality (3896), `project_team_members` (3994).
- Permissions: `assessments.manage_batches` (4996), `mentoring.manage_batches` (4999), `mentoring.view_students` (5000), `projects.manage` (5016).

**Backend**
- `assessment/routes.go`: 70-121 (`manage_batches`: batches, cohort-groups, mentors, courses, invites, import, offline tests), 124 (list), 152-185 (`view_results` + mentor scope), 191 (`/api/my/batches`).
- `assessment/mentor_scope.go`: 16, 31-62, 66-71, 131-155 (scoping lifted by `manage_batches`).
- `assessment/repo_cohort.go`: 39-50 (cycle check), 128-169 (subtree CTE). `repo_batch.go`: 137 (move), 155 (add members), 194 (`enrollInBatchCourses`), 368-417 (mentors), 419-470 (courses). `handler_cohort.go`, `handler_batch_ext.go`, `handler_assessment.go:370` (assignee `'batch'`).
- Other assessment files: `repo_dashboard`, `repo_offline_tests`, `repo_import`, `grading_queue`, `repo_analytics:175`, `repo_attempt:55`, `jobs/handlers/batch_import.go`.
- `gitlab/routes.go`: 73-112 (`projects.manage`), 120-125 (`projects.manage` or `view_students`). `gitlab/handler_assignment.go`: 52, 89. `gitlab/repo_team.go`: 41-62, 80-83. `service_workspace_provision.go`: 20-68. `repo_workspace_provision.go`: 15-31.
- `workspace/service_cohort.go` (whole file), `routes_cohort.go:11-14`, `repo_project.go:309-332` (`cohort_id` filter).
- `rewards/repo.go`: 50-53, 416, 560-580, 641-660, 870-881, 922, 1018-1022; `rewards/handler.go`: 134-201.
- `sessions/routes.go:84`, `messaging/routes.go:23-24`, `messaging/repo.go:52-56`, `calendar/repo.go` (313, 411, 454, 497), `learnhub/repo.go:78`, `courses/repo.go` (886-904, 1208-1220), `profile/repo.go:47-51`, `privacy/repo.go:133`.
- `api/router.go`: 473-476 (assessments flag), 700-707 (gitlab flag; the workspace router has no flag).

**Frontend**
- `app/(app)/cohort-groups/*` (Batches hub; mentor branch ~line 90), `app/(app)/batches/page.tsx` (redirect), `batches/[id]/*` (people, courses, progress, analytics, tests, chat, import), `mentoring/batches/page.tsx` (redirect), `workspaces/cohorts/{page,new,[cohortId]/[[...tab]]}`.
- Components: `components/cohorts/*`, `components/batches/*`, `components/workspace/cohort/*`, `assessments/[id]/edit/batches*`, `leaderboard/page.tsx:8`, `dashboard/_components/mentor/mentor-data.ts:30`.
- Lib: `lib/server/{batches,cohorts,messaging,sessions,calendar}.ts`, `lib/batches/actions.ts`, `lib/workspace/cohort-*.ts`; `lib/nav.ts` (287-304, 317-324, 423, 536-574), `lib/routes.ts` (96-97, 104-105, 216-224, 281-282), `lib/terminology.ts:44`, `lib/auth/permission-codes.ts` (20, 27).

**Tests:** backend `assessment/{cohort_e2e,mentor_scope_db,rbac_membership_db,grading_queue_db}_test.go`, `rewards/{cohort_group_leaderboard_e2e,scope_isolation_db}_test.go`, `workspace/cohort_db_test.go`, `gitlab/{team,checkpoint,dashboard,deadline,webhook}_test.go`, `api/rbac_routes_db_test.go:131-150`; frontend `lib/nav.test.ts`, `lib/auth/personas.test.ts`.

**Docs to update:** `rbac.md` (201-261, 631, 652), `erd.md` (generated: run `scripts/db-erd.sh`), `learning.md`, `project-workspace*.md`, `project-workspace-plan/00-decisions.md` (D8), `db/REMAINING_PHASES.md` (#6, #17, #40).

## 3. Bugs and issues found (each is fixed by this plan)

1. **Cross-tenant link.** `CreateAssignment` never checks that `batch_id` belongs to the caller's org (`gitlab/repo_team.go:41`). Plain FK, no org check. → composite FK `(group_id, org_id)`.
2. **Fake group.** A hidden "Project Workspaces" batch is created per org (`service_workspace_provision.go:20-31`) and appears in batch UIs. → workspace-origin projects get `group_id NULL`; the hidden group is not created.
3. **Team rosters not checked against the group.** Team members are only checked for org membership (`workspace/service_cohort.go`, the `IsActiveOrgMember` loop); the roster limit exists only in the UI. → server validates against the group subtree.
4. **Mentors see every project dashboard.** `mentoring.view_students` holders open any cohort's dashboards (`gitlab/routes.go:120`), contradicting "mentors see only assigned groups". → dashboards go through group access.
5. **GitLab-only orgs are stuck.** Batch routes need the Assessments flag, yet a cohort requires a `batch_id`. → group structure is core, not behind the Assessments flag.
6. **Mentor stored twice:** `batches.mentor_id` and `batch_members.role='mentor'`. → one `group_members` row with `role='mentor'`, `is_lead`.
7. **Cycle-check race.** The check runs outside a transaction with no lock (`repo_cohort.go:39-50`); two concurrent moves can create a cycle. → move in a transaction under `pg_advisory_xact_lock`.
8. **Batch and group leaderboards are always 0.** No caller sets `AwardXPRequest.BatchID` (`handler_attempt.go:242`, `courses/service.go:63`, `eval.go:231`). → member-based subtree total.
9. **Course enrollment gaps.** Assigning a course does not enroll existing members; adding members by hand does not enroll them. Only invite-accept and import do (`repo_batch.go:155-208`). → enroll the subtree in the same transaction.
10. **`mentoring.manage_batches` is never checked in the backend**; only a nav/persona marker. → kept as the nav marker only; backend uses group access.
11. **"Cohorts" twice in nav** for bootcamp orgs: terminology relabels Batches to Cohorts next to the Cohorts item (`terminology.ts:44` + `nav.ts:297`). → one nav item; Projects is labelled "Projects".
12. **Cohort detail page can 404.** It calls `getBatch`/`getBatchMembers` (need `view_results`) but only the list page guards for it (`[cohortId]/page.tsx:71` vs `page.tsx:27`). → roster fetch goes through group access.
13. **`POST /api/workspace-cohorts/{id}/workspaces` is not behind the GitLab flag.** → behind the flag.
14. **Mentors offered as team members.** `ListBatchMembers` includes mentors, so they appear in "available students". → students only.
15. **Dead code:** unattached trigger function `enroll_batch_members_in_course`. → dropped.

## 4. Target design

### 4.1 Schema (one migration, `010_groups.sql`, one transaction)

- `groups`: `id, org_id, parent_id, name, slug, description, level_label, image_url, starts_at, ends_at, status ('active'|'archived', soft delete), created_by, created_at, updated_at`.
  - `UNIQUE(id, org_id)`; `FK (parent_id, org_id) → groups(id, org_id)` (parent always in the same org); `UNIQUE(org_id, slug)`; existing date check; indexes `(org_id, status)`, `(parent_id)`.
  - Former batch = node with the batch's id; former cohort group = node with its id. Slug collisions get an id suffix.
- `group_members(group_id, user_id, role 'student'|'mentor', is_lead, added_at, added_by)`: PK `(group_id, user_id)`; index `(user_id, role)`; partial unique `(group_id) WHERE is_lead`. `batches.mentor_id` becomes the lead mentor row.
- Tree storage: adjacency list + recursive CTE (hundreds of nodes per org, depth ≤ 4, single-row moves). `// ponytail:` ceiling ~10k nodes per org or slow authz p95; upgrade path is a trigger-maintained `path uuid[]` with a GIN index.
- Feature tables point at `group_id` (renamed from `batch_id`; composite FK `(group_id, org_id)` where the table has `org_id`): `enrollments`, `xp_events`, `calendar_events`, `mentor_sessions`, `group_messages`, `group_invitations`, `group_member_details`, `project_assignments` (nullable).
- `workspace_projects.cohort_id` → `assignment_id`. `content_assignments.assignee_type` and `assessments.parent_type`: `'batch'`/`'cohort_group'` → `'group'`.
- A project on a parent group covers its whole subtree.
- Migration also: inserts permission `groups.manage` (granted to every role that has `assessments.manage_batches`, custom org roles included), drops `batches`, `cohort_groups`, `batch_members`, the dead function, updates the privacy export key map, and `RAISE`s if any row count differs from a snapshot taken at the start. Down migration rebuilds the old tables.
- Redis keys stay valid (ids unchanged); the warm job reads `groups`.

### 4.2 Backend

New `internal/groups` package, one place for all group logic:
- `Access(ctx, claims, groupID)` → manager | mentor | member | none. Manager = holds `groups.manage`; a mentor of an ancestor counts as mentor of descendants; always org-scoped.
- `RequireGroupAccess(min)` middleware; `SubtreeSQL`, `MentoredSubtreeSQL` (replaces `mentor_scope.go` and the duplicated CTEs in `rewards/repo.go:641-643`).
- Move = transaction + advisory lock + subtree/cycle check.

API:
- Core: `GET /api/groups` (managers all; others own groups + subtree + ancestors for breadcrumbs); `POST /api/groups`; `PATCH /api/groups/{id}`; `PUT /api/groups/{id}/parent`; `POST /api/groups/{id}/archive`; `/image` (`groups.manage`). `GET|POST|DELETE /api/groups/{id}/members` (mentor or above, matching today's mentor roster rights). `/mentors`, `/invite`, `/invitations/*`, `/import/*` (`groups.manage`). `/api/my/groups` replaces `/api/my/batches`.
- Modules mounted under `/api/groups/{id}/…`, keeping their codes: `courses` (`assessments.manage_batches`); `progress`, `analytics`, `offline-tests` read (`assessments.view_results` + group access); `offline-tests` write (`assessments.manage_batches`); `messages` (membership or `messaging.moderate`); `sessions`; `projects` (`projects.manage`, GitLab flag). `/api/group-projects/{projectID}/…` registered in the same loop that today registers `/api/workspace-cohorts/…`.
- Leaderboard: `scope=group` (member-based subtree total).
- Permission codes: one new, `groups.manage` (replaces `manage_batches` as the thing that lifts mentor scoping). `mentoring.manage_batches` stays as nav/persona marker.
- Projects fixes: group org check (bug 1), subtree roster validation (3), mentor-scoped dashboards (4), GitLab flag on the workspace route (13), course auto-enroll in the same transaction (9). Every multi-table write in a transaction.

### 4.3 UI

Routes (tabs are path segments):
- `/groups`: tree for managers (`GroupTree`, renamed from `CohortGroupTree`/`CohortTreeNode`/`UngroupedDropZone`), stat cards, `?filter=unresolved|unmentored`. Mentors see `MentorGroupList` (renamed from `MentorBatchList`).
- `/groups/projects` (org-wide list, `AssignmentList` + group-name column) and `/groups/projects/new`, as a segmented switcher on `/groups` (animated pill).
- `/groups/[groupId]`: Members, then `courses`, `progress`, `analytics`, `tests[/new|/testId]`, `chat`, `import`, `mentoring`, `projects[/new|/[projectId]/[[...tab]]]`. The `batches/[id]/*` files move over unchanged.
- `GroupTabs` (from `BatchTabs`) driven by a pure `groupTabs(perms, features, capabilities)`: a tab shows only when its feature flag is on and the viewer holds its code.
- Nav: one `groups` item, `requiredPermission: [GROUPS.MANAGE, MENTORING.MANAGE_BATCHES]`, terminology relabel (`BATCH_LABEL_HREFS = {ROUTES.GROUPS}`); items `cohort_groups`, `mentor_batches`, `cohorts` removed; Projects labelled "Projects"; node subtitles from `level_label`.
- Reuse, not rewrite: `AssignmentTabs` (add `hrefFor`), `EditAssignmentPanel`, Checkpoint*, Originality*, `CohortWorkspaceList`, `CreateTeamWorkspaceDialog` (roster = subtree students), `components/batches/*` charts, `LeaderboardGroupPicker`, `CreateAssignmentForm` (batch picker → group picker). Merge: `BatchesPanel` + `CohortGroupsPanel` → `CreateGroupPanel`; two edit panels → `EditGroupPanel`; `MoveBatchSelect` → `MoveGroupSelect`.
- Redirects (`next.config.ts`): `/batches/:id/:path*` → `/groups/:id/:path*`; `/batches`, `/cohort-groups`, `/mentoring/batches` → `/groups`; `/workspaces/cohorts[/new]` → `/groups/projects[/new]`; `/workspaces/cohorts/[id]/[[...tab]]` → small page that fetches the project and redirects to its group URL. Old bookmarks and emailed links keep working.
- User preferences (view, grouping) saved on the account, not `localStorage` (CLAUDE.md rule 12).

## 5. Feature parity (nothing is dropped)

| # | Current capability | After merge |
|---|---|---|
| 1 | Create/edit batch (name, description, dates, mentor), cover image | `POST`/`PATCH /api/groups`, `/image`; `CreateGroupPanel`/`EditGroupPanel` |
| 2 | Create/edit/archive cohort group (parent, level label) | Same endpoints and panels |
| 3 | Drag-and-drop move into a group; cycle prevention | `PUT /groups/{id}/parent`, now locked (bug 7); `GroupTree` |
| 4 | Tree with batch/child counts; stat cards; unresolved/unmentored filters | `/groups` |
| 5 | Mentor sees only assigned batches | `/groups` mentor view, subtree-scoped |
| 6 | Batch mentors add/remove/list; primary mentor | Members tab, role mentor + `is_lead` |
| 7 | Add/remove members (mentors on their own batches) | Members tab, `RequireGroupAccess(mentor)` |
| 8 | Bulk invite, list/revoke/resend, accept/decline/preview | Members tab; public `/api/invitations/*` unchanged |
| 9 | Excel import, member details, locked profile fields | `/groups/[id]/import`; `group_member_details` |
| 10 | Course assign/unassign/list, auto-enroll | `/groups/[id]/courses` (enrollment gaps fixed, bug 9) |
| 11 | Progress, analytics (heatmap, scatter, blockers) | `progress`, `analytics` tabs |
| 12 | Offline tests and templates | `tests` tab |
| 13 | Batch chat (reactions, pin, resolve, FAQ) | `chat` tab; `group_messages` |
| 14 | Schedule session for a batch | `mentoring` tab |
| 15 | Calendar batch events, virtual schedule | `calendar_events.group_id`, same UI |
| 16 | Assign assessment to batch; mentor-scoped results, attempts, grading and review queues | Group picker; `groups.Access` |
| 17 | Learnhub/attempt visibility via membership | `group_members` |
| 18 | Leaderboard batch/group scope and picker | `scope=group`, member-based |
| 19 | My batches (profile card), mentor dashboard data | `/api/my/groups`, `/api/groups` |
| 20 | `enrollments.batch_id` blocks self-unenroll | `enrollments.group_id` |
| 21 | Terminology relabel | Groups nav item and `level_label` |
| 22 | Privacy export of roster | `group_members` key |
| 23 | Org-wide cohort list with batch names | `/groups/projects` |
| 24 | Create cohort (template, course, lab, installation, visibility, approvals, branch, dates) | `/groups/[id]/projects/new` and `/groups/projects/new` |
| 25 | Edit, delete draft, publish, pin installation, template sync | Project header |
| 26 | Teams: team workspaces, create from roster, reprovision, handoff | Teams tab (roster = subtree, enforced) |
| 27 | Checkpoints, submissions grade/merge/comment, design proposals | Checkpoints tab |
| 28 | Originality scans and reports | Originality tab |
| 29 | Commit leaderboard, burndown, ownership, dashboard | Insights tab (mentor-scoped) |
| 30 | Workspaces filtered by cohort | `?assignment_id=` (renamed column) |
| 31 | Workspace-origin GitLab projects | `group_id` NULL, no hidden group |
| 32 | Student "my checkpoints", webhooks, activity | Unchanged (keyed by team) |
| 33 | GITLAB + `projects.manage` gating | Projects tab and section, same gating |

## 6. Phases (end to end)

No compatibility layer is needed (no data), so the work is cut by layer, not by expand/contract. Everything ships in one release because dev and prod share the DB.

| # | Phase | Work | Size |
|---|---|---|---|
| 1 | Schema | `010_groups.sql` + down; row-count self-check; `groups.manage` permission; privacy key map; regenerate `erd.md` | 1 day |
| 2 | Core | `internal/groups` (Access, middleware, subtree SQL, locked move); routes; port `mentor_scope.go` and the rewards CTEs onto it | 3-4 days |
| 3 | Modules | Re-point assessment, messaging, sessions, calendar, learnhub, courses, profile, rewards, jobs at `group_id`; course auto-enroll (bug 9); member-based leaderboard (bug 8) | 3-4 days |
| 4 | Projects | Move gitlab/workspace cohort code under groups; fixes for bugs 1-4, 12-14; drop the hidden group (bug 2); rename `cohort_id` → `assignment_id` | 2-3 days |
| 5 | Frontend | `/groups` pages and tabs, nav, routes, terminology, redirects, component renames/merges; delete old pages | 5-6 days |
| 6 | Tests + docs | Tests below; update `rbac.md`, `learning.md`, `project-workspace*.md`, `REMAINING_PHASES.md`; delete dead code and imports | 1-2 days |

Order inside the release: 1 → 2 → 3/4 (parallel) → 5 → 6. Run `go vet ./...`, `bun x tsc --noEmit`, `bun x eslint <file>` after each file (post-edit hook).

## 7. Tests (logic that can break only)

- `groups.Access`: manager, ancestor mentor, member, outsider, other org.
- Concurrent opposite moves: exactly one succeeds; cross-org parent rejected.
- Migration DB test: row counts before/after, down/up round trip.
- Projects: foreign-org group rejected; non-subtree team member rejected; mentor sees only their groups' dashboards.
- Subtree leaderboard total.
- `groupTabs` gating; update `lib/nav.test.ts` and `lib/auth/personas.test.ts`.
- Port `mentor_scope_db_test`, `rbac_routes_db_test` entries (`api/rbac_routes_db_test.go:131-150`), `cohort_e2e`, `cohort_group_leaderboard_e2e`, `scope_isolation_db`, `workspace/cohort_db_test`. Grep for existing coverage first; no duplicate tests.

## 8. Risks

- Shared Neon DB: the first deploy to start runs the migration, so dev and prod must deploy the same release together. Take a Neon branch snapshot first.
- The migration takes short exclusive locks (it runs inside a transaction, so `CONCURRENTLY` is not available); run at low traffic.
- Orphaned polymorphic `content_assignments` rows (no FK today) are dropped or remapped by the migration; it reports the count.
- Adjacency-list tree ceiling (see 4.1).
- Large rename surface (assessments and rewards touch batches heavily); the compiler and the ported tests are the safety net.
