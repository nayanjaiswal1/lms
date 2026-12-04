# backend/internal/calendar

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type eventRequest`

eventRequest is the JSON shape for both POST /events (all fields
meaningful) and PATCH /events/{id} (only present fields are applied —
see Handler.UpdateEvent's merge onto the existing row).

### `func (eventRequest) applyTo`

applyTo merges the request's present (non-nil) fields onto base and
returns the result. Time fields are parsed here so a malformed timestamp
surfaces as a normal 422 rather than a service-level error.

### `func emptyToNil`

emptyToNil maps "" to nil so a client can clear an optional text field.

### `func (Handler) ListEvents`

─── GET /api/calendar/events ───────────────────────────────────────────────

### `func (Handler) CreateEvent`

─── POST /api/calendar/events ──────────────────────────────────────────────

### `type eventDetail`

─── GET /api/calendar/events/{id} ──────────────────────────────────────────

### `func (Handler) UpdateEvent`

─── PATCH /api/calendar/events/{id}?scope=single|series ────────────────────

### `func (Handler) DeleteEvent`

─── DELETE /api/calendar/events/{id}?scope=single|series ───────────────────

### `func (Handler) UpdateNotes`

─── PATCH /api/calendar/events/{id}/notes ──────────────────────────────────

### `func (Handler) SetCompleted`

─── PATCH /api/calendar/events/{id}/complete ───────────────────────────────

### `func (Handler) RSVP`

─── POST /api/calendar/events/{id}/rsvp ────────────────────────────────────

### `func (Handler) InviteExternal`

─── POST /api/calendar/events/{id}/invite ──────────────────────────────────

### `func (Handler) AcceptInvite`

─── POST /api/calendar/invites/{token}/accept ──────────────────────────────
Requires a session whose verified email equals the invited address; the
token alone is not proof of access.

### `func (Handler) EventsICS`

─── GET /api/calendar/events.ics ───────────────────────────────────────────
No auth required — ?token= (a calendar_feed_tokens entry) is the proof of
access; external calendar clients (Google Calendar, Outlook) cannot carry
session cookies. Mounted via RegisterPublicRoutes.

-1 month to +11 months spans 365 days — Service.ListRange rejects
anything over maxRangeWindow (366 days), and a full -1/+1 year window
(~395 days) exceeds it.

### `func (Handler) MintFeedToken`

─── POST /api/calendar/events.ics/token?rotate=true ────────────────────────
Authenticated — mints (or, with ?rotate=true, reissues) the caller's
personal feed URL. See Service.GetOrCreateFeedURL / ErrFeedTokenExists.

## ics.go

### `func BuildICS`

BuildICS renders events as a minimal RFC 5545 VCALENDAR/VEVENT feed: UID,
DTSTAMP, DTSTART, DTEND (when known), SUMMARY, DESCRIPTION. No alarms,
attendees, or recurrence rules in the output — consumers (Google Calendar,
Outlook, Apple Calendar) that subscribe to this feed only need to render
the expanded, concrete occurrences Repo.ListRange already produced.

### `func icsUID`

icsUID builds a UID unique per occurrence: recurring events share an ID
across occurrences, so the occurrence's own start time (plus its position
in the slice as a final tiebreaker) disambiguates them.

### `func icsEscape`

icsEscape escapes the characters RFC 5545 §3.3.11 requires escaping in
TEXT values, and folds newlines into the literal "\n" escape sequence.

## invite.go

### `const inviteTokenTTL`

inviteTokenTTL mirrors orgs.InviteService's 7-day org-invite window
(backend/internal/orgs/invite.go) — no reason for a calendar event invite
to expire on a different schedule.

### `func generateRawToken`

generateRawToken and hashToken duplicate orgs.generateRawToken /
hashInviteToken (backend/internal/orgs/invite.go) at the statement level:
32 random bytes, hex-encoded, sha256'd. Six lines of stdlib glue isn't
worth exporting from another package and taking a cross-package dependency
for — every domain package in this codebase that hashes a token
(orgs, here) keeps its own copy rather than sharing a "tokens" package.

### `func newFeedToken`

newFeedToken mints a fresh personal-feed token payload ("userID:orgID:rawHex")
and its hash. Embedding userID/orgID in the hashed payload (rather than
looking them up purely by hash) costs nothing and matches the
invite_id:rawHex shape orgs invites use.

### `func (Service) InviteExternal`

InviteExternal issues a bare-email invite to eventID. Only an existing
owner/editor attendee or a calendar.events.manage holder may invite others
(same gate as any other mutation on the event — an invite changes who can
see/edit it, so it IS a mutation). The one-time token (id:rawHex) is emailed
to the invited address and never returned to the inviter; only its hash is
stored. If the email cannot be sent the invite is removed and the error
returned, so no orphaned pending invite remains.

Confirms eventID actually belongs to orgID before anything else — the
same order UpdateEvent/DeleteEvent use (org-scoped existence check
before the mutate-permission check).

Inserted with a placeholder hash first (mirrors orgs.InviteService.Create)
so the invite's own generated ID can be folded into the real token
payload before it's hashed.

### `func (Service) AcceptInvite`

AcceptInvite validates rawToken ("inviteID:rawHex") and adds the calling
user as an attendee of the invite's event with the invite's role. The caller
must be signed in with a verified email equal to the invited address: the
token alone is not proof of identity, no account is created here, and no org
membership is granted. The attendee insert and token consumption happen in
one transaction, and the token can be consumed only once. An invitee from
outside the event's org then sees it through GetEvent/ListRange as an
external attendee.

bound by the hash match above

## invite_db_test.go

### `func TestExternalInvite_AcceptRequiresMatchingVerifiedSession`

The accepted invitee belongs to no org of the event's, yet sees it from
their own org; an account that was never invited does not.

## models.go

### `package`

Package calendar owns the org calendar: real calendar_events rows (mentor
sessions, live classes, deadlines, custom entries) plus a read-only,
non-persisted view of assessments, groups, courses, and course_modules
(lessons) that have a starts_at/ends_at window — merged into one feed by
Repo.ListRange. See Event.IsVirtual.

### `const EventTypeMentorSession, EventTypeLiveClass, EventTypeDeadline, ...`

Event type values — mirrors calendar_events.event_type CHECK constraint
(backend/db/migrations/031_calendar.sql). EventTypeAssessment, EventTypeGroup,
EventTypeCourse, and EventTypeLesson are pseudo types used only on virtual
(IsVirtual=true) Event values synthesized by Repo.ListRange from the
assessments/groups/courses/course_modules tables — never written to
calendar_events and absent from that column's CHECK constraint.

### `func IsValidEventType`

IsValidEventType reports whether t is one of the whitelisted
calendar_events.event_type CHECK values a caller may create.

### `const AttendeeRoleOwner, AttendeeRoleEditor, AttendeeRoleViewer`

Attendee role values — mirrors calendar_event_attendees.role.

### `var validInviteRoles`

External-invite role values — mirrors calendar_event_invites.role, a
subset of the attendee roles (an external invite can never grant 'owner').

### `func IsValidInviteRole`

IsValidInviteRole reports whether role is a valid calendar_event_invites.role.

### `const RSVPPending, RSVPAccepted, RSVPDeclined`

RSVP status values — mirrors calendar_event_attendees.rsvp_status.

### `func IsValidRSVPStatus`

IsValidRSVPStatus reports whether status is a valid rsvp_status value.

### `const VisibilityPrivate, VisibilityShared, VisibilityPublic`

Visibility values — mirrors calendar_events.visibility.

### `func IsValidVisibility`

IsValidVisibility reports whether v is a valid calendar_events.visibility value.

### `const PriorityLow, PriorityMedium, PriorityHigh, ...`

Priority values — mirrors calendar_events.priority. Meaningful only on
EventTypeTask rows (mirrors CompletedAt's doc comment), left unenforced
at the DB layer and validated in normalizeAndValidateEvent instead.

### `func IsValidPriority`

IsValidPriority reports whether p is a valid calendar_events.priority value.

### `const EventStatusScheduled, EventStatusDone, EventStatusPassed, ...`

Event status values — mirrors calendar_events.status.

### `func IsValidEventStatus`

IsValidEventStatus reports whether s is a valid calendar_events.status value.

### `const KindInterview, KindDeadline, KindStudy, ...`

Event kind values — mirrors calendar_events.kind: what the entry is about,
independent of event_type (which says how it behaves in the calendar UI).

### `func IsValidKind`

IsValidKind reports whether k is a valid calendar_events.kind value.

### `const MaxLabelLen`

MaxLabelLen caps calendar_events.company and .round (mirrors their CHECKs).

### `const ScopeSingle, ScopeSeries`

Edit/delete scope values accepted by the ?scope= query param on
PATCH/DELETE /events/{id}.

### `func IsValidScope`

IsValidScope reports whether scope is "single" or "series".

### `type Event`

Event is a single calendar_events row, or (when IsVirtual is true) a
read-only assessment window synthesized by Repo.ListRange and never
persisted to calendar_events. Matches calendar_events (031_calendar.sql).

CompletedAt is set only on EventTypeTask rows — when non-nil, the task
is checked off. Meaningless on every other event type.

Priority is set only on EventTypeTask rows — drives sort order in the
task list view. Meaningless on every other event type.

Kind, Company and Round describe interview/deadline entries for the
daily timeline; Status also carries the outcome (done/passed/rejected/offer).

IsVirtual marks a synthesized, read-only entry that has no
calendar_events row backing it (currently: an org assessment window).
Virtual events cannot be mutated, RSVPed to, or invited to.

### `type Attendee`

Attendee is a single calendar_event_attendees row, optionally enriched
with the user's name/email for detail views (GetByID).

### `type EventInvite`

EventInvite is a single calendar_event_invites row. TokenHash is never
serialized — the raw token is only ever returned once, at creation time,
by Service.InviteExternal.

## recurrence.go

### `type RRule`

RRule is a deliberately small RFC 5545 RRULE subset: FREQ (DAILY or
WEEKLY), INTERVAL, and one bound (COUNT or UNTIL). No BYDAY, BYMONTH,
BYSETPOS, or any other modifier — every recurring event MindForge schedules
(weekly mentor sessions, recurring live classes) fits "every N days/weeks,
stopping after COUNT occurrences or on UNTIL".

"DAILY" | "WEEKLY"

0 = unbounded (Until governs instead, if set)

### `func ParseRRule`

ParseRRule parses a semicolon-separated "KEY=VALUE" RRULE string, e.g.
"FREQ=WEEKLY;INTERVAL=1;COUNT=10" or "FREQ=DAILY;UNTIL=20261231T000000Z".

RFC 5545 forbids setting both; UNTIL wins deterministically instead
of rejecting the whole rule.

### `func parseRRuleTime`

parseRRuleTime accepts the RFC 5545 UTC basic form (20060102T150405Z), a
bare date (20060102), or RFC3339 — whichever the caller supplied.

### `const maxOccurrenceScan`

maxOccurrenceScan bounds the enumeration loop ExpandOccurrences runs once
it has already closed-form-jumped to the first occurrence at or after
`from` (see occurrenceIndexAtOrAfter) — a defensive cap on the size of the
[from, to] window itself (e.g. a 1-day INTERVAL queried across a
multi-year window), not on the distance from the event's start date. It also doubles as the
fallback scan length for any future RRule extension that can't jump in
closed form (e.g. BYDAY/BYSETPOS); unreachable today since RRule only
supports plain DAILY/WEEKLY INTERVAL rules, every one of which has a
constant per-occurrence day step and jumps exactly.

### `func occurrenceIndexAtOrAfter`

occurrenceIndexAtOrAfter returns the 0-based index (i.e. the occurrence at
start.AddDate(0, 0, i*stepDays)) of the first occurrence at or after
`from`, computed directly instead of by iterating every occurrence
between start and from. stepDays is always a whole number of days
(DAILY/WEEKLY are the only supported FREQs), so dividing the elapsed
wall-clock duration by it gives an exact-or-near estimate; the correction
loops below nudge that estimate to the true index and are bounded by a
small constant (DST shifts wall-clock duration by at most a couple hours
around a transition), never by the number of occurrences skipped.

### `func ExpandOccurrences`

ExpandOccurrences returns concrete occurrences of a recurring base event
(base.RecurrenceRule must be set) whose start falls within [from, to],
skipping any occurrence start present in base.ExcludedOccurrences (set when
a single occurrence has been detached into its own row — see
Service.UpdateEvent). Each returned Event is a shallow copy of base with
StartsAt/EndsAt shifted to that occurrence; ID is unchanged since these are
virtual instances of the same logical event, not separate rows.

## recurrence_test.go

### `func TestExpandOccurrences_FarFutureDaily`

TestExpandOccurrences_FarFutureDaily proves a far-future window (10 years
out) resolves via the closed-form jump, not a scan: maxOccurrenceScan is
only 400, so a 1-day-INTERVAL rule scanning from base.StartsAt would never
reach 10 years out (3650+ steps) without the jump landing the loop's start
index there directly.

10 years out

a narrow 5-day window

The occurrence stream is daily starting at `start`, so every date in
[from, to] should appear.

### `func TestExpandOccurrences_FarFutureWeekly`

TestExpandOccurrences_FarFutureWeekly is the WEEKLY analogue of the DAILY
far-future test above.

a Monday

Every occurrence must land exactly on a 14-day step from start.

### `func TestExpandOccurrences_CountExhaustedBeforeWindow`

TestExpandOccurrences_CountExhaustedBeforeWindow proves a COUNT-bounded
rule whose occurrences all fall before `from` returns nothing, without
scanning up to `from`.

far past the 5th (and last) occurrence

### `func TestExpandOccurrences_ExcludedOccurrenceStillSkippedAfterJump`

TestExpandOccurrences_ExcludedOccurrenceStillSkippedAfterJump proves the
closed-form jump lands on the correct absolute occurrence (not merely a
nearby one), so an excluded occurrence at the exact jump target is still
excluded.

some occurrence 3 years out

### `func TestOccurrenceIndexAtOrAfter`

TestOccurrenceIndexAtOrAfter checks the closed-form index computation
directly, including a DST-transition case where wall-clock elapsed
duration doesn't divide evenly by 24h per day, to prove the correction
loop lands on the exact index rather than an off-by-one neighbor.

exactly 10 steps of 3 days

one day past the 10th step (step=3)

start + 33 days is the first occurrence >= start+31

2026-03-08 is when America/New_York springs forward.

## repo.go

### `var ErrNotFound`

ErrNotFound is returned when a lookup scoped to an org/user finds no row.

### `func (Repo) tx`

tx runs fn inside a transaction, committing on success and rolling back on
any error fn returns. Mirrors mentoring.Repo's tx helper.

### `type rowScanner`

rowScanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query).

### `func (Repo) CreateTx`

CreateTx inserts a new calendar_events row within tx.

### `func (Repo) AddAttendeeTx`

AddAttendeeTx inserts (or, on conflict, updates the role of) an attendee
within tx.

### `func (Repo) GetByID`

GetByID returns a single event scoped to orgID, real or already-detached
(recurrence_parent_id set); virtual assessment entries are never persisted
so they cannot be fetched here.

### `func (Repo) GetEventUnscoped`

GetEventUnscoped returns an event by ID with no org filter. Only used by
the invite-accept flow, where the possession of a valid (unexpired,
unaccepted) invite token IS the authorization — there is no caller org
context yet to scope against.

### `const externalAttendeeSQL`

externalAttendeeSQL matches an event ce that user $N attends without being an
active member of its org — an accepted external invite (see AcceptInvite).
Such an attendee sees the event from whichever org they are signed into.

### `func (Repo) GetForExternalAttendee`

GetForExternalAttendee returns eventID when userID attends it from outside
its org (see externalAttendeeSQL); ErrNotFound otherwise.

### `func (Repo) GetAttendees`

GetAttendees returns every attendee of eventID, enriched with name/email.

### `func (Repo) GetAttendeeRole`

GetAttendeeRole returns the caller's attendee role on eventID, or ok=false
if they are not an attendee.

### `func (Repo) Update`

Update overwrites the mutable fields of an event scoped to orgID, including
its recurrence_rule (a scope=series edit may reshape the whole series —
e.g. weekly to biweekly). recurrence_parent_id/excluded_occurrences/status
are managed by dedicated methods, not this general-purpose update.

### `func (Repo) CreateDetachedTx`

CreateDetachedTx inserts a standalone copy of a recurring master's single
occurrence within tx: recurrence_rule is cleared, recurrence_parent_id
points at the master, and starts_at/ends_at are pinned to that occurrence.

### `func (Repo) AddExcludedOccurrenceTx`

AddExcludedOccurrenceTx appends occurrenceStart to the master event's
excluded_occurrences array within tx, so future ExpandOccurrences calls
skip the slot now covered by a detached row.

### `func (Repo) Cancel`

Cancel marks an event (or an entire recurring series, if eventID is the
master row) cancelled.

### `func (Repo) Restore`

Restore un-cancels an event previously cancelled by Cancel — the mirror
operation, used to revert an MCP delete_calendar_event call. Only flips a
currently-cancelled row, so it can't accidentally "restore" an event that
was never deleted.

### `func (Repo) UpdateRSVP`

UpdateRSVP sets the caller's own rsvp_status on eventID. Returns
ErrNotFound if the caller is not an attendee of eventID.

### `func (Repo) CanAccessEvent`

CanAccessEvent reports whether userID may view eventID within orgID: they
are an attendee, the event is org-visibility 'public', or it belongs to a
group/course they're a member of.

### `func (Repo) UpdateNotes`

UpdateNotes overwrites only the notes field of an event scoped to orgID.

### `func (Repo) SetCompleted`

SetCompleted checks (completed=true) or unchecks (completed=false) a task
event scoped to orgID.

### `type AttendeeIDRole`

AttendeeIDRole is a minimal (user_id, role) pair — the data
ListAttendeeUserIDsTx needs to replicate a master event's attendee list
onto a newly detached single-occurrence row.

### `func (Repo) ListAttendeeUserIDsTx`

ListAttendeeUserIDsTx returns every attendee (user_id, role) for eventID
within tx — used to copy a recurring master's attendee list onto a newly
detached single-occurrence row.

### `func (Repo) ListRange`

ListRange returns every event userID may see in orgID whose window
overlaps [from, to]: real calendar_events (expanded from recurring rules)
the user attends, or that belong to a group/course they're a member of, or
that are org-visibility 'public' — unioned with read-only virtual entries
for org assessments, groups, courses, and lessons (course_modules) that
have a starts_at/ends_at window and that the user is assigned/enrolled to
see (the assessment condition mirrors assessment.Repo.IsUserAssigned's
access check).

### `func (Repo) listVirtualAssessmentEvents`

listVirtualAssessmentEvents returns read-only Event values (IsVirtual=true,
EventType=EventTypeAssessment) for every assessment in orgID that has a
starts_at/ends_at window overlapping [from, to] and that userID may take —
the same access condition assessment.Repo.IsUserAssigned checks
(assessment_assignments direct/group grant, or enrollment in a course
whose module embeds the assessment), reimplemented here as a set filter
(rather than imported) because assessment.Repo only exposes a per-ID
existence check, not a list query, and importing assessment here for one
query would pull in that package's whole dependency graph.

### `func (Repo) listVirtualGroupEvents`

listVirtualGroupEvents returns read-only Event values (IsVirtual=true,
EventType=EventTypeGroup) for every group in orgID that has a
starts_at/ends_at window overlapping [from, to] and that userID is a
member or mentor of.

### `func (Repo) listVirtualCourseEvents`

listVirtualCourseEvents returns read-only Event values (IsVirtual=true,
EventType=EventTypeCourse) for every course in orgID that has a
starts_at/ends_at window overlapping [from, to] and that userID is
enrolled in.

### `func (Repo) listVirtualLessonEvents`

listVirtualLessonEvents returns read-only Event values (IsVirtual=true,
EventType=EventTypeLesson) for every course_module (lesson) in orgID that
has a starts_at/ends_at window overlapping [from, to] and belongs to a
course userID is enrolled in.

### `func (Repo) ListDueForReminder`

ListDueForReminder returns every scheduled event (across all orgs) whose
window could contain an occurrence starting within [from, to]: a
non-recurring event whose own starts_at falls in that window, or a
recurring master whose series hasn't necessarily ended yet
(starts_at <= to — the caller must still run ExpandOccurrences on each
returned master and check whether it actually produced an occurrence
inside [from, to], since this query can't evaluate COUNT/UNTIL/INTERVAL
in SQL). Used only by the calendar reminder cron job
(jobs/handlers/calendar_reminder.go), which is system-wide, not
org-scoped — unlike every other Repo method here.

### `func (Repo) GetFeedTokenHash`

─── personal ICS feed tokens ───────────────────────────────────────────────

GetFeedTokenHash returns the stored token hash for (userID, orgID), if any.

### `const feedTokenTTL`

feedTokenTTL bounds how long a minted feed URL stays valid; the user rotates
it from settings to get a fresh one.

### `func (Repo) UpsertFeedTokenHash`

UpsertFeedTokenHash replaces any existing feed token for (userID, orgID)
with tokenHash, so a rotation revokes the previous URL.

### `func (Repo) ResolveFeedTokenHash`

ResolveFeedTokenHash returns the (userID, orgID) that own tokenHash. The
token must be unexpired and its owner must still be an active user and an
active member of an active org; otherwise it resolves as not found.

### `func (Repo) CreateInvite`

─── external event invites ─────────────────────────────────────────────────

CreateInvite inserts a pending external invite for eventID into calendar_event_attendees
and creates an auth_tokens entry for the token.

If token_hash is provided, insert into auth_tokens

### `func (Repo) ListPendingInvitesByEvent`

ListPendingInvitesByEvent returns eventID's pending external invites.

### `func (Repo) SetInviteTokenHash`

SetInviteTokenHash stores the final token hash in auth_tokens for an invite.

Get attendee details

Insert token into auth_tokens

### `func (Repo) GetInviteByTokenHash`

GetInviteByTokenHash returns the invite matching tokenHash via auth_tokens lookup.

### `func (Repo) ConsumeInviteTokenTx`

ConsumeInviteTokenTx marks the invite token consumed, failing if another
request already did, so a token redeems at most once.

### `func (Repo) DeleteInvite`

DeleteInvite removes a pending invite (attendee row and token) that was
never delivered.

### `func (Repo) AcceptInviteTx`

AcceptInviteTx marks an invite accepted within tx. Updates both the attendee
status and the auth_tokens consumed_at timestamp.

Get attendee details

Update attendee rsvp_status

Mark auth_tokens as consumed

## routes.go

### `type Router`

Router mounts the calendar HTTP API. Service is exported so other domains
that need to act on a user's calendar (e.g. mcpconnect's calendar tools)
share this exact instance instead of constructing a second repo/service
pair — same pattern as mentoring.Router.Service.

### `func New`

New wires the calendar package's repo/service/handler dependency graph.
authzSvc backs the calendar.events.manage permission override inside
Service (an org admin holding it can view/mutate any event regardless of
attendee role).

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the authenticated calendar API onto r. Caller has
already applied RequireAuth + RequireCSRF. Every mutation here is gated
inline by Service (owner/editor attendee or calendar.events.manage), not
by route-level RBAC middleware — a plain org member with no special
permission still needs to create/edit their own events.

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts routes that do not require authentication: the
personal ICS feed (external calendar clients cannot carry session cookies; proof of
access is the ?token= query param).

## service.go

### `var ErrInvalid`

ErrInvalid signals a request that failed validation before reaching the database.

### `var ErrForbidden`

ErrForbidden is returned when the caller may see an event (or isn't even
allowed that much) but may not perform the requested mutation on it.

### `const PermissionManageEvents`

PermissionManageEvents lets a role mutate ANY event in the org regardless
of attendee role — mirrors backend/db/migrations/031_calendar.sql.

### `const maxRangeWindow`

maxRangeWindow bounds how wide a single ListRange query may span, so an
unbounded ?from=&to= can't force a full-history scan (or, worse, an
unbounded-recurrence expansion) on every request.

### `type Service`

sendInvite emails an external invite's accept link to the invited
address; the raw token is never returned to the inviter.

### `func normalizeAndValidateEvent`

normalizeAndValidateEvent defaults an empty Visibility to 'private' and
validates the result, returning the (possibly-defaulted) Event so the
caller uses the same value that was actually validated — a value-receiver
default that the caller then discarded would let an empty Visibility slip
through to the DB's NOT NULL CHECK constraint instead of being normalized.

runes, like the DB length() CHECK

### `func checkStatusChange`

checkStatusChange guards the outcome status. Cancelling and restoring go through
DeleteEvent/RestoreEvent only (they also drive the series exclusion rules), and a
recurring master has one status for the whole series, so an outcome (done, passed,
rejected, offer) can only be set on a single occurrence. base is the stored row;
the zero Event for a create.

### `func (Service) CreateEvent`

CreateEvent validates and creates a new event. The creator is always
inserted as its 'owner' attendee; any additional attendeeUserIDs are added
as 'viewer'. Both inserts happen in the same transaction as the event row.

No jobs.Enqueue call is made here: the reminder job (see
jobs/handlers/calendar_reminder.go) is a periodic sweep over
calendar_events.status='scheduled' by starts_at window, matching every
other time-based notification in this codebase (srs.go, mentor_escalation.go,
assessment expiry) — a new event is simply picked up on its own by the next
tick, with no per-write scheduling call needed.

### `func (Service) GetEvent`

GetEvent returns an event, its attendees, and its still-pending external
invites, scoped to orgID, if callerID may view it. An event outside orgID is
returned only to an attendee who is not a member of its org (an accepted
external invite), who has no other way to open it.

### `func (Service) ListRange`

ListRange returns every event (real, expanded from recurrence, and virtual
assessment windows) callerID may see in orgID between from and to.

### `func (Service) canView`

canView reports whether callerID may view eventID — an org-wide
calendar.events.manage permission also grants view access, matching how it
grants mutate access.

### `func (Service) canMutate`

canMutate reports whether callerID may edit/delete/invite-on eventID: they
hold the 'owner' or 'editor' attendee role, or they hold
calendar.events.manage in orgID.

### `func (Service) UpdateEvent`

UpdateEvent applies patch (the caller's fully-resolved desired state — see
Handler.UpdateEvent, which merges the incoming partial JSON body onto the
current row before calling this) to eventID.

scope only matters when the target is a recurring master
(RecurrenceRule set, RecurrenceParentID nil): ScopeSeries edits the master
row directly (every future occurrence changes); ScopeSingle requires
occurrenceStartsAt (which occurrence is being edited) and instead creates a
standalone detached copy — recurrence_parent_id pointing at the master,
recurrence_rule cleared, attendees copied — and excludes that occurrence
from the master's own expansion. An event that is already a detached
single occurrence (RecurrenceParentID set) or has no recurrence at all is
always edited in place regardless of scope.

The detached copy is a fresh standalone row: it starts scheduled and may take an outcome.

A series edit may keep the master's status; a detached row is not recurring (no rule), so it may take an outcome.

### `func (Service) detachOccurrence`

detachOccurrence creates a standalone copy of one occurrence of a
recurring master, carries over its attendee list, and marks the occurrence
excluded from the master's own expansion — all in one transaction.

### `func (Service) UpdateNotes`

UpdateNotes overwrites only an event's notes field — the lightweight path
for the collaborative "plan" content, separate from the full UpdateEvent
so an editor jotting notes doesn't need to resend the entire event.

### `func (Service) SetCompleted`

SetCompleted checks or unchecks a task event. Meaningful only on
EventTypeTask rows, but not restricted to them at this layer — the same
checkbox toggle a caller might reuse for a deadline they want to track.

### `func (Service) DeleteEvent`

DeleteEvent cancels eventID. scope/occurrenceStartsAt follow the same
rules as UpdateEvent, except a single-occurrence delete never creates a
detached row — it only records the occurrence as excluded, removing it
from the master's expansion.

### `func (Service) RestoreEvent`

RestoreEvent un-cancels an event previously removed by DeleteEvent — used
to revert an MCP delete_calendar_event call. Reuses the same canMutate
check DeleteEvent applies, so a revert is held to the same authorization
as the original delete.

### `func (Service) RSVP`

RSVP sets the caller's own rsvp_status on eventID. Any attendee (owner,
editor, or viewer) may change their own RSVP; the UPDATE is scoped to
(event_id, user_id) so it can never touch another attendee's row.

### `var ErrFeedTokenExists`

ErrFeedTokenExists is returned by GetOrCreateFeedURL when callerID already
has a feed token and rotate=false. Only the hash is stored (by design — a
DB leak must not hand out usable feed URLs), so the raw token cannot be
re-displayed after the mint that created it; silently minting a fresh one
on every call instead would rotate — and break — every external calendar
subscription each time the user revisits the settings page. The caller
must explicitly ask to rotate.

### `func (Service) GetOrCreateFeedURL`

GetOrCreateFeedURL returns callerID's personal ICS feed URL for orgID. On
first call it mints a token and returns the URL. On a later call, unless
rotate is true, it returns ErrFeedTokenExists without changing anything —
see that error's doc comment for why. rotate=true always mints a fresh
token, invalidating any URL handed out previously.

### `func (Service) VerifyFeedToken`

VerifyFeedToken resolves a raw feed token from a GET /events.ics?token=
request into the (userID, orgID) that own it.

## validate_test.go

### `func TestNormalizeAndValidateEvent_LabelLengthInRunes`

The DB CHECK is length() (characters), so multi-byte labels must be measured in runes.
