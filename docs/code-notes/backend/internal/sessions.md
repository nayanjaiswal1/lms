# backend/internal/sessions

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## availability.go

### `type timeRange`

timeRange is a half-open [Start, End) interval used while folding rules,
exceptions, and existing bookings into a slot grid.

### `const maxSlotWindow`

maxSlotWindow bounds how wide a single slot query may span. Slot expansion
is O(days x rules x slots-per-day), so an unbounded ?from=&to= is a cheap
way to make the server do a year of arithmetic per request.

### `func ExpandSlots`

ExpandSlots computes every bookable window for one mentor between from and
to, marking the ones already taken rather than dropping them (see Slot).

Precedence, highest first:
 1. a blocking exception removes a slot outright — a mentor marking a day
    off means off, even if a weekly rule says otherwise;
 2. an opening exception (is_blocked=false) adds a window the weekly rules
    don't cover;
 3. the weekly rules themselves.

busy is the mentor's existing scheduled sessions; overlapping slots come
back Taken=true. Slots starting sooner than minNotice from now, or further
out than the org's horizon, are not returned at all — an unbookable slot
rendered as free is a booking the server will only reject later.

Exceptions first: a block is authoritative over everything below it,
and an opening exception is an extra window in its own right.

A zone that no longer resolves must not take the whole
availability query down with it — skip the one bad row.

Weekly rules, expanded date by date in each rule's own zone. The
iteration is padded a day either side because a window that starts on
the day before `from` in the mentor's zone can still end inside it.

time.Date normalizes an out-of-range minute, so a start of
540 becomes 09:00 local — and picks the correct UTC offset
for that wall-clock time, which is what makes a "every
Tuesday 09:00" rule survive a DST shift.

Chop each open window into its slot grid, dropping anything blocked,
out of range, or outside the bookable horizon.

slot bounds -> index into out

Two rules can publish the same slot (an opening exception
layered over a weekly rule is the common case). Keep one,
and let Taken win — a duplicate that says "free" must not
mask the copy that knows it is booked.

### `func validateRule`

validateRule checks one availability rule against the same bounds the
mentor_availability_rules CHECK constraints enforce, so a bad rule is
rejected with a readable message instead of a 500 from a constraint
violation. The timezone is validated by actually resolving it — a name the
server's tzdata doesn't know would silently disable the rule in
ExpandSlots, which looks like "my availability vanished" to the mentor.

### `func validateException`

validateException mirrors validateRule for one-off overrides.

## availability_test.go

### `func baseCfg`

baseCfg is a permissive policy so each test exercises the one rule it is
about rather than tripping over the notice/horizon guards.

### `func TestExpandSlots_WeeklyRule`

A Tuesday 09:00-12:00 rule with 30-minute slots is six slots, starting at
wall-clock 09:00 in the mentor's zone.

Tuesday 2026-08-04.

### `func TestExpandSlots_InactiveRuleIgnored`

An inactive rule publishes nothing — a mentor pausing availability must
actually stop showing up as bookable.

### `func TestExpandSlots_BlockingExceptionWins`

A blocking exception wins over the weekly rule it overlaps.

### `func TestExpandSlots_WholeDayBlock`

A whole-day block clears the day, and only a block may span a whole day.

### `func TestExpandSlots_BusyMarkedNotDropped`

A booked session marks its slot taken — it must still be returned, so the
grid shows a busy time rather than a hole (see Slot's doc comment).

### `func TestExpandSlots_MinNoticeHidesImminentSlots`

min_notice_hours hides slots too soon to book. Returning them would render
a free slot the server then refuses.

09:00 — 13:00 is the earliest bookable

### `func TestExpandSlots_HorizonCapsFutureSlots`

The horizon caps how far ahead slots are published.

a Tuesday

Only this Tuesday falls inside a 3-day horizon; the next one is 7 days out.

### `func TestExpandSlots_WallClockSurvivesDST`

A weekly rule is a wall-clock promise: "Sundays at 09:00" stays 09:00 local
across a DST transition, even though the UTC instant moves. This is the
whole reason the rule stores a timezone instead of UTC minutes.

US DST ends Sunday 2026-11-01. Span the Sundays either side of it.

Same wall clock, different UTC offsets — proof the conversion is
happening per-date rather than once.

### `func TestExpandSlots_OpeningException`

An opening exception adds a window the weekly pattern does not cover.

No weekly rules at all — the exception is the only availability.

### `func TestExpandSlots_PartialTrailingSlotDropped`

A window that does not divide evenly by the slot length drops the short
tail rather than publishing a slot the mentor did not offer.

### `func TestExpandSlots_DuplicateSlotKeepsTaken`

Two sources publishing the same slot collapse to one, and a taken copy
beats a free one.

### `func TestExpandSlots_RejectsHugeRange`

The range guard keeps an unbounded ?from=&to= from forcing a year of
arithmetic per request.

### `func TestValidateException`

A whole-day entry is legal as a block...

...but not as an opening, which would be a 24-hour shift nobody means.

## feedback_db_test.go

### `func TestUpsertFeedbackCarriesSessionOrg`

TestUpsertFeedbackCarriesSessionOrg: feedback.org_id is NOT NULL, so a
session rating must take its org from the session row.

## handler.go

### `func parseRange`

parseRange reads ?from=&to= as RFC3339, defaulting to the next 14 days —
the window the booking grid opens on.

### `func (Handler) GetConfig`

─── config ────────────────────────────────────────────────────────────────

GetConfig returns the org's booking policy plus the caller's own credit
balance — one round trip for everything the booking UI needs before it can
render a single button.

### `func (Handler) UpdateConfig`

UpdateConfig writes the org's booking policy. Route-gated by
PermissionManageBooking.

### `func (Handler) GetMyAvailability`

─── availability ──────────────────────────────────────────────────────────

GetMyAvailability returns the calling mentor's own weekly pattern.

### `func (Handler) ReplaceMyAvailability`

ReplaceMyAvailability swaps the calling mentor's whole weekly pattern.

### `func (Handler) AddException`

AddException records a one-off block or extra opening.

### `func (Handler) DeleteException`

DeleteException removes one of the calling mentor's overrides.

### `func (Handler) GetSlots`

GetSlots returns a mentor's bookable grid, taken windows included.

### `func (Handler) Book`

─── sessions ──────────────────────────────────────────────────────────────

Book creates a 1:1 session. A student booking themselves may omit
student_id; a mentor booking a mentee must supply it.

The caller is the student — the common case, and the one where
making the client send its own id is a way to get it wrong.

### `func (Handler) BookForGroup`

BookForGroup schedules one session for a whole group. Route-gated by
PermissionManageBooking plus mentor access to the group — no credits are
charged (see Book).

### `func (Handler) ListSessions`

ListSessions returns the caller's sessions for ?scope=upcoming|past|all.

### `func (Handler) GetSession`

GetSession returns one session with its feedback and (mentor only) notes.

### `func (Handler) Cancel`

Cancel cancels a session and reports whether the credit came back.

A cancellation with no body is valid — the reason is optional.

### `func (Handler) Reschedule`

Reschedule moves a session to a new window.

### `func (Handler) SetOutcome`

SetOutcome marks a session completed or no_show (mentor only).

### `func (Handler) SubmitFeedback`

SubmitFeedback records the caller's rating of a session.

### `func (Handler) GetMenteeProgress`

GetMenteeProgress returns one mentee's full history with the calling mentor.

### `func (Handler) GetCredits`

─── credits & packs ───────────────────────────────────────────────────────

GetCredits returns the caller's balance and recent ledger movements.

### `func (Handler) ListPacks`

ListPacks returns the packs on sale. ?all=true (admin surface) includes
archived ones.

### `func (Handler) SavePack`

SavePack creates or updates a credit pack. Route-gated by
PermissionManageBooking.

### `func (Handler) BuyPack`

BuyPack opens a gateway checkout for a credit pack.

### `func (Handler) GrantCredits`

GrantCredits adds or removes a user's credits by admin action.
Route-gated by PermissionManageBooking.

### `func (Handler) RefundPack`

RefundPack refunds a completed credit-pack purchase and claws back its
unspent credits. Route-gated by payments.manage_refunds.

## isolation_concurrency_db_test.go

### `type failingProjector`

failingProjector makes every calendar projection fail; Book tolerates that
(the booking stays), which keeps these tests about the booking transaction.

### `func TestSessions_TenantIsolation`

Tenant B must not read or modify tenant A's session by id.

Even the real participants, asking through org B, learn nothing.

Org A's row is untouched.

### `func TestBook_ConcurrentCreditSpendNeverOverdraws`

Credit spend: 10 concurrent bookings against a balance of 3 -> exactly 3
succeed, the rest are ErrInsufficientCredits, and the ledger lands on 0.

### `func TestBook_ConcurrentSameSlotExactlyOneWins`

Double-book: 8 students race for the same mentor slot -> exactly one wins.

### `func TestBook_LedgerFailureRollsBackSession`

Transaction rollback: Book inserts the session, then the credit-ledger row.
A trigger makes the ledger insert fail; the session row must not survive.

## models.go

### `package`

Package sessions owns mentor session booking: a mentor's published
availability, the bookable slots that expand from it, the credit balance a
student spends to book one, and the session record itself through
completion, cancellation, feedback, and the mentor's private notes.

A booked session is projected onto the org calendar as a real
calendar_events row (event_type='mentor_session') created through
calendar.Service, which is what puts it on both parties' calendars and in
the personal ICS feed for free. mentor_sessions.calendar_event_id is that
link; this package owns the booking, calendar owns the projection.

### `const StatusScheduled, StatusCompleted, StatusCancelled, ...`

Session status values — mirrors mentor_sessions.status
(013_mentor_session_booking.sql).

### `const ReasonPurchase, ReasonAdminGrant, ReasonAdminRevoke, ...`

Ledger reason values — mirrors session_credit_ledger.reason.

### `const RoleStudent, RoleMentor`

Feedback author roles — mirrors mentor_session_feedback.author_role.

### `const PurchaseStatusPending, PurchaseStatusCompleted, PurchaseStatusFailed, ...`

Purchase status values — mirrors session_pack_purchases.status. Same set
course_purchases uses, since both ride the same payments.Provider seam.

### `const PermissionManageRefunds`

PermissionManageRefunds is the permission code courses also uses for a
course refund (payments.manage_refunds).

### `const PermissionManageBooking`

PermissionManageBooking gates the org-admin surface of this package:
editing the booking policy, creating credit packs, granting credits, and
scheduling a whole-group session. Seeded in 013_mentor_session_booking.sql
via the same authz catalogue every other permission code lives in.

### `const FeatureKey`

FeatureKey is the features-package key this domain is gated by. Its org
toggle is backed by org_session_booking_config.enabled.

### `type Config`

Config is one org_session_booking_config row — the org's booking policy.
A missing row resolves to DefaultConfig(), matching the column defaults.

### `func DefaultConfig`

DefaultConfig mirrors the column defaults in org_session_booking_config.
Kept in sync by hand deliberately: the alternative (a SELECT against a
seeded row) would make every org's first booking request depend on a row
nobody has created yet.

### `type AvailabilityRule`

AvailabilityRule is one mentor_availability_rules row: a weekly recurring
window in the mentor's own timezone. See the migration for why the zone is
stored rather than normalizing to UTC.

### `type AvailabilityException`

AvailabilityException is one mentor_availability_exceptions row: a one-off
block (a holiday) or an extra window opened outside the weekly pattern.
StartMinute/EndMinute nil means the whole day, which only a block may be.

YYYY-MM-DD, in Timezone

### `type Slot`

Slot is one bookable (or already-taken) window on a mentor's calendar,
computed on read from the rules + exceptions + existing sessions. Never
persisted — a slot only becomes a row when someone books it.

Taken slots are returned rather than filtered out on purpose: the booking
UI shows a mentor's day as a grid of free and busy times, and a grid with
the busy ones silently missing reads as "the mentor doesn't work then".

### `type Session`

Session is one mentor_sessions row. Exactly one of StudentID (a 1:1
booking) or GroupID (a whole-group session) is set.

Display fields joined on read — never columns on mentor_sessions.

### `type Notes`

Notes is one mentor_session_notes row — the mentor's write-up of what
happened. Private unless VisibleToStudent is explicitly set.

### `type CreditPack`

CreditPack is one session_credit_packs row — what an org sells.

### `type MenteeProgress`

MenteeProgress is the mentor-facing rollup for one mentee: every session
they have had with this mentor plus the aggregate the mentor needs before
walking into the next one.

## repo.go

### `var ErrNotFound, ErrForbidden, ErrInvalid, ...`

ErrNotFound is returned when a row does not exist, or exists in another
org (the two are indistinguishable to a caller by design).

ErrForbidden is returned when the caller may not act on a session that
isn't theirs.

ErrInvalid signals a request that failed validation before reaching the
database. The handler maps it to 422 with the message attached.

ErrSlotTaken is returned when the mentor_sessions_no_overlap /
_student_no_overlap exclusion constraint rejects a booking — someone
else took the slot between the availability read and this write. The
handler maps it to 409 so the UI can refresh the grid.

ErrInsufficientCredits is returned when the org requires credits and
the student's ledger balance is zero.

ErrBookingDisabled is returned when the org has session booking turned
off entirely.

ErrTooManyUpcoming is returned when the student already holds the org's
maximum number of scheduled sessions.

### `func exclusionViolation`

exclusionViolation reports whether err is a Postgres exclusion-constraint
violation (SQLSTATE 23P01) — the double-booking guard firing.  A deadlock (40P01) counts
too: concurrent inserts into the same range can deadlock on the exclusion
index and Postgres aborts the loser, i.e. someone else got the slot.

### `func uniqueViolation`

uniqueViolation reports whether err is a Postgres unique violation (23505).

### `func (Repo) tx`

tx runs fn inside a transaction, committing on success and rolling back on
any error. Mirrors mentoring.Repo's tx helper.

### `func (Repo) GetConfig`

─── config ────────────────────────────────────────────────────────────────

GetConfig returns the org's booking policy by reading org_settings.session_booking jsonb,
falling back to DefaultConfig when no row exists or the jsonb is empty.

Unmarshal the jsonb into the config struct. If jsonb is empty ({}),
json.Unmarshal leaves all fields at their zero values, so we fall back
to DefaultConfig's filled-in values via COALESCE-like logic below.

Skip empty {}

Apply parsed values, falling back to defaults if nil

### `func (Repo) UpsertConfig`

UpsertConfig writes the org's booking policy to org_settings.session_booking jsonb.

### `func (Repo) ListRules`

─── availability ──────────────────────────────────────────────────────────

ListRules returns a mentor's weekly availability rules, active first.

### `func (Repo) ReplaceRules`

ReplaceRules swaps a mentor's entire weekly pattern in one transaction.
A whole-pattern replace rather than per-row CRUD: the editor UI is a weekly
grid the mentor saves as a unit, and diffing it client-side into
create/update/delete calls is three ways to leave it half-applied.

### `func (Repo) ListExceptions`

ListExceptions returns a mentor's one-off overrides overlapping [from, to].
The date filter is deliberately loose by a day either side: on_date is a
local date and the caller's window is in UTC, so an exception on the
boundary date can still overlap the window once its zone is applied.

### `func (Repo) CreateException`

CreateException inserts a one-off availability override.

### `func (Repo) DeleteException`

DeleteException removes one override, scoped to its owning mentor so a
mentor can never delete someone else's day off.

### `func (Repo) BusyRanges`

BusyRanges returns a mentor's scheduled sessions overlapping [from, to] —
what marks a computed slot Taken.

### `func (Repo) lockUserCredits`

─── credits ───────────────────────────────────────────────────────────────

lockUserCredits takes a transaction-scoped advisory lock on one user's
credit balance. The ledger has no single row to SELECT ... FOR UPDATE (a
balance is an aggregate over many rows), so without this two concurrent
bookings can both read balance=1 and both insert a -1, overdrawing the
student. Held until the transaction ends; no explicit unlock needed.

### `func (Repo) CreditBalance`

CreditBalance returns SUM(delta) over a user's ledger — their spendable
session count.

### `func (Repo) insertLedgerTx`

insertLedgerTx appends one ledger movement. A unique violation here is the
idempotency guard firing (see session_credit_ledger_booking_uq) — reported
as such so callers can treat a retry as a no-op rather than an error.

### `func (Repo) GrantCredits`

GrantCredits appends an admin grant (or revoke, when delta is negative).

A revoke may not push a student negative — a negative balance would
silently swallow their next legitimate purchase.

### `func (Repo) ListLedger`

ListLedger returns a user's most recent credit movements.

### `func (Repo) ListPacks`

─── credit packs & purchases ──────────────────────────────────────────────

ListPacks returns an org's credit packs. activeOnly is what the student-
facing store uses; the admin view wants archived packs too.

### `func (Repo) GetPack`

GetPack returns one active-or-not pack, org-scoped.

### `func (Repo) UpsertPack`

UpsertPack creates a pack, or updates it when p.ID is set.

### `func (Repo) CreatePackPurchase`

CreatePackPurchase opens a pending purchase row in the purchases table
with product_type='session_pack'.

### `func (Repo) SetPurchaseProviderRef`

SetPurchaseProviderRef swaps the placeholder provider_ref for the gateway's
real session/order id once CreateCheckout returns it.

### `func (Repo) GetPurchaseByProviderRef`

GetPurchaseByProviderRef resolves a webhook delivery back to its purchase.

### `func (Repo) MarkPurchaseFailed`

MarkPurchaseFailed records a gateway failure.

### `func (Repo) CompletePurchase`

CompletePurchase marks a purchase completed and credits the ledger, in one
transaction. The guarded UPDATE (pending, or failed then retried at the
gateway) is the idempotency backstop: a redelivered webhook finds no such row, reports
transitioned=false, and never credits a second time.

### `type ReverseOutcome`

ReverseOutcome reports what ReversePurchase did.

false: already refunded, nothing to do

credits removed from the ledger

credits already spent, which could not be clawed back

### `func (Repo) GetPurchaseByPaymentRef`

GetPurchaseByPaymentRef resolves a refund/dispute event back to its pack
purchase (payment_ref is the charge handle captured at confirmation).

### `func (Repo) GetOrgPurchase`

GetOrgPurchase loads one pack purchase scoped to its org.

### `func (Repo) MarkPurchaseRefunding`

MarkPurchaseRefunding persists the refund intent before the gateway call
(completed or already refunding -> refunding). False when in neither state.

### `func (Repo) ReversePurchase`

ReversePurchase marks a pack purchase refunded and claws its credits back
out of the ledger in one transaction. The clawback is capped at the user's
current balance - the ledger never goes negative - and whatever was already
spent is recorded as the shortfall (in the ledger note and in
purchases.granted.reversal_shortfall). The guarded UPDATE (status IN
completed/refunding) makes it idempotent: a redelivery reverses nothing.

## repo_sessions.go

### `const sessionColumns`

sessionColumns is the shared SELECT list + joins every session read uses,
so the display names attached to a session are identical whether it came
from a list, a detail fetch, or a mentee rollup.

### `const visibilityPredicate`

visibilityPredicate is the one definition of "may this user see this
session": they are the mentor, the student, or a member of the group it was
scheduled for. Every read path interpolates this same string, so a group
member can never be visible to a list query but invisible to the detail
query it links to. $2 is the caller's user id.

### `func (Repo) CreateSessionTx`

CreateSessionTx inserts the booking. An exclusion-constraint violation is
translated to ErrSlotTaken: the caller read a free slot, someone else
booked it first, and the DB — not this code — is what noticed.

### `func (Repo) SetCalendarEventIDTx`

SetCalendarEventIDTx links the booking to the calendar_events row it
projects onto.

### `func (Repo) GetSession`

GetSession returns one session if callerID may see it (see
visibilityPredicate). A session in another org, or one the caller has no
part in, is reported as ErrNotFound rather than ErrForbidden — its
existence is not something a stranger gets to learn.

### `func (Repo) getSessionUnscoped`

getSessionUnscoped reads a session by id within an org with no visibility
filter. Only for internal checks that then apply their own authorization
(e.g. Cancel, which must tell "not yours" apart from "doesn't exist").

### `const ScopeUpcoming, ScopePast, ScopeAll`

ListScope values accepted by ListSessions.

### `func (Repo) ListSessions`

ListSessions returns every session callerID takes part in, newest-first for
past scopes and soonest-first for upcoming — the order each view actually
reads in.

### `func (Repo) CountUpcomingForStudent`

CountUpcomingForStudent backs the max_upcoming_per_student limit. Counted
inside the booking transaction (hence the tx parameter) so two concurrent
bookings cannot both see count = limit-1 and both succeed.

### `func (Repo) CancelSessionTx`

CancelSessionTx flips a scheduled session to cancelled. The status guard in
the WHERE makes a double-cancel a no-op (transitioned=false) rather than
an error — and, critically, stops a retried cancel from issuing a second
refund.

### `func (Repo) SetOutcome`

SetOutcome marks a scheduled session completed or no_show. Only a session
that is still 'scheduled' can transition, so an outcome cannot be flipped
back and forth after the fact.

### `func (Repo) Reschedule`

Reschedule moves a scheduled session. The same exclusion constraint that
guards booking guards this, so moving onto a busy slot is ErrSlotTaken.

### `func (Repo) UpsertFeedback`

─── feedback ──────────────────────────────────────────────────────────────

UpsertFeedback writes one author's rating for a session, replacing their
previous one rather than stacking a second (see the unique index). The
feedback row carries the session's org (feedback.org_id is NOT NULL).

### `func (Repo) ListFeedback`

ListFeedback returns both sides' feedback for a session.

Derive author_role based on whether they are the mentor or student

### `func (Repo) UpsertNotes`

─── mentor notes ──────────────────────────────────────────────────────────

### `func (Repo) GetNotes`

GetNotes returns a session's notes. includePrivate is false for a student
reading their own session — the row is filtered in SQL rather than fetched
and then dropped in Go, so private notes never leave the database.

### `func (Repo) MenteeProgress`

─── mentee progress ───────────────────────────────────────────────────────

MenteeProgress returns everything one mentor should see about one mentee
before their next session: the full shared session history plus the
aggregate over it.

The average rating is a scalar subquery rather than a third JOIN: joining
feedback here fans out one row per rating, so a session
rated by BOTH parties would be counted twice in every count below.

Rows arrive newest-first, so the last scheduled one seen is the
soonest — which is the "next session" a mentor is preparing for.

### `func (Repo) ListGroupMemberIDs`

ListGroupMemberIDs returns every member of a group — the attendee list a
whole-group session is projected onto everyone's calendar with.

### `func (Repo) IsMentorInOrg`

IsMentorInOrg reports whether userID holds the mentor role in orgID —
checked before a session can be booked against them, so a student cannot
book "sessions" with an arbitrary classmate.

### `func (Repo) HasMentoredStudent`

HasMentoredStudent reports whether mentorID has an existing session record
with studentID in orgID — the same (org_id, mentor_id, student_id) scoping
the mentee session list itself uses. Being *a* mentor in the org is not
enough to authorize MenteeProgress; the caller must be *this* student's
mentor, or the endpoint discloses any user's name/session stats to any
mentor in the org.

### `func (Repo) IsOrgMember`

IsOrgMember reports whether userID belongs to orgID — the guard that keeps
a mentor from booking a session against someone outside their tenant.

## reverse_db_test.go

### `func seedPackPurchase`

seedPackPurchase creates org+user and a completed pack purchase worth
`sessions` credits (credited to the ledger), returning ids.

### `func TestReversePurchase_SpentCreditsBecomeShortfallNeverNegative`

Student spent 3 of the 5 credits.

### `func TestCompletePurchase_AfterFailureCreditsOnce`

A pack payment that failed and then succeeded on the same order is credited once.

A second, still-unpaid purchase of the same pack that the gateway reported failed.

## routes.go

### `type Router`

Router mounts the session-booking HTTP API. Service is exported so the
mentoring package's single payment-webhook endpoint can hand pack
purchases here (see mentoring.PackConfirmer) — same pattern
mentoringRouter.Service already uses for courses.

### `func New`

New wires the sessions package. cal is the shared *calendar.Service, so a
booked session is projected onto the org calendar through exactly the code
path a hand-created event uses — including its ICS feed and attendee RSVP.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the session-booking API. Caller has already applied
RequireAuth + RequireCSRF.

Note what is NOT role-gated here: booking, cancelling, rescheduling, and
rating a session are all things a plain learner does for their own
sessions, so authorization is per-row inside Service (am I this session's
student or mentor?) rather than per-route. Only the org-admin surface and
the mentor's own availability get middleware.

Booking policy + the caller's balance — read by every booking screen.

Mentor availability. The service checks the caller actually holds the
mentor role before publishing, so no route-level role guard is needed
(and a route guard would 403 an instructor who is also a mentor).

The bookable grid for one mentor — free and taken windows both.

Sessions.

A mentor's view of one mentee's whole history with them.

Credits — read your own balance, browse and buy packs.

Refunding a pack is money movement, so it is gated by the same
permission as a course refund, not by manage_booking.

Org-admin surface.

## service.go

### `type CalendarProjector`

CalendarProjector is the slice of calendar.Service this package needs to
put a booked session on both parties' calendars (and therefore in their
ICS feeds). A local interface rather than the concrete *calendar.Service so
the booking logic can be exercised without standing up the calendar
package's own dependency graph.

### `func (Service) Repo`

Repo exposes the repository for the sibling checkout/admin files in this
package. Not part of the public surface of the domain.

### `func (Service) UpdateConfig`

UpdateConfig validates and writes the org's booking policy. The bounds
mirror the CHECK constraints so an out-of-range value comes back as a
readable 422 rather than a constraint violation.

### `func (Service) ListAvailability`

─── availability ──────────────────────────────────────────────────────────

ListAvailability returns a mentor's own weekly rules plus their upcoming
one-off overrides.

### `func (Service) ReplaceAvailability`

ReplaceAvailability validates and swaps a mentor's whole weekly pattern.

### `func (Service) AddException`

AddException records a one-off block or opening.

### `func (Service) Slots`

Slots returns a mentor's bookable grid for [from, to], with already-booked
windows flagged rather than hidden.

### `type BookRequest`

─── booking ───────────────────────────────────────────────────────────────

BookRequest is one booking attempt. Exactly one of StudentID or GroupID is
set; the caller (student booking themselves, mentor booking a mentee, or
staff scheduling a group) is CallerID.

### `func (Service) Book`

Book creates a session, charges a credit if the org requires one, and
projects the result onto everyone's calendar — all in one transaction, so
a failure at any step leaves no half-booked session and no orphaned charge.

The slot-is-free check is deliberately NOT done here with a SELECT: the
mentor_sessions_no_overlap exclusion constraint is what actually decides,
and it decides correctly under concurrency (see ErrSlotTaken). Re-reading
availability first would only widen the race it cannot close.

Authorization: a student books only for themselves; a mentor books only
against their own calendar. Group scheduling is permission-gated at the
route, so reaching here with a GroupID is already authorized.

Credits and the upcoming-session cap apply to 1:1 bookings only.
A whole-group session is scheduled by staff for a group — charging
every member a credit for a class they did not individually request
would be a silent mass debit.

The calendar projection is created after the booking transaction
commits, not inside it: calendar.Service.CreateEvent opens its own
transaction on the same pool, and nesting one inside ours would
deadlock against the advisory lock we may still be holding. A booking
that exists without its calendar row is recoverable and visible in the
sessions list; a deadlocked booking request is neither.

### `func (Service) projectToCalendar`

projectToCalendar creates the calendar_events row a session shows up as.
Attendees are the other party (or every group member), so the session lands
on their calendar and in their ICS feed without this package knowing how
either works.

### `type CancelResult`

─── cancellation ──────────────────────────────────────────────────────────

CancelResult reports what a cancellation actually did, so the UI can say
"credit returned" or "cancelled inside the 12-hour window, credit
forfeited" rather than guessing.

### `func (Service) Cancel`

Cancel cancels a scheduled session.

Refund policy: the credit comes back when the cancellation lands earlier
than cancel_cutoff_hours before the start, OR when the mentor is the one
cancelling — a student must never pay for the mentor's change of plans, no
matter how late it is. A late student cancellation forfeits the credit,
which is the entire point of having a cutoff.

session_credit_ledger_refund_uq makes this at-most-once: a
retried cancel inserts nothing and reports refunded=false
rather than minting a second credit.

Clear the calendar entry too, so a cancelled session stops occupying
both parties' days. Best-effort for the same reason projection is:
the booking is already cancelled, and failing the whole request now
would leave the caller thinking it wasn't.

### `func (Service) SetOutcome`

─── outcome, feedback, notes ──────────────────────────────────────────────

SetOutcome marks a session completed or no_show. Only the mentor decides
this — a student marking their own no-show away would erase the record the
policy depends on.

### `func (Service) SubmitFeedback`

SubmitFeedback records one party's rating of a session. Both sides may
rate, once each, and only after the session has actually happened —
rating a session that has not started yet is rating nothing.

### `type SessionDetail`

SessionDetail is one session plus everything the detail page renders.

MyFeedback is the caller's own rating, if they have left one — so the
form renders pre-filled for an edit instead of inviting a duplicate.

### `func (Service) GetDetail`

GetDetail returns a session with its feedback and (where the caller is
allowed to see them) the mentor's notes.

### `func (Service) ListSessions`

ListSessions returns the caller's sessions for the given scope.

### `func (Service) MenteeProgress`

MenteeProgress returns one mentee's full history with the calling mentor.

Being *a* mentor in orgID is not enough: the caller must actually be
*this* student's mentor, or any mentor in the org could pull any other
user's name and session stats by ID. HasMentoredStudent enforces that with
the same (org_id, mentor_id, student_id) scoping the session list below
already uses.

### `func (Service) Reschedule`

Reschedule moves a session and drags its calendar entry along with it.
Either party may move a session they are part of; the same exclusion
constraint that guards booking rejects a move onto a busy window.

### `type CreditSummary`

CreditSummary is a student's balance plus the recent movements behind it.

### `func (Service) Credits`

Credits returns a user's balance and recent ledger.

### `func (Service) GrantCredits`

GrantCredits adds (or, with a negative delta, removes) credits by admin
action.

## service_checkout.go

### `type CheckoutSession`

CheckoutSession is what the frontend needs to open a gateway checkout for
a credit pack. Mirrors courses.CheckoutSession field-for-field so the
existing checkout UI can consume either without a second code path.

### `func (Service) StartPackCheckout`

StartPackCheckout opens a pending session_pack_purchases row and asks the
gateway to start a checkout. It never credits the ledger itself — only a
webhook-confirmed ConfirmPackPurchase does, since a real gateway confirms
asynchronously. This is the same split mentoring.StartCheckout uses for
course purchases, for the same reason.

A free pack (an org handing out credits through the same catalogue UI
rather than the admin grant screen) has nothing to charge and no
gateway that would accept a zero-amount checkout — credit it now.

CourseID/CourseTitle are the provider's generic description and
metadata slots (see stripe.go/razorpay.go — neither treats them as
a foreign key), so a pack rides them as its own identity rather
than needing a parallel set of fields on CheckoutParams.

### `type permanentErr`

permanentErr marks a confirmation failure retrying cannot fix; the webhook
owner (mentoring) acks it instead of asking the gateway to redeliver.

### `func (Service) ConfirmPackPurchase`

ConfirmPackPurchase implements mentoring.PackConfirmer — the pack half of
payment-webhook handling. The mentoring package owns the single webhook
endpoint (one gateway, one URL) and calls this when a delivery's
provider_ref matches no course purchase. matched=false means the delivery
is not a credit pack either, and the caller writes it off.

The amount/currency cross-check mirrors the one mentoring performs: a valid
signature proves the delivery is authentically from the gateway, not that
it is about the amount we asked the gateway to charge.

A redelivery of an event we already credited. Normal, not an error.

### `func (Service) ReversePackPurchase`

ReversePackPurchase implements mentoring.PackConfirmer for refund/dispute
events: a full reversal claws the pack's unspent credits back. A partial
refund (0 < amountCents < price) is left alone; 0 means a dispute (full).

### `func (Service) RefundPack`

RefundPack is the admin refund of a completed credit pack: persist the
'refunding' intent, call the gateway, then reverse the credits. Retryable:
a 'refunding' purchase (crash or gateway error mid-way) can be re-run.

### `func (Service) SavePack`

SavePack creates or updates a credit pack. Currency is always the
deployment's PAYMENTS_CURRENCY — an org cannot price one pack in a
currency the rest of the checkout stack does not use.

## routes.go (availability)

### `hostSessions := authz.RequirePermission(authzSvc, PermissionHostSessions)`

Only people who host sessions (`mentoring.view_students`) can set availability. QA #816 found learners
could open and save /mentoring/availability, which put them in the booking pool.

## meeting links

### `const resyncLink` (repo_sessions.go)

Cancel, reschedule and retry share it: a session with a provider becomes due now
with fresh attempts. A working link stays `ready` while the remote meeting is
moved, so the join button does not disappear.

### `func (*Repo) SetCalendarEventIDTx`

The calendar event is created after the booking commits, so the link job can be
faster. Copying `meeting_url` here covers that order; the job covers the other.

## repo.go

### `func (r *Repo) DeletePack`

A pack somebody bought keeps its purchase history, so it can only be switched off (`ErrPackSold`, 409); an unsold one is
deleted.
