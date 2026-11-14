---
kind: lesson
id_key: interview-prep-45/note-rest-graphql-http-basics
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: REST Constraints, GraphQL & HTTP Basics"
position: 20
estimated_minutes: 25
source:
    - knowledge/backend/api/api-design.md
---

Builds on the REST API design lesson (Richardson model, CRUD, REST vs SOAP, TLS handshake) and the GraphQL lesson in the frontend section. This adds the interview wording the notes carry on top: what "REST" literally means, the six constraints, GraphQL's REST comparison table, status-code distinctions, the full idempotency answer and a worked task API.

## REST word by word

The name describes how it works.

- **Representational**: the server never sends the actual resource (DB row, file). It sends a *representation*, usually JSON or XML. The real data stays on the server; you get a copy formatted for transfer.
- **State**: the current data/condition of a resource at a point in time (a profile, a cart's contents, a post). `PUT`/`PATCH` change that state on the server.
- **Transfer**: the representation moves over a network, typically HTTP.

```json
{
  "id": 42,
  "name": "Arjun",
  "email": "arjun@example.com"
}
```

| Word | Meaning |
|---|---|
| **Representational** | A formatted copy of the data (JSON, XML) |
| **State** | The current data/condition of a resource |
| **Transfer** | Moving that representation over HTTP |

> "Send me a representation of the current state of a resource over the network."

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-rest-word-q1", "type": "mcq", "prompt": "In REST, what does a GET /users/42 response actually contain?",
    "options": [{"id":"a","text":"The database row itself"},{"id":"b","text":"A representation (e.g. JSON) of the resource's current state"},{"id":"c","text":"A session object for the user"},{"id":"d","text":"Executable code for the client"}],
    "correct": "b", "explanation": "The real data lives on the server; the client receives a formatted copy (a representation) of its state." }
] }
```

## REST vs RESTful and the six constraints

**REST** is an architectural style (Roy Fielding, 2000 dissertation), not a protocol or standard. The six constraints:

1. **Client-Server**: separation of concerns between UI and data storage
2. **Stateless**: each request carries all info needed; no session stored on the server
3. **Cacheable**: responses declare themselves cacheable or not
4. **Uniform Interface**: consistent way to interact with resources (URIs, HTTP verbs)
5. **Layered System**: client can't tell whether it talks directly to the server
6. **Code on Demand** *(optional)*: server can send executable code to the client

**RESTful** is the adjective: an API that implements those principles. It typically uses HTTP verbs correctly, resource URLs (`/users/42`, not `/getUser?id=42`), stateless communication, standard status codes and JSON/XML.

| Term | Analogy |
|---|---|
| REST | The rules of chess |
| RESTful | A game being *played* by those rules |

Many APIs that call themselves RESTful aren't fully compliant (for example they keep session state). These are called **REST-like** or **REST-ish**. In everyday use the two terms are interchangeable, which is technically imprecise but accepted.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-rest-constraints-q1", "type": "mcq", "prompt": "Which is the only OPTIONAL REST constraint?",
    "options": [{"id":"a","text":"Stateless"},{"id":"b","text":"Cacheable"},{"id":"c","text":"Code on Demand"},{"id":"d","text":"Layered System"}],
    "correct": "c", "explanation": "Code on Demand (server sends executable code to the client) is the single optional constraint." },
  { "id": "backend-apis-notes-rest-constraints-q2", "type": "mcq", "prompt": "An API uses JSON over HTTP but stores login state in server memory per client. What is it?",
    "options": [{"id":"a","text":"Fully RESTful"},{"id":"b","text":"REST-like, because it violates the stateless constraint"},{"id":"c","text":"SOAP"},{"id":"d","text":"GraphQL"}],
    "correct": "b", "explanation": "Server-side session state breaks statelessness, so it is REST-ish rather than fully RESTful." }
] }
```

## REST vs GraphQL

**GraphQL** (Facebook, 2015) is a query language for APIs where the client specifies exactly the data it needs in one request.

| Problem with REST | GraphQL fix |
|---|---|
| **Over-fetching**: endpoint returns more fields than needed | Client asks for only the fields it wants |
| **Under-fetching**: data spread over several endpoints (extra round trips) | One query traverses relationships and returns nested data |
| Many endpoints (`/users/:id`, `/users/:id/posts`, ...) | One endpoint (`/graphql`), many possible queries |

```graphql
query {
  user(id: "42") {
    name
    posts(limit: 5) {
      title
    }
  }
}
```

```json
{
  "data": {
    "user": {
      "name": "Arjun",
      "posts": [{ "title": "Post 1" }, { "title": "Post 2" }]
    }
  }
}
```

| Concept | Purpose |
|---|---|
| **Schema** | Strongly-typed contract of all queries/types (SDL, Schema Definition Language) |
| **Query** | Read operation, client-shaped fetch |
| **Mutation** | Write operation (create/update/delete) |
| **Subscription** | Real-time updates over WebSocket (e.g. live chat) |
| **Resolver** | Server function that fetches the data for one field |

| Feature | REST | GraphQL |
|---|---|---|
| Endpoints | Many (per resource) | Single (`/graphql`) |
| Data shape | Fixed by server | Chosen by client |
| Over/under-fetching | Common problem | Solved by design |
| Versioning | URI/header versioning | Usually versionless: evolve schema, deprecate fields |
| Caching | Easy (HTTP caching, CDN, `GET`) | Harder (single endpoint, usually `POST`; needs Apollo/Relay client cache) |
| Error handling | HTTP status codes | Always `200 OK`; errors in an `errors` array in the body |
| File uploads | Native (multipart) | Needs extensions/conventions |
| Learning curve | Lower | Higher (schema, resolvers, N+1) |

**N+1 resolver problem:** resolving a list of users, then each user's posts, fires one query per user. Fix with a batching layer, most commonly **DataLoader**, which batches and dedupes resolver calls within one request tick.

**When to use what:** REST for simple CRUD, public APIs, when HTTP caching matters and clients are simple. GraphQL for complex/nested data, many client types (web, mobile) with different needs, and fast-evolving front ends where you don't want to version the API.

> "REST exposes fixed-shape resources per endpoint; GraphQL exposes a single typed schema and lets the client ask for exactly the fields it needs in one round trip. GraphQL fixes over/under-fetching but trades away easy HTTP caching and needs care around the N+1 resolver problem."

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-graphql-q1", "type": "mcq", "prompt": "A GraphQL request fails inside a resolver. What does the HTTP status usually look like?",
    "options": [{"id":"a","text":"500 with no body"},{"id":"b","text":"200 OK with an errors array in the body"},{"id":"c","text":"404"},{"id":"d","text":"422"}],
    "correct": "b", "explanation": "GraphQL conventionally returns 200 and reports errors in the response body's errors array." },
  { "id": "backend-apis-notes-graphql-q2", "type": "mcq", "prompt": "Why is HTTP/CDN caching harder with GraphQL than REST?",
    "options": [{"id":"a","text":"It uses UDP"},{"id":"b","text":"Single endpoint, usually POST, so URL-based caching doesn't apply"},{"id":"c","text":"Responses are always encrypted"},{"id":"d","text":"It has no schema"}],
    "correct": "b", "explanation": "REST caches per URL on GET; GraphQL funnels everything through one POST endpoint, so clients like Apollo/Relay cache instead." }
] }
```

## HTTP vs HTTPS: the interview answer

HTTPS is HTTP with SSL/TLS encryption. Ports, certificate types and the handshake are in the REST API design lesson. In short: HTTP is plain text and vulnerable; HTTPS is encrypted, needs a certificate and uses `https://`.

Simplified flow: client asks for a secure connection, server sends its certificate, client verifies it, an encrypted tunnel is established, data flows through it.

Why it matters:
- **Data encryption**: unreadable to attackers, prevents man-in-the-middle
- **Authentication**: confirms you're talking to the real server
- **Data integrity**: can't be tampered with in transit
- **SEO and trust**: Google ranks HTTPS higher; browsers flag HTTP as "Not Secure"

> "HTTPS is HTTP with encryption using SSL/TLS. It secures data in transit between client and server, preventing eavesdropping and tampering, whereas HTTP sends data in plain text."

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-https-q1", "type": "mcq", "prompt": "Which is NOT something HTTPS gives you?",
    "options": [{"id":"a","text":"Encryption in transit"},{"id":"b","text":"Server authentication via certificate"},{"id":"c","text":"Integrity against tampering in transit"},{"id":"d","text":"Protection against SQL injection in your app"}],
    "correct": "d", "explanation": "TLS protects the channel only; application-level flaws like SQL injection are unaffected." }
] }
```

## Status codes: the table and the distinctions

| Code | Name | When to use |
|---|---|---|
| 200 | OK | Successful GET, PUT, PATCH |
| 201 | Created | Resource created (POST) |
| 204 | No Content | Successful DELETE (no body) |
| 301 | Moved Permanently | URL permanently changed |
| 304 | Not Modified | Cached version still valid |
| 400 | Bad Request | Invalid request body / validation failed |
| 401 | Unauthorized | Not authenticated (no/invalid token) |
| 403 | Forbidden | Authenticated but no permission |
| 404 | Not Found | Resource doesn't exist |
| 409 | Conflict | Duplicate resource (e.g. email exists) |
| 422 | Unprocessable Entity | Semantic validation error |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Unexpected server crash |
| 502 | Bad Gateway | Upstream service failed |
| 503 | Service Unavailable | Server down / overloaded |

- **401 vs 403**: 401 = *who are you?*, 403 = *I know who you are, but no.*
- **400 vs 422**: 400 = bad syntax, 422 = valid syntax but fails business/validation rules
- **201 vs 200**: return 201 whenever a new resource is created

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-status-q1", "type": "mcq", "prompt": "A valid token belongs to a user who lacks permission for the resource. Which code?",
    "options": [{"id":"a","text":"401"},{"id":"b","text":"403"},{"id":"c","text":"404"},{"id":"d","text":"409"}],
    "correct": "b", "explanation": "403: identity is known but access is denied. 401 is for missing/invalid credentials." },
  { "id": "backend-apis-notes-status-q2", "type": "mcq", "prompt": "A gateway calls an upstream service that is failing. Which code fits?",
    "options": [{"id":"a","text":"502 Bad Gateway"},{"id":"b","text":"304 Not Modified"},{"id":"c","text":"204 No Content"},{"id":"d","text":"422"}],
    "correct": "a", "explanation": "502 means an upstream service returned a failure; 503 means this server is down or overloaded." }
] }
```

## Idempotency: the full interview answer

An operation is idempotent if doing it many times equals doing it once: `f(f(x)) = f(x)`. Setting a value to 10 five times still gives 10; adding 10 five times does not.

| Method | Idempotent | Reason |
|---|---|---|
| GET | Yes | Only reads |
| PUT | Yes | Replaces with the same data each time |
| DELETE | Yes | Deleting an already-deleted resource = same state |
| POST | No | Creates a new resource each time |
| PATCH | No (usually) | Partial update may differ per call |

Why it matters: safe retries in APIs/microservices, network-failure retries in distributed systems (no double charges), and message queues that deliver more than once.

**"How do you implement idempotency?"**

> Idempotency ensures that retrying the same request (network failure, timeout) doesn't cause duplicate side effects like double charges.
>
> I use an **Idempotency Key**: a UUID the client generates once per intent and sends as a header. On retry the same key is reused.
>
> On the server, before processing, I check whether the key exists in Redis or the DB. If yes, I replay the stored response and run no business logic. If no, I process and atomically store the result against the key.
>
> For races (two retries at once) I rely on a DB unique constraint and catch the `IntegrityError`, or Redis `SET NX`, which is atomic.
>
> On the React client I keep the key in `sessionStorage` so it survives a refresh, and clear it only on success, so any failure retries with the same key.
>
> In production, Redis with a 24-hour TTL is preferred for speed; the DB gives stronger durability for financial transactions.

| Question | Answer |
|---|---|
| Where do you store the key? | Redis for speed, DB for durability; use both in payments |
| What's the TTL? | 24 hours is standard, long enough to cover any retry window |
| Who generates the key? | Always the **client**; if the server generated it, retries couldn't match |
| Is PUT idempotent by default? | Yes: same payload, same result. POST is not |
| PATCH idempotent? | Not always: `set name=X` is, `increment by 1` is not |

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-idempotency-q1", "type": "mcq", "prompt": "Who should generate the idempotency key?",
    "options": [{"id":"a","text":"The server on first request"},{"id":"b","text":"The client, once per intent, reused on retries"},{"id":"c","text":"The load balancer"},{"id":"d","text":"The database"}],
    "correct": "b", "explanation": "A server-generated key can't match a retried request; the client must reuse the same key." },
  { "id": "backend-apis-notes-idempotency-q2", "type": "mcq", "prompt": "Two retries with the same key arrive simultaneously. What prevents double processing?",
    "options": [{"id":"a","text":"A DB unique constraint or atomic Redis SET NX"},{"id":"b","text":"A longer TTL"},{"id":"c","text":"Using PATCH"},{"id":"d","text":"Returning 201"}],
    "correct": "a", "explanation": "An atomic claim of the key means only one request wins; the other replays or fails on the constraint." }
] }
```

## Worked example: task API design

Sample object:

```json
{
  "id": "TASK-1001",
  "title": "Prepare monthly report",
  "description": "Generate and review monthly sales report",
  "status": "OPEN",
  "priority": "HIGH",
  "assignedTo": "john.doe",
  "createdBy": "manager1",
  "createdAt": "2026-06-12T10:00:00Z",
  "updatedAt": "2026-06-12T10:00:00Z",
  "dueDate": "2026-06-20T23:59:59Z"
}
```

| Action | Method & path | Payload | Response | Status |
|---|---|---|---|---|
| Create | `POST /api/v1/task` | `{title, description, priority, assignedTo, dueDate}` | full task (id, createdAt, createdBy, updatedAt, ...) | 201 |
| Get | `GET /api/v1/task/:id` | none | full task | 200 |
| Update | `PATCH /api/v1/task/:id` | any of title, description, priority, assignedTo, dueDate | full task | 200 |
| Delete | `DELETE /api/v1/task/:id` | none | none | 204 |
| List | `GET /api/v1/task` | none | array of tasks | 200 |

List filtering and pagination:

```http
GET /api/v1/tasks?status=open&limit=10
```

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-taskapi-q1", "type": "mcq", "prompt": "Which status does a successful POST that creates a task return?",
    "options": [{"id":"a","text":"200"},{"id":"b","text":"201"},{"id":"c","text":"202"},{"id":"d","text":"204"}],
    "correct": "b", "explanation": "201 Created signals a new resource; DELETE returns 204 with no body." }
] }
```

## Key takeaways

- REST = Representational State Transfer: a copy of a resource's state moved over HTTP. Six constraints, one optional (Code on Demand).
- RESTful is an API that plays by those rules; many are only REST-ish.
- GraphQL fixes over/under-fetching with one typed endpoint but costs HTTP caching and needs DataLoader for N+1.
- 401 = identity, 403 = permission; 400 = syntax, 422 = semantics; 201 for creates.
- Idempotency: client-generated key, store the result in Redis (24h TTL) or the DB, atomic claim to beat races.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-rest-takeaways-q1", "type": "mcq", "prompt": "Which pairing is correct?",
    "options": [{"id":"a","text":"PUT is not idempotent, POST is"},{"id":"b","text":"PUT is idempotent, POST is not"},{"id":"c","text":"Both are idempotent"},{"id":"d","text":"Neither is idempotent"}],
    "correct": "b", "explanation": "PUT replaces with the same payload each time; POST creates a new resource per call." }
] }
```
