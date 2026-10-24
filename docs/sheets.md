# Sheet Tracker

Everything about the problem-list tracker: UI, tab behavior, progress model, subscribe/fork, and the overlap view.

---

## Overview

A curated-list tracker where users work through problems/topics from multiple sheets simultaneously, see which problems appear across sheets (overlap), and track when they solved each one and when to revise it.

Not DSA-specific — works for any topic list (System Design, Frontend, Backend, etc.).

Platform ships with four system-seeded sheets (`is_system = true`): Striver's A2Z, NeetCode 150, Blind 75, Grind 169. These can be subscribed or forked but not edited.

---

## UI Layout

```
┌─[Striver A2Z]─[NeetCode 150]─[Blind 75]─[My Sheet]─[+ Add]─┐
│                                                               │
│  Filter: [All ▾] [Difficulty ▾] [Only Overlapping] [Unsolved]│
│                                                               │
│  #  │ Problem        │ Category │ Diff  │ In Sheets  │ Solved On │ Revision  │
│─────┼────────────────┼──────────┼───────┼────────────┼───────────┼───────────│
│  1  │ Two Sum        │ Arrays   │ Easy  │ [S][N][B]  │ Jun 15    │ Jun 22    │
│  2  │ Binary Search  │ Arrays   │ Easy  │ [S]        │ —         │ —         │
│  3  │ Merge Sort     │ Sorting  │ Med   │ [S][N]     │ Jun 18    │ Jul 1     │
│                                                               │
│  [ Select problems → Create my sheet ]                        │
└───────────────────────────────────────────────────────────────┘
```

---

## Tab Behavior

- **Single tab active** → shows only that sheet's items; "In Sheets" column shows badges for all user-pinned sheets that also contain the same `topic_tag`
- **Multiple tabs selected** (click to toggle) → union of all selected sheets' items, deduped by `topic_tag`; ordered by overlap count descending
- **"+ Add" tab** → opens sheet browser to pin a new sheet

---

## Columns

| Column | Description |
|---|---|
| **#** | Row number within current view |
| **Problem** | Title + optional external link (LeetCode, article, video) |
| **Category** | Topic group (Arrays, DP, Trees, etc.) |
| **Difficulty** | Easy / Medium / Hard badge |
| **In Sheets** | Badge per user-pinned sheet containing this `topic_tag`; clicking badge switches to that sheet |
| **Solved On** | Date user marked done; click checkbox → sets today; click date → clear |
| **Revision** | Progress and next due date (`1/4 · in 3d`, `due today`, `2d overdue`, `4/4 done`); a chip in the list view and a cell in the table view, both opening the revision panel (see "Revision schedule") |

---

## Filters

- Category dropdown
- Difficulty dropdown (Easy / Medium / Hard / All)
- "Only Overlapping" toggle — hides items that appear in only 1 sheet
- "Unsolved" toggle — hides completed items

---

## Progress Rules

- Progress stored by `topic_tag`, not by `sheet_item_id` — marking "Two Sum" done on Striver's also marks it done on NeetCode 150 and Blind 75 (all share the same `topic_tag`)
- Status cycle: `todo` → `done` → `revisit`
- `solved_at` set when first marked `done`; cleared on reset to `todo`
- `revision_at` is the next due date from the sheet's revision schedule (below); the user can override it

---

## Subscribe vs Fork

| | Subscribe | Fork |
|---|---|---|
| Ownership | Not yours | Yours |
| Owner edits flow to you | Yes | No (snapshot at fork time) |
| You can edit items | No | Yes |
| Attribution | "Subscribed" badge | "Forked from X" |
| Progress | Your own (`user_problem_progress`) | Your own |

**Subscribe** — when you want to stay in sync with the owner's curation.
**Fork** — when you want your own version to customize independently.

---

## Create Custom Sheet

1. Multi-select rows (checkbox column)
2. Click "Create my sheet" → name prompt
3. New sheet created with same `topic_tag` values; user is owner

---

## Combine

Select 2+ pinned tabs → "Combine" → name prompt → new sheet that is the union of all selected sheets' items, deduped by `topic_tag` (first occurrence wins for title/category/difficulty/url). Source sheet IDs stored in `source_sheet_ids`. Changes to source sheets do NOT flow into the combined sheet — it is a snapshot at combine time.

---

## Visibility & Sharing

**Not yet implemented:** visibility levels, subscriber count, and per-sheet sharing controls. Current implementation:
- All system-seeded sheets are discoverable in the browser
- Custom sheets are personal (owner-only access until sharing implemented)
- Visibility (TEN-17): system sheets are public. A custom sheet is previewable/subscribable only by its owner/subscribers or users sharing an active org with its creator (`canViewSQL` in `sheets/repo.go`, used by `GetSheetPreview` and `Subscribe`, so HTTP and MCP share it). Anyone else gets 404, so a leaked slug/UUID grants nothing cross-org.

---

## API Endpoints

```
-- Browse
GET    /api/sheets/public                  paginated; filter: category, search
GET    /api/sheets/:slug                   sheet detail (owner: full access; others: read-only)
GET    /api/sheets/:slug/items             items in sheet

-- Manage own sheets
POST   /api/sheets                         body: {name, description, category}
PATCH  /api/sheets/:id                     body: {name?, description?}  (owner)
DELETE /api/sheets/:id                                                    (owner)
POST   /api/sheets/:id/items               body: {title, topic_tag, category, difficulty, external_url, order_index}
PATCH  /api/sheets/:id/items/:itemId       body: {title?, category?, difficulty?, external_url?, order_index?}
DELETE /api/sheets/:id/items/:itemId

-- Combine (NOT YET BUILT: forked_from_id not tracked)
-- POST   /api/sheets/combine                 body: {sheet_ids[], name, description}
-- POST   /api/sheets/:id/fork                creates owned copy; sets forked_from_id

-- Subscribe / Unsubscribe (NOT YET BUILT: subscriber_count not tracked)
-- POST   /api/sheets/:id/subscribe           pins as tab
-- DELETE /api/sheets/:id/subscribe           unpins

-- User's pinned sheets
GET    /api/user/sheets                    list owned sheets + sheet items

-- Combined / overlap view
GET    /api/sheets/view?ids=a,b,c          union of items from selected sheet IDs, deduped by topic_tag
                                           each item includes: in_sheets, in_sheet_count, status,
                                           solved_at, revision_at
                                           filter params: category, difficulty, status, overlap_only

-- Progress (upsert by topic_tag — cross-sheet)
PATCH  /api/progress/:topic_tag            partial body, one transaction: {status?, sheet_id?, revision_at?, notes?, starred?, no_revision?}
                                           status "done" without revision_at needs sheet_id (its growth scheme sets
                                           the first revision); revision_at alone reschedules a done/revisit item;
                                           notes = TipTap JSON (<= 100 KB)
POST   /api/progress/bulk                  body: {sheet_id, updates: [{topic_tag, ops: [...]}]}  -- many changes to many problems, in order, in ONE transaction (all or nothing); returns {items} (the resulting progress of each problem touched). Ops: status, starred, no_revision, revision_at, review_add, review_date, review_undo, review_reset (same rules as the single-change endpoints). Limits: 100 problems, 50 ops each, 300 ops total. A failing op answers with the single endpoint's status (404/409/422) and names the problem.
POST   /api/progress/:topic_tag/reviews    body: {sheet_id, reviewed_at?}  -- record a revision (default today); 404 not solved, 409 schedule complete, 422 bad date
PATCH  /api/progress/:topic_tag/reviews/:n body: {sheet_id, reviewed_at}  -- change the date of revision n (1-based)
DELETE /api/progress/:topic_tag/reviews/last?sheet_id=   -- undo the latest revision
DELETE /api/progress/:topic_tag/reviews?sheet_id=        -- clear every revision, restart from the solve date
GET    /api/sheets/preferences             -> {view: "list"|"table"|null, group_by: "none"|"topic"|"difficulty"|null}  -- how the user likes to see sheets (account-level)
PUT    /api/sheets/preferences             body: {view?, group_by?}  -- saves the fields sent, keeps the rest; 422 on any other value
GET    /api/sheets/settings?sheet_id=      -> {revision_intervals: [1,3,5,7]}
PUT    /api/sheets/settings                body: {sheet_id, revision_intervals}  -- 1-10 steps of 1-365 days
```

### Revision schedule

Each user sets, per sheet, an ordered list of revision steps in days (`user_sheets.revision_intervals`, 1-10 steps of 1-365 days; default `[1, 3, 5, 7]`). Each step is the wait **after the previous milestone**: marking a problem done starts the clock, so with `[1, 3, 5, 7]` the 1st revision is due 1 day after solving, the 2nd 3 days after the 1st revision was actually done, then 5, then 7. After the last step the problem is complete (`revision_at` is NULL) and further revisions are refused (409).

- **History:** every revision is a row in `user_problem_reviews (user_id, topic_tag, review_no, reviewed_at)`; `user_problem_progress.review_count` is its count and `revision_at` the next due date. Marking `todo` clears the history; `revisit` keeps it and is due now; solving again from `revisit` resumes the schedule.
- **Dates:** a revision can be dated today or any past day, never in the future and never before the previous milestone (422 otherwise). Editing the latest revision re-dates the next step. Comparisons are by UTC calendar day.
- **Changing the schedule** (`PUT /api/sheets/settings`) re-dates the next revision of every solved problem in that sheet; revisions already made are kept. Progress is per `topic_tag`, so the schedule of the sheet an action is made from applies to it.
- **No revision needed:** `PATCH /api/progress/:topic_tag {no_revision: true}` (`user_problem_progress.no_revision`, solved problems only) takes a problem out of revising: no due date, history kept, new revisions refused (409). `{no_revision: false, sheet_id}` resumes the schedule from the latest milestone. Marking the problem `todo` clears it.
- **UI:** clicking the revision chip (list view) or cell (table view) opens the revision panel (`RevisionPanel`): a **No revision needed** checkbox, then one checkbox per step with its done date or due/projected date. Check the next step to mark it revised today (a toast offers Undo) and uncheck the latest done one to undo it; the other steps are locked, so the order always holds. A pencil beside a step (and **Revised on another day**) opens the browser's calendar right away and saves the picked date, with no extra field or Save button; **Reset** clears the revisions.
- **Code:** `backend/internal/sheets/schedule.go` (pure rules), `revision.go` (repo), `frontend/lib/sheets/revision.ts` (the same state on the client, tested in `revision.test.ts`).

### View preferences (kept on the account)

The list/table choice and the grouping are saved per user (`user_sheet_preferences`, migration 022), not in the browser, so they follow the user to another browser or device. The toggles always put their choice in the URL (`?view=list|table`, `?group=none|topic|difficulty`) and save it when clicked (`saveSheetPreferencesAction`). The page resolves **URL, then the saved preference, then the default (list, no grouping)**, so a bare `/sheets/<slug>` opens the way the user last left sheets while a shared link with explicit parameters still opens exactly as written. Status filters stay in the URL only.

### Saving progress (debounced and bulk)

Every status, star and revision change on the sheet page goes through one per-page save queue (`ProgressSyncProvider`, `lib/sheets/save-queue.ts`) instead of one request per click:

- **Debounce:** changes wait 500 ms of quiet (3 s at most, however busy the clicking) and are then sent as ONE `POST /api/progress/bulk`, oldest first, one at a time. Adjacent repeats of a plain value (star, no revision, due date) collapse; status and revision changes are kept exactly as clicked because the result depends on the state before them.
- **Instant UI:** the page shows a click's result at once. `lib/sheets/progress-ops.ts` (`applyOps`) predicts what the server will store using the same rules as the backend, `useOptimisticItem(s)` applies the still-queued changes to the server data, and the server's answer replaces the guess. Keep `applyOps` and `backend/internal/sheets/revision.go` in sync.
- **No flicker:** after a save the server's answer stays on screen for a few seconds (`SaveQueue.confirmedFor`), so the view never steps back to the old values in the gap before the refreshed page data arrives, and the table only rebuilds its rows when what they show changes.
- **Failure:** a rejected batch is all-or-nothing on the server; the page drops the queued changes, shows the saved state again and toasts the reason (naming the problem).
- **Leaving:** the queue flushes when the tab is hidden or the page unmounts, and closing the tab with unsaved changes asks first.
- **Not queued:** note autosave has its own debounce, and sheet-level actions (settings, add/remove problems) are still single requests.

### Notes View

The sheet page renders a split view (`SheetSplitView`): the existing checklist table on the left (sticky on desktop), and a scrollable feed of every item's rich-text note on the right (`SheetNotesPanel`), one TipTap editor per problem. Scrolling the notes feed highlights the matching row on the left (`IntersectionObserver`, same scroll-spy pattern as the course TOC); clicking a row scrolls the feed to that problem's note. Editors mount lazily as their block nears the viewport — large system sheets (Striver A2Z ships ~450 items) would otherwise instantiate hundreds of ProseMirror instances at once.

### Table View

`?view=table` swaps the split view for a Notion-style grid (`SheetGridView`, the vendored `notion-table` web component in `frontend/vendor/notion-table/`, client-only via `next/dynamic`). Columns: Status and Star (checkbox cells; Status cycles To do → Done → Revisit), Day (only when some problem has one; comes from `sheet_items.metadata->>'day'`), Topic, Problem (the name links to its `external_url`), Difficulty and Revision (one clickable cell showing `1/4 · in 3d`, `due today`, `2d overdue`, `4/4 done` or `No revision needed`, tinted by urgency; clicking it opens the revision panel). Grouping (Topic/Difficulty, one collapsible grid per group) and the status chips work here too, and a column that a grouping or a single status filter already states is hidden. The notes panel only applies to the list view.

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
      "in_sheets": ["striver-a2z", "neetcode-150", "blind-75"],
      "in_sheet_count": 3,
      "status": "done",
      "solved_at": "2024-06-15T00:00:00Z",
      "revision_at": "2024-06-22T00:00:00Z",
      "notes": ""
    }
  ]
}
```

---

## Database Schema

```sql
sheets (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name             TEXT NOT NULL,
  slug             TEXT UNIQUE NOT NULL,
  description      TEXT,
  category         TEXT,
  is_system        BOOLEAN DEFAULT false,             -- true = platform-seeded
  created_by       UUID REFERENCES users(id) ON DELETE SET NULL,
  source_sheet_ids UUID[],                            -- for combined sheets only
  created_at       TIMESTAMPTZ DEFAULT now(),
  updated_at       TIMESTAMPTZ DEFAULT now()
)

sheet_items (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  sheet_id     UUID NOT NULL REFERENCES sheets(id) ON DELETE CASCADE,
  title        TEXT NOT NULL,
  topic_tag    TEXT NOT NULL,   -- normalized slug: "two-sum"; overlap detection key
  category     TEXT,
  difficulty   TEXT,
  external_url TEXT,
  order_index  INT NOT NULL DEFAULT 0,
  metadata     JSONB NOT NULL DEFAULT '{}',   -- free-form per-item data, e.g. {"day": 3}
  created_at   TIMESTAMPTZ DEFAULT now()
)

user_sheets (
  user_id   UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  sheet_id  UUID NOT NULL REFERENCES sheets(id) ON DELETE CASCADE,
  role      TEXT NOT NULL DEFAULT 'subscriber',  -- 'owner' | 'subscriber'
  added_at  TIMESTAMPTZ DEFAULT now(),
  revision_intervals INT[],                      -- days per revision step; NULL = default [1,3,5,7]
  PRIMARY KEY (user_id, sheet_id)
)

-- One row covers every sheet sharing the same topic_tag — cross-sheet progress
user_problem_progress (
  user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  topic_tag   TEXT NOT NULL,
  status      TEXT NOT NULL DEFAULT 'todo',  -- 'todo' | 'done' | 'revisit'
  solved_at   TIMESTAMPTZ,
  revision_at TIMESTAMPTZ,                  -- next revision due; NULL when none/complete
  review_count INT NOT NULL DEFAULT 0,      -- revisions done = rows in user_problem_reviews
  notes       JSONB NOT NULL DEFAULT '{}',  -- TipTap doc JSON
  PRIMARY KEY (user_id, topic_tag)
)

-- One row per revision actually done (review_no 1 = first revision after solving)
user_problem_reviews (
  user_id     UUID NOT NULL,
  topic_tag   TEXT NOT NULL,
  review_no   INT NOT NULL,
  reviewed_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (user_id, topic_tag, review_no),
  FOREIGN KEY (user_id, topic_tag) REFERENCES user_problem_progress ON DELETE CASCADE
)
```

### System-Seeded Sheets (inserted in migration, `is_system = true`)

| slug | name | category |
|---|---|---|
| `striver-a2z` | Striver's A2Z DSA | DSA |
| `neetcode-150` | NeetCode 150 | DSA |
| `blind-75` | Blind 75 | DSA |
| `grind-169` | Grind 169 | DSA |
