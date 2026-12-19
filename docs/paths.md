# Learning Paths

One data model for everything a learner works through: a **path** is an ordered list of items with progress. A path is built by hand (a curated problem list such as NeetCode 150, or your own) or **generated** from a goal by the AI (phase → milestone → module learning plan); a generated path is a path whose generation fields (`goal_description`, `mode`, …) are set, nothing more. UI, progress model, subscribe/fork, the overlap view, and the generate flow all live here. Every path shares one progress model (`user_problem_progress`), notes, stars and spaced revision.

---

## Overview

A curated-list tracker where users work through problems/topics from multiple paths simultaneously, see which problems appear across paths (overlap), and track when they solved each one and when to revise it.

Not DSA-specific — works for any topic list (System Design, Frontend, Backend, etc.).

Platform ships with four system-seeded paths (`is_system = true`): Striver's A2Z, NeetCode 150, Blind 75, Grind 169. These can be subscribed or forked but not edited.

---

## UI Layout

```
┌─[Striver A2Z]─[NeetCode 150]─[Blind 75]─[My Path]─[+ Add]─┐
│                                                               │
│  Filter: [All ▾] [Difficulty ▾] [Only Overlapping] [Unsolved]│
│                                                               │
│  #  │ Problem        │ Category │ Diff  │ In Paths  │ Solved On │ Revision  │
│─────┼────────────────┼──────────┼───────┼────────────┼───────────┼───────────│
│  1  │ Two Sum        │ Arrays   │ Easy  │ [S][N][B]  │ Jun 15    │ Jun 22    │
│  2  │ Binary Search  │ Arrays   │ Easy  │ [S]        │ —         │ —         │
│  3  │ Merge Sort     │ Sorting  │ Med   │ [S][N]     │ Jun 18    │ Jul 1     │
│                                                               │
│  [ Select problems → Create my path ]                        │
└───────────────────────────────────────────────────────────────┘
```

---

## Tab Behavior

- **Single tab active** → shows only that path's items; "In Paths" column shows badges for all user-pinned paths that also contain the same `topic_tag`
- **Multiple tabs selected** (click to toggle) → union of all selected paths' items, deduped by `topic_tag`; ordered by overlap count descending
- **"+ Add" tab** → opens path browser to pin a new path

---

## Columns

| Column | Description |
|---|---|
| **#** | Row number within current view |
| **Problem** | Title + optional external link (LeetCode, article, video) |
| **Category** | Topic group (Arrays, DP, Trees, etc.) |
| **Difficulty** | Easy / Medium / Hard badge |
| **In Paths** | Badge per user-pinned path containing this `topic_tag`; clicking badge switches to that path |
| **Solved On** | Date user marked done; click checkbox → sets today; click date → clear |
| **Revision** | Progress and next due date (`1/4 · in 3d`, `due today`, `2d overdue`, `4/4 done`); a chip in the list view and a cell in the table view, both opening the revision panel (see "Revision schedule") |

---

## Filters

- Category dropdown
- Difficulty dropdown (Easy / Medium / Hard / All)
- "Only Overlapping" toggle — hides items that appear in only 1 path
- "Unsolved" toggle — hides completed items

---

## Progress Rules

- A `topic_tag` is minted by `paths.TopicTag(title, url)`: the LeetCode slug from the URL, else the title slug, never random, so a custom list's problem shares progress with the system lists. Signed-out visitors get the same sharing across sheets in their browser (`GuestStore`)
- Progress stored by `topic_tag`, not by `path_item_id` — marking "Two Sum" done on Striver's also marks it done on NeetCode 150 and Blind 75 (all share the same `topic_tag`)
- Status is the topic's notebook status (`user_topics.status`): `new, learning, gap, stuck, taught, fixed, known, mastered, suppressed`. The tick sets `known` and un-ticks to `new`; done means taught, fixed, known or mastered; `gap` is "done, look again" (was `revisit`). Done is per topic: one tick shows on every path that holds the topic and in the notebook. Recording attempts on the topic's points updates it too (a stuck or gap point makes the topic stuck or gap). The notes panel has a picker for every status and links to the topic's notebook page.
- A path's notes for a topic are the topic's `note` block in `concept_sections` (one per user and topic, `path_id` = the path it was first written from); buddies who share notes see the blocks whose `path_id` is the shared path. The API still sends and takes TipTap JSON; it is stored as markdown.
- `solved_at` set when first marked `done`; cleared on reset to `todo`
- `revision_at` is the next due date from the path's revision schedule (below); the user can override it

---

## Subscribe vs Fork

| | Subscribe | Fork |
|---|---|---|
| Ownership | Not yours | Yours |
| Owner edits flow to you | Yes | No (snapshot at fork time) |
| You can edit items | No | Yes |
| Attribution | "Subscribed" badge | "Forked from X" |
| Progress | Your own (`user_topics`) | Your own |

**Subscribe** — when you want to stay in sync with the owner's curation.
**Fork** — when you want your own version to customize independently.

---

## Create Custom Path

1. Multi-select rows (checkbox column)
2. Click "Create my path" → name prompt
3. New path created with same `topic_tag` values; user is owner

`POST /api/paths` runs a near-duplicate guard (`CreatePathUnique`): unless the body has `force_new: true`, a title with pg_trgm similarity >= 0.6 to one of the caller's own live paths creates nothing and answers **200** with the closest existing path plus `created: false` and `similar_paths` (up to 5, closest first). A real create answers **201** with `created: true` and `similar_paths: []`. With `force_new: true` the lookup is skipped, so the response is always 201. The web UI always sends `force_new` (the user typed the name on purpose); the guard exists for the AI connector's `create_path`, which uses `created: false` to extend the existing path instead of forking it.

---

## Combine

Select 2+ pinned tabs → "Combine" → name prompt → new path that is the union of all selected paths' items, deduped by `topic_tag` (first occurrence wins for title/category/difficulty/url). Source path IDs stored in `source_path_ids`. Changes to source paths do NOT flow into the combined path — it is a snapshot at combine time.

---

## Visibility & Sharing

A path is visible to its owner and subscribers, and to users sharing an active org with its creator (`canViewSQL`), unless the owner sets `is_public`; a published path (status active/completed) is readable by anyone, read-only, and forkable by signed-in users. A generated path cannot be combined.

**Not yet implemented:** visibility levels, subscriber count, and per-path sharing controls. Current implementation:
- All system-seeded paths are discoverable in the browser
- Custom paths are personal (owner-only access until sharing implemented)
- Visibility (TEN-17): system paths are public. A custom path is previewable/subscribable only by its owner/subscribers or users sharing an active org with its creator (`canViewSQL` in `paths/repo.go`, used by `GetPathPreview` and `Subscribe`, so HTTP and MCP share it). Anyone else gets 404, so a leaked slug/UUID grants nothing cross-org.

---

## API Endpoints

Everything is gated on `content.paths` (`paths.PermUse`); generate / regenerate / replan additionally need `practice.use` (LLM quota). Only `GET /api/paths/discover` is unauthenticated, and `GET /api/paths/:slug/items` is optional-auth (anonymous callers read published roadmaps only).

```
-- Browse
GET    /api/paths/public                  system-seeded lists
GET    /api/paths/discover                PUBLIC, no auth: published paths gallery (bare Path[]; ?limit<=50&offset)
GET    /api/paths/:slug                   path preview (visible: system; owned/subscribed; same-org paths; published paths)
GET    /api/paths/:slug/items             {path, items, revision_intervals}. Optional auth: anonymous reads a published
                                           path read-only (all items todo); a path the caller cannot see is 404

-- Manage own paths
POST   /api/paths                         body: {name, description?, category?}
PATCH  /api/paths/:id                     body: {name?, description?, status?: active|archived, is_public?, icon?, duration_days?} (owner)
                                           (422 bad status, 409 while generating/failed)
DELETE /api/paths/:id                     owner; soft delete (deleted_at), the row is hidden everywhere
POST   /api/paths/:id/items               any path; on a generated path flips mode to 'defined'
PATCH  /api/paths/:id/items/:itemId       body: {title?, category?, difficulty?, external_url?, description?}; on a generated path flips mode to 'defined'
DELETE /api/paths/:id/items/:itemId       drops the item's own progress, flips a generated path to mode 'defined', re-derives completion
POST   /api/paths/combine                 hand-made paths only (400 if any source is generated)
POST   /api/paths/import/excel            parse an .xlsx into draft items
POST   /api/paths/:id/subscribe           any visible path
DELETE /api/paths/:id/subscribe           subscribers only

-- Generated paths
POST   /api/paths/generate                body: {title?, goal_description, target_role?, skill_level?, timeframe_weeks?, focus_areas?[]}
                                           -> 201 Path (status generating) + async job. 3 generations/day per user
                                           (generate + regenerate), 429 beyond. Needs practice.use
POST   /api/paths/:id/regenerate          owner only (404 otherwise); 409 while generating; 429 over the daily cap. Needs practice.use
POST   /api/paths/:id/replan              owner only; 409 unless active and behind schedule. Needs practice.use
POST   /api/paths/:id/fork                copies a visible path into a new one the caller owns -> 201 Path
                                           (404 unless published)

-- User's paths
GET    /api/user/paths                     owned + subscribed; each row has role, item_count, solved_count and,
                                           for active generated paths with a timeframe, expected_pct / progress_pct / is_behind / weeks_remaining

-- Progress (upsert by topic_tag — cross-path; generated items use topic_tag "rm:<item id>")
PATCH  /api/progress/:topic_tag            partial body, one transaction: {status?, path_id?, revision_at?, notes?, starred?, no_revision?}
                                           status "done" without revision_at needs path_id (its schedule sets the first revision);
                                           revision_at alone reschedules a done/revisit item; notes = TipTap JSON (<= 100 KB)
POST   /api/progress/bulk                  body: {path_id, updates: [{topic_tag, ops: [...]}]}  -- many changes to many problems, in order, in ONE transaction (all or nothing); returns {items}. Ops: status, starred, no_revision, revision_at, review_add, review_date, review_undo, review_reset. Limits: 100 problems, 50 ops each, 300 ops total.
POST   /api/progress/:topic_tag/reviews    body: {path_id, reviewed_at?}  -- record a revision (default today); 404 not solved, 409 schedule complete, 422 bad date
PATCH  /api/progress/:topic_tag/reviews/:n body: {path_id, reviewed_at}  -- change the date of revision n (1-based)
DELETE /api/progress/:topic_tag/reviews/last?path_id=   -- undo the latest revision
DELETE /api/progress/:topic_tag/reviews?path_id=        -- clear every revision, restart from the solve date

-- Per-user settings
GET    /api/paths/preferences             -> {view: "list"|"table"|null, group_by: "none"|"topic"|"difficulty"|null}
PUT    /api/paths/preferences             body: {view?, group_by?}  -- saves the fields sent, keeps the rest; 422 on any other value
GET    /api/paths/settings?path_id=      -> {revision_intervals: [1,3,5,7]}
PUT    /api/paths/settings                body: {path_id, revision_intervals}  -- 1-10 steps of 1-365 days
```

### Revision schedule

Each user sets, per path, an ordered list of revision steps in days (`user_paths.revision_intervals`, 1-10 steps of 1-365 days; default `[1, 3, 5, 7]`). Each step is the wait **after the previous milestone**: marking a problem done starts the clock, so with `[1, 3, 5, 7]` the 1st revision is due 1 day after solving, the 2nd 3 days after the 1st revision was actually done, then 5, then 7. After the last step the problem is complete (`revision_at` is NULL) and further revisions are refused (409).

- **History:** every revision is a row in `completions (user_id, topic_tag, review_no, reviewed_at)`; `user_topics.review_count` is its count and `revision_at` the next due date. Marking `todo` (an un-check) keeps `solved_at`, the history and the no-revision flag and only drops the due date; `revisit` keeps it and is due now. Solving again from `todo` or `revisit` resumes the schedule; only a problem never solved starts a fresh one. The reset endpoints clear the history. Progress is stored once per problem but confirmed per sheet: a sheet counts a problem as done only when `path_item_acks (user_id, path_id, topic_tag)` has a row for it. Ticking on a sheet writes the shared progress and that row in one transaction; a problem done elsewhere (another sheet, a lab or lesson, the MCP tool, a LeetCode import) is listed with `solved_elsewhere: true`, not counted, and ticking it confirms it. Un-ticking removes only that sheet's row, and the shared progress goes back to `todo` only when no sheet confirms it any more. Sheet reset (`POST /api/paths/:id/progress/reset`) is per sheet: it deletes that sheet's rows, wipes problems only on that sheet, and leaves problems shared with other sheets (and those sheets' rows) as they are.
- **Dates:** a revision can be dated today or any past day, never in the future and never before the previous milestone (422 otherwise). Editing the latest revision re-dates the next step. Comparisons are by UTC calendar day.
- **Changing the schedule** (`PUT /api/paths/settings`) re-dates the next revision of every solved problem in that path; revisions already made are kept. Progress is per `topic_tag`, so the schedule of the path an action is made from applies to it.
- **No revision needed:** `PATCH /api/progress/:topic_tag {no_revision: true}` (`user_topics.no_revision`, solved problems only) takes a problem out of revising: no due date, history kept, new revisions refused (409). `{no_revision: false, path_id}` resumes the schedule from the latest milestone. Marking the problem `todo` keeps it.
- **Checkbox:** unchecked (to do), checked (done) or, once the next revision's day has come, a *due* look (revisit icon). A click on to do solves it, on done un-solves it (history kept), and on due logs today's revision (`review_add`) and returns to done, with no trip to the revision panel. `lib/paths/check-state.ts` (`checkState`, `checkClickOp`) is the one place for this, used by the list row and the table cell. Marking a problem `revisit` is no longer on the checkbox.
- **Solve day:** the `solved_at` bulk op (and the dotted date after "solved" in the revision panel) moves the day a problem was solved; the next revision is re-dated from it. It can't be in the future or after the first revision (422), and the problem must be solved.
- **UI:** clicking the revision chip (list view) or cell (table view) opens the revision panel (`RevisionPanel`): one horizontal timeline of numbered milestones (filled = done, ringed = next, muted = planned) with each date underneath. A date is the control: click a done or next one to pick another day (a done one stays between its neighbours; the "solved" date in the header moves the solve day). Click the next milestone to log that revision as done today (a toast offers Undo; the latest done milestone takes it back); a single alert says when it is due today or overdue. The footer has **No revision needed** and **Reset**.
- **Code:** `backend/internal/paths/schedule.go` (pure rules), `revision.go` (repo), `frontend/lib/paths/revision.ts` (the same state on the client, tested in `revision.test.ts`).

### View preferences (kept on the account)

The list/table choice and the grouping are saved per user (`user_path_preferences`, migration 022), not in the browser, so they follow the user to another browser or device. The toggles always put their choice in the URL (`?view=list|table`, `?group=none|topic|difficulty`) and save it when clicked (`savePathPreferencesAction`). The page resolves **URL, then the saved preference, then the default (list, no grouping)**, so a bare `/paths/<slug>` opens the way the user last left paths while a shared link with explicit parameters still opens exactly as written. Status filters stay in the URL only.

### Saving progress (debounced and bulk)

Every status, star and revision change on the path page goes through one per-page save queue (`ProgressSyncProvider`, `lib/paths/save-queue.ts`) instead of one request per click:

- **Debounce:** changes wait 500 ms of quiet (3 s at most, however busy the clicking) and are then sent as ONE `POST /api/progress/bulk`, oldest first, one at a time. Adjacent repeats of a plain value (star, no revision, due date) collapse; status and revision changes are kept exactly as clicked because the result depends on the state before them.
- **Instant UI:** the page shows a click's result at once. `lib/paths/progress-ops.ts` (`applyOps`) predicts what the server will store using the same rules as the backend, `useOptimisticItem(s)` applies the still-queued changes to the server data, and the server's answer replaces the guess. Keep `applyOps` and `backend/internal/paths/revision.go` in sync.
- **No flicker:** after a save the server's answer stays on screen for a few seconds (`SaveQueue.confirmedFor`), so the view never steps back to the old values in the gap before the refreshed page data arrives, and the table only rebuilds its rows when what they show changes.
- **Failure:** a rejected batch is all-or-nothing on the server; the page drops the queued changes, shows the saved state again and toasts the reason (naming the problem).
- **Leaving:** the queue flushes when the tab is hidden or the page unmounts, and closing the tab with unsaved changes asks first.
- **Not queued:** note autosave has its own debounce, and path-level actions (settings, add/remove problems) are still single requests.

### Notes View

The path page renders a split view (`PathSplitView`): the existing checklist table on the left (sticky on desktop), and a scrollable feed of every item's rich-text note on the right (`PathNotesPanel`), one TipTap editor per problem. Scrolling the notes feed highlights the matching row on the left (`IntersectionObserver`, same scroll-spy pattern as the course TOC); clicking a row scrolls the feed to that problem's note. Editors mount lazily as their block nears the viewport — large system paths (Striver A2Z ships ~450 items) would otherwise instantiate hundreds of ProseMirror instances at once.

### Table View

`?view=table` swaps the split view for a Notion-style grid (`PathGridView`, the vendored `notion-table` web component in `frontend/vendor/notion-table/`, client-only via `next/dynamic`). Columns: Status and Star (checkbox cells; Status is the same three-look checkbox as the list view, see below), Day (only when some problem has one; comes from `path_items.metadata->>'day'`), Topic, Problem (the name links to its `external_url`), Difficulty and Revision (one clickable cell showing `1/4 · in 3d`, `due today`, `2d overdue`, `4/4 done` or `No revision needed`, tinted by urgency; clicking it opens the revision panel). Grouping (Topic/Difficulty, one collapsible grid per group) and the status chips work here too, and a column that a grouping or a single status filter already states is hidden. The notes panel only applies to the list view.

`?view=notes` (a path on your account) is the notes-only view (`PathNotesView`): each problem that has a note, title above the note, editable in place; problems without one are left out. The status filter applies; grouping does not. Like the map it is not saved as the account's preferred view (the saved choice stays list or table).

`?view=insights` (a path on your account; opened from the path settings menu, not the view switcher, and left with "Close insights") is the insights view (`PathInsightsView`), computed in the browser from the path's items (`lib/paths/insights.ts`): a summary (percent solved, revisions done, need revising, notes), a 26-week activity grid, total solved over time, where the solved problems stand in the revision schedule, and solved-out-of-total by topic and difficulty. It covers the whole path, so the status filter and grouping don't apply. Not saved as the preferred view either.

### Combined View Response Shape

```json
{
  "data": [
    {
      "topic_tag": "two-sum",
      "title": "Two Sum",
      "category": "Arrays",
      "difficulty": "easy",
      "external_url": "https://leetcode.com/problems/two-sum/",
      "in_paths": ["striver-a2z", "neetcode-150", "blind-75"],
      "in_path_count": 3,
      "status": "done",
      "solved_at": "2024-06-15T00:00:00Z",
      "revision_at": "2024-06-22T00:00:00Z",
      "notes": ""
    }
  ]
}
```

---

## Generated paths (`goal_description` set)

The user states a goal ("become a job-ready backend engineer in 12 weeks") and the AI generates a structured plan: **phases → milestones → modules**. A generated path is a path whose items carry `group_path` (`[]`, `[phase]` or `[phase, milestone]`) and whose grouping metadata (description, `estimated_weeks` per phase, `estimated_hours` per milestone) lives in `paths.group_meta`, keyed by the group path joined with `/` (e.g. `"Foundations"`, `"Foundations/Linux basics"`; a `/` inside a title is replaced by `-`, a repeated title gets ` (2)`). A module is a `path_item`; where it matches something in MindForge (course, lab, coding question) `resource_type`/`resource_id` link to it, and `resource_title`/`resource_slug` are resolved at read time, never stored.

- **Progress**: each generated item's `topic_tag` is `rm:<item id>` (unique per item, so a fork never shares progress). Completing a module is the normal progress write (`PATCH /api/progress/:topic_tag` or `POST /api/progress/bulk` with status done/todo), so roadmap items get notes, stars and spaced revision for free.
- **Mode**: `generated` (AI-authored) or `defined` (the owner has since edited, added or deleted a module, or it is a fork).
- **Status**: `generating` → `active` (or `failed` with `generation_error`) → `completed` / `archived`. `completed` is derived: every progress write on an item re-checks "all items done" and flips active ⇄ completed in the same transaction (also on item delete and on reactivating from archived). The owner only sets `active`/`archived`.
- **Generation** is async through the job queue (task `roadmap_generate`, entity = path id, handler in `internal/jobs/handlers/llm.go`); the frontend polls until `status` leaves `generating`. The AI is called once per (re)generation: a retry for a path no longer `generating` is skipped, and the tree is persisted (group_meta + items) in one transaction guarded by `status = 'generating'`. Failure sets `failed` + `generation_error`; the old tree stays until a new one is stored. Regenerate replaces the whole tree (and the old items' progress).
- **Daily cap**: 3 generations per user per 24h (generate + regenerate), counted from the jobs table (`paths.maxGenerationsPerDay`).
- **Ownership**: regenerate/replan answer 404 (not 403) to non-owners.
- **Discover / fork**: an owner may publish an `active`/`completed` path (`is_public`). Forking a generated path clones path + items into a new path owned by the caller (status active, mode `defined`, new `rm:` tags, `source_path_ids` = the source). Catalog links are never copied: `RematchForOrg` (`matcher.go`) re-runs the generation matcher against the caller's org, because courses/labs/questions are org-scoped catalogs. Titles of unpublished catalog entries are hidden from non-owners.

### Catalog matching

After generation each module is best-effort matched against real content (`pg_trgm` similarity over the title, threshold 0.3):

| `item_type` | Matched against | Visibility filter |
|---|---|---|
| `course` | `courses.title` | `status='published' AND (is_public OR org_id = caller's org)` |
| `lab` | `lab_definitions.title` | `is_published AND org_id = caller's org` |
| `dsa_problem` | `questions.title` where `type='coding'` | `status='active' AND org_id = caller's org` |
| `project`, `reading`, `quiz` | no catalog | always unmatched, a plain checklist item |

Below the threshold, or with no org context, the item stays unlinked: a wrong link is worse than none. The AI never supplies a URL or resource name (`ai.RoadmapSystemPrompt`).

### Auto-adjust (deterministic, no AI)

Active generated paths with a `timeframe_weeks` carry `expected_pct`, `progress_pct`, `is_behind`, `weeks_remaining` (`ComputePace`, `paths/pace.go`): `elapsed = now - COALESCE(generated_at, created_at)`, `expected_pct = min(100, elapsed / timeframe * 100)`, `is_behind = done < total AND expected_pct - progress_pct > 15`. `POST /api/paths/:id/replan` (owner, active and behind, else 409) in one transaction: `pace = max(120, completed_minutes / max(elapsed_weeks, 1))` (minutes default 60), `timeframe_weeks = clamp(ceil(elapsed) + ceil(remaining_minutes / pace), 1, 104)`, and the remaining weeks are split over phases with unfinished items, proportional to remaining minutes (min 1), written to `group_meta[phase].estimated_weeks`. Items and progress are untouched; a second call answers 409 (now on pace).

---

## Database Schema

```sql
paths (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name             TEXT NOT NULL,
  slug             TEXT UNIQUE NOT NULL,
  description      TEXT,
  category         TEXT,
  is_system        BOOLEAN DEFAULT false,             -- true = platform-seeded
  created_by       UUID REFERENCES users(id) ON DELETE SET NULL,
  source_path_ids  UUID[],                            -- combined lists: the sources; forked paths: the origin
  created_at       TIMESTAMPTZ DEFAULT now(),
  updated_at       TIMESTAMPTZ DEFAULT now(),
  -- generated paths (migration 023; 027 dropped `kind`)
  org_id           UUID REFERENCES organizations(id) ON DELETE SET NULL,  -- generated: creator's org at creation (catalog matching)
  is_public        BOOLEAN NOT NULL DEFAULT false,    -- shown in Discover
  mode             TEXT,                              -- 'generated' | 'defined'; NULL on a hand-made path
  status           TEXT NOT NULL DEFAULT 'active',    -- generating | active | completed | archived | failed
  goal_description TEXT, target_role TEXT, skill_level TEXT,
  timeframe_weeks  INT,                               -- 1..104
  focus_areas      JSONB NOT NULL DEFAULT '[]',
  generation_error TEXT, generated_at TIMESTAMPTZ, deleted_at TIMESTAMPTZ,
  group_meta       JSONB NOT NULL DEFAULT '{}'        -- {"Phase": {description, estimated_weeks}, "Phase/Milestone": {description, estimated_hours}}
)
-- CHECK: (goal_description IS NOT NULL) = (mode IS NOT NULL): the generation fields come together
-- Indexes: (created_by, status) and (created_at DESC WHERE is_public) on live paths

path_items (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  path_id     UUID NOT NULL REFERENCES paths(id) ON DELETE CASCADE,
  title        TEXT NOT NULL,
  topic_key    TEXT NOT NULL,   -- normalized slug: "two-sum"; overlap key, = the notebook concept_key (API name: topic_tag)
  category     TEXT,
  difficulty   TEXT,
  external_url TEXT,
  order_index  INT NOT NULL DEFAULT 0,
  metadata     JSONB NOT NULL DEFAULT '{}',   -- free-form per-item data, e.g. {"day": 3}
  created_at   TIMESTAMPTZ DEFAULT now(),
  -- generated items (topic_tag = 'rm:<id>', unique)
  group_path   TEXT[] NOT NULL DEFAULT '{}',  -- [] | [phase] | [phase, milestone]
  description  TEXT,
  item_type    TEXT,                          -- course | lab | dsa_problem | project | reading | quiz
  resource_type TEXT, resource_id UUID,       -- course | lab | question: link into the catalog
  estimated_minutes INT
)

user_paths (
  user_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  path_id  UUID NOT NULL REFERENCES paths(id) ON DELETE CASCADE,
  role      TEXT NOT NULL DEFAULT 'subscriber',  -- 'owner' | 'subscriber'
  added_at  TIMESTAMPTZ DEFAULT now(),
  revision_intervals INT[],                      -- days per revision step; NULL = default [1,3,5,7]
  PRIMARY KEY (user_id, path_id)
)

-- One row per user and topic, shared by every path and the notebook (was user_problem_progress;
-- a compat view under the old name stays until phase 5 of docs/paths-notebook-merge-plan.md)
user_topics (
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  topic_key   TEXT NOT NULL,                 -- path_items.topic_key = concept_key
  status      TEXT NOT NULL DEFAULT 'new',   -- new|learning|gap|stuck|taught|fixed|known|mastered|suppressed
  solved_at   TIMESTAMPTZ,
  revision_at TIMESTAMPTZ,                  -- next revision due; NULL when none/complete
  review_count INT NOT NULL DEFAULT 0,      -- revisions done = rows in completions
  starred     BOOLEAN NOT NULL DEFAULT false,
  no_revision BOOLEAN NOT NULL DEFAULT false,
  subject     TEXT,                         -- notebook folder of the topic
  notes       JSONB NOT NULL DEFAULT '{}',  -- legacy, no longer read: notes are concept_sections note blocks; dropped in phase 5
  PRIMARY KEY (user_id, topic_key)
)

-- One row per revision actually done (review_no 1 = first revision after solving)
completions (
  user_id     UUID NOT NULL,
  topic_tag   TEXT NOT NULL,
  review_no   INT NOT NULL,
  reviewed_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (user_id, topic_tag, review_no),
  FOREIGN KEY (user_id, topic_tag) REFERENCES user_problem_progress ON DELETE CASCADE
)
```

### System-Seeded Paths (inserted in migration, `is_system = true`)

| slug | name | category |
|---|---|---|
| `striver-a2z` | Striver's A2Z DSA | DSA |
| `neetcode-150` | NeetCode 150 | DSA |
| `blind-75` | Blind 75 | DSA |
| `grind-169` | Grind 169 | DSA |

---

## LeetCode sync

A user links their LeetCode account in **Settings → Integrations** (`LeetcodeSyncCard`), and problems solved there are marked done on every list that contains them. This works because progress is keyed by `topic_tag`, which for a LeetCode problem is its slug (`TopicTag`).

- **Sources:** the public GraphQL `recentAcSubmissionList` (username only, LeetCode caps it at the 20 most recent accepted solves, dated) for link, "Sync now" and auto-sync. For a full history, the user pastes their `LEETCODE_SESSION` cookie once, and `GET leetcode.com/api/problems/all/` returns every solved problem (`status = "ac"`, undated). The username that cookie proves becomes the linked one.
- **Writes:** `paths.MarkSolved` in one transaction with the account row. It only touches problems with no progress or `todo`, so an import never downgrades, re-dates or resets progress made here. A dated solve from the last 7 days goes on the default schedule from its real date. Older or undated solves are marked "no revision needed", so an import never floods the revision queue (the user can turn revision back on per problem).
- **Auto-sync:** cron `leetcode.sync` runs hourly and syncs, stalest first, every account not synced in 6h (batch of 300, 500 ms apart). A failure is stored in `leetcode_accounts.last_error`, and the card shows it.
- **Security:** fixed host (`https://leetcode.com`), `netguard` transport, no redirects followed (a signed-out cookie gets redirected to login), 20 s timeout, 8 MB body cap. Upstream slugs are re-validated before they become topic tags. The cookie must be bare JWT characters (no `;`, `,` or CR/LF, so nothing can be injected into the header). It is used for one request and is never stored, logged or echoed. Link, sync and import share a per-user limit of 10/hour (Redis, 429 with Retry-After). All routes need `content.paths` and CSRF.

```
GET    /api/leetcode           {account: {username, linked_at, last_synced_at, last_full_import_at, last_marked, last_error} | null}
PUT    /api/leetcode           {username} -> checks the user exists, links it, syncs recent  (422 fields.username if unknown)
POST   /api/leetcode/sync      recent solves now -> {checked, marked, account}  (404 when not linked)
POST   /api/leetcode/import    {session} -> full history, one shot  (422 fields.session when signed out)
DELETE /api/leetcode           unlink; marked progress stays
```
Code: `backend/internal/leetcode/`, `backend/internal/paths/import_solved.go`, migration `002_leetcode_accounts.sql`.
