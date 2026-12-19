# Paths + notebook merge plan

Goal: one learning model. A **topic** (notebook page) is the single unit; a **path** is an ordered, scheduled playlist of topics. Notes, stars, done-ness and revision live once, on the topic, and both the path screens and `/learning/subjects` read the same rows.

## Today: two models that already share a key

`path_items.topic_tag` and the notebook's `concept_key` are the same string. `knowledge/concept_paths.go` already joins on it (`path_items` ⋈ `user_paths` ⋈ `path_item_acks` ⋈ `user_problem_progress`). Nothing enforces it, and each side keeps its own copy of the per-topic data.

| Per-user, per-topic fact | Path side | Notebook side |
|---|---|---|
| Topic identity | `path_items.topic_tag` | `concept_key` on `concept_sections`, `user_concept_state`, `learning_questions`, `concept_attempts`, `concept_links` |
| Folder / subject | `paths.category`, `path_items.category`, `path_items.group_path` | `concept_sections.subject`, repeated on every section row |
| Notes | `user_problem_progress.notes` (jsonb) | `concept_sections` (blocks), `learning_questions.notes` |
| Star | `user_problem_progress.is_starred` | `learning_questions.starred` |
| Done / status | `user_problem_progress.status`, `solved_at`, `path_item_acks` | `user_concept_state.status` (new, gap, stuck, known, mastered, suppressed), `concept_attempts` |
| Revision | `user_problem_progress.no_revision`, `user_paths.revision_intervals`, `srs_items`, `srs.ProblemReviewCountSQL` | point level and due date in `user_concept_state` and `learning_questions` |
| Link note → path | none | `concept_sections.path_id` |

Users who use both see different stars, notes and "done" states for the same topic.

## Target model

```
paths ──< path_items (topic_key) >── user_topics (user_id, topic_key)  ◄── the page row
                                        │
                                        ├──< concept_sections   (blocks, path_id)
                                        ├──< learning_questions (points)
                                        ├──< user_concept_state (point mastery)
                                        └──< concept_attempts   (event log)
user_paths (schedule, revision_intervals) ── drives what is due today, not where data lives
```

- **`user_topics`** is a rename of `user_problem_progress`, which is already keyed `(user_id, topic_tag)`. It gains `subject` and becomes the page row. Columns: `user_id, topic_key, subject, status, solved_at, starred, no_revision, updated_at`.
- **`path_items.topic_tag`** is renamed `topic_key`. It keeps the item's path-only fields (`title`, `order_index`, `day_offset`, `estimated_minutes`, `cue_text`, `item_type`, `resource_*`, `external_url`).
- **Notes** live only in `concept_sections`. Path notes become sections with `path_id` set. Question notes become sections linked to the question (`concept_links` with `ref_type='question'`).
- **Done** comes from `user_topics.status`, updated by attempts (hit or taught) or a manual tick. `path_item_acks` is folded in.
- **Revision**: one due source per point (`user_concept_state`). `srs_items` with `subject_type='problem'` and the path's `revision_intervals` feed into it.

## One copy of each fact

Both screens (path and notebook) read and write the same rows:

| | Today | After |
|---|---|---|
| Notes | Path → `user_problem_progress.notes`. Notebook → `concept_sections`, plus a separate `learning_questions.notes` per question | Only `concept_sections`. A note written from a path gets `path_id`, and a question's notes become a block on its topic page linked to the question. Both screens show the same blocks |
| Done | Path → `path_item_acks` and `upp.status` (todo, done, revisit). Notebook → point status in `user_concept_state` | One `user_topics.status` in the shared notebook enum, set by a tick on either screen or by attempts; done is global per topic |
| Revision | Path → `srs_items` and `user_paths.revision_intervals`. Notebook → its own point due dates | One due date per point. Path "due today" and notebook "Start revision" read it. `revision_intervals` only sets the spacing |

## Fields to merge or drop

| Field / table | Action |
|---|---|
| `user_problem_progress` | Rename to `user_topics`, `topic_tag` → `topic_key`, add `subject` |
| `user_problem_progress.notes` (jsonb) | Backfill into `concept_sections` (one section per note, `source='path'`, `path_id` from the item), then drop |
| `learning_questions.notes` | Backfill each non-empty note into a `concept_sections` block on the question's topic (kind `note`, title = question title), linked through `concept_links`, then drop. The question tab edits that block |
| `user_problem_progress.is_starred` | Rename to `starred`. This is the topic star; the question star stays on `learning_questions` |
| `path_item_acks` | Backfill to `user_topics.status='done'` (`solved_at = acked_at`), then drop the table |
| `concept_sections.subject` | Copy to `user_topics.subject` (most recent section wins), then drop the column. Folder moves become one-row updates instead of rewriting every section (`knowledge/restructure.go`) |
| `path_items.category` | Drop: `group_path[1]` already carries it. Verify no reader first |
| `path_items.topic_tag` | Rename to `topic_key`, add an index on `(topic_key)` |
| `srs_items` rows with `subject_type='problem'` | Move to point-level due dates, then delete those rows. Card and annotation rows stay |
| `user_path_preferences.group_by/view` vs notebook prefs (`/api/concepts` prefs) | Keep both. They are per-screen view settings, not duplicate data |

## Phases (one PR each, expand → backfill → switch reads → contract)

1. **Expand (migration only).**
   - Create `user_topics`: rename `user_problem_progress` and add a compat view under the old name so current code keeps working.
   - Add `user_topics.subject` (nullable) and the `path_items(topic_key)` index.
   - No behaviour change.
2. **Backfill (one migration, run once, in a transaction per batch).**
   - Subject from `concept_sections`.
   - Acks to status `done`.
   - `upp.notes` to sections.
   - `learning_questions.notes` to sections linked to their question.
   - Problem `srs_items` to point due dates.
   - Idempotent: re-running skips rows already moved (`ON CONFLICT DO NOTHING`, `source='path'` fingerprint).
3. **Switch writes, then reads, in Go.**
   - `paths/*` (repo, today, day, due, week, revision, replan, presence, buddies, import_solved): write status, star and notes to `user_topics` and `concept_sections`.
   - `knowledge/*`: read subject from `user_topics`.
   - `learnhub`, `activity`, `profile`, `rewards`, `assignments/state.go`, `mcpconnect` tools: switch to the new names.
   - One shared `topics` package owns the "topic state" queries (DRY rule 1), so each caller stops writing its own SQL.
4. **Frontend.**
   - Path item → opens the topic as an editor tab (`ROUTES.learningConcept`).
   - Explorer gets a third grouping: **Paths** (items in `day_offset` order) next to Subject and Status.
   - Path screens show the notebook's star, status and notes.
   - The topic page shows "In paths: …" (`conceptPaths` already returns it).
   - The question tab's Notes field edits the question's block, so it shows on the topic page too.
5. **Contract (migration).**
   - Drop the compat view, `path_item_acks`, `user_topics.notes`, `learning_questions.notes`, `concept_sections.subject`, `path_items.category`, and the problem rows in `srs_items`.
   - Only after one release with phase 3 live.
6. **Docs and index.** Update `docs/paths.md`, `docs/subject-notebook-plan.md`, `docs/knowledge-memory-plan.md` and `docs/erd.md`, then regenerate the code index.

## Decisions (agreed 2026-12-19)

1. **Done is per topic, everywhere.** Finishing a topic in one path ticks it in every path and in the notebook.
   - `path_item_acks` goes away.
   - So does the "done on this sheet" vs "solved elsewhere" split in `paths/repo.go` (`doneOnSheetSQL` / `solvedElsewhereSQL`). Both become one "done" check on `user_topics.status`.
2. **One status vocabulary.** Topics and points share the notebook enum: `new, learning, gap, stuck, taught, fixed, known, mastered, suppressed`.
   - **Path values map once in the backfill:**
     - `todo` → `new`
     - `done` → `known`
     - `revisit` → `gap` (done but due for another look)
   - **Done** means `taught, fixed, known` or `mastered`.
   - **Topic status is stored on `user_topics`.** A tick sets `known`. Attempts update it through the same rules as points. A topic with any `stuck` or `gap` point shows that status until it is fixed.
   - **Code to change:** `validProgressStatuses` (`paths/handler.go`), the `revision.go` switch, and the path UI's status picker use the new enum.
   - **The old CHECK constraints are replaced by one.**
3. **Buddies share topic notes.** When `*_shares_notes` is on, a buddy sees the topic's `concept_sections` blocks whose `path_id` is the shared path. They no longer see `upp.notes`.

## Status (2026-12-19, branch `feat/paths-notebook-merge`)

Phases 1–4 and 6 are built. **Phase 5 (contract) is the remaining step**: no migration in this branch drops or deletes anything.

- **Phase 1:** migration `004_user_topics.sql` renames `user_problem_progress` → `user_topics` (`topic_tag` → `topic_key`, `is_starred` → `starred`), adds `subject` and `updated_at`, maps `todo/done/revisit` to `new/known/gap` under one 9-value CHECK, and leaves a compat view `user_problem_progress` with the old column names. `path_items.topic_tag` → `topic_key` (index renamed). `concept_sections.kind` allows `note`.
- **Phase 2:** migration `005_user_topics_backfill.sql` (idempotent): acks → `known`, `subject` from sections or points, topic status from points, `learning_questions.notes` → note blocks linked by `concept_links` (`ref_type='question'`). `upp.notes` (TipTap JSON) → note blocks needs the Go TipTap→markdown converter, so it runs as the one-shot job `topics.notes_backfill.v1` (`jobs/handlers/topic_notes_backfill.go`), enqueued at start-up; it never overwrites a note block that already exists.
- **SRS merge left out.** Point due dates live in `srs_items` (`subject_type='point'`, `subject_id='concept/point'`); path revisions live in `srs_items` with `subject_type='problem'` and `subject_id` = the topic key, plus `user_topics.revision_at`. A topic-level due date has no point to move to, and the problem rows are already keyed by the same string as the topic, so they stay as they are. Revisit only if topic revisions should become point reviews.
- **Phase 3:** package `internal/topics` owns topic state (`DoneSQL`, `SolvedSQL`, `SetState`, `SetStarred`, `SetSubject`, `SaveNote`, `SaveQuestionNote`, `SyncFromPoints`). Every reader and writer named above switched; `path_item_acks` is no longer read or written; `solved_elsewhere` is gone from the API. JSON names are unchanged (`topic_tag`, `is_starred`, `notes` as TipTap JSON).
- **Phase 4:** status picker with the new enum and a notebook link in the path notes panel, path grouping in the notebook explorer, `note` section kind, question notes say where they live.

### Phase 5 (to do, after one release with phase 3 live)

Back up first and ask before running on prod. Drop: the `user_problem_progress` compat view, `path_item_acks`, `user_topics.notes`, `learning_questions.notes`. Keep `srs_items` problem rows (see above). `path_items.category` is still read (`paths/repo.go` category lists, the note's subject fallback in `topics.writeNote`), so it stays. `concept_sections.subject` is still the notebook folder, so it stays.

### Decisions made while building

- The concept list is still built from points and sections; `user_topics.subject` follows notebook moves and is only a fallback for path items.
- Renaming a topic does not move its `user_topics` row.
- Profile and rewards "solved" counts only count topics in one of the user's paths.
- Buddy note sharing filters on the note block's `path_id` (the path it was first written from).
- Activity "by day" path events are one per topic, not one per path.
- Rollout: until old pods are gone, an old pod writing `todo/done/revisit` fails the new CHECK.
- User-made path items have uuid topic keys, so their notes open a notebook topic named by that uuid.

## Risks and checks

- **Data volume:** `user_problem_progress` and `path_item_acks` sizes need measuring on prod before the backfill. Batch the backfill if they are over ~100k rows.
- **Ordering:** every path query that joins `upp ON topic_tag` (about 15 files) must move in the same PR as the rename, or be covered by the compat view.
- **Tests:** keep only what can break:
  - Backfill idempotency.
  - Done-ness from attempts.
  - Due dates after the SRS move.
  - Tenant scoping of `user_topics`.
  - Run these with `make test-backend`, or as prebuilt test binaries on the Oracle box against its local Postgres, one package at a time.
- **Rollback:** phases 1–4 are reversible; the compat view keeps old readers working. Phase 5 is the only destructive step: back up the dropped columns and tables first, and ask before running it on prod.

## Verified (2026-12-19)

- Prod volume: 106 `user_problem_progress` rows, 93 `path_item_acks`, 1 question with notes, 2,531 path items. The backfill runs in one pass; no batching needed.
- `revision_plans` / `revision_plan_topics` are course-module recommendations keyed by `module_id`; they do not overlap with topics.
- The DB tests of every affected package (db, paths, knowledge, rewards, profile, srs, activity, assignments, jobs/handlers, mcpconnect, digest) pass on the branch.
