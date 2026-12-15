# backend/internal/mentoring

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## checkout_test.go

### `func seedCheckoutCoupon`

seedCheckoutCoupon inserts an org-wide coupon of the given percent discount.

### `func TestStartCheckout_CouponHeldByOpenCheckout`

TestStartCheckout_CouponHeldByOpenCheckout proves the same one-per-customer
coupon cannot back two simultaneous discounted checkouts on two different
courses. coupon_redemptions is only written at webhook confirmation, so
without ux_purchases_coupon_user_open (009_coupon_hold_guard.sql)
both checkouts would be created — and both would be charged the discounted
price, since confirmPurchase deliberately enrolls even when the redemption
loses its race.

### `func TestStartCheckout_ZeroTotalCompletesImmediately`

TestStartCheckout_ZeroTotalCompletesImmediately proves a 100%-off coupon
enrolls the student without any gateway round-trip — the branch that
records its own payment_events row, whose payload column is jsonb NOT NULL.

## handler.go

### `const PermissionAssignTickets, PermissionManageReports, PermissionVerifyMentors, ...`

Fine-grained RBAC permission codes for mentor-ticket assignment — mirrors
backend/db/migrations/022_mentor_ticket_permissions.sql.

PermissionVerifyMentors mirrors 006_mentor_verification.sql.

PermissionClaimTickets mirrors 009_staff_permission_codes.sql.

### `var domainErrors`

Ticket lookups (GetTicket, RequestMentorChange, GetTicketDetail) now
delegate to the shared internal/tickets package, which returns its own
sentinel errors rather than this package's.

## handler_change_requests.go

### `func (Handler) RequestMentorChange`

RequestMentorChange lets the authenticated student (who must be the
ticket's own student) ask for a different mentor. Body: {"reason": "..."}.

### `func (Handler) ListChangeRequests`

ListChangeRequests returns mentor change requests for the caller's org,
optionally filtered by ?status=.

### `func (Handler) ApproveChangeRequest`

ApproveChangeRequest approves a pending change request and reopens its
ticket. Body: {"note"?: "..."}.

### `func (Handler) DenyChangeRequest`

DenyChangeRequest denies a pending change request. Body: {"note"?: "..."}.

## handler_directory.go

### `func (Handler) ListMentorDirectory`

ListMentorDirectory returns every mentor in the caller's org with a live
mentee count and aggregated rating.

## handler_dm.go

### `func (Handler) CreateOrGetConversation`

CreateOrGetConversation starts (or resumes) a ticket-independent DM thread
between the caller and a mentor. Body: {"mentor_id": "..."}.

### `func (Handler) ListMyConversations`

ListMyConversations returns a page of the DM conversations the caller is a party to.

### `func (Handler) ListConversationMessages`

ListConversationMessages returns the caller's DM thread for a conversation
— allowed only for that conversation's student or mentor.

### `func (Handler) SendConversationMessage`

SendConversationMessage posts a message on a DM thread. Body: {"body": "..."}.

## handler_profile.go

### `func (Handler) GetMentorProfile`

GetMentorProfile returns the single-mentor profile view (directory fields
plus verified/response-time/hours/percentile) for the mentor profile page.

### `func (Handler) VerifyMentor`

VerifyMentor toggles the verified-expert badge on a mentor profile.
Body: {"verified": bool}. Gated by the mentoring.verify_mentors permission
at the route level.

## handler_reports.go

### `func (Handler) ReportMentor`

ReportMentor lets any authenticated user file a complaint against a mentor.
Body: {"reason", "description", "ticket_id"?}.

### `func (Handler) ListReports`

ListReports returns mentor complaint reports for the caller's org,
optionally filtered by ?status=.

### `func (Handler) ResolveReport`

ResolveReport marks a report resolved or dismissed.
Body: {"status": "resolved"|"dismissed", "resolution_note"?: "..."}.

## handler_tickets.go

### `func (Handler) RequestMentor`

RequestMentor lets the authenticated student open a mentor ticket for a
course they're enrolled in, when they don't already have an active one.
Body: {"course_id": "..."}.

### `func (Handler) ListTicketChangeRequests`

ListTicketChangeRequests handles GET /api/mentor-tickets/{ticketID}/change-requests
(mentoring.assign_tickets) — the change requests filed against a ticket.

### `func (Handler) ListTicketReports`

ListTicketReports handles GET /api/mentor-tickets/{ticketID}/reports
(mentoring.manage_reports) — the complaints filed in a ticket's context.

### `func (Handler) ClaimTicket`

ClaimTicket lets the authenticated mentor self-assign an open ticket.

### `func (Handler) AssignTicket`

AssignTicket lets a permitted staff member hand-assign a mentor to an open
ticket. Body: {"mentor_id": "..."}.

### `func (Handler) CloseTicket`

CloseTicket closes a ticket. Allowed for the ticket's student (ending their
own mentorship), the ticket's assigned mentor, or anyone holding
mentoring.assign_tickets — enforced here (not via middleware) since it's an
either/or condition rather than a single role/permission gate.

## handler_webhook.go

### `const maxWebhookBodyBytes`

maxWebhookBodyBytes caps the request body read — a real Stripe/Razorpay
delivery is a few KB; this exists only to bound a malformed/malicious
request, not real traffic.

### `func (Handler) Webhook`

1MB

Webhook handles POST /api/payments/webhooks/{provider} — every payment
gateway's confirmation callback. Public route (see RegisterPublicRoutes):
the gateway itself is the caller, never a logged-in browser, so
authentication is the provider's own signature scheme, not a session.

The raw body is read here, in full, before anything else touches it.
Razorpay's (and Stripe's) signature covers the exact bytes received, and
re-serializing a JSON-decoded body does not reproduce them — no decoding
happens in this function; Provider.ParseWebhook (called inside
Service.HandleWebhook) is the only place the body is parsed, and only
after verifying its signature against these same raw bytes.

A genuine internal failure is answered non-2xx on purpose: the
event row stays unprocessed, so the gateway's redelivery (Stripe
retries for up to 72h) re-runs it; Service.ReconcilePayments
alerts on whatever still isn't resolved.

## models.go

### `package`

Package mentoring owns the per-student mentor-assignment lifecycle built
on top of internal/tickets' shared ticket CRUD: claim/hand-assign/close,
escalation, change-requests, and mentor_reports (a moderation complaint
workflow, distinct from the star-rating stored generically in the
feedback package). It deliberately does not touch groups
(backend/internal/groups) — groups are roster containers, tickets are
individual 1:1 assignment records.

### `const ProviderStub, ProviderStripe, ProviderRazorpay`

Purchase provider identifiers — mirrors the course_purchases.provider CHECK
constraint in backend/db/migrations/018_payments_stub.sql.

### `const PurchaseStatusPending, PurchaseStatusCompleted, PurchaseStatusFailed, ...`

Purchase status values — mirrors course_purchases.status.

### `const TicketStatusOpen, TicketStatusAssigned, TicketStatusClosed`

Ticket status values — mirrors tickets.Status* for kind=mentorship.

### `const ReportReasonUnresponsive, ReportReasonInappropriateBehavior, ReportReasonUnqualified, ...`

Report reason values — mirrors mentor_reports.reason
(backend/db/migrations/020_mentor_reports.sql).

### `const ReportStatusOpen, ReportStatusReviewing, ReportStatusResolved, ...`

Report status values — mirrors mentor_reports.status.

### `func IsValidReportReason`

IsValidReportReason reports whether reason is one of the whitelisted
mentor_reports.reason CHECK values.

### `func IsValidReportResolution`

IsValidReportResolution reports whether status is a valid terminal value a
staff member may resolve a report to.

### `type Purchase`

Purchase is a single course purchase attempt, recorded via a
payments.Provider. Matches course_purchases (018_payments_stub.sql,
coupon/webhook columns added in 004_payments_coupons.sql). A row is
created 'pending' at checkout-start and only ever transitions to
'completed' or 'failed' via a confirmed webhook (see
service_purchase.go) — it is never marked complete synchronously.

stamped once, when status first transitions to 'completed' (see MarkPurchaseCompletedTx)

### `type Report`

Report is a student's complaint about a mentor. Matches mentor_reports
(020_mentor_reports.sql).

### `const ChangeRequestStatusPending, ChangeRequestStatusApproved, ChangeRequestStatusDenied`

Change-request status values — mirrors mentor_change_requests.status
(024_mentor_change_requests.sql).

### `type ChangeRequest`

ChangeRequest is a student's request to be reassigned a different mentor.
Matches mentor_change_requests (024_mentor_change_requests.sql).

### `type MentorDirectoryEntry`

MentorDirectoryEntry is one row of the org-wide mentor directory: a
mentor's live assigned-mentee count and aggregated rating pulled from the
generic feedback table (subject_type = 'mentor'), plus the bio/title a
mentor set on their own user_profiles row (org members viewing a mentor's
profile are trusted context, so this is shown regardless of that row's
public_enabled flag — public_enabled only gates the external /u/{slug} page).

### `type MentorProfile`

MentorProfile is the single-mentor superset of MentorDirectoryEntry shown
on a mentor's profile page: the same live directory fields plus the
verified-expert flag (a stored admin attestation, see 006_mentor_verification.sql)
and three additional live-computed stats. These are deliberately not added
to MentorDirectoryEntry/ListMentorDirectory — that query backs the mentor
list page and is called once per mentor shown there, so it stays cheap;
the extra aggregates here only run for the one mentor a profile page loads.

AvgResponseMinutes is the mean, across this mentor's tickets, of (first
mentor message timestamp - first student message timestamp) for tickets
where both exist — a "time to first reply" proxy, not full per-message
response analytics. Nil if the mentor has no ticket with both a student
and a mentor message yet.

TotalMentorshipHours sums ends_at-starts_at over this mentor's past,
non-cancelled calendar_events of type 'mentor_session'. There is no
"session actually happened" signal in the calendar domain (status only
distinguishes scheduled/cancelled), so "in the past and not cancelled" is
the completion proxy.

PercentileRank is this mentor's PERCENT_RANK() among the org's mentors
with at least one rating or session in the current calendar month, or nil
if the mentor isn't part of that active set — the UI omits the ranking
line entirely rather than showing a meaningless 0.

### `type MentorConversation`

MentorConversation is a ticket-independent 1:1 DM thread between a student
and a mentor. Matches mentor_conversations (007_mentor_conversations.sql).

### `type DirectMessage`

DirectMessage is a single message on a MentorConversation's thread —
kind='direct' conversations are owned entirely by this package, not
internal/tickets, so this stays a distinct type from tickets.Message even
though the two are structurally identical.

## repo.go

### `var ErrNotFound, ErrForbidden, ErrTicketAlreadyClaimed, ...`

ErrForbidden is returned when a caller acts on a ticket/request that
isn't theirs (e.g. requesting a mentor change on someone else's ticket).

ErrTicketAlreadyClaimed is returned by ClaimTicket/AssignTicket when the
target ticket no longer exists or is no longer 'open' — the handler
maps this to HTTP 409.

ErrChangeRequestPending is returned by CreateChangeRequest on a
UNIQUE (ticket_id) WHERE status='pending' violation — the handler maps
this to HTTP 409.

ErrAlreadyPurchased is returned by CreatePurchase on a UNIQUE
(user_id, course_id) violation. It implements IsConflict() so callers
in other packages (e.g. courses) can detect it via a locally-defined
interface without importing this package's concrete error value —
see courses.Handler.Purchase.

ErrAlreadyHasMentor is returned by RequestMentor when the student
already has an open or assigned ticket in this org — the handler maps
this to HTTP 409.


### `type conflictErr`

conflictErr is a sentinel error type that signals "this is a conflict, not
a server fault" to callers that only know about a narrow local interface
(IsConflict() bool), not this package's concrete types.

### `type clientErr`

clientErr mirrors conflictErr for "the client can fix this by sending
something different" errors (bad state, missing precondition) — see
Service.Refund. Kept distinct from ErrInvalid (a plain sentinel checked
via errors.Is within this package) because courses.Handler needs to
detect it through a local interface without importing mentoring's
concrete error value.

### `func (Repo) tx`

tx runs fn inside a transaction, committing on success and rolling back on
any error fn returns. Mirrors courses.Repo's tx helper.

### `type rowScanner`

rowScanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query),
letting scan helpers work with either.

### `func (Repo) CreatePurchase`

CreatePurchase inserts a new 'pending' purchases row — the record
checkout-start creates before ever contacting the gateway, so a charge can
never exist without a row to confirm/fail it against. ProviderRef must
already be a unique placeholder (see mentoring.newPendingProviderRef); the
real gateway reference overwrites it once CreateCheckout returns (see
SetProviderRef).

### `func (Repo) CreatePurchaseTx`

CreatePurchaseTx is CreatePurchase run inside an in-flight transaction —
used when the insert must happen while StartCheckout still holds the
coupon row lock from LockCouponRedeemedCount, so the redemption-cap check
and the hold it protects can't race with a concurrent checkout for the
same coupon.

### `type dbtx`

dbtx is satisfied by both *pgxpool.Pool and pgx.Tx, letting a query run
either standalone or inside an in-flight transaction without a second copy.

### `func createPurchase`

createPurchase inserts only; the coupon caps are checked before it, under the coupon row
lock taken by LockCouponForCheckoutTx in the same transaction.

### `func (Repo) LockCouponForCheckoutTx`

LockCouponForCheckoutTx locks the coupon row FOR UPDATE and, under that lock, counts the live
checkouts holding the coupon and this learner's open (live pending or completed) purchases
with it. StartCheckout refuses with coupons.ErrUserLimit at max_per_user and
coupons.ErrExhausted when redeemed + held reaches max_redemptions. The lock must be held
through CreatePurchaseTx in the same transaction: it is what makes both limits atomic now
that migration 090 replaced the unique index ux_course_purchases_coupon_user_open (which
fixed the per-user limit at one) with a plain index.

### `const purchaseHoldWindow`

purchaseHoldWindow is how long a 'pending' course_purchases row is treated
as a live checkout — both for reusing it on a retry (GetLivePendingPurchase)
and for how long it holds a coupon against its per-user/redemption caps
(ExpireStaleCouponHolds, LockCouponForCheckoutTx). After this it is an
abandoned checkout that must never keep blocking a new one.

### `func (Repo) ExpireStaleCouponHolds`

ExpireStaleCouponHolds fails userID's abandoned coupon-backed checkouts so
LockCouponForCheckoutTx stops counting them as a live hold —
without this, walking away from a coupon checkout would lock that student
out of the coupon until the gateway got around to expiring the session
(24h on Stripe, never on Razorpay).



### `func (Repo) GetLivePendingPurchase`

GetLivePendingPurchase returns a still-fresh (younger than 30 minutes)
pending purchase for userID+courseID+provider+coupon, if one exists — used
to make double-click/retry on StartCheckout reuse the same gateway
session instead of creating a second one. Returns ErrNotFound if none.

### `func (Repo) SetProviderRef`

SetProviderRef overwrites a pending purchase's placeholder provider_ref
with the gateway's real session/order id, once CreateCheckout returns it.

### `func (Repo) GetPurchaseByProviderRef`

GetPurchaseByProviderRef looks up the purchase a webhook event's
ProviderRef confirms or fails — the gateway has no notion of our purchase
id until CreateCheckout hands it the session/order id, so this is the only
lookup key a webhook can use.

### `func (Repo) MarkPurchaseCompletedTx`

MarkPurchaseCompletedTx transitions a purchase from 'pending' to
'completed' within tx. Zero rows updated means the purchase was already
completed by an earlier webhook delivery (or isn't pending for some other
reason) — the caller treats that as a safe no-op, since this guarded
transition (not payment_events dedup alone) is the real idempotency
backstop against a duplicated webhook. A unique violation on
ux_course_purchases_completed means the user somehow completed two
separate purchases for the same course concurrently — surfaced to the
caller to log loudly rather than silently picking one.

'failed' completes too: Razorpay lets the buyer retry on the same order, so a
verified success can follow payment.failed. If a newer checkout now holds
this purchase's coupon so that the learner is at max_per_user, drop the link: the coupon cap
must never reject a payment already taken (the price paid stays recorded).

### `func (Repo) MarkPurchaseFailed`

MarkPurchaseFailed transitions a purchase from 'pending' to 'failed' — a
no-op if it's already left 'pending' (e.g. a failure event delivered after
a success event already completed it, which must never downgrade a
completed purchase).

### `func (Repo) GetPurchase`

GetPurchase returns a single purchase by id, scoped to orgID — used by the
student-facing receipt page and the staff-facing refund action, both of
which need one specific purchase rather than "the latest for this course".

### `func (Repo) MarkPurchaseRefundedTx`

MarkPurchaseRefundedTx transitions a purchase from 'completed' to
'refunded' within tx. Zero rows updated means it wasn't 'completed'
(already refunded, or never completed) — the caller must not have already
called the gateway's refund API in that case, so this is checked before
the gateway call, not just guarded here (see Service.Refund).

### `func (Repo) MarkPurchaseRefunding`

MarkPurchaseRefunding persists the intent to refund before the gateway call
(completed or already refunding -> refunding), so a crash between the
gateway call and the DB write leaves a visible 'refunding' row to resolve
instead of a refunded charge on a still-'completed' purchase. Returns false
when the purchase is in neither state.

### `func (Repo) InsertPaymentEvent`

InsertPaymentEvent records a webhook delivery for audit and replay
protection. UNIQUE(provider, event_id) keys the row; shouldProcess is false
only when that event was already fully processed (processed_at set). A
redelivery of an event whose earlier attempt failed (row exists, still
unprocessed) returns shouldProcess=true so the gateway's retry actually
re-runs the work instead of being swallowed as a duplicate.

### `func (Repo) MarkPaymentEventProcessedTx`

MarkPaymentEventProcessedTx marks a payment_events row processed within
tx, atomically with the purchase-state transition it caused.

### `func (Repo) MarkPaymentEventError`

MarkPaymentEventError records why a payment_events row couldn't be applied
(no matching purchase, amount mismatch) without failing the webhook
request — the delivery is still acked 200 so the gateway doesn't retry a
condition retrying will never fix; the error is left for an operator to
investigate.

### `func (Repo) RecordPaymentEventFailure`

RecordPaymentEventFailure stores why processing failed but leaves
processed_at NULL, so the gateway's redelivery (or the reconciliation
sweep's alert) still sees the event as outstanding.

### `func (Repo) GetPurchaseByPaymentRef`

GetPurchaseByPaymentRef finds the course purchase a charge/payment id
(refund handle) belongs to — how refund and dispute events are matched.

### `type StalePendingPurchase`

StalePendingPurchase and StuckPaymentEvent are what the reconciliation
sweep reports on.

### `func (Repo) ListStalePendingPurchases`

ListStalePendingPurchases returns purchases still pending after olderThan
(course and pack products both live in purchases).

### `func (Repo) ListStuckPaymentEvents`

ListStuckPaymentEvents returns events received more than olderThan ago that
never reached processed_at — a failed confirm no redelivery fixed.

### `func (Repo) MarkPaymentEventProcessed`

MarkPaymentEventProcessed marks a payment_events row processed with no
purchase to associate it with — used for events that authenticated fine
but had nothing to act on (StatusIgnored, or a failure event whose
purchase was already handled).

### `func (Repo) GetLatestPurchase`

GetLatestPurchase returns the most recent purchase attempt (any status)
for userID+courseID, scoped to orgID — the row the frontend's checkout
return page polls via PurchaseStatus. Returns ErrNotFound if the student
has never attempted to purchase this course.

### `func (Repo) HasActiveMentor`

HasActiveMentor reports whether studentID already has an open or assigned
mentor ticket in orgID — used to dedupe ticket creation on repeat purchases.
HasActiveMentor reports whether studentID has an open or assigned
mentorship ticket in orgID — the dedup check RequestMentor and
confirmPurchase use before opening a new one. Deliberately kind='mentorship'
only: a ticket-independent DM (kind='direct') is not a mentor assignment
and must not suppress ticket creation.

### `func (Repo) HasBeenMentoredBy`

HasBeenMentoredBy reports whether mentorID is or was the assigned mentor
on one of studentID's mentorship tickets. Deliberately kind='mentorship'
only: a ticket-independent DM (kind='direct') is not a mentorship and must
not count for rating/report/certificate eligibility. Note:
mentor_ticket_assignments history was dropped in an earlier schema
refactor; this can only detect the current assignment, not past ones.

### `func (Repo) HasCompletedPurchase`

HasCompletedPurchase reports whether userID has a completed purchase on
record for courseID — the "has this learner paid" check certificates'
threshold-based auto-issue uses for non-free courses.

### `func (Repo) ClaimTicket`

CreateTicket opens a new 'open' mentorship conversation within tx.
ClaimTicket lets mentorID self-assign an open mentorship ticket within
orgID. Returns ErrTicketAlreadyClaimed if the ticket doesn't exist in this
org or is no longer open — the same error for "not found" and "not open"
avoids leaking whether a ticket exists in another org (mirrors the RBAC
"identical 404" no-leak convention). Deliberately kind='mentorship' only:
a ticket-independent DM (kind='direct') must never be claimable.

### `func (Repo) AssignTicket`

AssignTicket lets a staff member (assignedBy) hand-assign mentorID to an
open mentorship ticket within orgID. Returns ErrTicketAlreadyClaimed if the
ticket doesn't exist in this org or is no longer open.
Note: assignedBy info is not persisted (the schema has no assigned_by
column on conversations).

### `func (Repo) IsMentor`

IsMentor reports whether userID holds the 'mentor' org role in orgID —
used to validate the target of AssignTicket before hand-assigning a
ticket to them.

### `func (Repo) CloseTicket`

CloseTicket closes a mentorship ticket within orgID that isn't already
closed. Deliberately kind='mentorship' only: a ticket-independent DM must
never be closeable through this path.

### `func (Repo) ListMentorDirectory`

ListMentorDirectory returns every mentor-role org member with their live
assigned-mentee count (conversations with kind='mentorship', status='assigned')
and aggregated rating (feedback, subject_type='mentor').
Note: Skills are now stored in user_profiles.skills (jsonb); empty list returned here,
callers should fetch skills separately if needed.

### `func (Repo) GetMentorProfile`

GetMentorProfile returns the single-mentor superset of ListMentorDirectory
shown on a mentor's profile page. Deliberately four small queries instead
of one large CTE — each is independently easy to read/verify, and this
only runs once per profile-page view (not once per row in a list).

Skills are in jsonb now; empty list for backward compat

### `func (Repo) SetMentorVerified`

SetMentorVerified toggles the verified-expert badge on mentorID's profile,
upserting user_profiles since a mentor may not have completed onboarding
(and so may not have a row there yet).

### `func scanReport`

Note: TicketID is not available in new schema (content_reports doesn't track it)

### `func (Repo) CreateReport`

CreateReport files a new mentor complaint report with status 'pending'.
Maps to content_reports with content_type='mentor', content_id=mentor_id.

### `func (Repo) ListReports`

ListReports returns mentor reports for orgID, optionally filtered by status.

### `func (Repo) ResolveReport`

ResolveReport marks a mentor report within orgID resolved or dismissed. status
must be ReportStatusResolved or ReportStatusDismissed (validated by the service).

### `func (Repo) ListReportsByTicket`

ListReportsByTicket returns every complaint report filed about the mentor
of the given ticketID, most recent first. Note: mentor_reports.ticket_id
was dropped in the schema refactor; this now looks up the mentor from the
conversation and returns all reports about that mentor.

### `func scanMentorConversation`

Use second created_at as UpdatedAt (conversations doesn't track it separately)

### `func (Repo) GetOrCreateConversation`

GetOrCreateConversation returns the existing DM thread between studentID
and mentorID within orgID, creating it if it doesn't exist yet.
Maps to conversations with kind='direct', using requester_id and counterpart_id.

### `func (Repo) GetConversation`

GetConversation returns a single direct conversation by ID, scoped to orgID.

### `func (Repo) ListMyConversations`

ListMyConversations returns a page of the direct conversations userID is a
party to (as either requester or counterpart) within orgID, newest first.

### `func (Repo) CreateDirectMessage`

CreateDirectMessage posts a new message on conversationID's DM thread (messages.thread_type='mentor_conversation').
Note: conversations doesn't have an updated_at column, so we don't bump it.

### `func (Repo) ListDirectMessages`

ListDirectMessages returns a page of conversationID's thread, newest first;
the caller reads older messages by following the cursor.

### `func (Repo) CreateChangeRequest`

CreateChangeRequest files a new pending mentor-change request for a ticket.
Maps to change_requests with kind='mentor_reassignment', storing reason in requested_change jsonb.
Returns ErrChangeRequestPending if one is already pending for this subject
(database constraint on kind/subject_type/subject_id/status).

### `func (Repo) ListChangeRequests`

ListChangeRequests returns mentor reassignment change requests for orgID,
optionally filtered by status.

### `func (Repo) ListChangeRequestsByTicket`

ListChangeRequestsByTicket returns every change request ever filed for
ticketID, most recent first — used by GetTicketDetail to assemble a
ticket's full lifecycle.

### `func (Repo) GetChangeRequest`

GetChangeRequest returns a single mentor reassignment request scoped to orgID.

### `func (Repo) DenyChangeRequest`

DenyChangeRequest marks a pending mentor reassignment request denied within orgID.
Returns ErrNotFound if the request doesn't exist in this org or is no longer pending.

### `func (Repo) ApproveChangeRequest`

ApproveChangeRequest marks a pending mentor reassignment request approved and reopens its
ticket (status back to 'open', mentor cleared, escalation_level reset to 0)
atomically within orgID.

### `type StoredPaymentEvent`

StoredPaymentEvent is the part of a payment_events row a replay needs.

### `func (Repo) ClaimPaymentEventForReplay`

ClaimPaymentEventForReplay reopens an event that is unprocessed or finished
with an error (clearing both so the replay's own outcome is what remains)
and returns its stored body. ErrNotReplayable when the event does not exist
or was already applied cleanly — the guarded UPDATE makes that check atomic.

### `func (Repo) PaymentEventOutcome`

PaymentEventOutcome is the error an event was left with, empty if it applied.

## retry_after_failure_db_test.go

### `func TestHandleWebhook_SuccessAfterFailureEnrolls`

Razorpay lets the buyer retry on the same order: payment.failed then
payment.captured must still complete and enroll, even when a newer checkout
has since taken the same coupon.

## routes.go

### `type Router`

Router mounts the mentoring HTTP API. Service is exported so the courses
package's purchase handler (which must not import this package directly,
see courses.CoursePurchaser) can be handed the concrete *Service by
backend/internal/api/router.go at construction time.

### `func New`

New wires the mentoring package's repo/service/handler dependency graph.
coursesRepo is used only for its CreateEnrollmentTx capability inside
Service.confirmPurchase, so the paid-course enrollment insert stays
identical to the one courses.Repo.CreateEnrollment issues for free
enrollment. authzSvc backs the mentoring.assign_tickets /
mentoring.manage_reports permission checks. providers is the payments
registry built by payments.FromConfig; couponsSvc backs coupon
validation/redemption during checkout. packs receives payment webhooks
whose provider_ref belongs to a mentor-session credit pack rather than a
course — see PackConfirmer; it may be nil. ticketsRepo is the shared
internal/tickets repo this package builds mentorship-ticket creation on
top of — callers must construct it via tickets.New(pool, authzSvc, cfg)
before this, so both packages share the same *pgxpool.Pool.

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts the payment-gateway webhook receiver — public
because the gateway itself is the caller (authenticated by its own
signature scheme, not a session cookie), outside the RequireAuth/
RequireCSRF group RegisterRoutes assumes.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the mentoring API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware. Ticket
queue/list/detail/messaging routes live under /api/tickets and
/api/mentor-tickets/me (see internal/tickets) — this package only mounts
the mentor-specific lifecycle verbs (request/claim/assign/close/change-
request) plus the directory, reports, and ticket-independent DM routes.

Student-initiated mentor request — any authenticated org member; the
service verifies course enrollment and dedupes against an existing
active ticket.

Self-claim — mentoring.claim_tickets (default: mentor only).

Hand-assign — gated by the DB-configurable mentoring.assign_tickets
permission (default: instructor + tenant_admin) rather than a role.

Close — either the assigned mentor OR mentoring.assign_tickets; that
either/or condition is checked inline in the handler, not via middleware.

Student-initiated mentor change request — any authenticated org member;
the service verifies the caller owns the ticket.

Change-request review — gated by mentoring.assign_tickets, same staff
who can hand-assign a ticket in the first place.

A ticket's change requests — the ticket itself is GET /api/tickets/{ticketID}.

Directory + reporting — any authenticated org member.

Verified-expert badge toggle — gated by the DB-configurable
mentoring.verify_mentors permission (default: instructor + tenant_admin).

Ticket-independent mentor DMs — any authenticated org member; the
service verifies the caller is the conversation's student or mentor,
and that a new conversation's target actually holds the mentor role.

Report moderation — gated by mentoring.manage_reports.

## service.go

### `var ErrInvalid`

ErrInvalid signals a request that failed validation before reaching the
database.

### `type Service`

Service orchestrates the paid-course purchase flow (checkout -> webhook
confirm -> purchase record -> coupon redemption -> enrollment ->
mentor-ticket dedup, see service_purchase.go) plus the mentor
ticket/report/directory workflows.

### `type PackConfirmer`

PackConfirmer is the seam for products that check out through the same
payment gateway as a course but are not a course — currently only
sessions.Service and its mentor-session credit packs.

There is exactly one webhook URL per gateway (see RegisterPublicRoutes), so
something has to fan a delivery out to whichever product it belongs to.
This package owns that endpoint for historical reasons, so it does the
fan-out; matched=false means "not mine either", which is what turns an
unmatched delivery into a logged no-op instead of a 72-hour gateway retry
storm. A bool rather than a sentinel error so neither package has to
import the other's error values to interpret the answer.

ReversePackPurchase applies a gateway refund/dispute for paymentRef:
matched=false when no credit pack carries that payment ref.
amountCents is the refunded amount (0 for a dispute = full reversal).

### `func NewService`

NewService wires a Service. coursesRepo is used only for its
CreateEnrollmentTx capability, so the paid-course enrollment insert stays
byte-identical to courses.Repo.CreateEnrollment's free-course path instead
of being duplicated here. packs may be nil — a deployment with no session
booking simply has no second product to fan webhooks out to. ticketsRepo
backs mentorship ticket creation (RequestMentor, confirmPurchase) — the
shared internal/tickets package owns the conversations/messages CRUD both
this package and internal/tickets' own support-ticket flow build on.

### `func (Service) RequestMentor`

RequestMentor lets a student who does not currently have an active mentor
ticket open one for a course they are enrolled in. This is the
student-initiated counterpart to the auto-opened ticket in confirmPurchase
(service_purchase.go) — it covers free courses and any other case where no
ticket was opened automatically. Returns ErrInvalid if the student isn't
enrolled in courseID, ErrAlreadyHasMentor if they already have an open or
assigned ticket anywhere in the org (mirrors confirmPurchase's
HasActiveMentor dedup).

### `func (Service) ClaimTicket`

ClaimTicket lets a mentor self-assign an open ticket within orgID.

### `func (Service) AssignTicket`

AssignTicket lets a staff member hand-assign a mentor to an open ticket
within orgID. Validates that mentorID actually holds the mentor role in
this org before assigning — otherwise a staff member could hand a ticket
to an arbitrary user ID.

### `func (Service) CloseTicket`

CloseTicket closes a ticket within orgID. Callers must already have
verified the caller is either the assigned mentor or holds
mentoring.assign_tickets.

### `func (Service) GetTicket`

GetTicket returns a single ticket by ID, scoped to orgID — a thin
pass-through to the shared tickets.Repo, kept here since CloseTicket's
handler needs it for its either/or ownership check (own student, assigned
mentor, or mentoring.assign_tickets) before calling CloseTicket.

### `func (Service) ListMentorDirectory`

ListMentorDirectory returns every mentor in orgID with a live mentee count
and aggregated rating.

### `func (Service) GetMentorProfile`

GetMentorProfile returns the single-mentor profile view (directory fields
plus verified/response-time/hours/percentile) for mentorID within orgID.

### `func (Service) SetMentorVerified`

SetMentorVerified toggles mentorID's verified-expert badge. The caller's
permission to do this (mentoring.verify_mentors) is already checked by
route middleware; this only validates that mentorID is actually a mentor
in this org before writing.

### `func (Service) GetOrCreateConversation`

GetOrCreateConversation returns (creating if needed) the ticket-independent
DM thread between studentID and mentorID. mentorID must actually hold the
mentor role in orgID — this is a student-initiates-contact-with-a-mentor
flow, not a general "message anyone" feature.

### `func (Service) ListMyConversations`

ListMyConversations returns every DM conversation callerID is a party to,
newest first.

### `func (Service) SendConversationMessage`

SendConversationMessage posts a message on conversationID's DM thread.
Only the conversation's student or mentor may post — same access shape as
SendChatMessage, against mentor_conversations instead of mentor_tickets.

### `func (Service) ListConversationMessages`

ListConversationMessages returns a page of the DM thread for conversationID, newest first.
Only the conversation's student or mentor may read it.

### `func (Service) ListTicketChangeRequests`

ListTicketChangeRequests returns a mentorship ticket's change requests,
oldest first, after confirming the ticket belongs to orgID.

### `func (Service) ListTicketReports`

ListTicketReports returns the mentor reports filed on a ticket, after
confirming the ticket belongs to orgID.

### `func (Service) HasBeenMentoredBy`

HasBeenMentoredBy implements feedback.MentorshipVerifier — it lets the
feedback package gate mentor ratings without importing this package
directly (mentoring already imports courses, and feedback stays a
leaf dependency of both).

### `func (Service) HasCompletedPurchase`

HasCompletedPurchase implements certificates.PurchaseChecker — lets the
certificates package gate threshold-based auto-issue on payment for paid
courses without importing this package directly.

### `func (Service) ReportMentor`

ReportMentor validates and files a new complaint against a mentor.

### `func (Service) ListReports`

ListReports returns mentor complaint reports for orgID, optionally
filtered by status.

### `func (Service) ResolveReport`

ResolveReport marks a report within orgID resolved or dismissed.

### `func (Service) RequestMentorChange`

RequestMentorChange lets the ticket's own student ask for a different
mentor. Only allowed on a ticket that is currently 'assigned' (nothing to
change on an open or already-closed ticket) and only by that ticket's
student — returns ErrForbidden otherwise. ErrChangeRequestPending surfaces
if one is already pending for this ticket.

### `func (Service) ListChangeRequests`

ListChangeRequests returns mentor change requests for orgID, optionally
filtered by status.

### `func (Service) ApproveChangeRequest`

ApproveChangeRequest approves a pending change request and reopens its
ticket for reclaim/reassignment.

### `func (Service) DenyChangeRequest`

DenyChangeRequest denies a pending change request; the ticket is untouched.

## service_purchase.go

### Regional pricing (#282)

`StartCheckout` quotes the regional (PPP) price and the coupon, then charges the lower of the two (`ppp.Best`); the losing coupon is not redeemed. A PPP purchase stores `country`, `applied_ppp_percent`, `original_amount_cents` and `discount_type='ppp'`, and asks Stripe for the billing address. `GetLivePendingPurchase` matches on the amount too, so a pending full-price checkout is not reused for a cheaper regional one (and the other way round). In `processEvent`, a PPP purchase whose `Event.PayerCountry` is set and differs from the stored country is marked `refunding` with `failure_reason='ppp_country_mismatch'`, refunded in full and never enrolled (`refundCountryMismatch`). An empty payer country (Razorpay, stub without one) skips the check; see [regional-pricing.md](../../../regional-pricing.md). `ppp_mismatch_db_test.go` covers both outcomes.

### `func newPendingProviderRef`

newPendingProviderRef generates a unique placeholder for a purchase row
created before the gateway has returned a real session/order id —
provider_ref is NOT NULL and (provider, provider_ref) unique, so a pending
row needs a value here from the moment it's inserted, not just once
CreateCheckout returns.

### `func (Service) StartCheckout`

StartCheckout implements courses.CoursePurchaser. It validates the course
and any coupon, opens (or reuses) a pending course_purchases row, and asks
the requested payments.Provider to start a real checkout. It never grants
access itself — only a webhook-confirmed HandleWebhook call does, since a
real gateway confirms asynchronously (3DS, redirect, bank debit clearing)
and this call only starts that process. The one exception is a 100%-off
coupon (see the zero-total branch below), which has nothing to confirm.

GetCourse is org-scoped but status-agnostic (it also backs the author's
own draft views), so a student who knows a course id could otherwise pay
for a draft or archived course that has no catalog entry to consume.
Reported as courses.ErrNotFound, not a distinct error: an unpublished
course simply doesn't exist to a buyer.

Retire this student's own abandoned holds first, so a walked-away
checkout doesn't keep the coupon locked (see ExpireStaleCouponHolds).

c.RedeemedCount only counts webhook-confirmed redemptions; the live
holds are checkouts already opened at the discounted price whose
webhooks simply haven't landed yet. Both must count against the cap,
or a "first 10 customers" coupon can be handed to any number of
concurrent buyers, every one of whom then gets enrolled anyway once
their payment captures (see confirmPurchase's lost-race branch).

The actual cap enforcement (FOR UPDATE-locked, atomic with the hold
it protects) happens below, immediately around CreatePurchaseTx —
checking here too would just be a stale, unlocked pre-check.

Reuse a still-live pending row for a double-click/retry within the
same 30-minute window instead of accumulating a new course_purchases
row per click — the purchase id (not the row itself) is what actually
needs to stay stable, since Stripe's checkout call is idempotent per
PurchaseID and re-running CreateCheckout below with the same id is
exactly what makes that so.

No existing hold to reuse — this is what actually consumes a
redemption slot, so the capped-coupon check and the insert run
inside one transaction with the coupon row locked FOR UPDATE the
whole time: two concurrent requests can no longer both read
"under cap" and both insert a hold.

The coupon-hold index fired: this student already has an open
checkout (or a completed purchase) using this coupon. Same
meaning the API already has a message for.

Zero-total branch: a 100%-off coupon needs no gateway call at all —
several gateways reject a zero-amount checkout outright, and there is
nothing for the student to pay or confirm.

### `func (Service) completeZeroTotalCheckout`

completeZeroTotalCheckout runs the same confirmation path a webhook would,
synchronously, for a purchase a coupon has discounted to zero. A
payment_events row is still recorded (event id derived from the purchase
id, so this can never double-fire for the same purchase) so a completed
zero-total purchase is traceable through the same audit trail as a real
gateway confirmation.

payment_events.payload is jsonb NOT NULL — a nil []byte encodes as SQL
NULL, so this branch needs a real (synthetic) payload rather than the
gateway body a webhook-driven event carries.

### `func (Service) PurchaseStatus`

PurchaseStatus implements courses.CoursePurchaser — polled by the
frontend's checkout return page. The gateway redirect itself never grants
access; only a webhook-confirmed "completed" status here does, which may
land slightly after the redirect.

### `func (Service) GetReceipt`

GetReceipt returns purchaseID's receipt data, scoped to orgID and to
userID owning the purchase — a student can only ever see their own
receipt, there is no staff bypass here (staff work purchases through the
refund action instead, which is org-scoped, not user-scoped).

### `func (Service) Refund`

Refund reverses a completed purchase: calls the gateway's refund API,
then in one transaction marks the purchase 'refunded' and revokes the
enrollment it granted. Callers must already hold payments.manage_refunds
(checked by route middleware) — this is never self-serve.

The gateway call happens before the transaction, not inside it: a DB
transaction must not hold open while waiting on an external HTTP call,
and if the gateway call fails, nothing in our own data should have
changed anyway.

Persist the intent first: if we crash after the gateway refunds, the
row is 'refunding' (retryable, and resolved by the charge.refunded
webhook) rather than a refunded charge on a 'completed' purchase.

### `func (Service) revokePurchase`

revokePurchase marks a completed purchase refunded and revokes the
enrollment it granted, in one transaction; eventRowID (optional) is marked
processed in the same transaction. Shared by admin refunds and gateway
refund/dispute events.

!transitioned: already refunded (lost a race or a duplicate
notice) — safe no-op, but the event is still marked processed.

### `func (Service) handleReversal`

handleReversal applies a gateway refund/dispute event: revoke the course
purchase matched by payment ref. A partial refund (AmountCents below the
price) leaves access in place. A payment ref matching no course purchase is
offered to the credit-pack confirmer, which claws back unspent credits.

### `func (Service) reversePack`

reversePack hands a refund/dispute that matched no course purchase to the
credit-pack confirmer; if that matches nothing either, it is flagged.

### `func (Service) HandleWebhook`

HandleWebhook authenticates and processes a single gateway delivery for
providerName. Every code path other than an unknown provider or an invalid
signature acks the request (returns nil) — a webhook is never "failed"
back to the gateway just because our side found nothing to do with it
(unmatched purchase, already-processed event, amount mismatch), since that
would only trigger pointless retries the gateway can't recover from.

A gateway redelivering an event we've already fully processed is
normal (Stripe retries for up to 72h) — a no-op. An event whose
earlier attempt failed is NOT skipped: it falls through and retries.

### `var ErrNotReplayable`

ErrNotReplayable is returned by ReplayEvent for an event that has no
outstanding problem (already processed cleanly) or does not exist.

### `func (Service) ReplayEvent`

ReplayEvent re-runs a stored gateway event that is unprocessed or finished
with an error — the operator's recovery for a webhook that failed. The
stored body was authenticated at receipt, so it is re-normalized without a
signature check (payments.Replayer) and fed through the same processEvent a
live delivery uses: every transition there is guarded (completed/refunded
only move once), so replaying an event, or racing a gateway redelivery, can
never grant or revoke twice. Returns the event's outcome: empty when applied,
otherwise the error it was left with.

failEvent already recorded why on the row; the caller reports it.

### `func (Service) processEvent`

processEvent applies one authenticated, deduplicated event: the part of a
delivery after it has been recorded in payment_events. Shared by live
webhooks and operator replays.

Not a course purchase. Before writing this delivery off, offer it to
the other product that checks out through this same gateway — a
mentor session credit pack (see PackConfirmer). Its own amount /
currency cross-check runs on its side, against its own row.

A permanent failure (e.g. amount mismatch) is acked so the
gateway stops; anything else returns non-2xx so it retries.

StatusSucceeded: cross-check the event against what we stored at
checkout-creation time before ever completing the purchase — a valid
signature only proves the delivery is authentically from the gateway,
not that it's about the amount we actually asked the gateway to
charge (a tampered or mismatched replay must never slip through just
because it passed HMAC/signature verification).

The student ended up with two separately-paid checkouts for one
course (ux_course_purchases_completed rejected the second). Retrying
will never resolve that, so ack the delivery and leave the event
flagged for an operator to refund — returning the error would make
the gateway redeliver for 72h against a condition it cannot fix.

### `func (Service) failEvent`

failEvent logs and records a retryable failure on the event row (leaving it
unprocessed so redelivery or the sweep sees it) and returns cause so the
webhook answers non-2xx.

### `func (Service) confirmPurchase`

confirmPurchase runs every side effect of a confirmed payment in one
transaction: mark the purchase completed, consume the coupon redemption
(if any), enroll the student, and open a mentor ticket unless they already
have one — the exact same steps the old synchronous purchaseCourse ran,
just triggered by a confirmed webhook (or the zero-total branch above)
instead of an immediate stub charge.

MarkPurchaseCompletedTx's guarded UPDATE is the real idempotency
backstop: if it reports no transition (already completed by an earlier
delivery), this returns immediately without touching coupons, enrollment,
or tickets a second time.

The money is already taken — a lost coupon race must
never cost the student their paid enrollment. Logged
loudly for an operator to notice the discrepancy.

ON CONFLICT DO NOTHING on an already-existing enrollment surfaces
as a wrapped pgx.ErrNoRows (RETURNING finds no row) — treated as
success, not failure, for webhook-replay safety.

### `const DefaultReconcileStaleAfter`

DefaultReconcileStaleAfter is how long a purchase may stay pending (or a
payment event unprocessed) before the reconciliation sweep alerts on it.
Callers may override it from env; it must exceed a gateway's normal
confirmation latency plus its first retry.

### `func (Service) ReconcilePayments`

ReconcilePayments is the sweep behind the webhook's retry-only recovery:
it logs an error-level alert for every purchase still pending, and every
payment event still unprocessed (with its recorded error), older than
staleAfter, and returns how many items it flagged. Alerts repeat each run
until an operator or a gateway redelivery resolves the item, which is the
point — a stuck payment must not go quiet. It cannot itself re-drive the
confirm: the providers expose no "fetch payment status" call, and the
stored event body cannot be re-authenticated without its signature headers.

## webhook_replay_test.go

### `func TestReplayEvent`

An operator replay re-runs a stored event that failed, counts a gateway's
repeat delivery, and refuses an event that already applied cleanly.

The gateway redelivers the applied event: deduped, but counted.

## webhook_retry_test.go

### `type flakyPacks`

flakyPacks fails the first failFor calls, then confirms.

### `func TestHandleWebhook_FailedConfirmIsRetriedOnRedelivery`

A failed confirm must answer non-2xx and leave the event unprocessed, and
the gateway's redelivery of the same event must re-run it (not be deduped).

## webhook_test.go

### `func webhookTestService`

nil PackConfirmer: these tests only exercise course purchases, and a nil
confirmer is the supported "this deployment has no second product"
case HandleWebhook already guards for.

### `func seedWebhookPendingPurchase`

seedWebhookPendingPurchase inserts a 'pending' purchase with a unique
provider_ref — the state StartCheckout leaves a purchase in before any
webhook has confirmed or failed it.

### `func TestHandleWebhook_SuccessConfirmsAndDedupsReplay`

TestHandleWebhook_SuccessConfirmsAndDedupsReplay proves a success event
completes the purchase, enrolls the student, and opens a mentor ticket —
and that redelivering the exact same event is a safe no-op (the actual
idempotency guarantee payment_events' UNIQUE(provider, event_id) provides).

Redeliver the identical event — must be a no-op, not a second ticket
or an error.

### `func TestHandleWebhook_AmountMismatchLeavesPurchasePending`

TestHandleWebhook_AmountMismatchLeavesPurchasePending proves an event
claiming a different amount than what was stored at checkout-creation
never completes the purchase — a valid signature only proves the delivery
is authentically from the gateway, not that it's about the charge we
actually asked for.

wrong amount

### `func TestHandleWebhook_FailureMarksPurchaseFailed`

TestHandleWebhook_FailureMarksPurchaseFailed proves a failure event marks
the purchase failed without touching enrollment or coupon redemption.

### `func TestHandleWebhook_SuccessConsumesCoupon`

TestHandleWebhook_SuccessConsumesCoupon proves a confirmed, coupon-backed
purchase atomically increments the coupon's redeemed_count and records a
coupon_redemptions row — the redemption is consumed only on confirmed
payment, never at checkout-creation.
