# Paths: authoring user lists (shipped, partly deferred)

Status: list-based authoring is built on `feat/paths-authoring`. Companion: [paths-social-flow-plan.md](paths-social-flow-plan.md).

| Area | State |
|---|---|
| List authoring (day offset, cue, minutes), per-item progress, start date, fork, AI roadmap hardening | Built |
| Versions / revisions / diff / adoption | Deferred (not built, not planned in this shape) |
| Fixed-date schedule mode | Deferred |
| Social cohorts, moderation | Deferred (see social plan) |
| Reminders | In progress, built separately (new migration 018) |

## Goal
A user creates their own list (e.g. "Learn English": Day 1 do X, Day 2 do Y) and checks items off like any other list. Others can fork it.

## Research basis
If-then implementation intentions improve goal attainment (d ≈ 0.65; [Gollwitzer & Sheeran](https://kops.uni-konstanz.de/handle/123456789/69905)), so each item gets a when/cue. Missed days do not reset habits ([Lally](https://bps.org.uk/research-digest/how-form-habit)), so overdue items roll forward and are never marked failed.

## What was built
- **Items**: `path_items` gained `day_offset` (0-1095), `cue_text` (max 200) and `estimated_minutes`. Migration `017_path_item_schedule.sql`.
- **Own progress**: every item gets its own UUID as `topic_tag` (`AddItem`, combine, fork), so the same title in two lists never shares progress in `user_problem_progress (user_id, topic_tag)`.
- **Start date**: `user_paths.started_on` (backfilled from `added_at`); `PATCH /api/paths/{id}/start` sets it. Item due date = `started_on + day_offset`; relative mode only.
- **Fork**: `POST /api/paths/{id}/fork` copies a viewable list (structure only, fresh item tags, starts today in the caller's timezone). The copy records `paths.forked_from`; forking again returns the caller's existing copy (200, new copy is 201), serialised by an advisory lock. A roadmap fork still goes through `Service.Fork`.
- **Partial updates**: `Patch[T]` (`internal/paths/patch.go`) separates absent (leave), `null` (clear) and value, so a PATCH can clear `day_offset`, `cue_text` and `estimated_minutes`.
- **Deleting an item deletes its progress.** There is no archive and no `archived_at`; with one tag per item nothing else shares that progress.
- **Check-off** reuses the debounced bulk sync (rules 6, 11).
- Inputs validated at the boundary (`item_validation_test.go`); owner-only writes; permission codes only.

## AI roadmap hardening
- Generation start is idempotent (`middleware.Idempotency`) so a double submit never burns a second generation.
- `startGeneration` takes a per-user `pg_try_advisory_xact_lock`, checks the daily cap and inserts the generating roadmap in one transaction, then enqueues after commit; an enqueue failure marks the roadmap failed.
- Stale sweep (`RoadmapStaleSweepHandler`): roadmaps stuck in `generating` past 15 minutes are failed so the shell never spins forever.
- Permanent failures: after an AI call is paid for or can never succeed, the job fails with `jobs.Permanent` and the reason is recorded on the roadmap; the user retries via Regenerate.

## Deferred
- **Versions, diff, adoption**: dropped for now. Owner edits apply live to the list; forks are the way to diverge.
- **Fixed-date mode**, **unscheduled templates** ("30-day habit" starters).
- **Reminders**: Day-N reminders at the cue time via `Notify()`; in progress separately.
- Social cohorts and moderation: see the social plan.
