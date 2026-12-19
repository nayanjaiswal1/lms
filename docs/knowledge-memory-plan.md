# Knowledge memory plan (no-repeat adaptive learning)

Goal: whatever the user learns, practises or is quizzed on (in the app or through an external AI client over MCP), nothing already known is asked again, partial answers are followed up on the missed points only, fixed mistakes stay fixed in every channel (MCP, practice, revision cards, digest email), and year-old knowledge is re-checked cheaply. No new models, no extra LLM calls, flat token cost as history grows.

## Verified facts about today's code (commit 4e53703d)

| Question | Finding |
|---|---|
| Migrations | `backend/db/migrations/`, latest is `036_content_fingerprint_dedupe`. `content_fingerprint()` exists in SQL: reuse for question fingerprints. |
| `get_learning_context` | `mcpconnect/tools.go:804`, `courses/service.go:391`. No args, no topic scope: all courses, 10 full reflections, today's plan with notes. Unbounded. |
| `get_mistake_history` | `mcpconnect/tools.go:883`, returns up to `MaxListLimit` (200) full entries. |
| Mistakes | `learning_annotations` (`annotation_type='mistake'`, `meta` has category/sub-topic/topic tag), `mistakes/repo.go`. User-scoped. Status computed on read. |
| SRS | `srs_items` (`subject_type` card/problem), `srs.SM2` at `srs/service.go:21` (quality 0-3). Review log in `completions.metadata`. User-scoped. |
| Practice | `practice/service.go:93-96` always serves `banks[0].Questions[:count]`: same questions every time, no per-user exclusion. Grading returns score + gaps (`AIFeedback`). |
| Interview prep | Revision cards only for answers < 70% (`interviewprep/report.go:161`). |
| MCP init | `rpcInitialize` (`mcp_server.go:113`) sends no `instructions`. |
| Digest email | `digest/mistakes.go` groups the last 30 days of mistakes; AI builds "mistake fix" from them. Fixed mistakes still appear. |
| Text similarity | `textsim.Similarity` (Go), pg_trgm already used in `captures/repo.go`. |
| Other helpers | `ratelimit.Limiter`, `privacy.ExportData`, `usertz`, features middleware (tool visibility follows flags). |
| Missing | No interview/goal date on paths (`user_paths`, `paths/repo.go:1098`). |

## Decisions

1. **User-scoped.** Knowledge follows the person across orgs (same as mistakes and SRS). `org_id` stored for audit only; org admins get no view.
2. **"Taught" never counts toward mastery.** Sets level 0 and schedules a recall check in 1 day.
3. **Repeat in `vet_questions`: warn, not reject.** Returns `{rep, last, lvl_next}`; a recorded repeat is counted.
4. **Unit = key point under a concept**, not the whole question. Labels are named by the AI client and snapped to existing labels by trigram similarity (>= 0.6, same concept). No server LLM.
5. **Server decides what to ask.** The AI gets a small session plan, never the history.
6. **Attempts set the topic status too.** After every recorded attempt, `topics.SyncFromPoints` sets `user_topics.status` from the concept's points (stuck > gap > all mastered > all done → known > learning; a done topic is not pulled back to learning). Paths and the notebook show that one status (`docs/paths-notebook-merge-plan.md`).

## Rules (pure Go, `knowledge/rules.go`)

- Quality from score: < 40 -> 0, < 70 -> 1, < 90 -> 2, else 3 (70 matches `report.go`).
- Level ladder per point: recall -> explain -> apply -> debug -> tradeoff (0-4). Quality >= 2 up one, 1 stay, 0 down one (min 0).
- Re-asked point: new wording (new `q_fp`) and level + 1.
- Spacing: `srs.SM2` on a `point` SRS item. Interval grows on success, shrinks on failure.
- Status: `new`, `learning`, `gap`, `stuck` (3rd consecutive miss), `taught`, `fixed`, `mastered` (level >= 4, >= 2 hits from different sessions, interval >= 21d), `known`, `suppressed`. Mastery is never permanent: overdue x lapse drops it to `learning` without resetting level.
- **Fixed** = answered at quality >= 2 at a higher level than the failed attempt, after the last miss. Same-level repeat of the old answer stays open. A later miss reopens and restarts the streak.
- Source weight: in-app graded 1.0, mcp 0.8, self-report 0.5.
- Stuck: re-teach with a different angle at level - 1, never quiz twice in one session.
- Demotivation: after `max_consecutive_fails` (default 2) in a session the next target is an easy win.
- Returning mode (gap since last seen >= `returning_after_days`, default 60): 1-2 canary questions per cluster. Pass: cluster interval = max(current, 30d), skip rest. Fail: drill 2-3 points now, schedule the rest.
- Rank = overdueness x goal weight (grows as `goal_date` nears, x path `importance`) + gap/stuck bonus. Daily review cap default 20.

## Schema (migration `045_knowledge`, + `.down.sql`)

- `concept_attempts` (append-only ledger, source of truth): `id`, `user_id` (FK CASCADE), `org_id` null, `concept_key`, `point_key`, `outcome` (hit/miss/taught/known/reset), `level` 0-4, `quality` 0-3, `source` (mcp/practice/round/coding/revision/mistake/manual/backfill), `conn_id`, `idem_key`, `q_fp`, `err_type` (misconception/forgot/confused/syntax/edge_case/other), `err_sig` varchar(120), `occurred_at` (clamped to [recorded_at-24h, recorded_at]), `recorded_at`, `voided_at`. UNIQUE `(user_id, idem_key, concept_key, point_key)` WHERE idem_key NOT NULL; indexes `(user_id, concept_key, point_key, occurred_at)` and `(user_id, q_fp)`.
- `user_concept_state` (cache, PK `(user_id, concept_key, point_key)`): `label`, `cluster_key`, `ref` (short int per user), `level`, `status`, `miss_streak`, `hits`, `misses`, `last_err_type`, `last_err_sig`, `rollup` varchar(200), `last_seen_at`, `version`, `updated_at`. Indexes `(user_id, status)`, `(user_id, cluster_key)`, GIN trigram on `label`.
- `srs_items`: add subject_type `point` (`ADD CONSTRAINT ... NOT VALID` then `VALIDATE`), partial unique `(user_id, subject_id) WHERE subject_type='point'`.
- `user_paths`: `goal_date date NULL`, `importance smallint DEFAULT 2`.
- `user_profiles.learning` jsonb: `daily_review_cap` 20, `session_targets` 5, `max_consecutive_fails` 2, `returning_after_days` 60. Validate in `profile/repo.go` (rule 12).
- The state table is always rebuilt by `Recompute` from the ledger (advisory lock per user+concept+point, fold sorted by `occurred_at`, skips voided). Undo, merge and backfill use the same function.

## Phases

1. **Schema + rules + tests.** Migration 045, `knowledge/rules.go`, table-driven tests.
2. **Store.** `knowledge/{repo,service}.go`: `Record` (one transaction: snap labels, insert with ON CONFLICT DO NOTHING, `Recompute`), undo, merge. `ponytail:` fold is bounded ~100 rows per point; add checkpoint if exceeded.
3. **Backfill job** (`backend/internal/jobs`, idempotent, 1,000 per user per batch, cursor): mistakes -> `miss` attempts (key `m:<annotation_id>`, same as the live mistake path, concept = slug(category), point = slug(sub_topic), sig = truncated wrong->right). Practice items seed seen fingerprints only; no invented points.
4. **In-app writers** call `knowledge.Record` inside their transaction or right after commit with an idempotency key from the source row id: `practice.SubmitAnswer` (grading prompt also returns `points_hit`/`points_missed` in its existing single call), `interviewprep.SubmitRoundAnswer`/`SubmitCodingItem`, `srs.ReviewCard` (`mark_revision_result`), `mistakes.LogMistakes` (adds `err_type`/`err_sig`).
5. **Question bank** (`practice/service.go:93`): generator tags `{concept, point, level}` in its single cached call; selection excludes the user's seen `q_fp`; exhausted bank -> one level up, generate once, cache.
6. **MCP** (`tools.go`, `mcp_server.go`): rework `get_learning_context`, add `record_knowledge` (tools 53 -> 54), `get_mistake_history` gains `point_ref` drill-down, default limit 20 and `compact=true`. `initialize` sends ~150-word `instructions`; same protocol repeated in both tool descriptions. Update `docs/ai-connector.md` and `frontend/lib/paths/skill-template.ts` (guarded by `tools_doc_test.go`, `skill_template_test.go`).
7. **Channels read one status** (see Fixed-mistake rule): digest, revision reminders, practice, MCP.
8. **Frontend** `frontend/app/(app)/learning/knowledge/page.tsx`: mastery by cluster, gaps, stuck. Per point: Reset, "I already know this" (records `known`, re-checked once after 90d), "Don't ask again" (`suppressed`), edit label / merge. Edits debounced into one batch `PATCH /api/knowledge/points` in one transaction (rule 11). Routes behind `authz.RequirePermission(practice.PermUse)`; nav item has `requiredPermission`. Settings saved on the account.

## MCP I/O

- `record_knowledge` in: `{items:[{c, p, label, outcome:"hit|miss|taught", score?, level, err_type?, sig?, q?}], idem_key, undo?}` (<= 20 items). Out: `{res:[{r, l_next, due, m}]}`. Permission: scope signals + `srs.PermUse`.
- `get_learning_context` in: `{topic?, vet_questions?:[{q,c?,p?}], since?, cursor?}`. Out: `{etag, mode:"normal|returning", t:[...], cl?:[...], vet?:[...], next?}`. Falls back to the old shape (capped) when called with no args and no state.

## Mistake memory and token budget

- **Error signature**: `err_type` + `err_sig` (<= 120 chars, e.g. "said HashMap is ordered; insertion order needs LinkedHashMap") written once by the AI at record time. Only the latest lives in `user_concept_state`; older stay in the ledger.
- **Tiers**: T0 `{r, c, p, l, m}` ~20 tokens (default); T1 adds `e`, `s`, `ru` only for the 3-5 session targets ~60 tokens; T2 ledger rows for one point, paginated, only via `get_mistake_history(point_ref)`.
- **Server-side selection**: due/gap/stuck/rank in SQL with `LIMIT session_targets` on `(user_id, status)` and `srs_items (user_id, due_at)`. Client never filters.
- **Rollups**: on mastery or every 8 attempts, last signatures fold into one `rollup` (<= 200 chars, deterministic concat + dedupe, no LLM). Returning mode uses cluster lines `{k, n_pts, mastered, gaps, last_seen}`, top 8 clusters.
- **Budget**: hard cap 1,200 tokens (bytes/3.5). Drop order: rollups -> signatures of lowest-ranked targets -> clusters beyond 3 -> courses/today_plan detail. `since=<etag>` unchanged -> `{nc:1}` (~5 tokens). Short JSON keys, integer `ref`s, no prose.
- **Cost**: ~450 tokens normal, ~650 returning, ~5 unchanged, identical at 100 / 1,000 / 10,000 points (bounded by LIMIT, O(log N) query).

## Fixed-mistake rule (all channels)

| Status | Digest email | MCP plan | Revision mail |
|---|---|---|---|
| gap, stuck | "fix this" with drill from the point's signature + level | targeted | if due |
| fixed | one line in "fixed this week" (from ledger, no AI call) | normal review schedule | if due |
| mastered | no | only if due | if due |
| suppressed | never | never | never |

- `digest/mistakes.go` `gatherMistakes` reads open gaps/stuck from `user_concept_state` instead of the 30-day timeline, so the AI "mistake fix" is never built on something fixed.
- `learning_annotations` mistakes get a resolved marker when their point is fixed; `mistakes/repo.go` status reads the same state.
- Revision reminder mails use the same due list and daily cap as MCP, so nothing is mailed that the AI already covered today.

## Edge cases

| Case | Handling | Where | Test |
|---|---|---|---|
| Repeated failure | `stuck` at 3rd miss, re-teach at level - 1 | rules | yes |
| Demotivation | easy win after N fails; stuck never asked twice per session | rules.SessionPlan | yes |
| Lenient/harsh grader | source weights; mastery needs >= 2 hits in different sessions | rules.Fold | yes |
| Duplicate record call | idempotency unique index, returns current state | repo | DB test |
| Wrong record | `undo` sets `voided_at`, `Recompute` | service | in Fold test |
| AI ignores protocol | record still works; vet warns; repeat metric | tools.go | no |
| Client lacks `instructions` | protocol also in tool descriptions | tools.go | no |
| Key splintering / synonyms | trigram snap; UI merge rewrites keys in one tx | service | yes (merge) |
| Non-English labels | stored as given; merge fixes the rest | service | no |
| Goal/date change | Rank reads `user_paths` live | rules.Rank | yes |
| Delete path/course | state is user-level, unaffected | n/a | no |
| Delete account | FK cascade; tables added to `ExportData` | `privacy/repo.go` | extend `erasure_db_test` |
| Org switch | user-scoped | n/a | no |
| Two clients at once | advisory lock + order-independent fold | Recompute | DB test |
| Clock skew | `occurred_at` clamp; days via `usertz` | service | in Fold test |
| Guessing | hit at quality <= 1 doesn't raise level; mastery needs level >= 4 | rules | in Fold test |
| Memorised answers | re-ask = new `q_fp` + level up; seen fps excluded | bank, vet | yes |
| Backlog after vacation | daily cap; returning mode; canary | rules | yes |
| Year-old mastered | overdue x lapse -> learning; canary decides | rules.Status | yes |
| Upstream content edited | points are user concepts, not content ids | n/a | no |
| Abuse/size | <= 20 items, label <= 60, sig <= 120, 30 calls/min via `ratelimit`, <= 5,000 new points/user/day | tools.go | no |
| Over token cap | deterministic drop order | `knowledge/context.go` | yes |
| Personal data | question/answer text never stored, only `q_fp` + signature; AI told no names; in export | schema | no |
| AI consent off | in-app writers record score-derived outcome only, no LLM tagging | practice | no |
| Big-table migration | new tables empty; `NOT VALID` constraint; backfill in a job | 045 | no |
| Fixed mistake still mailed | digest reads status table | digest | yes |

## Tests (rule 10; grep existing coverage first)

- `rules_test.go`, table-driven: quality boundaries, level ladder, stuck at 3rd miss, easy-win insertion, fixed vs same-level repeat, mastery threshold and decay, canary pass/fail, daily cap, rank by goal date, token-budget drop order, fold skipping voided rows and clamping skew.
- `knowledge_db_test.go`: idempotent duplicate call, concurrent `Record` consistent state, merge rewriting keys, export/erasure coverage.
- Digest: a fixed point is absent from `Sources.Mistakes`.
- `permissions_db_test.go` case for `record_knowledge`.

## Rollout

Feature flag `knowledge_memory` (existing features middleware; tool visibility follows flags). Ship phases 1-3, then 4-7 behind the flag staff-only for 2 weeks, then everyone. Frontend (8) ships with MCP (6).

## Metrics (`backend/internal/metrics`)

`knowledge_repeat_total{same_level}`, `vet_repeat_warn_total`, `record_total{source}`, `context_tokens` histogram, `stuck_resolved_ratio`. Target: same-level repeats -80% vs first-week baseline, p95 context < 900 tokens.

## Risks

- Point-label quality depends on the AI; merge is a manual fix.
- Grader honesty can be weighted down, never verified.
- Without `goal_date`, ranking is uniform.
- Advisory-lock hash collisions only over-serialize.
- Backfilled history is coarse (concept = practice technology name).

## API (P8) and metrics (P9)

All routes sit behind the `knowledge_memory` flag (404 when off) and `practice.PermUse`; every query is scoped to the caller.

- Points are listed through `GET /api/learning/questions` (every visible point, with its question text when it has one; `state=hidden` lists suppressed ones) and `GET /api/concepts/{key}` (the points of one concept). The old `/api/knowledge/clusters`, `GET /api/knowledge/points` and `/api/concepts/subjects` were removed when Questions and the Notebook merged.
- `PATCH /api/knowledge/points` takes `{"edits":[{concept, point, op, label?, into?}]}` with `op` one of `reset`, `known`, `suppress`, `relabel`, `merge`. Up to 100 edits apply in ONE transaction (all or nothing; an unknown point returns 404) and the touched points come back. The page queues clicks and sends one batch per burst.
- The daily review cap is `learning.daily_review_cap` on `PATCH /api/profile/me` (account level, no new endpoint).
- Metrics: `mindforge_knowledge_repeat_total{same_level}`, `mindforge_vet_repeat_warn_total`, `mindforge_knowledge_record_total{source}`, `mindforge_context_tokens` (histogram), `mindforge_stuck_resolved_ratio` (gauge, cached 1 min).
- The page has no merge control yet; merge is available through the API and the MCP tools.
