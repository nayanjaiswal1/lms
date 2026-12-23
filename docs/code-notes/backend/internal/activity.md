# backend/internal/activity

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## count_db_test.go

### `func TestCountByKind_WindowAndGrouping`

CountByKind groups the same events ListWindow returns, honors the window,
and omits kinds with no events.

## handler.go

### `type Handler`

Handler exposes the activity feed over HTTP.

### `func New`

New constructs the activity domain handler.

### `const tzOffsetBoundMin`

tzOffsetBoundMin mirrors the tasks API's ?tz= convention (UTC offset in
minutes east of UTC, clamped to the real range of UTC-14..UTC+14).

### `func (Handler) List`

List handles GET /api/activity — the caller's own cross-domain timeline,
newest first. Never org-wide: every branch of the underlying query is
scoped to claims.UserID (see repo.go's org-scoping note).

An explicit ?tz= offset wins; otherwise days follow the user's saved timezone.

## isolation_db_test.go

### `func TestActivityFeed_OrgScopedCourseCompletion`

The activity feed is read-only. A course completion recorded under org A
must appear in org A's feed and never in the same user's org B feed.

## models.go

### `package`

Package activity aggregates existing per-domain timestamps (module/course
completions, quiz attempts, MCP-logged reflections, path problems solved,
lab completions, SM-2 flashcard reviews) into one read-only, reverse-
chronological feed — "what did I do, and when" — for the dashboard widget
and the /activity page. It owns no writes and no tables of its own beyond
what srs.ReviewCard already writes to completions; every source table is
written by its own domain package as it always was.

### `const KindModuleCompleted, KindCourseCompleted, KindQuizAttempt, ...`

Kind identifies which domain an Entry came from — drives the icon/label
the frontend renders and, for "reflection", the AI-tinted surface (it's
the only kind ever written by the MCP connector rather than the student
acting directly).

### `type Entry`

"<kind>:<source row id>" — unique, cursor tiebreak, React key

YYYY-MM-DD in the requester's tz offset (see repo.go List)

course slug, for deep links

### `func OrgVisible`

The part of a member's feed an org admin may see (admin user overview): drops
highlights, mistakes and flashcard reviews (personal, not org-scoped, and
their titles are the learner's own text) and blanks a reflection's summary
(the reflection text). The learner's own /activity feed is unfiltered.

## repo.go

### `const eventsCTE`

feedQuery unions every activity source into one (occurred_at, kind, key,
title, summary, ref_id, ref_type, ref_slug) row set, ordered newest first.

Org scoping: module_progress/enrollments (via courses.org_id),
assessment_attempts, and lesson_reflections all carry org_id and are
filtered to the caller's active org. user_topics (paths) and
srs_items/completions have no org_id — they're per-user personal data by
design, not per-tenant, so they appear regardless of the caller's active
org; that is intentional, not a leak.

Performance: ORDER BY occurred_at DESC over a UNION ALL lets Postgres use
a MergeAppend (pulling only ~limit rows per branch) as long as each branch
can be produced pre-sorted — see migration 014's per-branch
(user_id, ts DESC) indexes. If EXPLAIN ever shows a full Sort as a branch
grows, push `ORDER BY ... LIMIT $6` into that branch subquery: the global
top-N is always a subset of each branch's own top-N.

eventsCTE is shared by feedQuery (cursor-paginated feed, $3/$4 = cursor
position) and windowQuery (ListWindow's fixed [from, to) range, $3/$4 =
bounds) — same event union, two different WHERE clauses layered on top in
each query's own final SELECT, so the source list is defined exactly once.

### `const windowQuery`

windowQuery is eventsCTE filtered to a fixed [$3, $4) time range instead of
feedQuery's cursor position — ListWindow's caller (internal/digest) wants
"everything that happened in this window", not a page of the infinite feed.

### `const countByKindQuery`

countByKindQuery is eventsCTE aggregated to one row per kind over the same
[$3, $4) window as windowQuery, so the per-kind counts can never drift from
the event list.

### `func (Repo) UserLocation`

UserLocation is the zone userID's activity days are cut in when the caller
sends no explicit offset: their saved timezone, else UTC.

### `func (Repo) List`

List returns up to limit entries for userID (scoped to orgID where the
source table is org-scoped — see feedQuery), older than the cursor
position when one is given, newest first. loc is the zone Entry.Day is cut in.

### `func (Repo) ListWindow`

ListWindow returns every entry for userID in [from, to), newest first,
scoped to orgID exactly like List. Used by internal/digest to gather a
student's notes/reflections/mistakes/completions for a revision window
(one night, or the last 3/7/30 days) rather than a paginated feed page, so
it takes a fixed range instead of a cursor and has no page-size cap beyond
limit as a sanity bound. Entry.Day is left unset — callers of ListWindow
work from OccurredAt directly.

### `func (Repo) CountByKind`

CountByKind returns how many entries of each Kind userID has in [from, to),
scoped to orgID exactly like ListWindow. Kinds with no entries are absent.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the activity feed endpoint.
