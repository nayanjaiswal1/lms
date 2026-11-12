---
kind: lesson
id_key: interview-prep-45/note-pagination-keyset
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Pagination and Keyset (Seek) Method"
position: 21
estimated_minutes: 15
source:
    - knowledge/backend/api/pagination.md
---

The REST API design lesson already compares offset and cursor pagination and shows the composite `(created_at, id)` tuple comparison. This adds the formal "keyset / seek method" name, the cursor-encoding rules, the response shape, the page-size cap gotcha and the interview checklist.

## Offset vs cursor in SQL

Pagination splits a large dataset into chunks for performance and UX.

```sql
SELECT * FROM users
ORDER BY id
LIMIT 10 OFFSET 20;  -- page 3 (skip 20, take 10)
```

```text
page = 3, limit = 10
offset = (page - 1) * limit = 20
```

Offset: simple, can jump to any page; slow on large datasets (the DB still scans skipped rows) and inconsistent if data changes.

```sql
SELECT * FROM users
WHERE id > 20        -- last seen id (cursor)
ORDER BY id
LIMIT 10;
```

Cursor: fast and consistent (no duplicate/skipped rows on insert/delete); can't jump to an arbitrary page.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-pagination-sql-q1", "type": "mcq", "prompt": "Why does OFFSET 1000000 LIMIT 10 get slow?",
    "options": [{"id":"a","text":"The DB still scans and discards the skipped rows"},{"id":"b","text":"LIMIT disables indexes"},{"id":"c","text":"OFFSET locks the table"},{"id":"d","text":"It sorts twice in the client"}],
    "correct": "a", "explanation": "Offset cost grows with the offset (O(n)); keyset seeks straight past the last seen key via an index." }
] }
```

## Keyset pagination (the formal name for cursor-based)

"Cursor-based" is the API-facing name. **Keyset pagination** (the **seek method**) is the SQL-level technique: the cursor is the actual value(s) of the last row's sort key(s), used in a `WHERE` clause to seek past everything already seen.

Single-column:

```sql
SELECT * FROM users
WHERE id > 20            -- last row's id from the previous page
ORDER BY id
LIMIT 10;
```

Composite, needed once the sort column isn't unique:

```sql
SELECT * FROM posts
WHERE (created_at, id) < (:last_created_at, :last_id)   -- tuple/row comparison
ORDER BY created_at DESC, id DESC
LIMIT 10;
```

Without the tie-breaker (`id`), rows sharing a `created_at` can be skipped or duplicated across pages.

Why the terms are interchangeable: most APIs wrap the keyset values in one opaque, Base64-encoded cursor token, so clients can't infer or tamper with the underlying columns.

- Sort keys must be **indexed** (ideally a covering index matching the `ORDER BY`), otherwise keyset buys nothing.
- Include a **unique tie-breaker** whenever the primary sort column can repeat.
- Encode the cursor (e.g. Base64 of `"{created_at}|{id}"`) so it is opaque and URL-safe.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-pagination-keyset-q1", "type": "mcq", "prompt": "You paginate posts by created_at DESC. Why add id to the keyset?",
    "options": [{"id":"a","text":"To make the URL shorter"},{"id":"b","text":"Ties on created_at could otherwise skip or duplicate rows between pages"},{"id":"c","text":"To allow jumping to page N"},{"id":"d","text":"It is required by Base64"}],
    "correct": "b", "explanation": "A unique tie-breaker gives a total order, so the seek position is unambiguous." },
  { "id": "backend-apis-notes-pagination-keyset-q2", "type": "mcq", "prompt": "Why Base64-encode the cursor?",
    "options": [{"id":"a","text":"To encrypt it against attackers"},{"id":"b","text":"To keep it opaque and URL-safe so clients can't hand-craft seek positions"},{"id":"c","text":"To speed up the query"},{"id":"d","text":"To compress rows"}],
    "correct": "b", "explanation": "Encoding is obfuscation, not security: it keeps the cursor opaque and URL-safe." }
] }
```

## REST design, response shape and the page-size gotcha

```text
GET /users?page=2&limit=10          -> offset-based
GET /users?cursor=abc123&limit=10   -> cursor-based
```

```json
{
  "data": [],
  "pagination": {
    "total": 100,
    "page": 2,
    "limit": 10,
    "totalPages": 10,
    "nextCursor": "xyz"
  }
}
```

`data` holds the items (return `[]`, never `null`); `nextCursor` is only for cursor-based. Offset responses use `page`/`totalPages`.

**Gotcha seen in practice:** backends often cap page size, so a bigger `limit` still returns only the server maximum. Check the API's max `limit` and keep paging until `next`/`cursor` is empty. Never assume one call returns everything.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-pagination-rest-q1", "type": "mcq", "prompt": "You request limit=1000 but get 100 items. What should a client do?",
    "options": [{"id":"a","text":"Assume that is all the data"},{"id":"b","text":"Follow the next cursor/page until it is empty"},{"id":"c","text":"Retry with limit=10000"},{"id":"d","text":"Switch to POST"}],
    "correct": "b", "explanation": "The server caps page size; the end of data is signalled by an empty next/cursor." }
] }
```

## When to use which

| Scenario | Use |
|---|---|
| Admin panels, small data | Offset |
| Infinite scroll, feeds | Cursor |
| Large tables (millions of rows) | Cursor |
| Need "Go to page 5" | Offset |

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-pagination-choice-q1", "type": "mcq", "prompt": "An infinite-scroll feed over a table with millions of rows should use:",
    "options": [{"id":"a","text":"Offset pagination"},{"id":"b","text":"Cursor (keyset) pagination"},{"id":"c","text":"No pagination"},{"id":"d","text":"Random sampling"}],
    "correct": "b", "explanation": "Feeds and huge tables need fast, stable paging; users never jump to an arbitrary page." }
] }
```

## Key takeaways

- Offset degrades at O(n) with large offsets; keyset seeks via an index.
- Cursor columns must be indexed and unique (add a tie-breaker).
- Always use `ORDER BY`; without it results are non-deterministic.
- Encode the cursor (Base64) so it stays opaque.
- Respect server page-size caps and page until the cursor is empty.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-pagination-takeaways-q1", "type": "mcq", "prompt": "What happens if you paginate without ORDER BY?",
    "options": [{"id":"a","text":"Results are non-deterministic across pages"},{"id":"b","text":"Results are sorted by id automatically"},{"id":"c","text":"The query errors"},{"id":"d","text":"The DB switches to keyset"}],
    "correct": "a", "explanation": "Without ORDER BY the DB may return rows in any order, so pages can overlap or miss rows." }
] }
```
