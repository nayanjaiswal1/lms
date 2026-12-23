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

Returns the new row's id, or "" on a dedupe no-op (RETURNING yields no row
on ON CONFLICT DO NOTHING). The id doubles as the push tag.

Insert dedupe-inserts one notification row inside the caller's own
transaction tx, keyed UNIQUE(user_id, dedupe_key) — ON CONFLICT DO NOTHING
so calling this twice for the same logical event (e.g. a redelivered
webhook) produces exactly one row. Returns "" (not an error)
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

Delivery gate (#286): the in-app row is always written, so quiet hours or a
switched-off channel never lose a notice. Email and push are then checked
per category (prefs.go): `email.<category>` / `push.<category>` = false in
user_profiles.notifications turns that pair off, anything else leaves it on.
An email with no caller-supplied link gets the category's one-click
unsubscribe link. Push is queued only when VAPID is configured and the user
has an active subscription, and is deferred with RunAt to the end of quiet
hours. Security mail (verify, reset, passkey and session alerts) is sent
straight through email.send and never passes here, so preferences cannot
silence it.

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

### `const UnsubscribePath`

UnsubscribePath is the public one-click unsubscribe endpoint (POST for mail
clients' List-Unsubscribe-Post, GET for the footer link). Under /api/public/
so the public rate limit applies; no auth, since the signed token is the proof.

### `const KeyRevisionDigest, KeyPathReminder, KeyWeeklyRecap, unsubscribeKeyArg, ...`

Preference keys under user_profiles.notifications that an unsubscribe link
can switch off: these three (daily recap, path reminder, weekly recap), plus `email.<category>` for every category in
prefs.go (see `unsubscribable`). KeyRevisionDigest is the default for links
with no key. Moved here from internal/digest so Notify can mint category
links (digest imports notifications, so the reverse import would cycle). The
path stays /api/public/digest/unsubscribe so links already emailed keep working.

### `func TokenFor`

TokenFor returns the unsubscribe token for one preference key: base64url(userID
"." hex HMAC-SHA256 over key:userID). No expiry and no table: it can only
switch that one email off, and the secret is the only thing that can mint one.
The digest key signs "revision_digest:<id>", so links already sent stay valid.

### `func VerifyFor`

VerifyFor returns the user a token for key was minted for, or ok=false if it
is malformed or its signature does not match.

### `func UnsubscribeURLFor`

UnsubscribeURLFor is the absolute link that switches key off for userID,
built on the backend's public base URL (the endpoint is served by the backend).

### `type UnsubscribeHandler`

UnsubscribeHandler serves UnsubscribePath.

### `func (UnsubscribeHandler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the endpoint outside auth and CSRF.

### `func (UnsubscribeHandler) handle`

handle verifies the token before touching the DB. GET (a person clicking the
footer link) answers with a page; POST (a mail client's one-click) with an
empty 200. Both perform the same idempotent write.

### `func (UnsubscribeHandler) optOut`

optOut flips notifications.<key> off, creating the profile row if the user
never had one. A token for a deleted user inserts nothing. key is one of
unsubscribableKeys, never caller text, but it is still bound as a parameter.

## prefs.go

### `package`

ponytail: preferences live as flat keys in the existing
user_profiles.notifications jsonb (`email.assignments`, `push.labs`,
`quiet_start`, `quiet_end`) instead of a separate notification_preferences
table. That column was already saved by the preferences page through the
debounced saver, written by the one-click unsubscribe, and covered by GDPR
export/erasure, so a table would have added a second store for the same
facts. Ceiling: no per-org defaults and no SQL-side reporting on who opted
out of what. Move to a table when either is needed.

Categories come from the notification type prefix. A new type with no
matching prefix falls into `other`, which the user can still switch off.

### `func QuietUntil`

Hours are whole hours in the user's time zone (user_profiles.timezone, UTC
when unset or invalid). 0 is a valid hour, start == end means off, and
start > end is an overnight window. The window end is built with time.Date
on the local calendar day, so it stays at the chosen wall-clock hour across
DST changes.

### `func ValidatePrefs`

Called from profile.validate on PATCH /api/profile/me. It only checks keys
it owns (`email.*`, `push.*`, quiet hours) and leaves other notification
keys (weekly_recap, revision_digest, legacy email/push master toggles) alone.

## push.go

### `type PushSender`

push.send job handler, registered only when VAPID_* are set (see
config.validateVAPID: all three or none). Without them, /api/push/config
reports enabled=false, the UI hides the push column, and Notify queues no
push jobs.

ponytail: one job per notification sends to all of the user's active
subscriptions. A retry after a 429/5xx resends to the subscriptions that
already succeeded. The service worker shows each message with `tag` = the
notification id, so a resend replaces the shown notification and does not
duplicate it. Ceiling: one extra request per healthy device on a retry.
Split into a job per subscription if that load ever matters.

### `func classifyPush`

404/410: the subscription is gone, so it is deactivated and never retried.
429/5xx and network errors: the job fails and the queue retries it with
backoff. Other 4xx (for example 413): recorded in last_error and not
retried, but the subscription stays active, since the fault is in the
message, not the device.

## handler.go (push)

### `func (Handler) SavePushSubscription`

POST /api/me/push-subscriptions upserts on (user_id, endpoint) and
reactivates a previously dead endpoint. Self-scoped like the rest of this
handler: no permission code, only the caller's own rows. Returns 404 when
push is not configured.

## unsubscribe_token_test.go

### `func TestTokenVerify`

Built at run time so the scanner never sees a key-shaped literal.

Same signature re-labelled for another user, a different secret, and junk.
