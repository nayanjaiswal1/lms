# Subject notebook (one page per concept, no duplicate notes)

A subject (Django, English, DSA) holds one page per concept. Notes, mistakes, revision cards, attempts and interview questions for that concept show on that page. A note about a covered concept is merged, never stored twice. An AI client reads one small timeline of what is going on (interviews, status, due work).

## Why (prod data, 2026-11-12 to 11-23)

- 140+ mistake labels for ~10 real topics (`grammar` 33, `Grammar` 11, `English grammar` 7): the same fact stored under several names.
- Journal entries are flat, and the duplicate check only warns. The journal is the wrong primitive for this, so it is not used.
- `get_learning_context` had no per-subject coverage, so the AI could not tell what was already written.
- No record of interviews, rounds or outcomes.
- Not analysed: ideapad request logs (no access path checked). Findings come from the MCP read tools.

## Design (built on the #422 knowledge layer)

Subject = `cluster_key`, concept = `concept_key` in `user_concept_state`. No new concept table.

| Piece | Where |
|---|---|
| Notes per concept | `concept_sections` (047). Kinds: explanation, example, gotcha, qa, problem, session, note (`note` = a path note or a question's notes, see `docs/paths-notebook-merge-plan.md`). Unique `(user_id, concept_key, fingerprint)`; near-duplicate bodies are skipped; per-concept advisory lock; order in 049. |
| Write | MCP `record_knowledge` saves items, then sections (snaps the concept to an existing one). REST `POST /api/concepts/.../sections` is exact (no snapping). |
| Read before write | MCP `get_learning_context(topic)` returns covered section titles, gaps, due revisions. |
| Mistake labels | `mistakes/snap.go` snaps `log_mistake` category to an existing label (trigram 0.6). Idempotent backfill job `mistake_labels_backfill`, original kept in `meta.category_original`. |
| Duplicate paths | `paths/similar.go`: `create_path` returns the similar path (`created=false`, `similar_paths`) unless `force_new`. |
| Timeline | Migration 048: `calendar_events` gets `kind`, `status`, `company`, `round`, `notes`. `GET /api/timeline` and MCP `get_timeline` return one capped feed (about 1,200 tokens). Sections and attempts only for users with `knowledge_memory`. |
| Weekly patterns | Migration 050 `user_learning_patterns` (one jsonb row per user). Job `knowledge.patterns` (Monday 03:00 UTC, SQL only, overwrites the row so reruns are safe) computes, over the last 28 days of `concept_attempts` (mistakes arrive there as `source=mistake`): top `err_sig` per concept (2+ times; `knowledge.CleanSig` drops values that are not error signatures, such as instructions to the assistant, multi-sentence or long text, here, on write and when the snapshot or a point's sig is read), concepts missed in 3+ distinct `conn_id` sessions, subjects idle 7-90 days. `GET /api/knowledge/patterns` (same permission and `knowledge_memory` gate as the other knowledge routes); `get_learning_context` adds `patterns` capped at 3 per list. |
| UI | `/learning/subjects`, `/learning/subjects/[subject]`, `/learning/subjects/[subject]/[concept]`. Edits are debounced and batched; view/grouping prefs live on the account. The explorer groups by subject, status or path (`notebook_group` = `subject` \| `status` \| `path`; a topic sits under the first path the user tracks that holds it, else "Not in a path"). |
| Paths | A topic is the unit shared with paths: `user_topics` (one row per user and topic) holds its status, star and subject for both screens, and `path_items.topic_key` = `concept_key`. Path notes and question notes are `note` blocks on the topic page. Plan and status: `docs/paths-notebook-merge-plan.md`. |

## Not built yet

- Path-item revisions in the timeline. (Timeline strip is built: top of `/learning/subjects`.)
- Per-call MCP history beyond logs: each `/mcp` tool call now logs `mcpconnect: tool call` (tool, status, duration, args hash, `repeat`), but nothing is stored in a table.
