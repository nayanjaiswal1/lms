---
kind: quiz
id_key: interview-prep-45/code-comeback/fastapi-backend
course: interview-prep-45
section: code-comeback
section_title: 100-Day Code Comeback
section_position: 100
section_group: Personal practice
title: Code Comeback — FastAPI & Backend (Days 50–56)
position: 9
estimated_minutes: 420
source:
- 100-Day Coding Comeback Plan (user supplied)
pass_percentage: 70
duration_minutes: 420
questions:
- id_key: d50-notes-crud
  type: coding
  difficulty: advanced
  points: 7
  prompt: |-
    **Day 50 — Notes CRUD, framework-free.** Model the behaviour of a FastAPI + Pydantic Notes service. A note is `{"id", "title", "body"}`; ids start at 1 and are never reused. Commands (one per line): `POST {json}`, `GET`, `GET <id>`, `PUT <id> {json}`, `PATCH <id> {json}`, `DELETE <id>`. Print `<status> <json>` using `json.dumps` defaults (for `204` print only `204`).

    - `POST` and `PUT` bodies need `title` (string, 1 to 100 characters) and `body` (string); `PATCH` accepts either, but any field present is validated the same way. Unknown fields are ignored.
    - Success: `POST` `201` with the note, `GET` list `200` ordered by id, `GET <id>` / `PUT` / `PATCH` `200`, `DELETE` `204`.
    - Check order for commands with an id: id must be an integer else `422 {"errors": {"id": "must be an integer"}}`; unknown id `404 {"detail": "not found"}`; then the body: not valid JSON object `400 {"detail": "malformed json"}`; then field validation `422 {"errors": {field: msg}}` in `title, body` order where msg is `field required` (missing), `invalid title` or `invalid body` (wrong type, or title length).
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      # One command per line:
      #   POST {json}              GET              GET <id>
      #   PUT <id> {json}          PATCH <id> {json}          DELETE <id>
      # Print "<status> <json body>" per command, or just the status for 204.
      notes = {}
      for line in sys.stdin.read().splitlines():
          if not line.strip():
              continue
          # Route the command, validate, respond.
  test_cases:
  - stdin: |
      POST {"title": "a", "body": "b"}
      POST {"title": "c"}
      GET
      GET 1
      GET 2
      GET x
      PUT 1 {"title": "A", "body": "B"}
      PATCH 1 {"body": "z"}
      DELETE 1
      GET
      DELETE 1
    expected: |-
      201 {"id": 1, "title": "a", "body": "b"}
      422 {"errors": {"body": "field required"}}
      200 [{"id": 1, "title": "a", "body": "b"}]
      200 {"id": 1, "title": "a", "body": "b"}
      404 {"detail": "not found"}
      422 {"errors": {"id": "must be an integer"}}
      200 {"id": 1, "title": "A", "body": "B"}
      200 {"id": 1, "title": "A", "body": "z"}
      204
      200 []
      404 {"detail": "not found"}
    hidden: false
    weight: 1
  - stdin: |
      POST nope
      POST []
      POST {"title": "", "body": 5}
      POST {"title": "t", "body": "b"}
      PATCH 1 {"title": 3}
      PATCH 9 {bad
      PUT 1 {"title": "t"}
    expected: |-
      400 {"detail": "malformed json"}
      400 {"detail": "malformed json"}
      422 {"errors": {"title": "invalid title", "body": "invalid body"}}
      201 {"id": 1, "title": "t", "body": "b"}
      422 {"errors": {"title": "invalid title"}}
      404 {"detail": "not found"}
      422 {"errors": {"body": "field required"}}
    hidden: true
    weight: 1
  - stdin: |
      POST {"title": "x", "body": ""}
      DELETE 1
      POST {"title": "y", "body": ""}
      GET
      PUT 1 {"title": "q", "body": "r"}
      GET 2
    expected: |-
      201 {"id": 1, "title": "x", "body": ""}
      204
      201 {"id": 2, "title": "y", "body": ""}
      200 [{"id": 2, "title": "y", "body": ""}]
      404 {"detail": "not found"}
      200 {"id": 2, "title": "y", "body": ""}
    hidden: true
    weight: 1
  explanation: 'Order matters: path parameter validation, existence, then body parsing and field validation. 404 for a missing resource wins over 422 for a bad body. Ids are never reused after deletes.'
- id_key: d50-status-codes
  type: mcq
  difficulty: beginner
  points: 2
  prompt: In FastAPI, a client sends `POST /notes` with a JSON body missing the required `title`. What does the framework return by default, and which status should a successful create return?
  multiple: false
  options:
  - text: 400 Bad Request; 200 OK
    correct: false
  - text: 422 Unprocessable Entity with a list of validation errors; 201 Created
    correct: true
  - text: 422 Unprocessable Entity; 204 No Content
    correct: false
  - text: 500 Internal Server Error; 201 Created
    correct: false
  explanation: Pydantic validation failures become a 422 response automatically. A create that makes a new resource should respond 201 (usually with a Location header or the created body); 204 is for no-body successes such as DELETE.
- id_key: d51-dependency-injection
  type: coding
  difficulty: expert
  points: 8
  prompt: |-
    **Day 51 — Dependency injection and error mapping.** Mimic FastAPI `Depends`. Input: `{"deps": {name: {"kind", "needs": [names]}}, "items": {id: obj}, "handler": [dep names the endpoint uses], "request": {"token", "item"}}`. Implement `run`:

    - Resolve every handler dependency, sub-dependencies (`needs`, in order) first. Each dependency is built **at most once per request** (cached), even if several others need it.
    - Kinds: `db` appends `db:open` to `log` and registers a teardown that appends `db:close`; `user` raises `AuthError("missing token")` when `request.token` is absent, else returns `{"name": token}`; `admin` needs `user` then `db`, raises `ForbiddenError("admin only")` unless the user's name is `root`, else appends `audit:root` to `log`; `item` raises `NotFoundError("item <id> not found")` when `request.item` is not a key of `items`; any other kind raises a plain `KeyError`.
    - Teardowns always run in reverse order, whether the handler succeeded or not.
    - Result: success `(200, {"result": "ok", "deps": sorted names of resolved deps})`; `AuthError` 401, `ForbiddenError` 403, `NotFoundError` 404, each `{"detail": str(exc)}`; any other exception 500 `{"detail": "internal error"}`.

    Print `{"status", "body", "log"}` with `json.dumps` defaults.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys


      class AuthError(Exception):
          pass


      class ForbiddenError(Exception):
          pass


      class NotFoundError(Exception):
          pass


      d = json.loads(sys.stdin.read())
      log = []


      def run(deps, handler_deps, request):
          """Resolve handler_deps (each dependency at most once per request, sub-dependencies first),
          always run teardowns in reverse order, and map exceptions to (status, body)."""
          return 200, {}


      status, body = run(d["deps"], d["handler"], d["request"])
      print(json.dumps({"status": status, "body": body, "log": log}))
  test_cases:
  - stdin: '{"deps": {"db": {"kind": "db"}, "user": {"kind": "user", "needs": ["db"]}, "admin": {"kind": "admin", "needs": ["user", "db"]}, "item": {"kind": "item", "needs": ["db"]}, "bad": {"kind": "boom"}}, "items": {"1": {"id": 1}}, "handler": ["item"], "request": {"token": "t", "item": "1"}}'
    expected: '{"status": 200, "body": {"result": "ok", "deps": ["db", "item"]}, "log": ["db:open", "db:close"]}'
    hidden: false
    weight: 1
  - stdin: '{"deps": {"db": {"kind": "db"}, "user": {"kind": "user", "needs": ["db"]}, "admin": {"kind": "admin", "needs": ["user", "db"]}, "item": {"kind": "item", "needs": ["db"]}, "bad": {"kind": "boom"}}, "items": {"1": {"id": 1}}, "handler": ["admin", "item"], "request": {"token": "root", "item": "1"}}'
    expected: '{"status": 200, "body": {"result": "ok", "deps": ["admin", "db", "item", "user"]}, "log": ["db:open", "audit:root", "db:close"]}'
    hidden: false
    weight: 1
  - stdin: '{"deps": {"db": {"kind": "db"}, "user": {"kind": "user", "needs": ["db"]}, "admin": {"kind": "admin", "needs": ["user", "db"]}, "item": {"kind": "item", "needs": ["db"]}, "bad": {"kind": "boom"}}, "items": {"1": {"id": 1}}, "handler": ["admin"], "request": {"token": "bob"}}'
    expected: '{"status": 403, "body": {"detail": "admin only"}, "log": ["db:open", "db:close"]}'
    hidden: true
    weight: 1
  - stdin: '{"deps": {"db": {"kind": "db"}, "user": {"kind": "user", "needs": ["db"]}, "admin": {"kind": "admin", "needs": ["user", "db"]}, "item": {"kind": "item", "needs": ["db"]}, "bad": {"kind": "boom"}}, "items": {"1": {"id": 1}}, "handler": ["user"], "request": {}}'
    expected: '{"status": 401, "body": {"detail": "missing token"}, "log": ["db:open", "db:close"]}'
    hidden: true
    weight: 1
  - stdin: '{"deps": {"db": {"kind": "db"}, "user": {"kind": "user", "needs": ["db"]}, "admin": {"kind": "admin", "needs": ["user", "db"]}, "item": {"kind": "item", "needs": ["db"]}, "bad": {"kind": "boom"}}, "items": {"1": {"id": 1}}, "handler": ["item", "user"], "request": {"token": "t", "item": "9"}}'
    expected: '{"status": 404, "body": {"detail": "item 9 not found"}, "log": ["db:open", "db:close"]}'
    hidden: true
    weight: 1
  - stdin: '{"deps": {"db": {"kind": "db"}, "user": {"kind": "user", "needs": ["db"]}, "admin": {"kind": "admin", "needs": ["user", "db"]}, "item": {"kind": "item", "needs": ["db"]}, "bad": {"kind": "boom"}}, "items": {"1": {"id": 1}}, "handler": ["db", "bad"], "request": {"token": "t"}}'
    expected: '{"status": 500, "body": {"detail": "internal error"}, "log": ["db:open", "db:close"]}'
    hidden: true
    weight: 1
  explanation: Per-request caching gives a single db session shared by all dependencies; teardown in a finally block (the generator-after-yield pattern) guarantees cleanup. Domain exceptions map to status codes in one place, unknown ones to a generic 500 without leaking details.
- id_key: d51-depends-scope
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: 'Two dependencies in the same FastAPI request both declare `db: Session = Depends(get_db)`. How many times does `get_db` run for that request, and why does it matter?'
  multiple: false
  options:
  - text: Twice, each dependency gets an isolated session.
    correct: false
  - text: Once, the result is cached per request, so both see the same session and a single transaction scope.
    correct: true
  - text: Once per process, the session is a global singleton.
    correct: false
  - text: Zero, `Depends` only declares a type.
    correct: false
  explanation: FastAPI caches a dependency's value per request (use_cache=True). A shared per-request session gives consistent reads and one commit/rollback point, and the code after `yield` runs once at the end.
- id_key: d52-offset-pagination
  type: coding
  difficulty: intermediate
  points: 4
  prompt: '**Day 52 — Offset pagination envelope.** Input: `{"items": [...], "page": P, "size": S}`. If `page` or `size` is not an integer, `page < 1` or `size` is outside 1..100, print `422`. Otherwise print the JSON envelope with keys in this order: `items` (the slice for the page; empty when the page is beyond the end), `page`, `size`, `total` (all items), `pages` (`ceil(total/size)`, 0 when empty), `has_next` (`page < pages`) and `has_prev` (`page > 1` and `total > 0`).'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      d = json.loads(sys.stdin.read())
      items, page, size = d["items"], d["page"], d["size"]

      # Print the page envelope as JSON, or 422 for invalid page/size.
  test_cases:
  - stdin: '{"items": [1, 2, 3, 4, 5, 6, 7], "page": 2, "size": 3}'
    expected: '{"items": [4, 5, 6], "page": 2, "size": 3, "total": 7, "pages": 3, "has_next": true, "has_prev": true}'
    hidden: false
    weight: 1
  - stdin: '{"items": [1, 2, 3, 4, 5, 6, 7], "page": 3, "size": 3}'
    expected: '{"items": [7], "page": 3, "size": 3, "total": 7, "pages": 3, "has_next": false, "has_prev": true}'
    hidden: false
    weight: 1
  - stdin: '{"items": [], "page": 1, "size": 10}'
    expected: '{"items": [], "page": 1, "size": 10, "total": 0, "pages": 0, "has_next": false, "has_prev": false}'
    hidden: true
    weight: 1
  - stdin: '{"items": [1, 2], "page": 0, "size": 10}'
    expected: '422'
    hidden: true
    weight: 1
  - stdin: '{"items": [1, 2], "page": 1, "size": 101}'
    expected: '422'
    hidden: true
    weight: 1
  - stdin: '{"items": [0, 1, 2, 3, 4], "page": 9, "size": 2}'
    expected: '{"items": [], "page": 9, "size": 2, "total": 5, "pages": 3, "has_next": false, "has_prev": true}'
    hidden: true
    weight: 1
  - stdin: '{"items": [1], "page": "1", "size": 2}'
    expected: '422'
    hidden: true
    weight: 1
  explanation: Offset pagination is simple and supports jumping to a page, but costs O(offset) in the database and shifts when rows are inserted. The envelope gives clients everything needed to render controls.
- id_key: d52-keyset-pagination
  type: coding
  difficulty: expert
  points: 8
  prompt: |-
    **Day 52 — Keyset (cursor) pagination.** Input: `{"rows": [{"id", "created"}], "limit": L, "start_cursor": null | string, "insert": optional}`. Rows are ordered `created DESC, id DESC`. A cursor is `urlsafe_b64encode(json.dumps([created, id]).encode())` with the `=` padding removed, taken from the last row of the page it follows. A page contains the first `limit` rows strictly after the cursor row in that order (`(created, id)` less than the cursor tuple); fetch `limit + 1` rows to decide whether `next` is a cursor or `null`.

    Walk the pages starting at `start_cursor` (null means the first page) until `next` is null, printing one line per page: `{"ids": [...], "next": ...}` (`json.dumps` defaults). If `insert` is `{"after_page": k, "row": {...}}`, add that row to the table once, right after page `k` has been printed, which models a write between requests. A cursor that does not decode, or does not decode to a list of two integers, prints `400 invalid cursor` and stops.
  languages:
  - python
  starter_code:
    python: |
      import base64
      import json
      import sys

      d = json.loads(sys.stdin.read())
      rows = d["rows"]
      limit = d["limit"]

      # Keyset pagination. Order: created DESC, id DESC. Fetch limit+1 rows to know whether more exist.
      # cursor = urlsafe base64 (no "=" padding) of json.dumps([created, id]) of the LAST row of the page.
      # Start from d.get("start_cursor") (None means first page) and keep following "next" until it is null.
      # Optional d["insert"] = {"after_page": k, "row": {...}}: add that row once, after page k was printed.
      # Print one JSON line {"ids": [...], "next": cursor_or_null} per page;
      # an undecodable cursor (or one not decoding to two integers) prints "400 invalid cursor" and stops.
  test_cases:
  - stdin: '{"rows": [{"id": 1, "created": 100}, {"id": 2, "created": 100}, {"id": 3, "created": 105}, {"id": 4, "created": 90}, {"id": 5, "created": 105}, {"id": 6, "created": 110}, {"id": 7, "created": 95}], "limit": 3, "start_cursor": null}'
    expected: |-
      {"ids": [6, 5, 3], "next": "WzEwNSwgM10"}
      {"ids": [2, 1, 7], "next": "Wzk1LCA3XQ"}
      {"ids": [4], "next": null}
    hidden: false
    weight: 1
  - stdin: '{"rows": [{"id": 1, "created": 100}, {"id": 2, "created": 100}, {"id": 3, "created": 105}, {"id": 4, "created": 90}, {"id": 5, "created": 105}, {"id": 6, "created": 110}, {"id": 7, "created": 95}], "limit": 2, "start_cursor": null, "insert": {"after_page": 1, "row": {"id": 8, "created": 120}}}'
    expected: |-
      {"ids": [6, 5], "next": "WzEwNSwgNV0"}
      {"ids": [3, 2], "next": "WzEwMCwgMl0"}
      {"ids": [1, 7], "next": "Wzk1LCA3XQ"}
      {"ids": [4], "next": null}
    hidden: true
    weight: 1
  - stdin: '{"rows": [{"id": 1, "created": 100}, {"id": 2, "created": 100}, {"id": 3, "created": 105}, {"id": 4, "created": 90}, {"id": 5, "created": 105}, {"id": 6, "created": 110}, {"id": 7, "created": 95}], "limit": 4, "start_cursor": "WzEwNSwgM10"}'
    expected: '{"ids": [2, 1, 7, 4], "next": null}'
    hidden: true
    weight: 1
  - stdin: '{"rows": [{"id": 1, "created": 100}, {"id": 2, "created": 100}, {"id": 3, "created": 105}, {"id": 4, "created": 90}, {"id": 5, "created": 105}, {"id": 6, "created": 110}, {"id": 7, "created": 95}], "limit": 3, "start_cursor": "%%%"}'
    expected: 400 invalid cursor
    hidden: true
    weight: 1
  - stdin: '{"rows": [{"id": 1, "created": 100}, {"id": 2, "created": 100}, {"id": 3, "created": 105}, {"id": 4, "created": 90}, {"id": 5, "created": 105}, {"id": 6, "created": 110}, {"id": 7, "created": 95}], "limit": 3, "start_cursor": "e30"}'
    expected: 400 invalid cursor
    hidden: true
    weight: 1
  - stdin: '{"rows": [{"id": 1, "created": 100}, {"id": 2, "created": 100}, {"id": 3, "created": 105}, {"id": 4, "created": 90}, {"id": 5, "created": 105}, {"id": 6, "created": 110}, {"id": 7, "created": 95}], "limit": 2, "start_cursor": null, "insert": {"after_page": 2, "row": {"id": 9, "created": 50}}}'
    expected: |-
      {"ids": [6, 5], "next": "WzEwNSwgNV0"}
      {"ids": [3, 2], "next": "WzEwMCwgMl0"}
      {"ids": [1, 7], "next": "Wzk1LCA3XQ"}
      {"ids": [4, 9], "next": null}
    hidden: true
    weight: 1
  - stdin: '{"rows": [], "limit": 5, "start_cursor": null}'
    expected: '{"ids": [], "next": null}'
    hidden: true
    weight: 1
  explanation: Keyset pagination seeks with `WHERE (created, id) < (:c, :i)` on an index, so cost is constant and rows inserted at the head do not shift later pages. The id tie-breaker keeps the order total. A client-supplied cursor is untrusted input and must be validated.
- id_key: d52-offset-vs-cursor
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A feed gets thousands of new posts per minute and clients scroll through it infinitely. Why is cursor pagination preferred over `?page=N&size=20`?
  multiple: false
  options:
  - text: Cursors let the client jump directly to page 500.
    correct: false
  - text: Offsets make the database skip N rows each time and, with concurrent inserts, items repeat or are skipped; a cursor seeks from the last seen key.
    correct: true
  - text: Cursors return smaller payloads because they omit the items.
    correct: false
  - text: Offset pagination cannot be sorted.
    correct: false
  explanation: OFFSET cost grows with depth, and inserted rows shift every later page. Keyset seeks use an index on the sort key and give stable continuation. The price is losing random page access and total counts.
- id_key: d53-backoff-schedule
  type: coding
  difficulty: beginner
  points: 3
  prompt: '**Day 53 — Exponential backoff schedule.** Input: `{"base": float, "cap": float, "retries": N, "jitter": optional list of N fractions}`. The delay before retry `i` (0-based) is `min(cap, base * 2**i)`. When `jitter` is present multiply each delay by `jitter[i]` (full jitter: a fraction in 0..1 chosen per retry). Round every delay to 3 decimals with `round(x, 3)` and print the list with `json.dumps`.'
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      d = json.loads(sys.stdin.read())

      # Delay before retry i (0-based) = min(cap, base * 2**i); when "jitter" is given
      # (one fraction per retry), multiply the delay by jitter[i]. Round to 3 decimals.
      # Print the list of delays as JSON.
  test_cases:
  - stdin: '{"base": 1, "cap": 30, "retries": 6}'
    expected: '[1, 2, 4, 8, 16, 30]'
    hidden: false
    weight: 1
  - stdin: '{"base": 0.5, "cap": 4, "retries": 5, "jitter": [1, 0.5, 0.25, 0.1, 0]}'
    expected: '[0.5, 0.5, 0.5, 0.4, 0]'
    hidden: true
    weight: 1
  - stdin: '{"base": 2, "cap": 100, "retries": 0}'
    expected: '[]'
    hidden: true
    weight: 1
  - stdin: '{"base": 1.5, "cap": 10, "retries": 4, "jitter": [0.333, 0.7, 0.9, 0.123]}'
    expected: '[0.5, 2.1, 5.4, 1.23]'
    hidden: true
    weight: 1
  explanation: Capped exponential backoff stops retries from hammering a recovering service, and jitter spreads clients out so they do not retry in lockstep (thundering herd).
- id_key: d53-idempotent-runner
  type: coding
  difficulty: advanced
  points: 6
  prompt: |-
    **Day 53 — Idempotent task runner with retries.** Simulate a Celery-style worker. Input: `{"max_attempts": M, "fail_counts": {id: k}, "tasks": [{"id": ...}]}`. Tasks are processed in order. Each attempt of task `id` fails while it has remaining failures (`fail_counts[id]` starts the count and every failed attempt uses one up); the first attempt after the failures are used up succeeds. A task retries immediately up to `M` attempts in total; if all `M` fail it goes to the dead-letter list.

    Idempotency: a task id that was already successfully sent, or already dead-lettered, earlier in the queue is **skipped** (not attempted, listed in `skipped` once per duplicate occurrence). Print `{"sent": [ids in completion order], "dead": [ids], "attempts": {id: attempts used, keys sorted}, "skipped": [ids]}` with `json.dumps` defaults. Skipped duplicates add no attempts.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      d = json.loads(sys.stdin.read())
      max_attempts = d["max_attempts"]
      fail_counts = d.get("fail_counts", {})

      # Process d["tasks"] ([{"id": ...}], in order). Print
      # {"sent": [...], "dead": [...], "attempts": {...}, "skipped": [...]} as JSON.
  test_cases:
  - stdin: '{"max_attempts": 3, "fail_counts": {"b": 2, "c": 5}, "tasks": [{"id": "a"}, {"id": "b"}, {"id": "c"}, {"id": "a"}]}'
    expected: '{"sent": ["a", "b"], "dead": ["c"], "attempts": {"a": 1, "b": 3, "c": 3}, "skipped": ["a"]}'
    hidden: false
    weight: 1
  - stdin: '{"max_attempts": 1, "fail_counts": {"x": 1}, "tasks": [{"id": "x"}, {"id": "y"}, {"id": "x"}, {"id": "y"}]}'
    expected: '{"sent": ["y"], "dead": ["x"], "attempts": {"x": 1, "y": 1}, "skipped": ["x", "y"]}'
    hidden: true
    weight: 1
  - stdin: '{"max_attempts": 4, "fail_counts": {}, "tasks": []}'
    expected: '{"sent": [], "dead": [], "attempts": {}, "skipped": []}'
    hidden: true
    weight: 1
  - stdin: '{"max_attempts": 2, "fail_counts": {"z": 1, "w": 2}, "tasks": [{"id": "z"}, {"id": "w"}, {"id": "w"}, {"id": "z"}]}'
    expected: '{"sent": ["z"], "dead": ["w"], "attempts": {"w": 2, "z": 2}, "skipped": ["w", "z"]}'
    hidden: true
    weight: 1
  explanation: 'Queues deliver at least once, so handlers must be idempotent: dedupe on a task id before doing side effects. Bounded retries plus a dead-letter list keep poison tasks from looping forever.'
- id_key: d53-queue-when
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: An endpoint sends a welcome email after signup and the SMTP provider is sometimes slow or down. What is the right design?
  multiple: false
  options:
  - text: Send inline in the request and return 500 if SMTP fails.
    correct: false
  - text: Commit the signup, enqueue an idempotent email task with retries and backoff, and return 201 immediately.
    correct: true
  - text: Sleep and retry inside the request until SMTP answers.
    correct: false
  - text: Skip emails when SMTP is down, since they are optional.
    correct: false
  explanation: Slow or flaky side effects belong in a background worker so request latency and success do not depend on them. Retries plus idempotency avoid lost or duplicate emails. Enqueue after the commit so a worker never sees an uncommitted row.
- id_key: d54-cache-aside
  type: coding
  difficulty: advanced
  points: 6
  prompt: |-
    **Day 54 — Cache-aside with TTL.** The first stdin line is the TTL in seconds; the clock starts at 0. Commands follow: `T <int>` sets the current time, `GET <key>`, `SET <key> <value>`. The "database" is a dict.

    - `GET`: if the cache has the key and it has not expired (`now < expires_at`) print `HIT <value>`. Otherwise it is a miss: load from the database (this counts as one load, even if the key is absent); a found value is cached with `expires_at = now + ttl` and printed as `MISS <value>`; a missing key prints `MISS null` and is **not** cached.
    - `SET`: write to the database, invalidate (delete) the cache entry for that key and print `OK`. The cache is never populated by `SET`.
    - After the last command print `loads=<number of database loads>`.
  languages:
  - python
  starter_code:
    python: |
      import sys

      lines = sys.stdin.read().splitlines()
      ttl = int(lines[0])
      now = 0
      # Commands: "T <int>" sets the clock, "GET <key>", "SET <key> <value>".
      for line in lines[1:]:
          parts = line.split()
          if not parts:
              continue
          # Implement cache-aside over a dict "database".

      print("loads=0")
  test_cases:
  - stdin: |
      10
      SET a 1
      GET a
      GET a
      T 9
      GET a
      T 10
      GET a
    expected: |-
      OK
      MISS 1
      HIT 1
      HIT 1
      MISS 1
      loads=2
    hidden: false
    weight: 1
  - stdin: |
      5
      GET x
      GET x
      SET x v
      GET x
      GET x
      SET x w
      GET x
    expected: |-
      MISS null
      MISS null
      OK
      MISS v
      HIT v
      OK
      MISS w
      loads=4
    hidden: true
    weight: 1
  - stdin: |
      3
      SET k 1
      T 1
      GET k
      T 3
      GET k
      T 4
      GET k
      T 6
      GET k
      T 7
      GET k
    expected: |-
      OK
      MISS 1
      HIT 1
      MISS 1
      HIT 1
      MISS 1
      loads=3
    hidden: true
    weight: 1
  explanation: Cache-aside reads the cache first and fills it on a miss. Writes update the source of truth and invalidate, never write-through guess. Absent keys are not cached here, so a later insert is visible immediately. Negative caching needs a short TTL of its own.
- id_key: d54-invalidation
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A cached product page must show a price change within seconds. Which approach is the most robust?
  multiple: false
  options:
  - text: Raise the TTL so the page is rarely recomputed.
    correct: false
  - text: Update the database, then delete the cache key (and keep a short TTL as a safety net).
    correct: true
  - text: Update the cache first, then the database, ignoring failures.
    correct: false
  - text: Never cache product pages.
    correct: false
  explanation: Delete-on-write after the committed update means the next read repopulates with fresh data. Writing the cache first can leave stale or wrong data when the database write fails, and a TTL bounds any missed invalidation.
- id_key: d55-idempotency-key
  type: coding
  difficulty: advanced
  points: 6
  prompt: |-
    **Day 55 — Idempotency-Key on POST /payments.** Each line is `POST <key> <amount>`; the key `-` means the header is missing. Rules in order:

    1. missing key: print `400`
    2. amount not a positive integer: print `422` (nothing is stored, the key is not consumed)
    3. key already used: with the **same** amount replay the original response and append ` replayed`, for example `201 {"payment_id": 1, "amount": 500} replayed`; with a **different** amount print `422` (key reuse with a different payload)
    4. otherwise create the payment: ids start at 1, print `201 <json>` where the body is `{"payment_id": N, "amount": A}` (`json.dumps` defaults) and remember the response for this key.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      # Commands: POST <idempotency-key> <amount>. Print one response line per command.
      for line in sys.stdin.read().splitlines():
          parts = line.split()
          if len(parts) != 3 or parts[0] != "POST":
              continue
          # key is parts[1] ("-" means the Idempotency-Key header is missing), amount is parts[2].
  test_cases:
  - stdin: |
      POST k1 500
      POST k1 500
      POST k2 700
      POST k1 501
      POST - 5
      POST k3 -4
      POST k3 abc
      POST k3 10
    expected: |-
      201 {"payment_id": 1, "amount": 500}
      201 {"payment_id": 1, "amount": 500} replayed
      201 {"payment_id": 2, "amount": 700}
      422
      400
      422
      422
      201 {"payment_id": 3, "amount": 10}
    hidden: false
    weight: 1
  - stdin: |
      POST a 1
      POST a 1
      POST a 1
      POST b 1
      POST b 2
      POST c 0
      POST c 3
    expected: |-
      201 {"payment_id": 1, "amount": 1}
      201 {"payment_id": 1, "amount": 1} replayed
      201 {"payment_id": 1, "amount": 1} replayed
      201 {"payment_id": 2, "amount": 1}
      422
      422
      201 {"payment_id": 3, "amount": 3}
    hidden: true
    weight: 1
  - stdin: |
      POST x 12
      POST y 12
      POST x 12
      POST - 1
    expected: |-
      201 {"payment_id": 1, "amount": 12}
      201 {"payment_id": 2, "amount": 12}
      201 {"payment_id": 1, "amount": 12} replayed
      400
    hidden: true
    weight: 1
  explanation: A retried POST must not charge twice. The server stores the first response under the client's key, replays it for the same request, and rejects the key if it is reused for a different request body.
- id_key: d55-upload-validate
  type: coding
  difficulty: advanced
  points: 6
  prompt: |-
    **Day 55 — File upload validation.** Each line is `<filename> <content-type> <size-bytes>`. Allowed types: `png` with `image/png`, `jpg` / `jpeg` with `image/jpeg`, `pdf` with `application/pdf` (extension compared case-insensitively). Checks in order, first failure wins:

    1. line does not have exactly three fields, or the filename is unsafe: print `400`. A safe filename matches `[A-Za-z0-9._-]+`, does not start with `.` and does not contain `..`.
    2. size is 0: `400`
    3. extension not in the allowed list, or the declared content type does not match the extension: `415`
    4. size above 5 MiB (5 * 1024 * 1024): `413`
    5. otherwise `201 {"stored_as": "<len(filename)+size>.<ext lowercased>", "size": <size>}` with `json.dumps` defaults.
  languages:
  - python
  starter_code:
    python: |
      import json
      import re
      import sys

      MAX = 5 * 1024 * 1024
      # Lines: <filename> <content-type> <size-in-bytes>. Print the response for each upload.
      for line in sys.stdin.read().splitlines():
          parts = line.split()
          if not parts:
              continue
  test_cases:
  - stdin: |
      a.png image/png 100
      report.PDF application/pdf 5242880
      big.pdf application/pdf 5242881
      x.gif image/gif 10
      mov.png image/jpeg 10
    expected: |-
      201 {"stored_as": "105.png", "size": 100}
      201 {"stored_as": "5242890.pdf", "size": 5242880}
      413
      415
      415
    hidden: false
    weight: 1
  - stdin: |
      ../etc.png image/png 5
      .hidden.png image/png 5
      sp ace.png image/png 5
      empty.png image/png 0
      noext image/png 5
      photo.JPEG image/jpeg 1
    expected: |-
      400
      400
      400
      400
      415
      201 {"stored_as": "11.jpeg", "size": 1}
    hidden: true
    weight: 1
  - stdin: |
      only two

      f.jpg image/jpeg 5242880
      f.jpg image/png 5
      a..b.png image/png 7
    expected: |-
      400
      201 {"stored_as": "5242885.jpg", "size": 5242880}
      415
      400
    hidden: true
    weight: 1
  explanation: 'Validate before reading the whole body: filename safety (path traversal), emptiness, allowed type by both extension and declared content type, then size. 415 is for the wrong media type and 413 for a payload that is too large.'
- id_key: d55-version-router
  type: coding
  difficulty: intermediate
  points: 4
  prompt: |-
    **Day 55 — API versioning.** Users: `1 Ada Lovelace`, `2 Alan Turing`, `3 Grace Hopper Murray` (first `Grace`, last `Hopper Murray`). Each line is a GET path. Only paths of the exact form `/<version>/users/<digits>` are routed, with version `v1` or `v2`; every other path, unknown version or unknown user prints `404`.

    - `/v1/users/N`: `200 {"name": "<first> <last>"} Deprecation: true` (the trailing text stands for the response header advertising the retirement of v1).
    - `/v2/users/N`: `200 {"id": N, "first": "<first>", "last": "<last>"}`.

    JSON uses `json.dumps` defaults.
  languages:
  - python
  starter_code:
    python: |
      import json
      import sys

      # Users: 1 Ada Lovelace, 2 Alan Turing, 3 Grace "Hopper Murray" (first "Grace", last "Hopper Murray").
      users = {1: ("Ada", "Lovelace"), 2: ("Alan", "Turing"), 3: ("Grace", "Hopper Murray")}
      # Each line is a GET path such as /v1/users/2. Print the response.
      for line in sys.stdin.read().splitlines():
          pass
  test_cases:
  - stdin: |
      /v1/users/1
      /v2/users/1
      /v2/users/3
      /v3/users/1
      /v1/users/9
    expected: |-
      200 {"name": "Ada Lovelace"} Deprecation: true
      200 {"id": 1, "first": "Ada", "last": "Lovelace"}
      200 {"id": 3, "first": "Grace", "last": "Hopper Murray"}
      404
      404
    hidden: false
    weight: 1
  - stdin: |
      /v1/users/x
      /v1/users/
      /users/1
      /v1/users/2/extra
      v1/users/1
      /v2/users/02
    expected: |-
      404
      404
      404
      404
      404
      200 {"id": 2, "first": "Alan", "last": "Turing"}
    hidden: true
    weight: 1
  - stdin: |
      /v1/users/3
      /V1/users/1
      /v2/users/2
    expected: |-
      200 {"name": "Grace Hopper Murray"} Deprecation: true
      404
      200 {"id": 2, "first": "Alan", "last": "Turing"}
    hidden: true
    weight: 1
  explanation: URL versioning lets v1 clients keep working while v2 changes the shape; the deprecation signal tells them to migrate. Keep the routing strict so unknown versions return 404 rather than a silent default.
- id_key: d55-status-choice
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: 'Which status fits each case: (1) `PUT /notes/5` for a note that does not exist, (2) a valid JWT whose user lacks the role, (3) a duplicate unique email on signup?'
  multiple: false
  options:
  - text: (1) 400, (2) 401, (3) 500
    correct: false
  - text: (1) 404, (2) 403, (3) 409
    correct: true
  - text: (1) 204, (2) 401, (3) 422
    correct: false
  - text: (1) 404, (2) 401, (3) 200
    correct: false
  explanation: A missing resource is 404, an authenticated user without permission is 403 (401 means unauthenticated), and a uniqueness conflict is 409. A 500 would mean the server failed, which a constraint violation handled properly is not.
- id_key: d56-token-bucket
  type: coding
  difficulty: advanced
  points: 6
  prompt: '**Day 56 (revision) — Token-bucket rate limiter.** The first line is `capacity rate` (integers: bucket size, tokens added per second). Every following line is `<second> <client>` with non-decreasing seconds. Each client has its own bucket that starts full at the time of its first request. Before handling a request refill by `(now - last_seen) * rate` tokens, capped at `capacity`. If at least 1 token is available take one and print `200`. Otherwise print `429 retry-after=<seconds>` where seconds is `ceil((1 - tokens) / rate)` and the bucket is not charged (refill time still advances).'
  languages:
  - python
  starter_code:
    python: |
      import sys

      lines = sys.stdin.read().splitlines()
      capacity, rate = (int(x) for x in lines[0].split())  # bucket size, tokens refilled per second
      # Following lines: "<second> <client>". Print one response per request.
      for line in lines[1:]:
          pass
  test_cases:
  - stdin: |
      3 1
      0 a
      0 a
      0 a
      0 a
      1 a
      1 b
    expected: |-
      200
      200
      200
      429 retry-after=1
      200
      200
    hidden: false
    weight: 1
  - stdin: |
      2 2
      0 u
      0 u
      0 u
      1 u
      1 u
      1 u
      10 u
      10 u
      10 u
      10 u
    expected: |-
      200
      200
      429 retry-after=1
      200
      200
      429 retry-after=1
      200
      200
      429 retry-after=1
      429 retry-after=1
    hidden: true
    weight: 1
  - stdin: |
      1 1
      0 x
      0 y
      0 x
      0 y
      1 x
      1 y
    expected: |-
      200
      200
      429 retry-after=1
      429 retry-after=1
      200
      200
    hidden: true
    weight: 1
  - stdin: |
      5 3
      0 c
      0 c
      0 c
      0 c
      0 c
      0 c
      0 c
    expected: |-
      200
      200
      200
      200
      200
      429 retry-after=1
      429 retry-after=1
    hidden: true
    weight: 1
  explanation: A token bucket permits bursts up to the capacity while enforcing the average rate. Retry-After tells a well-behaved client exactly when to come back. In production the bucket lives in Redis so every replica shares it.
- id_key: d56-jwt-recap
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: A FastAPI endpoint receives a JWT whose signature is valid but whose `exp` is one minute in the past. What should it return?
  multiple: false
  options:
  - text: 200, the signature is what matters.
    correct: false
  - text: 401 Unauthorized, the credential is no longer valid.
    correct: true
  - text: 403 Forbidden, the user lacks permission.
    correct: false
  - text: 404 Not Found, to hide the endpoint.
    correct: false
  explanation: 'Expiry is an authentication failure: the caller must obtain a new token, hence 401 (ideally with a `WWW-Authenticate` header). 403 is for a valid identity that is not allowed to do the action.'
- id_key: d56-idempotency-recap
  type: mcq
  difficulty: intermediate
  points: 2
  prompt: Which HTTP methods are idempotent by definition, and what does that imply for retries?
  multiple: false
  options:
  - text: GET, PUT and DELETE are idempotent, so clients can retry them safely; POST needs an Idempotency-Key to be retried safely.
    correct: true
  - text: Only GET is idempotent; every other method must never be retried.
    correct: false
  - text: POST and PATCH are idempotent; GET is not because it can be cached.
    correct: false
  - text: All methods are idempotent when the server returns 2xx.
    correct: false
  explanation: Repeating a PUT or DELETE leaves the same server state as doing it once. POST creates a new resource per call, so a retried network failure can duplicate it unless the client sends an idempotency key that the server stores and replays.
---

# Code Comeback: FastAPI and Backend Engineering (Days 50 to 56)

Auto-checked parts run as Python programs (stdin to stdout) with the standard library only, so each day's framework-independent logic is extracted: routing and validation, dependency resolution, pagination, retries, caching, idempotency and rate limiting. The FastAPI project itself is built locally and must meet the definition of done listed under each day.

## Phase: FastAPI foundations (Days 50 to 52)

- **Day 50, FastAPI + Pydantic CRUD.** Auto-checked: `d50-notes-crud` (a command script against the full Notes contract: status codes, 404 versus 422 versus 400 ordering, ids never reused) and an MCQ on 422 versus 201. Build locally: a Notes service with `POST /notes` (201), `GET /notes` and `GET /notes/{id}` (200, 404), `PUT` and `PATCH /notes/{id}` (200, 404, 422) and `DELETE /notes/{id}` (204, 404). Done when the OpenAPI page at `/docs` lists all routes and `pytest` with `TestClient` passes at least 10 tests covering each status code above.
- **Day 51, dependency injection and error handling.** Auto-checked: `d51-dependency-injection` (per-request caching, teardown order, exception to status mapping) and an MCQ on `Depends` scope. Build locally: `get_db` as a yielding dependency, a `current_user` dependency and a `require_admin` dependency, plus exception handlers for domain errors. Done when a test overrides `get_db` through `app.dependency_overrides`, a request without a token returns 401, a non-admin returns 403, domain not-found returns 404 with `{"detail": ...}`, and an unexpected exception returns 500 without a stack trace in the body.
- **Day 52, pagination.** Auto-checked: `d52-offset-pagination` (envelope with total, pages, has_next, has_prev), `d52-keyset-pagination` (cursor encoding, tie-breaker, insert between pages, invalid cursor) and an MCQ on offset versus cursor. Build locally: `GET /notes?page=&size=` and `GET /notes/feed?cursor=&limit=`. Done when invalid `page` or `size` returns 422, a bad cursor returns 400, walking the feed page by page while a row is inserted returns every row exactly once, and tests cover both endpoints.

## Phase: Backend engineering (Days 53 to 56)

- **Day 53, background jobs.** Auto-checked: `d53-backoff-schedule` (capped exponential delays with jitter), `d53-idempotent-runner` (retries, dead letter, duplicate skipping) and an MCQ on when to use a queue. Build locally: a Celery (or RQ) task that sends a mock welcome email with `autoretry_for`, exponential backoff and `max_retries`. Done when a test with the broker in eager mode shows a task failing twice then succeeding, a task exceeding `max_retries` recorded as failed, and running the same task id twice sending one email.
- **Day 54, Redis caching.** Auto-checked: `d54-cache-aside` (TTL expiry, miss and hit counts, invalidation on write, no caching of absent keys) and an MCQ on invalidation. Build locally: cache `GET /notes/{id}` in Redis with a TTL, deleting the key on `PUT`, `PATCH` and `DELETE`. Done when tests show the second read hitting the cache (database query count stays at 1), a write forcing the next read to the database, and an expired key reloading.
- **Day 55, REST design.** Auto-checked: `d55-idempotency-key` (replay and reuse rules), `d55-upload-validate` (400, 415, 413, 201 ordering), `d55-version-router` (v1 versus v2 shapes, 404s) and an MCQ on status codes. Build locally: `POST /payments` with an `Idempotency-Key` header, `POST /uploads` with the validation above, and `/v1` plus `/v2` user routes. Done when replays return the stored response, a missing key returns 400, an oversized file returns 413, a wrong type returns 415, `/v1` responses carry a `Deprecation` header, and one test per rule passes.
- **Day 56, revision.** Auto-checked: `d56-token-bucket` (per-client buckets, burst, `Retry-After`) and two MCQs on JWT expiry and HTTP idempotency. Build locally: a rate-limit dependency (Redis-backed in the real app) applied to the Notes API. Done when the (capacity + 1)th request inside one second returns 429 with a `Retry-After` header, a different client is unaffected, and a re-run of Day 50 from a blank project finishes in under 45 minutes.
