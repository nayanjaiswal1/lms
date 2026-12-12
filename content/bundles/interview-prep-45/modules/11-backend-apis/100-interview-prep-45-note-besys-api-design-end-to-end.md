---
kind: lesson
stable_key: interview-prep-45/note-besys-api-design-end-to-end
course: interview-prep-45
section: backend-apis
section_title: APIs, Security & Deployment
section_position: 11
section_group: Backend
title: 'Notes: Designing a Real API End to End: Ordering, Actions, Public IDs, Deprecation'
position: 100
estimated_minutes: 25
source:
  - learning/interview-prep-60days/day30-api-design.md
---

REST API Design and "Notes: REST Constraints, GraphQL & HTTP Basics" cover methods, status codes, idempotency and HATEOAS. API Versioning and Error Handling and "Notes: Error Response Design and Versioning Answers" cover versioning styles and the error envelope, and "Notes: Pagination and Keyset (Seek) Method" covers cursors. This note covers the parts that come up when an interviewer says "design the API for a Trello-like board app" and then keeps asking questions. You will see how to lay out a three-level hierarchy, store a user-controlled order, model actions that are not CRUD (including bulk operations), choose IDs you can safely show to clients, and retire an API version with standard headers and date-based versions.

## Laying out a resource hierarchy

A board app has workspaces, boards, lists and cards, plus members, labels and comments. Use **shallow nesting**. Put a collection under its parent, because creating or listing items needs the parent. Give each item a top-level URL, because once an item exists its own ID is enough to find it.

```text
GET    /v1/boards                         boards the caller can see
POST   /v1/boards
GET    /v1/boards/{board_id}              board with its lists (cards via ?include=cards)
PATCH  /v1/boards/{board_id}
DELETE /v1/boards/{board_id}              archive

GET    /v1/boards/{board_id}/lists        collection under its parent
POST   /v1/boards/{board_id}/lists
PATCH  /v1/lists/{list_id}                item at top level: rename, reorder

GET    /v1/lists/{list_id}/cards?cursor=...
POST   /v1/lists/{list_id}/cards
GET    /v1/cards/{card_id}
PATCH  /v1/cards/{card_id}                title, description, due date, position
POST   /v1/cards/{card_id}/move           action: change list and position together
PUT    /v1/cards/{card_id}/assignees/{user_id}     idempotent "add"
DELETE /v1/cards/{card_id}/assignees/{user_id}
GET    /v1/cards/{card_id}/comments
POST   /v1/cards/{card_id}/comments
PATCH  /v1/comments/{comment_id}
```

Two details make this design stronger.

- **Membership as `PUT` on a sub-resource.** `PUT /cards/42/assignees/7` is idempotent, so a retried request cannot add the assignee twice. `POST /cards/42/assign {"user_id": 7}` needs extra deduplication to get the same guarantee.
- **Create returns `201 Created` with a `Location` header and the full representation**, including server-assigned fields (`id`, `position`, `created_at`). The client then does not need a second `GET`.

```http
POST /v1/lists/7/cards
Content-Type: application/json

{"title": "Fix login bug", "due_date": "2026-03-25T00:00:00Z", "label_ids": [1, 3]}

HTTP/1.1 201 Created
Location: /v1/cards/c_01HZX3K8Q2
Content-Type: application/json

{"id": "c_01HZX3K8Q2", "list_id": "l_7", "title": "Fix login bug",
 "position": "a0V", "labels": [{"id": 1, "name": "Bug"}], "created_at": "..."}
```

## Storing a user-controlled order

Users drag cards between other cards. If `position` were `1, 2, 3, ...`, inserting between 1 and 2 would renumber every card below it, and every one of those rows would be written.

**Leave gaps.** Give new items positions 65536, 131072 and so on. To insert between two items, take the midpoint, so a move writes one row.

```python
def position_between(before: float | None, after: float | None) -> float:
    """Position for an item dropped between two neighbours (None = list edge)."""
    if before is None and after is None:
        return 65536.0
    if before is None:
        return after / 2
    if after is None:
        return before + 65536.0
    return (before + after) / 2
```

The gap halves on every insert into the same spot. A float runs out of precision after roughly 50 halvings, an integer gap even sooner. Detect it (`after - before` below a threshold) and **rebalance** that list: rewrite its positions with even gaps in one transaction. This is rare, and it touches only one list.

**Fractional string keys** avoid the precision limit. Positions are strings that sort lexicographically, and you can always generate a string between two others (`"a0" < "a0V" < "a1"`). Jira's LexoRank and the open-source "fractional indexing" libraries work this way. Keys grow slowly in length with repeated inserts in the same spot, and a background job can rebalance them occasionally.

Two follow-ups interviewers ask:

- **Two users drop a card into the same gap at the same moment.** Both get the same position. Sort by `(position, id)` so the order is still deterministic, and the next insert there will separate them.
- **Index it.** `CREATE INDEX ON cards (list_id, position)` serves "cards of this list in order" without a sort step.

## Actions that are not CRUD

Some operations do not map onto create, read, update or delete on an existing resource. Three patterns cover almost all of them.

**1. Action sub-resource.** `POST /v1/cards/{id}/move`, `POST /v1/articles/{id}/publish`. Use it when the action changes several fields under business rules. A move changes `list_id` and `position` and must check permission on the target board. A plain `PATCH` that sets `list_id` would skip those rules.

**2. Model the request as a noun.** "Send a password reset email" becomes `POST /v1/password-reset-requests {"email": "..."}`. Return `202 Accepted` because the email is sent asynchronously. Return the same `202` and the same body **whether or not the email has an account**. A `404` for unknown emails lets anyone test which addresses are registered (account enumeration). Rate-limit the endpoint by IP and by email.

**3. Bulk operations.** `POST /v1/cards/bulk-archive {"card_ids": [...]}`. Decide on three things and document them:

| Decision | Options |
|---|---|
| Atomicity | All or nothing, in one transaction. Or best effort, with a result for each item |
| Response | All or nothing: `200`, or `4xx` with the failing IDs. Best effort: `200` with a result for each item, or `207 Multi-Status` |
| Limits | Cap the batch size (e.g. 100) and return `413` or `422` above it. Larger jobs become an async job resource (`202` plus `GET /v1/jobs/{id}`) |

```json
{"results": [
  {"id": "c_1", "status": "archived"},
  {"id": "c_2", "status": "error", "error": {"code": "FORBIDDEN", "message": "Not a board member"}}
]}
```

Check authorization **per item**. A bulk endpoint that checks only the first ID, or only the board in the URL, lets a caller archive cards they cannot see.

Never put side effects behind `GET` (`GET /archiveTasks?ids=1,2`). Crawlers, link previews and browser prefetch issue GETs freely, and caches may replay them.

## IDs you can safely expose

Sequential integer IDs in URLs (`/cards/1041`) have two problems.

- **They leak business data.** The difference between the IDs of two cards created a week apart tells a competitor your weekly volume. This is the "German tank problem": wartime analysts estimated tank production from serial numbers on captured tanks.
- **They invite enumeration.** An attacker increments the number and probes every object.

Options:

| ID | Notes |
|---|---|
| UUIDv4 | Random and unguessable. Random inserts scatter across a B-tree index, which hurts write locality on large tables |
| UUIDv7 / ULID | Time-ordered prefix plus randomness. Inserts stay near the right edge of the index. Reveals the creation time |
| Internal `bigint` PK plus a public opaque ID | Fast joins internally. Expose only a random public ID, often with a type prefix (`c_`, `usr_`) that makes logs readable and catches IDs passed to the wrong endpoint |

An unguessable ID is **not** access control. Every request still needs an object-level permission check ("is this caller a member of the card's board?"). A missing check is the top item on the OWASP API Security list (Broken Object Level Authorization, also called IDOR). Return `404` instead of `403` for objects the caller may not see, so that probing does not even confirm the object exists.

Also keep internals out of error bodies: no table names, SQL text or stack traces. Log them server-side under a `request_id` and return only the code, message and `request_id`.

## Retiring a version with standard headers

The versioning lessons say "announce a sunset date". These are the standard headers for it:

| Header | Standard | Meaning | Example value |
|---|---|---|---|
| `Deprecation` | RFC 9745 | This endpoint is (or will be) deprecated, as of this moment | `@1767225600` (structured-field date: Unix seconds) |
| `Sunset` | RFC 8594 | After this time the endpoint may stop responding | `Fri, 01 Jan 2027 00:00:00 GMT` (HTTP-date) |
| `Link` | RFC 8288 | Where to go instead, and where the policy is documented | `</v2/cards/42>; rel="successor-version"` |

Note the two different date formats. Older drafts and many blog posts put an HTTP-date in `Deprecation`, but the published standard uses `@` plus Unix seconds.

```python
from fastapi import APIRouter, Response

v1 = APIRouter(prefix="/v1")

@v1.get("/cards/{card_id}")
async def get_card_v1(card_id: str, response: Response):
    response.headers["Deprecation"] = "@1767225600"                 # 2026-01-01T00:00:00Z
    response.headers["Sunset"] = "Fri, 01 Jan 2027 00:00:00 GMT"
    response.headers["Link"] = f'</v2/cards/{card_id}>; rel="successor-version"'
    card = await card_service.get(card_id)
    return to_v1_shape(card)                                         # same service, old shape
```

Headers alone are not enough, because most client code never reads them. Log the version for each API key, email the owners of keys that still call v1, and remove v1 only when that traffic is close to zero. Some teams run short scheduled "brownouts" (v1 returns `410 Gone` for an hour) before the final shutdown, so that forgotten clients fail loudly while you can still help them.

## Date-based versions with a transformation chain

URL versions (`/v1`, `/v2`) force every client to migrate everything at once. Some API providers, Stripe being the well-known example, use date-based versions instead.

- Each account is pinned to the version that was current when it first integrated, e.g. `2024-06-20`. A request header can override it.
- The core code implements **only the latest** version.
- Each breaking change is written as a small, self-contained **version change** that can turn a new-style response back into the old shape, and an old-style request into the new shape.
- To answer a request pinned to an older date, the gateway layer takes the latest response and applies, newest first, every change released after the pinned date.

```python
from datetime import date

# Each change: release date + a function that downgrades a response to the previous shape.
def split_assignees(resp: dict) -> dict:
    """2025-03-01 changed 'assignee' (object) to 'assignees' (list). Undo it for older clients."""
    assignees = resp.pop("assignees", [])
    resp["assignee"] = assignees[0] if assignees else None
    return resp

def rename_due(resp: dict) -> dict:
    """2025-09-15 renamed 'due' to 'due_at'."""
    resp["due"] = resp.pop("due_at", None)
    return resp

CHANGES = [  # newest first
    (date(2025, 9, 15), rename_due),
    (date(2025, 3, 1), split_assignees),
]

def render_for(pinned: date, latest_response: dict) -> dict:
    resp = dict(latest_response)
    for released, downgrade in CHANGES:
        if released > pinned:
            resp = downgrade(resp)
    return resp
```

The trade-off: there is one code path for business logic, and old clients never break. In return, every breaking change must be expressible as a pure transformation, and the chain needs its own tests against recorded responses for each supported version.

**Contract tests** guard the same promise from the other side. In consumer-driven contract testing (Pact is the common tool), each client publishes the requests it makes and the response fields it relies on. The provider's CI replays those contracts against the real service, so a change that would break a known consumer fails the build before it is deployed.

```knowledge-check
{ "questions": [
    { "id": "ip45-besys-apidesign-q1", "type": "mcq", "prompt": "Cards are ordered by a numeric position. What is the cheapest way to support dragging a card between two others?",
      "options": [
        {"id":"a","text":"Give it the midpoint of its neighbours' positions and occasionally rebalance a list whose gaps have run out"},
        {"id":"b","text":"Renumber every card in the list on each move"},
        {"id":"c","text":"Store the order as a JSON array on the list row"},
        {"id":"d","text":"Sort by created_at and forbid reordering"}],
      "correct": "a",
      "explanation": "A midpoint insert writes one row. Gaps halve with repeated inserts in one spot, so detect a tiny gap and rebalance that one list." },
    { "id": "ip45-besys-apidesign-q2", "type": "mcq", "prompt": "POST /password-reset-requests receives an email with no account. What should it return?",
      "options": [
        {"id":"a","text":"The same 202 Accepted response as for a real account"},
        {"id":"b","text":"404 Not Found"},
        {"id":"c","text":"400 Bad Request with 'no such user'"},
        {"id":"d","text":"200 with {\"exists\": false}"}],
      "correct": "a",
      "explanation": "Any difference in the response lets attackers enumerate registered emails. Return the same response for both cases, and rate-limit the endpoint." },
    { "id": "ip45-besys-apidesign-q3", "type": "mcq", "prompt": "You switched public IDs from sequential integers to UUIDs. What is still required?",
      "options": [
        {"id":"a","text":"An object-level authorization check on every request"},
        {"id":"b","text":"Nothing; unguessable IDs are access control"},
        {"id":"c","text":"Encrypting the UUIDs"},
        {"id":"d","text":"Removing the ID from the URL"}],
      "correct": "a",
      "explanation": "IDs leak through logs, shared links and browser history. Only a per-object permission check prevents BOLA/IDOR." }
] }
```

## Key takeaways

- Nest collections under their parent, and give every item its own top-level URL. Use `PUT`/`DELETE` on a membership sub-resource for an idempotent add or remove.
- Create returns `201` with `Location` and the full object.
- A user-controlled order uses gapped or fractional positions, an occasional rebalance, and `(position, id)` as the sort key.
- Non-CRUD operations become action sub-resources, noun resources (`202`, no enumeration) or bulk endpoints with a documented atomicity rule, per-item authorization and a size cap.
- Public IDs should be unguessable and should not leak volume. Authorization is still checked on every object.
- Deprecate with `Deprecation` (`@unix`), `Sunset` (HTTP-date) and `Link rel="successor-version"`. Track usage per key before removing anything.
- Date-based versions keep one code path and translate responses through a chain of version changes, newest first.
