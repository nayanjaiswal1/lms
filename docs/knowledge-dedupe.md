# Knowledge dedupe

One copy of each piece of knowledge, whoever writes it (web UI or any AI session over MCP) and whatever title or
category they use. Code: `backend/internal/dedupe`. Migration `073_knowledge_dedupe.sql`.

## Identity

- A path item's **topic** is its `topic_tag`. Items that share a tag share progress, notes, revision schedule and
  review log. Each sheet still has its own confirmation (`path_item_acks`), so a topic done in one path shows as
  "solved elsewhere" in another until confirmed there (unchanged behaviour).
- Counts across paths (learn hub totals) count distinct topics; due revisions and next tasks list a topic once.

## What happens on write

| Write | Certain match | Possible match | No match |
|---|---|---|---|
| Path item, same path | folded into the existing item (description appended), `outcome: merged` | added, pair queued for review | added |
| Path item, other path | added **linked** to the existing topic (`outcome: linked`), unless `DEDUPE_AUTO_LINK=false` or the tag is a roadmap tag | added, pair queued | added |
| Journal entry (web) | `409 {code: "duplicate", duplicate}`; the client offers "Update existing" or "Save as new" (`allow_duplicate`) | same | created |
| Journal entry (MCP) | the call fails naming the entry; the AI rewrites it with `entry_id` or passes `allow_duplicate` | same | created |
| Category (both) | snapped to an alias the user merged, else to the most-used existing spelling with the same key (`Projects` -> `Project`) | | kept |

*Certain* = the same title key (`dedupe.Norm`: case, punctuation, `&`/and, plural s), or embedding cosine at or
above `EMBED_AUTO_THRESHOLD`. *Possible* = cosine at or above `EMBED_DUP_THRESHOLD`; without embeddings, title
trigram similarity at or above 0.6. Titles that differ only in numbers ("Day 1" / "Day 2") are never paired.
Nothing ambiguous is merged without the user.

## Versions

Editing a journal entry keeps the replaced text in `knowledge_versions` (one version per 10 minutes per source,
newest 50 listed). `GET /api/entries/{id}/versions`, `POST /api/entries/{id}/versions/{version}/restore`; a
restore keeps the text it replaces, so it can be undone too.

## Review inbox (existing messy data)

The scanner (`Matcher.Scan`) compares a user's journal entries with each other, the items of the paths they own
with each other, and their category names. Signals: same title key, title trigram >= 0.5, shared rare words
("both mention: jwt", idf-weighted overlap >= `DEDUPE_TERM_OVERLAP`), and cached embeddings when configured.
It runs nightly (`dedupe.scan`, 02:30, accounts changed since their last scan) and on demand.

| Route | |
|---|---|
| `GET /api/review/duplicates?kind=&offset=` | pending pairs with both sides, strongest first, 50 per page |
| `GET /api/review/duplicates/count` | for the nav badge |
| `POST /api/review/scan` | scan now |
| `POST /api/review/duplicates/{id}/merge` `{keep: "a"\|"b"}` | merge, returns `{batch}` |
| `POST /api/review/duplicates/{id}/dismiss` | never suggest the pair again |
| `POST /api/review/merges/{batch}/undo` | reverse a merge |

Journal pairs need `content.entries`, item pairs `content.paths`.

### Merging

- **Entries**: the kept entry gets the other's text under *Merged from "Title" (date)* (skipped if already
  contained; refused past 20,000 characters); tasks move to it; the other is deleted. Any two entries can be merged,
  not only same-day ones.
- **Path items**: one topic tag survives (the retired tag must belong only to paths the user owns). Every user's
  progress on the two topics is combined: furthest status, earliest solve, both notes, both review logs renumbered
  by date, the sooner next revision, both confirmations. Same path: the other row is removed. Different paths: both
  rows stay, now one topic.
- **Categories**: every use is renamed and the variant becomes an alias.

Every merge snapshots what it changes; undo restores it exactly. Reviews logged after the merge stay on the kept
topic.

## Configuration

| Env | Default | |
|---|---|---|
| `EMBED_BASE_URL`, `EMBED_MODEL`, `EMBED_API_KEY` | unset | Embeddings (any OpenAI-compatible endpoint). Unset: title-only matching |
| `EMBED_DUP_THRESHOLD` / `EMBED_RELATED_THRESHOLD` | 0.88 / 0.78 | Possible duplicate / related |
| `EMBED_AUTO_THRESHOLD` | 0.93 | Cosine at which a match is certain (auto fold/link). 0 = only identical title keys are certain |
| `DEDUPE_AUTO_LINK` | true | Link a certain match in another path; false = add and queue it instead |
| `DEDUPE_TERM_OVERLAP` | 0.4 | Shared-rare-word score that makes a scanner suggestion |

## Limits

- The scanner compares pairs in memory: up to 3000 entries and 3000 items per user, embeddings over the newest
  1500, at most 300 new suggestions per scan.
- A merge whose result was merged again later can only be undone after the later one (`409`).
