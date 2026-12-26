# Tenant isolation checklist

Run it before a release that adds routes, and for every new route in review. Use two organizations (A, B),
a learner and an admin in A, and one resource of each kind in B. A failed line is a security bug.

| # | Check | Expected |
|---|---|---|
| 1 | Call every `/{id}` route with a B id and an A session | 404, same body as an id that does not exist |
| 2 | Lists, search, exports (`*.csv`), analytics, reports, webhooks log | No B rows, no B counts in totals |
| 3 | Update, delete, enroll, submit, publish with a B id | 404 and the B row is unchanged |
| 4 | Send `org_id` / `user_id` of B in the body or query | Ignored; the session decides both |
| 5 | Put a B id inside an A request (a B course in an A group, a B lesson in an A draft) | 404 or 422, nothing linked |
| 6 | Learner session on instructor and admin routes; A admin on B admin routes | 403 / 404 |
| 7 | Upload and download URLs: change the key to one of B, reuse after expiry | Refused |
| 8 | Live channels (`/api/events`, lab terminal, contest updates): subscribe with a B id | Refused, no events |
| 9 | Bulk endpoints with one B id among A ids | Whole request refused |
| 10 | Job payloads: the worker loads by org and id again | A payload with a B id does nothing |
| 11 | Ids of removed users, erased accounts and removed members | 404; an old session of a removed member stops working |
| 12 | Public pages (`/showcase/{org}`, `/p/{code}`, certificates) | Only what the org made public |

Some tables also have a check inside the database: [tenant-row-security.md](../tenant-row-security.md). It is a second lock and
does not replace this list; test as the schema owner too, where only the code protects the data.

Find routes to test: `grep -n '{' docs/index/backend.md`. A query without an `org_id` or owner condition on
an id from the request is the usual cause. Write a DB test for each bug found (rule 10 in `CLAUDE.md`).
