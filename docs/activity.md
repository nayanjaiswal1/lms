# Activity

A read-only, day-by-day "what did I do, and when" timeline for a student —
the dashboard's "Recent activity" widget and the full `/activity` page. Built
so a student can revise and track progress: see what module completed when,
and see it the moment an AI client updates their learning through the
[AI Connector (MCP)](ai-connector.md) — a reflection logged via
`save_lesson` (action `understanding`) or a flashcard graded via `mark_revision_result` shows up
here just like anything done in-app.

## Design

No new unified event-log table. Every source below already carries its own
per-user timestamp; `backend/internal/activity` aggregates them at read time
with one `UNION ALL` query, the same pattern `frontend/app/(app)/dashboard/page.tsx`
already uses to merge assessments and calendar events into one sorted
timeline. The one genuine gap was flashcard reviews — `srs_items` only ever
held *current* scheduling state, no history — so the activity-feed schema in `001_baseline.sql`
added `completions`, written atomically alongside every `srs_items` update
inside `srs.ReviewCard` (shared by `POST /api/srs/review` and the MCP
`mark_revision_result` tool). See [docs/learning.md](learning.md#spaced-repetition-sm-2).

## Sources

| `kind` | Source table | Timestamp | Notes |
|---|---|---|---|
| `module_completed` | `module_progress` | `completed_at` | `status = 'completed'` only; quiz (`type = 'assessment'`) modules are left out because their `quiz_attempt` row already shows them |
| `course_completed` | `enrollments` | `completed_at` | |
| `quiz_attempt` | `assessment_attempts` | `submitted_at` | includes pass/fail + whole-number score (`80%`) in the summary; lesson knowledge checks (`type = 'knowledge_check'`, one attempt per answered question) are left out |
| `reflection` | `lesson_reflections` | `created_at` | written by the MCP `save_lesson` tool (action `understanding`) (or the in-app Reflect box) |
| `path_problem_solved` | `user_topics` | `solved_at` | keyed by `topic_tag`, shared across every path containing it; titled with the item's title from the user's first followed path (by path name), so a problem shows its title, not its slug |
| `lab_completed` | `lab_sessions` | `completed_at` | |
| `card_reviewed` | `completions` | `reviewed_at` | new table, see above |
| `annotation:highlight`, `annotation:mistake` | `learning_annotations` | `created_at` | unified branch with `annotation_type` filter; replaced separate `highlights`/`mistake_entries` branches |

## API

```
GET /api/activity?limit=<1..200, default 50>&cursor=<opaque>&tz=<minutes east of UTC, default 0>
```

Cursor-paginated, newest first — same `base64(unixMicro:key)` shape as
`GET /api/mcp-action-log` (`backend/internal/mcpconnect/action_log.go`), except
the tiebreak field is `key` (`"<kind>:<source row id>"`, synthesized per branch
since a `UNION ALL` over heterogeneous tables has no shared surrogate id) not
a plain row id.

`?tz=` follows the same convention as `GET /api/whatnow/plan/day` — a UTC
offset in minutes, not an IANA zone name — used only to compute each entry's
`day` (`YYYY-MM-DD`) in Go after the query returns. Without it (the
`/activity` page is a server component and can't read the browser's offset),
days are cut in the user's saved `user_profiles.timezone` (IANA, via
`internal/usertz`), falling back to UTC when none is set.

### Response

```json
{
  "entries": [
    {
      "key": "module_completed:9c2e...",
      "kind": "module_completed",
      "occurred_at": "2026-08-02T14:30:00Z",
      "day": "2026-08-02",
      "title": "Two Pointers",
      "summary": "DSA Fundamentals",
      "ref_id": "9c2e...",
      "ref_type": "module",
      "ref_slug": "dsa-fundamentals"
    }
  ],
  "next_cursor": "MTc1NDEy..."
}
```

## Multi-tenant scoping

`module_progress`/`enrollments` (via `courses.org_id`), `assessment_attempts`,
and `lesson_reflections` are all filtered to the caller's active org.
`user_topics` (paths and notebook) and `srs_items`/`completions` have no
`org_id` — they're per-user personal data by design, not per-tenant, so they
appear in the feed regardless of which org the session is currently scoped
to. This is intentional, not a leak: don't "fix" it by adding an org filter
to those two sources.

The same feed backs the admin user overview (`GET /api/admin/rbac/users/{userID}/overview`),
but only through `activity.OrgVisible`: highlights, mistakes and flashcard reviews are dropped
and a reflection shows its module, never its text. An org admin sees what a member did in the
org's courses, not what they wrote.

## Adding a new source

Each source is one `UNION ALL` branch in `backend/internal/activity/repo.go`
plus one partial `(user_id, ts DESC) ` index in a new migration — see
`001_baseline.sql` (activity feed section) for the pattern. Deliberately not included yet:
`coding_submissions`, `practice_sessions`, `wiki_pages`. Add one when it's
actually asked for, not before — every branch added is one more index to keep
the `MergeAppend` query plan intact as data grows (see the `ponytail:`
note for `repo.go` in [code-notes](code-notes/backend/internal/activity.md)).

**Note:** `highlights` and `mistake_entries` are now unified under one
`learning_annotations` branch (annotation_type='highlight'/'mistake'); they
are no longer separate sources.

## Weekly recap

A Sunday email summarising the last 7 days: activity counts per kind
(`activity.Repo.CountByKind`, same `eventsCTE` as the feed so kinds stay in
sync) and current habit streaks (`weeklyrecap.CurrentStreak`, pure; the
in-progress period never breaks a streak).

- Cron `weekly_recap.fanout` at `0 9 * * 0` (**UTC for everyone** - no per-user
  local hour, unlike `digest.nightly`). It enqueues one `weekly_recap.user` job
  per active user with an org membership, idempotency key
  `weekly_recap:{isoYear-Www}:{userID}`.
- `weekly_recap.user` sends nothing when there is zero activity in the window
  and no active streak; otherwise it enqueues `email.send` (type
  `notification`, key `weekly_recap_email:{week}:{userID}`), which honors
  `cfg.ShouldSendRealEmail`. The email carries the one-click unsubscribe footer
  and `List-Unsubscribe` headers (key `weekly_recap`), so the email log files it
  as marketing and an unsubscribe suppresses it.
- Opt-out: `user_profiles.notifications.weekly_recap` (`false` = off, absent =
  on). Toggled in Settings > Profile > Preferences, or by the email's
  unsubscribe link.
- The `/learning/recap` page counts studied days out of the days the week has
  run so far (a week two days old reads "of 2 days"); per-course counts use a
  rolling last-7-days window and say so.
- Monthly report: `/learning/recap/monthly` over `GET /api/me/monthly-recap?month=YYYY-MM`, the same counts and streaks
  for a calendar month (UTC). Not emailed.
- Both have a CSV of the learner's own data: `GET /api/me/{weekly,monthly}-recap/export.csv`.
- Streak lookback is capped at 366 days.
