# Ponytail debt ledger

Harvested 2026-10-25 from every `ponytail:` comment (`grep -rnE '(#|//|--) ?ponytail:'`).
61 markers, 35 with no upgrade trigger. Each row: what was simplified · ceiling · upgrade, then the action taken.

Actions:
- **upgrade**: the named upgrade is implemented and the marker removed.
- **intent**: not a shortcut, a deliberate permanent design choice; `ponytail:` prefix dropped, comment kept.
- **fixed**: stale or wrong comment corrected.

Status: `[ ]` open · `[x]` done.

## backend/internal/calendar
- [ ] `invite.go:127` cross-org invitee gets an attendee row but can't open the event · org-scoped calendar API · no trigger. **upgrade**: attendee can read the event they accepted.

## backend/internal/courses
- [ ] `repo.go:958` extra `SELECT org_id` before upserting a review · none · no trigger. **upgrade**: fold into the INSERT.
- [ ] `repo.go:1259` module with no knowledge_check gets a fake zero-UUID attempt · none · no trigger. **upgrade**: return a typed error instead of a fabricated row.
- [ ] `repo_analytics.go:178` `LessonStats` unpaginated · tens to hundreds of lessons · page it if that grows. **upgrade**: paginate.
- [ ] `repo_analytics.go:333` enrollment trend days cut at UTC · per-org zones · add a tz param. **upgrade**: tz param.
- [ ] `service_test.go:8` stays pure-Go on purpose · **intent**.

## backend/internal/diary
- [ ] `service.go:203` re-analysis dedup is exact case-insensitive match · rephrased sentences slip through. **upgrade**: fuzzy (trigram) match.
- [ ] `service.go:328` habit match is substring · too strict/loose. **upgrade**: trigram similarity like journal.

## backend/internal/features
- [ ] `middleware.go:31` full feature config resolved per request · hot gated routes. **upgrade**: cache per (user, org) with invalidation.

## backend/internal/gitlab
- [ ] `service_ai_review.go:22` flat 16k char diff cap · truncation. **upgrade**: token-aware budget.

## backend/internal/interviewprep
- [ ] `models.go:80` `PracticeSessionID` stores `assessment_attempt_id` · no trigger. **upgrade**: rename field.
- [ ] `repo.go:68` column `practice_session_id` misnamed · rename deferred. **upgrade**: rename migration.

## backend/internal/jobs
- [ ] `registry.go:46` count + claim not atomic · cap overshoot by #workers. **upgrade**: advisory lock per handler.

## backend/internal/journal
- [ ] `repo.go:144` similar entries = title-only trigram · misses semantic matches. **upgrade**: embedding similarity over content.

## backend/internal/labs
- [ ] `models.go:87` one CPU-abuse threshold for all image profiles · multi-core profiles. **upgrade**: per-profile limits.

## backend/internal/leetcode
- [ ] `service.go:24` one sequential 300-account batch/hour · ~1,800 linked accounts. **upgrade**: fan out one job per account.

## backend/internal/library
- [ ] `service.go:218` `allowed_images` not re-checked at placement · error only at session start. **upgrade**: check at placement.

## backend/internal/mcpconnect
- [ ] `tools.go:796` no Revert, plan cap + AI cost · **intent**.
- [ ] `tools.go:850` no Revert, AI grading already ran · **intent**.
- [ ] `tools.go:894` no Revert, code already executed · **intent**.
- [ ] `tools.go:955` no Revert, attempts are never deleted · **intent**.
- [ ] `tools.go:1072` no Revert, AI feedback already billed · **intent**.
- [ ] `tools.go:1120` no Revert, AI reply already generated · **intent**.
- [ ] `tools.go:1238` `update_path` no Revert · no get-path read (stale: `GetPath` exists). **upgrade**: BeforeState + Revert.
- [ ] `tools.go:1264` `delete_path` no Revert · cascade delete. **upgrade**: snapshot path + items + user_paths, restore with ids.
- [ ] `tools.go:1440` `delete_path_item` no Revert · new topic_tag on re-add. **upgrade**: re-add with the original topic_tag.
- [ ] `tools.go:1472` `subscribe_to_path` no Revert · idempotent subscribe. **upgrade**: snapshot prior subscription, unsubscribe only if it was new.
- [ ] `tools.go:1594` `update_problem_progress` no Revert · no by-topic_tag read. **upgrade**: `GetProgress` + `RestoreProgress`.
- [ ] `tools.go:1633` `mark_problem_reviewed` no Revert · **upgrade**: `UndoLastReview` guarded on review count.
- [ ] `tools.go:1669` `update_problem_revision` no Revert · **upgrade**: `RestoreProgress`.
- [ ] `tools.go:1697` `update_problem_notes` no Revert · **upgrade**: restore prior notes.
- [ ] `tools.go:1736` `toggle_problem_starred` no Revert · **upgrade**: restore prior flag.
- [ ] `tools.go:2114` `set_habit_completion` no Revert · no by-period read. **upgrade**: `GetCompletion` + `RestoreCompletion`.
- [ ] `tools.go:2145` `clear_habit_completion` no Revert · **upgrade**: same.
- [ ] `tools.go:2308` wiki link graph O(pages × links × pages) · large spaces. **upgrade**: index lookup.
- [ ] `action_log_test.go:8` stays pure-Go on purpose · **intent**.

## backend/internal/presence
- [ ] `rollup.go:173` guest median from buckets, ±12 points · **upgrade**: percent per guest row.

## backend/internal/srs
- [ ] `service_test.go:5` says no DB test infra exists · stale · **fixed**.

## backend/internal/whatnow
- [ ] `service_test.go:5` stays pure-Go on purpose · **intent**.

## backend/internal/wiki
- [ ] `okf.go:270` tables/images/callouts/checklists flatten to text · lossy. **upgrade**: extend the node switch.
- [ ] `service.go:672` link resolution is substring match · false matches. **upgrade**: parse the internal-link URL.

## backend/internal/workspace
- [ ] `github.go:57` unauthenticated GitHub API, 60 req/hr · **upgrade**: token from env.
- [ ] `service_dashboard.go:211` `OverTargetPct` heuristic · **upgrade**: velocity-based projection.
- [ ] `service_dashboard.go:293` cycle time approximated as lead time (plus sibling metrics) · **upgrade**: real first-in_progress query.

## docs
- [ ] `activity.md:56` day grouping defaults to UTC · **upgrade**: pipe `user_profiles.timezone`.

## frontend
- [ ] `app/(app)/batches/[id]/batch-name-context.tsx:5` context to avoid refetch · **intent**.
- [ ] `app/(app)/interview-exp/layout.tsx:1` passthrough layout for revalidatePath · **intent**.
- [ ] `app/(app)/paths/layout.tsx:1` same · **intent**.
- [ ] `app/(app)/workspaces/[id]/bugs/page.tsx:22` untriaged filtered client-side · page size. **upgrade**: `severity=none` backend filter.
- [ ] `components/batches/batch-avatar.tsx:96` hash color fallback · **intent**.
- [ ] `components/diary/diary-calendar.tsx:17` always current month · **upgrade**: month navigation.
- [ ] `components/habits/habit-print-export.tsx:23` `MAX_SCALE = 3` · **upgrade**: derive the cap.
- [ ] `components/highlights/mermaid-diagram.tsx:103` silent drop on bad AI Mermaid · **intent**.
- [ ] `components/labs/lab-fixed-console.tsx:120` one CSS var per edge, last wins · **upgrade**: per-panel stacking.
- [ ] `components/labs/sandbox-terminal-panel.tsx:10` 4-terminal cap · resource limit · **intent**.
- [ ] `components/paths/dismissible-notice.tsx:36` dismissal per-browser · CLAUDE.md rule 12. **upgrade**: on the account, localStorage only for guests.
- [ ] `components/sessions/session-feedback-list.tsx:4` hardcoded role labels · **upgrade**: `resolveTerminology()` with org_type.
- [ ] `components/sessions/slot-picker.tsx:107` fetch on first render · **intent**.
- [ ] `lib/webauthn.ts:41` type cast · **intent**.
- [ ] `lib/webauthn.ts:80` type cast · **intent**.
- [ ] `vendor/notion-table/notion-table.js:445` auto-scroll only on pointer move · **upgrade**: rAF loop.
