---
kind: lesson
id_key: interview-prep-45/note-error-design-versioning
course: interview-prep-45
section: backend-apis
section_title: "APIs, Security & Deployment"
section_position: 11
section_group: "Backend"
title: "Notes: Error Response Design and Versioning Answers"
position: 22
estimated_minutes: 15
source:
    - knowledge/backend/api/api-design.md
---

Builds on the versioning and error-handling lesson (standard error shape, status codes, breaking changes). This adds the full error payload fields (`errorCode`, `traceId`), the multi-error validation shape, the 500 good/bad example, and the four versioning styles with the interview answer.

## Error response design

A good error is **consistent, informative and actionable**: what went wrong, why, and what to do next.

```json
{
  "status": 400,
  "error": "Bad Request",
  "message": "Email address is invalid",
  "errorCode": "INVALID_EMAIL",
  "path": "/api/users/register",
  "timestamp": "2024-03-22T10:15:30Z",
  "traceId": "abc-123-xyz"
}
```

| Field | Purpose |
|---|---|
| `status` | HTTP status code |
| `error` | Short error name |
| `message` | Human-readable description |
| `errorCode` | App-specific code for client logic |
| `path` | Endpoint where the error occurred |
| `timestamp` | When it happened |
| `traceId` | Debugging / log correlation |

Use the standard codes (400, 401, 403, 404, 409, 422, 429, 500); don't invent app-specific HTTP codes for things they already cover.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-errors-shape-q1", "type": "mcq", "prompt": "What is the traceId in an error body for?",
    "options": [{"id":"a","text":"Letting the client branch on error type"},{"id":"b","text":"Mapping a client-reported error to server logs"},{"id":"c","text":"Authenticating the request"},{"id":"d","text":"Caching the response"}],
    "correct": "b", "explanation": "The server logs the traceId so support can correlate a user's error report with the exact log lines. errorCode is for client logic." }
] }
```

## Validation errors and design rules

Return **all** validation errors at once, not one by one.

```json
{
  "status": 400,
  "message": "Validation failed",
  "errors": [
    { "field": "email", "message": "Email is required" },
    { "field": "age",   "message": "Age must be a positive number" }
  ]
}
```

Rules:
- **Never expose internals**: no stack traces, DB errors or SQL.
- **Use error codes** (`USER_NOT_FOUND`) so clients handle errors without parsing messages.
- **User-friendly messages for 4xx, generic for 5xx.**
- **Global exception handler** (`@ControllerAdvice` in Spring, middleware in Express/FastAPI/Django) instead of per-controller handling.
- **Log the traceId** server-side.

```json
{ "message": "NullPointerException at line 42 in UserService.java" }
```

That is the bad 500 (leaks internals). The good one:

```json
{ "status": 500, "message": "Something went wrong. Please try again later.", "traceId": "xyz-789" }
```

> "Error responses should be consistent, use correct HTTP codes, include an app-specific error code for programmatic handling, never leak internals, and be handled centrally via a global exception handler."

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-errors-rules-q1", "type": "mcq", "prompt": "Three form fields are invalid. How should the API respond?",
    "options": [{"id":"a","text":"Report only the first error"},{"id":"b","text":"Return all three in an errors array"},{"id":"c","text":"Return 500"},{"id":"d","text":"Return 200 with a flag"}],
    "correct": "b", "explanation": "Returning every validation error at once saves the user round trips." },
  { "id": "backend-apis-notes-errors-rules-q2", "type": "mcq", "prompt": "Which 500 body is acceptable?",
    "options": [{"id":"a","text":"The stack trace for debugging"},{"id":"b","text":"The failing SQL statement"},{"id":"c","text":"A generic message plus a traceId"},{"id":"d","text":"The exception class name"}],
    "correct": "c", "explanation": "Generic text to the client, details only in server logs keyed by traceId." }
] }
```

## Versioning styles

A way to change an API without breaking existing clients.

1. **URI path**: simple, visible, easy to test in a browser; arguably violates REST (the URI should name a resource, not a version).

```text
GET /api/v1/users
GET /api/v2/users
```

2. **Query parameter**: easy and backward compatible by default; easy to overlook, not standard.

```text
GET /api/users?version=1
```

3. **Custom header**: clean URLs, follows REST; invisible in the browser, harder to test.

```text
GET /api/users
X-API-Version: 1
```

4. **Accept header (media type / content negotiation)**: most REST-compliant; complex, needs tools like Postman.

```text
GET /api/users
Accept: application/vnd.company.v1+json
```

URI versioning is the most widely used in practice because it is simple and explicit.

| Point | Answer |
|---|---|
| When to version? | Breaking changes: removing fields, changing data types, auth changes |
| Non-breaking changes | Adding new fields needs no new version |
| Deprecation | Announce a sunset date, support the old version for a transition period |
| Granularity | Version the whole API or per resource |

Real world: Stripe uses **date-based versioning** (`2023-10-16`) pinned per API key; each client stays on its version until it upgrades explicitly.

> "URI versioning is the most practical approach. I use it to isolate breaking changes, maintain backward compatibility, and clearly communicate API evolution to consumers."

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-versioning-q1", "type": "mcq", "prompt": "Which change does NOT require a new API version?",
    "options": [{"id":"a","text":"Removing a response field"},{"id":"b","text":"Changing a field from string to integer"},{"id":"c","text":"Adding a new optional response field"},{"id":"d","text":"Changing the auth scheme"}],
    "correct": "c", "explanation": "Additive changes are non-breaking; removals, type changes and auth changes break clients." },
  { "id": "backend-apis-notes-versioning-q2", "type": "mcq", "prompt": "How does Stripe pin versions?",
    "options": [{"id":"a","text":"URI path /v1 only"},{"id":"b","text":"Date-based version pinned per API key"},{"id":"c","text":"A query parameter"},{"id":"d","text":"By subdomain"}],
    "correct": "b", "explanation": "Each account/key stays on the date version it started with until it explicitly upgrades." }
] }
```

## Key takeaways

- Error bodies: status, error, message, errorCode, path, timestamp, traceId.
- Return every validation error at once; never leak internals on 5xx.
- Handle errors in one global handler.
- URI versioning is the practical default; header and Accept styles are cleaner but harder to test.
- Version on breaking changes only; announce sunset dates.

```knowledge-check
{ "questions": [
  { "id": "backend-apis-notes-errors-takeaways-q1", "type": "mcq", "prompt": "Where should error handling live?",
    "options": [{"id":"a","text":"Duplicated in every controller"},{"id":"b","text":"A single global exception handler or middleware"},{"id":"c","text":"Only in the client"},{"id":"d","text":"In the database"}],
    "correct": "b", "explanation": "Central handling keeps error shape consistent and avoids duplicated logic." }
] }
```
