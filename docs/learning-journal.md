# Learning Journal

A personal, day-by-day log of what the user learned — free-typed category/subcategory tags, full CRUD, own MCP scope.

> **Storage (migration 075).** A journal entry is a `concept_sections` row (`source='journal'`, `kind='session'`), id unchanged: `category` is `subject`, `subcategory` is `concept_key`, plus `entry_date` and `path_id`. `entries` holds diary pages only. The `/api/entries` journal routes and MCP tools keep their shape and read the notebook table, so `/learning/subjects` shows every journal entry as a session section. The topics view that used to live on the journal page is gone; the journal page links to the notebook instead. Section bodies are capped at 20000 characters (journal entries and notebook sections share the cap).

---

## Overview

Unlike the [Activity tracker](activity.md) (read-only aggregation of module/quiz/lab/SRS events) and [Habits](overview.md) (lifestyle habit tracking), the Learning Journal is a manual "what I learned today" log the user writes themselves — one entry per topic, dated, under a category → subcategory path they type (Backend / Redis, DSA / Graphs, English / Modal Verbs, ...), no fixed enum on either level.

**v1 has no bespoke AI endpoint of its own.** No auto-structuring of raw notes, no gap-detection, no "needs review" nudges — none of that is built. The only AI-adjacent behavior is duplicate/similar-topic detection on create (`Repo.FindSimilarEntries`, Postgres `pg_trgm` title similarity, same `> 0.3` threshold `internal/roadmap/matcher.go` uses) — purely informational, never merges or blocks. Beyond that, AI access is entirely through the [AI Connector](ai-connector.md)'s `journal:manage` MCP tools — a connected client's own reasoning is the only "AI" in this feature.

---

## UI Layout

A single vertical timeline, newest entry first — a center spine on desktop (cards alternate left/right), a left-aligned spine on mobile. Each entry is a collapsed row (`Aug 11 · English / Modal Verbs` + title) that expands in place on click to show full content; no separate day-group headers, no pan/zoom canvas.

```
┌─ Learning Journal ──────────────────────────────────────────┐
│ [Search…]                                  [+ Add Learning] │
│ [All] [English] [Backend] [DSA]                              │
│         [All Backend] [Redis] [Postgres]                     │
│                                                                │
│  ●──[Aug 11 · English/Modal Verbs]  Can vs Could         ⋮▾ │
│  │                                                            │
│  │        [Aug 10 · Backend/Redis]  Redis Queues     ⋮▾──●  │
└────────────────────────────────────────────────────────────┘
```

Category chips are two rows: the top row picks a category, and once one is picked a second row (indented) narrows by that category's subcategories — `[All <category>]` plus each subcategory seen under it. Category, subcategory, and search are AND-combined URL-state filters that trigger a normal server refetch of the shared day feed (`lib/server/days.ts#getLearningDays` with `types=note,task`, category→subject, subcategory→concept) — no client-side graph layout to preserve, so no shallow-routing trick is needed. Picking a different top-level category clears the subcategory filter.

---

## API Endpoints

| Method | Path | Purpose |
|---|---|---|
| GET | `/api/entries` | List the caller's entries, optional `?category=`, `?subcategory=` (only meaningful alongside `category`), and `?q=` filters |
| GET | `/api/entries/categories` | The caller's category → subcategories tree: `[{category, subcategories: [...]}]`, ordered by category then subcategory |
| GET | `/api/entries/{id}` | Get one entry |
| POST | `/api/entries` | Create an entry — response includes `similar_entries` (see below) |
| PATCH | `/api/entries/{id}` | Partial update, nil fields unchanged |
| DELETE | `/api/entries/{id}` | Delete an entry |

Gated on permission `content.entries`. No `org_id` scoping — entries are user-owned only, same as `paths`/`habits`.

---

## Database Schema

```sql
entries (entry_type=journal) (
  id, user_id, entry_date date, category, subcategory, title, content,
  created_at, updated_at
)
```

- `entry_date` defaults to `CURRENT_DATE` but is settable, so a user can log a past day.
- `category` and `subcategory` are both required free-typed strings (1-60 chars each) — not an enum, not an array, and no FK between them (a subcategory string is only ever interpreted relative to the category on the same row). Added in `018_journal_subcategory.sql` on top of the `017_learning_journal.sql` baseline. Multi-category-per-entry later is an additive `text[]` migration, not a rewrite.
- Indexes: `(user_id, entry_date DESC, created_at DESC)` for the timeline read, `(user_id, category, subcategory)` for the filter chips (also serves plain category-only lookups as a prefix), and a GIN trigram index on `title` backing `FindSimilarEntries`.

---

## Similar-Entry Detection

`Repo.FindSimilarEntries(userID, title, excludeID)` returns the caller's own entries whose title clears the trigram similarity threshold against a given title — cross-category on purpose, since the same topic can resurface under a differently-typed tag. Called automatically after `CreateEntry` (surfaced as `similar_entries` in the create response) and exposed standalone as `list_journal_entries` with `similar_title`, so a connected AI can check before logging a near-duplicate.

`ponytail: title-only trigram match, the same mechanism courses already trusts for this; upgrade to pgvector/embedding similarity over content only if trigram misses too many semantically-similar-but-differently-worded entries in practice.`

---

## MCP Tools

Three tools under the `journal:manage` scope — `list_journal_entries`, `save_journal_entry` (create, or edit with `entry_id`), `delete_journal_entry`. Full tool definitions and the scope's security notes live in [docs/ai-connector.md](ai-connector.md#journalmanage--the-personal-learning-journal-one-scope-like-pathsmanage).

---

## Search & Filter

`q` is a plain `ILIKE '%term%'` scan over `title`/`content` — no full-text search infra (`tsvector`/`pg_trgm` beyond the title-similarity index above) since this is a personal-scale table with no volume problem to justify one. `category` and `subcategory` are both exact matches; `subcategory` is only applied alongside `category` (the frontend never sends one without the other). All AND-combine when present together.

## Paths and the notebook share one key

A path item's `topic_tag` is the notebook's `concept_key`. `GET /api/concepts/{key}` returns `paths`: every followed path that holds an item with that tag, with the user's done state (the topic's `user_topics` status). A tag with a followed path item but no notes or points still opens as a topic named after the path. A topic held by a followed path is labelled with that path item's title (a problem shows "Two Sum", not `two-sum`) in the notebook tree, the subject list and the page heading; a topic in no followed path shows its key. Path progress and notebook state share one `user_topics` row per topic (see [paths-notebook-merge-plan.md](paths-notebook-merge-plan.md)); `idx_path_items_topic_key` serves the lookup.

## Restructuring the notebook, and undo

`POST /api/notebook/restructure` renames or merges a subject (a subject is only a label on its topics, so renaming onto an existing name merges), renames or merges a topic, moves a topic to another subject, or deletes a topic. Topic renames reuse `Organize`, so a point that lands on its twin is merged the way it always was; the topic's notes follow once it has no points left, and its "Learn with AI" path item is repointed or dropped when the target already has one.

Before any change the affected topics are snapshotted into `notebook_undo` (migration 078), one slot per user, as JSON of every table that carries them: points, attempts, saved questions and their attempts, JD links, notes, links, review schedules and the user's own "Learn with AI" path items. `POST /api/notebook/undo` clears those rows for the same topics and reinserts the snapshot, inside one transaction. The slot expires after 15 minutes and holds one change, because a snapshot goes stale as soon as the topics are edited by anything else. Progress ticked on a path item that a merge removed is not restored, since acks hang off the item rather than the topic.

## Duplicate questions

Saving a question already matches by title fingerprint and trigram similarity. Older data still holds copies (`… (2)`, `… (3)`) from the migration that gave each point its own question. `GET /api/learning/questions/duplicates` groups questions of one topic whose titles match once a trailing `(N)` is stripped; the copy with the most attempts, then the longest answer, is listed first as the one to keep. `POST /api/learning/questions/merge-duplicates` merges every group: attempts and JD links move to the kept question, answer, takeaways, notes, star and importance are combined, the copies are deleted and their points merge into the kept one. It uses the same undo slot.

The MCP connector gets the same two things: `get_notebook` without a subject lists `duplicate_questions`, and `organize_notebook` accepts `merge_questions` alongside `moves`. The merges run first, then the moves, each in its own transaction.

## Images and diagrams in notes and answers

`JournalMarkdown` renders every notebook answer and note, including each block of a topic page in Read view. A topic page opens in Read view unless the user picked Edit (saved per account, `?view=` overrides); Edit shows the block controls (kind, reorder, delete). `![alt](https://…)` shows an image (https only; other schemes are dropped), and a fenced block tagged `mermaid` renders as a diagram through the shared `MermaidDiagram` (strict security level, theme-aware). Images are linked, not uploaded: there is no per-user image storage yet.
