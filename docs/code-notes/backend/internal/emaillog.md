# backend/internal/emaillog

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## admin.go

### `const actionResent, actionSuppressionAdded, actionSuppressionLifted`

Platform audit actions.

### `type Item`

Item is one row of the delivery log.

Resendable is true for a failed email whose job can be re-queued.

### `type Filter`

Filter narrows the log. Zero values mean "any".

recipient address (exact) or log id

### `var ValidStatus, ValidCategory`

ValidStatus / ValidCategory back the handler's input checks.

### `func (Log) List`

List pages the delivery log newest first across every tenant.

### `func (Log) Resend`

Resend re-queues the email.send job behind a failed email, so it goes out
again through the same guards (suppression, breaker, quota). Only a failed
email can be resent: a delivered one already arrived, and a suppressed one
must have its suppression lifted first.

### `type Suppression`

Suppression is one blocked address.

### `func (Log) ListSuppressions`

ListSuppressions pages the suppression list newest first. search is an exact address.

### `func (Log) AddSuppression`

AddSuppression blocks an address for every tenant (reason manual).

### `func (Log) RemoveSuppression`

RemoveSuppression lifts a block, whatever its reason (a provider can flag an
address wrongly). The removal is audited with the address and old reason.

## log.go

### `package`

Package emaillog is the delivery log for outbound email: one email_log row per
email.send job, written before the send and moved forward by the sender and by
the provider's delivery webhooks, plus the suppression list the sender checks
first (hard bounces, spam complaints, manual blocks).

Status only ever moves forward (queued < sent < delivered < bounced <
complained), so a late or replayed webhook can never turn a bounce back into
"delivered". Provider events are deduplicated on email_events(provider,
event_id), so a redelivered webhook is a no-op.

### `const StatusQueued, StatusSent, StatusDelivered, ...`

Status values of email_log.status.

### `const CategoryTransactional, CategoryMarketing, CategoryBroadcast`

Category values of email_log.category.

### `const ReasonHardBounce, ReasonComplaint, ReasonManual, ...`

Suppression reasons of email_suppressions.reason.

### `const softBounceLimit, softBounceWindowDays, uncorrelatedWindowDays`

softBounceLimit is how many soft bounces inside softBounceWindowDays suppress
an address as if it had hard-bounced.

uncorrelatedWindowDays bounds the by-address fallback used when a webhook
carries no message id we recognise (SMTP sends and the auth emails, whose
transports do not hand one back).

### `const statusRank`

statusRank orders statuses so a transition is only applied when it moves
forward. failed and suppressed are worker outcomes and never target of a webhook.

### `type Log`

Log reads and writes the delivery log.

### `func New`

New returns a Log over pool.

### `type Entry`

Entry identifies the email.send job being logged.

### `func Normalize`

Normalize lower-cases and trims an address the way every lookup does.

### `func (Log) Begin`

Begin writes the queued row for a job, or reuses it when the job is retried:
a failed row goes back to queued; a row already sent/delivered is left alone.

### `func (Log) SuppressionReason`

SuppressionReason reports why mail to the address must not be sent, "" when
it may be. A tenant suppression and a global one both count. An unsubscribe
only blocks marketing and broadcast mail: a password reset still goes out.

### `func (Log) MarkSent`

MarkSent records the provider's acceptance of the message.

### `func (Log) MarkFailed`

MarkFailed records a failed attempt. The job may retry, which moves the row
back through queued.

### `func (Log) MarkSuppressed`

MarkSuppressed records that the send was skipped because of a suppression.

### `type Event`

Event is one normalized provider webhook event.

EventDelivered | EventHardBounce | EventSoftBounce | EventComplaint

### `const EventDelivered, EventHardBounce, EventSoftBounce, ...`

Normalized event types.

### `type Outcome`

Outcome of applying one event.

the log row moved forward

a suppression was written

### `func (Log) ApplyEvent`

ApplyEvent records a provider event once and applies its effect: the log row
moves forward if (and only if) the new status outranks the current one, and a
hard bounce, complaint or third soft bounce suppresses the address globally.
All of it commits in one transaction, so a replay never half-applies.

### `func findLog`

findLog resolves the log row an event is about: by the provider's message id,
else the newest sent/delivered row to that address.

## log_db_test.go

### `func (fixture) sent`

sent seeds a log row the way the worker leaves it after a successful send.

### `func TestWebhookAuth`

A forged or missing credential is rejected before anything is recorded, and
an unconfigured secret never leaves the endpoint open.

### `func TestHardBounceSuppressesAndIsIdempotent`

A hard bounce bounces the log row and suppresses the address globally; the
same delivery again is a 200 no-op.

### `func TestStatusNeverRegresses`

Webhooks arrive out of order and twice; status only moves forward.

arrives after the bounce

### `func TestSoftBouncesSuppressOnThird`

Soft bounces only suppress on the third.

### `func TestSuppressionScopeByCategory`

An unsubscribe blocks marketing mail but never a password reset; a bounce blocks both.

### `func TestResendOnlyFailed`

Only a failed email can be resent, and the resend is audited and re-queues its job.

## routes.go

### `type Router`

Router mounts the platform staff email endpoints.

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the endpoints. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF). Platform staff only.

## webhook.go

### `type WebhookHandler`

WebhookHandler ingests Brevo's transactional email webhooks. Brevo does not
sign its payloads; it sends a header we configure, so the secret is compared
in constant time against "Authorization: Bearer <secret>". With no secret
configured the endpoint refuses everything instead of accepting unauthenticated
events that could suppress arbitrary addresses.

### `func NewWebhookHandler`

NewWebhookHandler returns the handler; secret is config.BrevoWebhookSecret.

### `func (WebhookHandler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the endpoint outside the session/CSRF group: the
provider is the caller and the secret is its credential.

### `type brevoPayload`

brevoPayload is the part of Brevo's event body we use.

### `func mapBrevoEvent`

mapBrevoEvent normalizes Brevo's event names (snake_case in the webhook body,
camelCase in newer docs) to ours; "" means the event is not one we act on
(opens, clicks, deferrals, requests).

### `func (WebhookHandler) brevo`

not an event we act on: acknowledge so Brevo does not retry

Brevo's numeric "id" is not a stable per-event key; message + event + time is.
