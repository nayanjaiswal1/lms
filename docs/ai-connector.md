# AI Connector (MCP)

Lets a student connect **their own** Claude or ChatGPT account to MindForge as
a remote MCP (Model Context Protocol) connector, instead of MindForge running
its own chat UI on its own API key. The student's client calls a handful of
MindForge tools to read their enrolled courses and lesson content, read/write
a personal lesson-notes overlay, log what they understood or struggled with,
and manage their MindForge calendar. MindForge never makes an LLM call for
this feature and pays nothing per token — the "AI" in the loop is entirely
the student's own client and their own subscription.

This is additive to two features that already existed: `backend/internal/highlights`
(select lesson text → AI explanation, platform-key-driven) and the per-module
"Reflect" box (`lesson_reflections`, student-typed understanding signal with
no consumer until `revisionplan` was built). The connector reuses
`lesson_reflections` for its `log_understanding` tool rather than creating a
second signal table.

## Non-Negotiables

- **Opt-in only, per user.** Nothing is connected until the student pastes
  the connector URL into their own client and completes the consent screen
  below. No org-admin toggle grants access on a student's behalf.
- **OAuth 2.1 + PKCE, no client secret.** MCP clients (Claude Desktop, Claude.ai
  Connectors, ChatGPT) are public/native apps — PKCE substitutes for a secret
  they cannot safely hold. Every token is scoped to exactly one user + one
  client; a tool call can never act on another user's data.
- **All-or-nothing scope, all mapped to the student's own data.** There is no
  cross-user or admin-level scope to request — every scope this connector can
  grant only ever reads or writes the connecting student's own account.
- **Fully revocable.** Settings → Integrations lists every active connection
  with a one-click Disconnect, which invalidates its refresh token
  immediately (its current access token, if any, simply expires within the
  hour).

## Architecture

### OAuth Flow

1. Student pastes the connector URL (`{BACKEND_URL}/mcp`) into their client's
   connector settings.
2. Client discovers endpoints via `GET /.well-known/oauth-authorization-server`
   and `GET /.well-known/oauth-protected-resource`, then self-registers via
   `POST /oauth/register` (Dynamic Client Registration, RFC 7591) — no admin
   approval step.
3. Client redirects the student's browser to `GET /oauth/authorize`, which
   validates `client_id`/`redirect_uri`/PKCE params, then hands off to
   MindForge's own consent screen at `/settings/integrations/authorize`
   (existing `/settings/*` auth middleware enforces login, including bouncing
   through `/login?next=` if needed).
4. Student approves → `POST /oauth/authorize/approve` mints a single-use
   authorization code, and the frontend navigates the browser to the
   client's own `redirect_uri` carrying that code.
5. Client exchanges the code (with its PKCE `code_verifier`) at
   `POST /oauth/token` for an access token (1h) and refresh token (30d,
   rotated on every use).

### MCP Server

A single stateless `POST /mcp` endpoint implements just the JSON-RPC methods
this tool set needs (`initialize`, `tools/list`, `tools/call`) — hand-rolled
rather than pulled from an SDK, since no MCP Go SDK dependency was
reachable/verifiable in the environment this was built in, and three
JSON-RPC methods with no streaming is a small enough surface that hand-rolling
carried less risk than an unverified new dependency. Every tool call carries
its own bearer access token, so no `Mcp-Session-Id`/SSE session state is
needed between requests.

Tools, each a thin wrapper over an existing domain service (no new business
logic, no new authorization rules beyond what the student-facing API already
enforces; see "Permission gate" below). `tools/list` offers four tools
(`toolSpecs` in `internal/mcpconnect/toolset.go`) so a session costs three calls
and little context: `get_learning_context` once at the start, `get` (an
`action` argument; `get` `help` returns one action's full schema) for anything
else to read, and `apply` once at the end with every write as `ops [{op, args}]`
(1 to 50, run in order, each op checked on its own scope, permission and feature
gate; ops are separate writes, so a failure reports how many were applied).
`delete` holds the destructive actions and needs `confirm=true`. `tools/list`
lists each tool's actions as one line with their argument names, and offers
only the actions the caller may run. The operation name is what the action log
records and reverts by. Only writing and deleting operations are logged; reads
(`get_learning_context`, every `get` action) write no `audit_logs` row. Wiki writing and the system-design whiteboard are
web-only: their former scopes (`wiki:write`, `system_design:manage`) are
ignored in an authorization request. `tools/list` sets `readOnlyHint` and
`destructiveHint` annotations per tool.

| Tool (action) | Scope | Permission | Delegates to (operation name in the action log) |
|---|---|---|---|
| `get_learning_context` | `courses:read` | any active member | `knowledge.Service.Context` — with `knowledge_memory` on, a 3-5 target session plan (hard cap 1,200 tokens, `since` etag returns `{nc:1}`, `vet_questions` flags repeats); plus `patterns:{recurring_errors,repeat_misses,idle_subjects}` (weekly snapshot, at most 3 per list, omitted when empty, dropped first when over the cap; see `GET /api/knowledge/patterns`); otherwise, or for a learner with no points and no arguments, `courses.Service.GetLearningContext` — enrolled courses + progress and recent reflections |
| `get` `help` | `courses:read` | any active member | `describe_action`: the full argument schema of one `get`, `apply` or `delete` action, so `tools/list` can stay a one-line-per-action index |
| `get` `questions_overview` | `signals:write` | `practice.use` | `get_questions_overview`: `qbank.Service.Overview` — totals, readiness, weak/due counts, per-concept mastery, top 5 to revise next |
| `get` `questions` | `signals:write` | `practice.use` | `list_questions`: `qbank.Service.List` — filter by q/concept/state/importance, most important and weakest first |
| `get` `question` | `signals:write` | `practice.use` | `get_question`: `qbank.Service.Detail` — answer, takeaways, notes, point status and level, attempts, related questions |
| `get` `jd` | `signals:write` | `practice.use` | `get_jd_analysis`: `qbank.Service.Analyses` / `qbank.Service.Analysis` — JD readiness, coverage, gaps, mapped questions |
| `get` `notebook` | `signals:write` | `practice.use` | `get_notebook`: `knowledge.Service.Notebook` — every point in one read, subject → concept → [r, label, status] |
| `get` `revisions_due` | `signals:write` | `content.srs` | `get_due_revisions`: `{mistake_cards, path_items, total, next_offset}` from `srs.Repo.GetDueCardsBySource` and `paths.Repo.DueRevisions`, one `limit` (1-100, default 20) / `offset` window over mistake cards then path items; optional `path_id` |
| `get` `mistakes` | `signals:write` | `practice.use` | `get_mistake_history`: `mistakes.Repo.List` — newest first, optional category/context_tag/topic_tag filter; `summary=true` returns `mistakes.Repo.Summary` (per-category counts and trend) instead; `point_ref` narrows to one knowledge point, `compact=true` returns short rows; paged `{items, next_offset}` with `limit` (1-100, default 20) and `offset` |
| `get` `courses` | `courses:read` | any active member | `list_my_courses`: `courses.Repo.GetMyEnrollments` |
| `get` `lesson` | `courses:read` | any active member | `get_lesson`: `courses.Service.GetModuleContent` |
| `get` `lesson_note` | `notes:write` | any active member | `get_my_lesson_note`: `courses.Service.GetMyLessonNote` |
| `get` `next_topic` | `courses:read` | any active member | `get_next_topic`: `courses.Service.GetNextTopic` — continue the latest started, unfinished course, else an enrolled course not yet opened, else the best-ranked new course (interests, difficulty step, rating); optional `skip_course_ids` |
| `get` `paths` | `paths:manage` | `content.paths` | `list_paths`: `paths.Repo.ListUserPaths` — the connection's tab bar (owned + subscribed), with per-path solved counts; `public=true` returns `paths.Repo.ListPublicPaths`, the system-seeded catalog (Striver's A2Z, NeetCode 150, Blind 75, Grind 169) |
| `get` `path_preview` | `paths:manage` | `content.paths` | `get_path_preview`: `paths.Repo.GetPathPreview` — metadata by slug, plus whether the connection already tracks it |
| `get` `path_items` | `paths:manage` | `content.paths` | `get_path_items`: `paths.Repo.GetPathBySlug` + `UserHasAccess` + `ListItemsWithProgress` — same access check `GetPathItems` enforces |
| `get` `today` | `paths:manage` | `content.paths` | `get_today_plan`: `paths.TodayPlan` — today's items and carried-over items per tracked day-by-day path, in the user's timezone |
| `get` `buddies` | `paths:manage` | `content.paths` | `get_buddy_progress`: `paths.Buddies.Progress` — accepted study buddies' progress on one path; notes only if that buddy opted in |
| `get` `path_settings` | `paths:manage` | `content.paths` | `get_path_settings`: `paths.Repo.GetPathSettings` — the connection's per-path revision schedule (`revision_intervals`) |
| `get` `calendar` | `calendar:manage` | any active member | `list_calendar_events`: `calendar.Service.ListRange` |
| `get` `timeline` | `calendar:manage` | any active member | `get_timeline`: `timeline.Service.Get` — compact feed (default last 7 / next 14 days, hard cap 1,200 tokens, `truncated` flag): calendar events with `kind`/`status`/`company`/`round`, due revisions, recent notebook sections and concept attempts, oldest first; optional `from`, `to`, `kind`. Same data as `GET /api/timeline` |
| `get` `journal` | `journal:manage` | `content.entries` | `list_journal_entries`: `journal.Repo.ListEntries` — the connection's own learning journal, newest day first, optional category/search filter; `similar_title` instead runs `FindSimilarEntries` to check for a near-duplicate before logging |
| `get` `habits` | `habits:manage` | any active member | `list_habits`: `habit.Service.MonthView` — the connection's own habits plus every completion for one month, `month` defaults to the current one |
| `get` `prep_plan` | `interview_prep:manage` | `practice.use` | `get_interview_prep_plan`: `interviewprep.Service.ListPlans` (no `plan_id`), `GetPlan` (plan + rounds, but not a conceptual/behavioral round's question text, see the `round` action) or `GetReport` (`report=true`, readiness report) |
| `get` `prep_round` | `interview_prep:manage` | `practice.use` | `get_interview_prep_round`: `interviewprep.Service.GetRoundSession` → `practice.Service.GetSession` — every plan's round 1 (conceptual or behavioral) is a practice session; this is the only way to read its actual question text/answers/AI feedback, since the `plan` action only returns the opaque `practice_session_id` |
| `get` `wiki_spaces` | `wiki:read` | `content.wiki` or project-workspace member | `get_wiki_space`: `wiki.Service.ListSpaces` (no `slug`) or `GetSpace` (with `slug` — metadata plus the nested page tree, titles/slugs only) |
| `get` `wiki_search` | `wiki:read` | `content.wiki` or project-workspace member | `search_wiki`: `wiki.Service.Search` — full-text over published pages, optional space filter|
| `get` `wiki_page` | `wiki:read` | `content.wiki` or project-workspace member | `get_wiki_page`: `wiki.Service.GetPageOKF` — the page as an OKF markdown document |
| `get` `wiki_graph` | `wiki:read` | `content.wiki` or project-workspace member | `get_wiki_knowledge_graph`: `wiki.Service.GetSpace` + `GetPageOKF` per page — nodes are pages, edges are in-space markdown links |
| `apply` `attempt` | `signals:write` | `practice.use` | `record_question_attempt`: `qbank.Service.Attempt` — Claude's score (required); written to concept_attempts in the same transaction via `knowledge.Service.RecordTx` |
| `apply` `question` | `signals:write` | `practice.use` | `save_question`: `qbank.Service.Save` (deduped by fingerprint + trigram title match; a match is enriched, not duplicated; a new one is linked to a knowledge point via `knowledge.Service.LinkPoint`) or `qbank.Service.Update` with question_id |
| `apply` `analyze_jd` | `signals:write` | `practice.use` | `analyze_jd`: `qbank.Service.AnalyzeJD` — maps a JD onto the student's questions, creates only missing ones; 5/day; needs `practice_ai` |
| `apply` `organize` | `signals:write` | `practice.use` | `organize_notebook`: `knowledge.Service.Organize` — move or relabel up to 500 points in one transaction; history, schedule and questions follow |
| `apply` `knowledge` | `signals:write` | `content.srs` | `record_knowledge`: `knowledge.Service.RecordBatch` — up to 20 `{c,label,outcome,level,...}` items per call, idempotent on `idem_key` (`undo=true` reverts), 30 calls/min per user, 5,000 new points/day. Optional `concept`, `subject`, `sections[{kind,title,body}]` (up to 10, `kind` explanation/example/gotcha/qa/problem/session) go to `knowledge.Service.AddSections`: the concept is snapped to the learner's existing one (trigram, 0.6), only sections whose body is new are inserted in one transaction into `concept_sections` (exact and near-duplicate bodies are skipped) and `sections:{c,subject,covered,added,skipped_duplicates}` comes back; sections are not undone by `undo`. `get_learning_context` with `topic` returns `topic:{c,sec,lm}` (section titles and last live miss) so the client writes only the delta; `apply` only: `done:[{topic_tag,path_id}]` on the op also marks those path items done (through `update_problem_progress`, so the paths scope and permission apply; `undo` does not reopen them); gated by the `knowledge_memory` feature flag |
| `apply` `learner` | `signals:write` | `content.srs` | `save_learner_notes`: `knowledge.Service.SetLearnerNotes` — replaces the learner's notes (max 8, 160 characters each) in `user_learning_patterns.notes`; the patterns job never touches them. `get_learning_context` returns them as `learner.notes` beside `learner.behavior` and rule-derived `learner.insights` (`knowledge.Service.Learner`, measured live over 28 days from `concept_attempts`: `active_days`, `peak_hour`, `avg_session_min`, `hit_rate`, `hit_rate_7d`, `top_err`); `GET /api/knowledge/learner` returns the same for the My learning "How you learn" card; `get_learning_context` also returns `today_plan` (the followed paths' day items with `section`) so a session resumes where the path left off; gated by the `knowledge_memory` feature flag |
| `apply` `mistake` | `signals:write` | `practice.use` | `log_mistake`: `mistakes.Service.LogMistakes` — one call logs up to 20 mistakes atomically (`mistakes[]`), each `category` snapped to the learner's existing label (`mistakes.SnapCategory`: case/punctuation, trigram, or a one-word label inside the other, so `Grammar`/`English grammar` become `grammar`; the `mistakes.labels_backfill` job merges old rows once), optional `topic_tag` links them to a path item (revert: `mistakes.Repo.Delete` per created id) |
| `apply` `link_concept` | `signals:write` | any active member | `link_concept`: `knowledge.Service.LinkConcept`: links a module, question, annotation or path item (`ref_type`, `ref_id`) to a concept (snapped onto an existing one); idempotent |
| `apply` `revision_result` | `signals:write` | `content.srs` | `mark_revision_result`: `srs.ReviewCard` — SM-2 reschedule from a correct/wrong flag |
| `apply` `problem_progress` | `paths:manage` | `content.paths` | `update_problem_progress`: `paths.Repo.PatchProgress` — the one progress tool: optional `status`, `notes_markdown`, `revision_at`, `reviewed`(+`reviewed_at`), `starred` in one transaction, keyed by `topic_tag`, shared across every path containing it; `path_id` resolves the revision schedule when marking `done` |
| `apply` `lesson_note` | `notes:write` | any active member | `save_my_lesson_note`: `courses.Service.SaveLessonNote` (source="ai") |
| `apply` `understanding` | `signals:write` | any active member | `log_understanding`: `courses.Service.LogUnderstanding` → `lesson_reflections` (source="ai") |
| `apply` `path_create` | `paths:manage` | `content.paths` | `create_path`: `paths.Repo.CreatePathUnique` — if one of the caller's own paths has a title with pg_trgm similarity >= 0.6, nothing is created: the result is that path with `created=false` and `similar_paths`, and the AI should use `save_path_items` / `save_path` `update`; `force_new=true` overrides (see "Duplicate detection"). A blocked call is not revertible |
| `apply` `path_update` | `paths:manage` | `content.paths` | `update_path`: `paths.Repo.UpdatePath` — ownership checked via `IsOwner` first, same as the HTTP handler |
| `apply` `path_combine` | `paths:manage` | `content.paths` | `combine_paths`: `paths.Repo.CombinePaths` — every source path id is access-checked first; the new path is a snapshot, not linked back to its sources |
| `apply` `path_subscribe` | `paths:manage` | `content.paths` | `set_path_subscription`: `paths.Repo.Subscribe` / `Unsubscribe` per the `subscribed` flag; revert restores the prior state |
| `apply` `path_settings` | `paths:manage` | `content.paths` | `update_path_settings`: `paths.Repo.UpsertPathSettings` |
| `apply` `path_items_add` | `paths:manage` | `content.paths` | `add_path_items`: duplicate check (see "Duplicate detection"), then `paths.Repo.AddItems`; a duplicate fails the call and adds nothing unless `allow_duplicate=true` |
| `apply` `path_items_update` | `paths:manage` | `content.paths` | `update_path_items`: `paths.Repo.UpdateItems` |
| `apply` `calendar_event` | `calendar:manage` | any active member | `save_calendar_event`: `calendar.Service.CreateEvent` (no `event_id`) or `GetEvent` + `UpdateEvent` (with `event_id`; merges patch onto the current row — a bare partial struct would silently wipe `batch_id`/`course_id`/`entity_type` etc., since `Repo.Update` overwrites every column it touches) |
| `apply` `journal` | `journal:manage` | `content.entries` | `save_journal_entry`: `journal.Repo.CreateEntry` (no `entry_id`; revert deletes it) or `UpdateEntry` (with `entry_id`; revert restores the before-state), then, on create, `FindSimilarEntries` — the response's `similar_entries` surfaces a likely-duplicate topic without blocking or merging the new entry; `related` lists look-alikes elsewhere, each with `match` (see "Duplicate detection") |
| `apply` `study_day` | `journal:manage` | `content.entries` | `log_study_day`: `journal.Repo.FindPathDayEntry` + create/append — one study-log entry per path day, linked by `path_id` |
| `apply` `habit` | `habits:manage` | any active member | `save_habit`: `habit.Service.Create` (no `habit_id`; revert deletes it) or `Get` + `Update` (with `habit_id`; color/icon/tags only, the only attributes changeable after creation; revert restores them) |
| `apply` `habit_check` | `habits:manage` | any active member | `set_habit_completion`: `habit.Service.SetCompletion` — checks off one period, capped at `target_count` for an "any N times a week" habit |
| `apply` `prep_answer` | `interview_prep:manage` | `practice.use` | `submit_interview_prep_round_answer`: `interviewprep.Service.SubmitRoundAnswer` → `practice.Service.SubmitAnswer` |
| `apply` `prep_code` | `interview_prep:manage` | `practice.use` | `submit_interview_prep_coding_item`: `interviewprep.Service.SubmitCodingItem` — round 2 (technical targeted plans only) |
| `delete` `calendar_event` | `calendar:manage` | any active member | `delete_calendar_event`: `calendar.Service.DeleteEvent` |
| `delete` `journal_entry` | `journal:manage` | `content.entries` | `delete_journal_entry`: `journal.Repo.DeleteEntry` |
| `delete` `habit` | `habits:manage` | any active member | `delete_habit`: `habit.Service.Delete` |
| `delete` `habit_check` | `habits:manage` | any active member | `clear_habit_completion`: `habit.Service.ClearCompletion` |
| `delete` `path` | `paths:manage` | `content.paths` | `delete_path`: `paths.Repo.DeletePath` — cascades to the path's items and every subscriber's `user_paths` row |
| `delete` `path_items` | `paths:manage` | `content.paths` | `delete_path_items`: `paths.Repo.DeleteItems` |

### Permission gate (RBAC)

A scope is what the student granted the client; it never widens what the
student's role allows. Every tool also declares `Permission` next to its
registration in `internal/mcpconnect/tools.go` — the same permission code
that gates its REST equivalent — and one gate (`Router.toolPermitted`) runs
for both `tools/call` and `tools/list`:

1. The caller must still be an active member of the token's org
   (`org_members.status = 'active'`); otherwise every call fails with
   "not an active member of this org".
2. Their effective permissions in that org come from `authz.Service.GetEffectivePermissions`
   (the `effective_permissions` view, Redis-cached), once per request.
3. `tools/call` on a tool whose code they lack returns a tool error
   (`isError: true`, "your role in this organization does not allow this tool")
   before any handler, before-state capture, or action-log write.
4. `tools/list` returns only tools whose scope the connection holds **and**
   whose permission the caller passes, so the model is never offered a tool
   that would always fail.

| Tools (by scope) | Permission | REST equivalent gate |
|---|---|---|
| `courses:read`, `notes:write`, `apply` `understanding` | any active member | learner course routes (`/api/enrollments/me`, `/api/modules/{id}`, notes, reflection) have no code |
| `calendar:manage` | any active member | `/api/calendar/events` and `/api/timeline` have no code |
| `habits:manage` | any active member | `/api/habits` has no code |
| `log_mistake`, `get_mistake_history` | `practice.use` | `/api/mistakes*` |
| `get_due_revisions`, `mark_revision_result` | `content.srs` | `/api/srs/*` |
| `interview_prep:manage` | `practice.use` | `/api/interview-prep*` |
| `paths:manage` | `content.paths` | `/api/paths*`, `/api/user/paths`, `/api/progress/*` |
| `journal:manage` | `content.entries` | `/api/entries*` |
| `record_knowledge` | `content.srs` | `/api/srs/*`; also hidden from `tools/list` and refused when the `knowledge_memory` flag is off (on by default; an org can switch it off) |
| `wiki:read` | `content.wiki`, or membership of any project workspace in the org | `requireWikiOrProjectAccess` (shared `wiki.IsProjectMember`); the per-space ACL still applies inside each tool |

"Any active member" tools use the `permActiveMember` sentinel; an empty
`Permission` is a registration bug and is denied, and
`TestToolPermissionsAreLiveCodes` fails on a code missing from `permissions`.
So after migration 010 a `tenant_admin` without the `member` role sees no
journal, paths, SRS, mistake or interview-prep tools, the same as the REST
API. The org's `ai_connector` setting is still checked first, in `requireMCPAuth`. No other
feature flag gates these REST routes server-side, so none gates the tools.
Tests: `internal/mcpconnect/permissions_db_test.go`.

### `interview_prep:manage` — one combined scope, no revert on generation

Every interview-prep tool shares one scope rather than splitting read/write, mirroring `calendar:manage` — every call is already scoped to the connection's own plans. New plans can no longer be created (in the app or through MCP): question practice moved to My learning, where Claude drives it on the student's own subscription. The two submit tools have no `Revert`: they have already run AI grading (and, for coding items, executed the code) by the time they return, so there's no meaningful undo for the stored answer alone.

### `paths:manage` — the problem-path tracker, one scope like `calendar:manage`

Covers `internal/paths` end to end: browsing/creating/combining paths, adding/editing/removing items, subscribe/unsubscribe, spaced-repetition settings, and cross-path problem progress (status, revision date, notes, star) keyed by `topic_tag` — see `docs/paths.md`. One combined scope rather than a read/write split, same reasoning as `calendar:manage`/`interview_prep:manage`: every tool is already scoped to the connection's own paths (owned or subscribed) and the connection's own `user_topics` rows, enforced the same way the HTTP handlers do (`paths.Repo.IsOwner`/`UserHasAccess` before any write or cross-path read). `POST /api/paths/import/excel` has no MCP tool — it's a multipart `.xlsx` upload with no sensible JSON-RPC shape; a student importing a spreadpath still does that step in the web app, then the connected AI can pick up from `add_path_items` onward. Most paths mutations have no `Revert`: `paths.Repo` has no get-by-id/get-by-topic_tag read to snapshot a prior name, item field, progress state, or settings from (unlike `courses`/`calendar`, which expose one), so the exceptions are `create_path`, `combine_paths`, `add_path_items` (reverting a create deletes the rows it made), `update_path_items` (re-applies the logged item fields) and `delete_path_items` (re-adds the items under their original `topic_tag`, so progress and notes reattach). Path items are edited in batches of 1 to 100, all-or-nothing in one transaction; there is no reorder.

### `journal:manage` — the personal learning journal, one scope like `paths:manage`

Covers `internal/entries` end to end: list/create/update/delete entries in the connection's own day-by-day learning log, plus `list_journal_entries(similar_title=…)` for checking before logging a near-duplicate — see `docs/learning-journal.md`. One combined scope, same reasoning as `paths:manage`: every tool is already scoped to the connection's own `user_id` (ownership is baked into `journal.Repo`'s `WHERE id = $1 AND user_id = $2`, not a separate check). Unlike paths, every mutation gets a full `Revert` — `journal.Repo.GetEntry` exists from day one (a single-column ownership check needs no join-table lookup the way paths' does), and a reverted `delete_journal_entry` is safe to recreate since nothing else in the schema references a journal entry by id. v1 has no bespoke AI endpoint of its own — no auto-structuring, gap-detection, or "needs review" nudges — a connected client's own reasoning over `list_journal_entries`/`find_similar_journal_entries` is the only "AI" in this feature.

### `habits:manage` — the habit tracker, one scope like `journal:manage`

Covers `internal/habit` end to end: list/save/delete habits and check/clear their period completions — see `docs/overview.md`'s feature list; there's no standalone habits doc. One combined scope, same reasoning as `journal:manage`/`paths:manage`: every tool is already scoped to the connection's own `user_id`. `save_habit`/`delete_habit` get a full `Revert` via `habit.Service.Get`. `set_habit_completion`/`clear_habit_completion` revert by restoring the period's prior completion (`habit.Service.RestoreCompletion`).

## Database Schema

Introduced by migration `015_add_lesson_notes_and_mcp_connections.sql` (now folded into `001_baseline.sql` — all migrations were squashed 2026-10-09):

```sql
lesson_notes (id, org_id, user_id, module_id, content, source, created_at, updated_at)
  UNIQUE (user_id, module_id) -- one overlay per user per module, upserted

lesson_reflections.source  -- added column: 'manual' | 'ai'

mcp_clients (client_id, client_name, redirect_uris, created_at)
mcp_connections (id, org_id, user_id, client_id, scopes, refresh_token_hash,
                  refresh_token_expires_at, status, last_used_at, created_at, revoked_at)
  UNIQUE (user_id, client_id)
mcp_access_tokens (id, connection_id, token_hash, expires_at, created_at)
mcp_auth_codes (code, client_id, org_id, user_id, scopes, code_challenge,
                redirect_uri, expires_at)
```

Access and refresh tokens are stored **hashed** (SHA-256, compare-only),
mirroring the existing login `refresh_tokens` table — never encrypted-and-
reversible, since nothing ever needs to recover the raw token server-side.

## API Endpoints

| Method | Path | Auth | Purpose |
|---|---|---|---|
| GET | `/.well-known/oauth-authorization-server` | none | RFC 8414 discovery |
| GET | `/.well-known/oauth-protected-resource` | none | RFC 9728 discovery |
| POST | `/oauth/register` | none | Dynamic Client Registration |
| GET | `/oauth/authorize` | none (hands off to session-protected frontend) | Authorization redirect entry point |
| GET | `/oauth/authorize/details` | session | Consent screen data (client name, scopes) |
| POST | `/oauth/authorize/approve` | session + CSRF | Mint auth code, return client's redirect URL |
| POST | `/oauth/authorize/deny` | session + CSRF | Return client's redirect URL with `error=access_denied` |
| POST | `/oauth/token` | PKCE / refresh token (form-encoded, RFC 6749) | Code/refresh → access + refresh token |
| POST | `/mcp` | Bearer access token | JSON-RPC tool calls |
| POST | `/mcp/public` | none (read-only, public roadmaps only, own rate limit) | `list_public_subjects`, `get_public_subject`, `get_public_stats`, `suggest_next`. See [public-path-presence-plan.md](public-path-presence-plan.md) |
| GET | `/api/mcp-connections` | session | List my active connections |
| POST | `/api/mcp-connections/revoke` | session + CSRF | Revoke one or more of my connections (`{"ids": [...]}`, max 100) |
| GET / PUT | `/api/modules/{moduleID}/notes(/me)` | session | Manual (non-AI) lesson-notes read/write, same overlay the `save_my_lesson_note` tool writes |

## Frontend

- `Settings → Integrations` (`app/(app)/settings/integrations/page.tsx`): the
  connector URL to paste into a client, plus a list of active connections
  with a Disconnect action — same list/revoke shape as the Passkeys page.
- `app/(app)/settings/integrations/authorize/page.tsx`: the consent screen
  the OAuth redirect lands on. Protected by the existing `/settings/*` edge
  middleware, so an unauthenticated visitor is bounced through `/login?next=`
  and back automatically.
- Lesson page: a "My notes" side panel (`components/courses/lesson-notes.tsx`)
  — a `<Path>`, separate from the existing "Reflect" box. The lesson content
  underneath is always visible; closing the panel is "view original."

## Security

- PKCE mandatory (`S256` only), refresh tokens rotate on every use, every
  query is scoped by the token's resolved `user_id`/`org_id` — never a
  client-supplied id.
- `redirect_uri` is validated against the client's registration at every step
  (`/oauth/authorize`, `/oauth/authorize/approve`, `/oauth/token`) before it
  is ever redirected to, closing the open-redirect risk an unchecked
  client-supplied URL would otherwise create.
- Protocol-facing responses (discovery, register, authorize, token, `/mcp`)
  return bare JSON — never MindForge's usual `{"data": ...}` app envelope,
  which a real OAuth/MCP client would not know to unwrap.


---

## Duplicate detection

`add_path_items` and `save_journal_entry` (on create) compare what the AI is writing against the student's own path items, enrolled-course lessons and journal entries (`internal/mcpconnect/related.go`). Each source is read only when the connection holds its scope, and every query starts from the caller's own rows.

- Always: pg_trgm title similarity (`> 0.3`), reported as `match: "related"`.
- With `EMBED_BASE_URL` set: the title plus the first 500 characters of the body are embedded and compared by cosine in Go. A hit is `duplicate` at cosine >= `EMBED_DUP_THRESHOLD`, or at title similarity >= 0.6 with cosine >= `EMBED_RELATED_THRESHOLD`; it is `related` at cosine >= `EMBED_RELATED_THRESHOLD`.
- `add_path_items` checks before writing: a `duplicate` fails the call and adds nothing unless `allow_duplicate=true`; `related` hits come back as warnings. `save_journal_entry` never blocks; its `related` hits carry `match`.
- `create_path` and `POST /api/paths` share `paths.Repo.CreatePathUnique`: a title with trigram similarity >= 0.6 to a path the caller owns returns that path (`created=false`, HTTP 200) plus `similar_paths` instead of inserting; `force_new` skips the check (the web form always sends it). The slug's random suffix means slug uniqueness never catches repeats. `scripts/similar-paths-report.sql` lists existing near-duplicate pairs (title similarity or shared item titles) read-only, for merging by hand.
- Vectors are cached in `content_embeddings` (`real[]`, no pgvector), keyed by source and model, and refreshed lazily when the content hash changes: up to 100 rows per call, over the caller's newest 2000 rows.
- An embedder error or timeout falls back to the trigram result; it never fails the tool.

## Privacy, retention and token hygiene

- Connecting and revoking a connection write `mcp_connected` / `mcp_revoked` to the `auth_events` trail.
- The MCP action log (`audit_logs`: full tool arguments, which reverts read, and before/after text) records read-only operations (every op of the `ReadOnly` specs `get_learning_context` and `get`, `isReadOnlyOp`) with their arguments only, never the payload they returned, and `ListMyActionLog` drops `after_state` from older read-only rows so they never show a result payload. The activity page (`/settings/integrations/activity`) shows changed fields as a Field/Before/After table (`lib/settings/action-log-changes.ts`: ids and timestamps hidden, Go zero times and empty values treated as unset) and shows Revert only on a revertible, not yet reverted entry. It is purged after `RETENTION_MCP_ACTION_DAYS` (default 180); expired auth codes and access tokens are purged once past `expires_at`.
- `content_embeddings` rows whose path item, lesson or journal entry is gone are deleted by the same `retention.purge` job. Titles and body snippets are sent to the configured embedding endpoint.
- Refresh tokens rotate on every use; presenting a rotated-out token again means it leaked and revokes the connection (migration 058, `previous_refresh_token_hash`).
- `/oauth/register` is rate-limited per IP (`OAUTH_REGISTER_RATE_LIMIT_*`, default 10/h); `/oauth/*` and `/mcp` share the public per-IP budget (`PUBLIC_RATE_LIMIT_*`).
- Account erasure deletes the user's connections and action history. MCP connection rows are excluded from the data export because they hold token hashes.
