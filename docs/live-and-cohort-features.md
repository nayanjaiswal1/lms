# Live updates, discussions, access rules, cohort work and AI drafts

Short rules and reasons. The code is the reference; `docs/index/` finds the routes.

## Live updates (`internal/realtime`, migration 015)
- Database triggers call `pg_notify('user_events', 'user|kind|thread')`; one connection per replica listens and hands events to that replica's open `EventSource` streams. Postgres, not process memory, joins the replicas.
- An event says only that something changed. The page then reloads through the normal API, so no permission check is repeated here and a lost event costs nothing but time.
- After a reconnect every stream gets `sync`, which makes pages refetch. A user has at most 6 streams per replica.
- The listener opens its own connection: `LISTEN` does not work through a transaction-mode PgBouncer, so `DATABASE_URL` must then be a direct address for it.

## Course discussions (`internal/discussions`, migration 016)
Readers must be able to open the course. Moderating needs `messaging.moderate`. Posts are limited to 30 an hour per person. Notifications use the `discussion.reply` category.

## Lesson access rules (`courses/access_rules.go`, migration 017)
- A lesson can open some days after joining, or after another lesson; a course can require other courses.
- A module's `starts_at` is now enforced as its opening time. Before, it was only shown.
- People who can edit the course skip every rule.

## Daily recommendations and placement (`internal/adaptive`, migration 018)
At most 5 items a day, at most 2 of them reviews, computed from saved answers with no AI call. A placement test needs at least 5 questions and skips a topic only on 2 or more answers for it.

## Cohort work (`internal/cohort`, migration 019)
- Peer reviewers are assigned in a ring, fewest reviews first, never one's own work. When there are too few people the result says how many submissions are short.
- Homework with submissions cannot be deleted.
- An application moves from pending or waitlisted to accepted or rejected; rejecting needs a note.

## AI drafts (`internal/aidraft`, migration 020)
Output is always a draft. A person publishes it, and flagged content needs a second confirmation. A coding draft is publishable only after its own solution passes its tests in the sandbox.

## Lab setup after a restart (`labs/provision_resume.go`)
The server doing a setup holds a 30 second Redis lease and renews it every 10. The `lab.resume_provisioning` job runs each minute and takes over setups with no lease, two tries in all. The existing 4 minute timeout stays the last word.

## Paths with a shared start (`paths/cohort.go`, migration 024)
`paths.shared_start_on` is the first day for everyone who joins later; people already on the path keep their date. The progress line shows only groups of 5 or more, rounded to 10 percent, so nobody can be singled out.
