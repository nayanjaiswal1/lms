---
kind: lesson
stable_key: white-hat-hacking/client-side/access-control
course: white-hat-hacking
section: client-side
section_title: 'Chapter 4: XSS, CSRF and Broken Access Control'
section_position: 4
title: Broken Access Control and IDOR
position: 2
estimated_minutes: 20
source:
  - OWASP Top 10 2021 A01 Broken Access Control
  - OWASP Authorization Cheat Sheet
  - CWE-639 Authorization Bypass Through User-Controlled Key
---

## The number one web risk

Broken access control is A01 in the OWASP Top 10 (2021): it was found in
94% of tested applications. Two questions get mixed up:

- **Authentication:** who are you? (login)
- **Authorisation:** are *you* allowed to do *this* to *that* object?

An app can have perfect login and still let any logged-in user read anyone's
data.

```knowledge-check
{ "questions": [
  { "id": "whh-ac-authz-q1", "type": "mcq",
    "prompt": "GET /api/invoices/1043 returns 401 when logged out, but any logged-in user can read any invoice. What is missing?",
    "options": [{"id":"a","text":"Authentication"},{"id":"b","text":"Authorisation - a check that the invoice belongs to the caller"},{"id":"c","text":"HTTPS"},{"id":"d","text":"Rate limiting"}],
    "correct": "b",
    "explanation": "The 401 shows authentication works. The missing ownership check is an authorisation flaw (an IDOR)." }
] }
```

## IDOR and its relatives

**IDOR (insecure direct object reference):** the client names an object by id
and the server returns it without checking ownership.

```
GET /api/orders/1001        -> mine
GET /api/orders/1000        -> someone else's
```

Where to look: numeric ids, ids in JSON bodies, file names
(`/download?file=invoice_1001.pdf`), ids in GraphQL queries. UUIDs make
guessing harder but are **not** access control: they leak in URLs, logs and
other API responses.

Related flaws:

- **Vertical escalation:** a normal user calls admin-only endpoints
  (`/api/admin/users`) because only the UI hides the button.
- **Mass assignment:** sending `{"role":"admin"}` in a profile update that
  blindly copies all fields to the model.
- **Method confusion:** `GET` is checked, `PUT`/`DELETE` on the same path is
  not.

Testing tip: use two accounts (A and B) in two browsers or two Burp sessions
and replay every request of A with B's session.

```knowledge-check
{ "questions": [
  { "id": "whh-ac-idor-q1", "type": "mcq",
    "prompt": "An API switched from numeric ids to random UUIDs. Is the IDOR fixed?",
    "options": [{"id":"a","text":"Yes, UUIDs can't be guessed"},{"id":"b","text":"No - UUIDs reduce guessing but leak elsewhere; the server must still check ownership on every request"},{"id":"c","text":"Yes, if HTTPS is used"},{"id":"d","text":"Only for GET requests"}],
    "correct": "b",
    "explanation": "Unguessable ids are obscurity. Authorisation must be enforced server-side for every object access." }
] }
```

## Fixing access control

- Enforce in **one server-side layer** (middleware, policy functions), deny
  by default, and look objects up **scoped to the user**:
  `SELECT * FROM orders WHERE id = $1 AND user_id = $2`.
- Never trust ids, roles or prices sent by the client. Take identity from the
  session, not from a request field.
- Allowlist which fields a request may update (prevents mass assignment).
- Write tests for the negative case: "user B gets 403/404 on A's object".
- Log authorisation failures; many of them from one user is an attack in
  progress.

```knowledge-check
{ "questions": [
  { "id": "whh-ac-fix-q1", "type": "mcq",
    "prompt": "Which query pattern best prevents IDOR when loading an order?",
    "options": [{"id":"a","text":"SELECT * FROM orders WHERE id = $1, then hide the order in the UI if it isn't the user's"},{"id":"b","text":"SELECT * FROM orders WHERE id = $1 AND user_id = $2 (user id from the session)"},{"id":"c","text":"SELECT * FROM orders WHERE id = $1 AND user_id = $2 (user id from the request body)"},{"id":"d","text":"Use base64-encoded ids"}],
    "correct": "b",
    "explanation": "Scoping the lookup to the session's user means another user's order simply isn't found. A user id from the request body is attacker-controlled." }
] }
```
