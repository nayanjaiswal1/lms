# backend/internal/notifications

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `const defaultListLimit`

defaultListLimit caps GET /api/notifications' page size — no pagination
cursor yet (kind-herding-cookie.md §0.6 explicitly defers a notification
preferences matrix too; add pagination when a real user has enough
notifications for it to matter).

### `type Handler`

Handler exposes the notifications domain over HTTP. Every route is scoped
to the authenticated caller's own rows (see Repo.List/MarkRead's own
WHERE user_id = $1 clauses) — there is no "view another user's
notifications" capability at all, so no role check beyond RequireAuth is
needed here.

### `func NewHandler`

NewHandler builds the notifications HTTP handler.

### `func (Handler) List`

List handles GET /api/notifications.

### `func (Handler) UnreadCount`

UnreadCount handles GET /api/notifications/unread-count.

### `func (Handler) MarkRead`

MarkRead handles POST /api/notifications/{id}/read.

### `func (Handler) MarkAllRead`

MarkAllRead handles POST /api/notifications/read-all.

### `func (Handler) ClearAll`

ClearAll handles DELETE /api/notifications.

## isolation_db_test.go

### `func TestNotifications_OtherTenantUserCannotReadOrModify`

Notifications are read and written by (user_id, id); org_id is a stored
attribute, not a read filter. A user in tenant B must not see, count, or
mark-read tenant A's notification.

## models.go

### `package`

Package notifications is a generic, dependency-free in-app notification
domain — any other package can call Service.Notify/NotifyMany to write a
notification, optionally also emailing it, without notifications knowing
anything about the caller's own domain. Built for the GitLab integration
feature's peer-review/CI-alert flows (see internal/gitlab/service_webhook.go
and service_checkpoint.go) but deliberately has zero GitLab-specific code —
mirrors internal/gitlab's own handler.go/repo.go/service.go/routes.go split.

### `const PriorityLow, PriorityNormal, PriorityHigh`

Priorities for Notification.Priority / New.Priority.

### `type Notification`

Notification mirrors one notifications row (migration 023 §1.6).

### `type New`

New is the input to Service.Notify/NotifyMany — one notification to
dedupe-insert keyed UNIQUE(user_id, dedupe_key). DedupeKey is the caller's
responsibility to make stable across redeliveries of the same logical
event (e.g. a webhook redelivery, or a repeated cron pass) — this package
only enforces the uniqueness, callers choose the key.

AlsoEmail, when true, additionally enqueues the existing email.send job
(Type:"notification", see internal/jobs/handlers/email.go's own case for
that type) so the user is emailed as well as notified in-app. Default
false; by convention (not enforced here — callers decide) set it true only
when Priority is "high", so routine activity doesn't spam inboxes while
something like a CI failure still reaches the user outside the app.

Priority defaults to PriorityNormal when left empty — see Service.Notify.

UnsubscribeLink, when set with AlsoEmail, adds the footer and the one-click
List-Unsubscribe headers to the emailed copy only.

### `type ListView`

ListView is GET /api/notifications' response body.

### `type UnreadCountView`

UnreadCountView is GET /api/notifications/unread-count's response body.

## repo.go

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `var ErrNotFound`

ErrNotFound — row does not exist or is not visible to the caller.

### `func (Repo) Insert`

Insert dedupe-inserts one notification row inside the caller's own
transaction tx, keyed UNIQUE(user_id, dedupe_key) — ON CONFLICT DO NOTHING
so calling this twice for the same logical event (e.g. a redelivered
webhook) produces exactly one row. Returns inserted=false (not an error)
on a dedupe no-op — Service.Notify uses this to decide whether to also
fire the AlsoEmail side-effect, so a redelivery never double-emails either.

### `func (Repo) userContact`

userContact resolves userID's email/name for the AlsoEmail side-effect —
New carries a UserID, not an email address, so Service.enqueueEmail looks
it up here rather than requiring every caller to already have it in hand.

### `func (Repo) List`

List returns a user's notifications newest-first, capped at limit.

### `func (Repo) UnreadCount`

UnreadCount returns how many of a user's notifications are unread.

### `func (Repo) MarkRead`

MarkRead marks one notification read — scoped to userID so a caller can
never mark another user's notification, idempotent (re-marking an already
read notification, or one that doesn't exist for this user, is only an
error in the latter case).

Row exists but was already read — repeat mark-read calls from the
frontend are a normal no-op, not an error.

### `func (Repo) MarkAllRead`

MarkAllRead marks every unread notification for userID read in one statement.

### `func (Repo) DeleteAll`

DeleteAll removes every notification for userID. Scoped to the caller's own
rows, so no one can clear another user's inbox.

## routes.go

### `type Router`

Router mounts the notifications HTTP API. Service is exported so other
domains can call Notify/NotifyMany directly (e.g. internal/api/router.go
passes this into gitlab.New's notifications dependency) — same pattern as
calendar.Router's own exported Service field.

### `func NewRouter`

NewRouter builds the notifications Router with its full dependency graph.
Named NewRouter rather than this codebase's usual New(...) convention
because New is already taken in this package — it's the dedupe-insert
input struct Service.Notify takes (see models.go), and that name is fixed
by this batch's own spec. jobsRegistry backs Service.Notify's AlsoEmail
side-effect.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the notifications API under the caller's
authenticated group — any org member, row-scoped to their own
notifications. The caller is responsible for applying RequireAuth +
RequireCSRF before this.

## service.go

### `const emailSendHandler`

emailSendHandler is the job handler key for the existing generic email job
(internal/jobs/handlers/constants.go's HandlerEmailSend = "email.send"),
duplicated here as a plain string literal rather than imported. Mirrors
gitlab/service_webhook.go's own jobIngestEvent constant and for the same
reason: internal/jobs/handlers imports domain packages (including this one,
transitively — gitlab calls Service.Notify) to build their job handlers, so
this package must not import jobs/handlers back, or a future handler that
itself calls notifications.Notify would create an import cycle. MUST stay
in sync with handlers.HandlerEmailSend.

### `type emailJobPayload`

emailJobPayload mirrors internal/jobs/handlers/email.go's EmailPayload
JSON shape exactly (duplicated locally for the same import-cycle reason as
emailSendHandler above) — its "notification" Type case reads
template_data.subject/body.

### `type Service`

Service is the notifications domain's business logic layer — a generic,
dependency-free package any domain can call to write an in-app
notification, optionally also emailing it (see this package's own doc
comment for why it has zero knowledge of any specific caller domain).

### `func NewService`

NewService builds the notifications Service. jobsRegistry backs the
AlsoEmail side-effect (enqueues the existing email.send job).

### `func (Service) Notify`

Notify dedupe-inserts one notification inside the caller's own transaction
tx — callers doing a multi-table write (e.g. gitlab's merge gate: update
project_team_checkpoints AND notify the team) pass their own tx so both
writes commit or roll back together. ON CONFLICT(user_id, dedupe_key) DO
NOTHING makes this safe to call twice for the same logical event (e.g. a
redelivered webhook) — see Repo.Insert's own doc comment. The AlsoEmail
side-effect only fires on a genuinely fresh insert, never on a dedupe
no-op, so a redelivery never double-emails either.

### `func (Service) NotifyMany`

NotifyMany calls Notify once per recipient inside the same tx, for
broadcasting one event (e.g. a CI failure) to every team member — callers
that need to notify a whole group don't have to loop by hand.

### `func (Service) enqueueEmail`

enqueueEmail enqueues the existing generic email.send job. The job is
enqueued against s.pool, not the caller's tx — a queued job row is its own
independent unit of work (same reasoning as gitlab's enqueueCommitStats:
enqueue right after the triggering write, not gated on the outer
transaction's eventual commit).

### `func (Service) List`

List returns a user's notifications newest-first.

### `func (Service) UnreadCount`

UnreadCount returns how many of a user's notifications are unread.

### `func (Service) MarkRead`

MarkRead marks one of userID's own notifications read.

### `func (Service) MarkAllRead`

MarkAllRead marks every unread notification for userID read.

### `func (Service) ClearAll`

ClearAll deletes every notification for userID.

## service_test.go

### `func TestNotify_DedupeKeyPreventsDuplicateRow`

TestNotify_DedupeKeyPreventsDuplicateRow proves ON CONFLICT(user_id,
dedupe_key) DO NOTHING makes calling Notify twice with the same dedupe_key
(e.g. a redelivered webhook triggering the same logical notification
twice) result in exactly one row.

### `func TestMarkRead_And_UnreadCount`

TestMarkRead_And_UnreadCount proves UnreadCount only counts unread rows and
MarkRead flips exactly the targeted row (never another user's).

A notification for a different user must never affect userID's count.

Re-marking the same notification read again is an idempotent no-op, not an error.

MarkAllRead clears the rest.

otherUserID's notification must be untouched by userID's MarkAllRead.

## unsubscribe.go

### `const HeaderListUnsubscribe, HeaderListUnsubscribePost, ListUnsubscribePostValue`

Message headers making an email one-click unsubscribable (RFC 8058).

### `func WithUnsubscribe`

WithUnsubscribe appends the footer link to body and returns the headers that
make mail clients show their own one-click unsubscribe button.
