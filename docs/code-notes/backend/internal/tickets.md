# backend/internal/tickets

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) canManage`

canManage reports whether callerID holds kind's manage permission in orgID.

### `func (Handler) canViewQueue`

canViewQueue reports whether callerID holds kind's queue-visibility
permission in orgID.

### `func (Handler) CreateSupportTicket`

CreateSupportTicket lets any authenticated org member raise a new support
ticket. Body: {"subject": "...", "message": "..."}.

### `func (Handler) ListMine`

ListMine returns the authenticated caller's own tickets, optionally
filtered by ?kind=.

### `func (Handler) ListQueue`

ListQueue returns every ticket of the required ?kind= in the org,
optionally filtered by ?status= and ?mine=true (assigned to the caller).
Requires kind's QueuePermission.

### `func (Handler) Get`

Get returns a single ticket's detail plus its full reply thread in one
response — allowed for its own requester, its current assignee, or a
caller holding its kind's manage permission.

### `func (Handler) ListMessages`

ListMessages returns a ticket's full reply thread — allowed for its own
requester, its current assignee, or a caller holding its kind's manage
permission.

### `func (Handler) SendMessage`

SendMessage posts a reply on a ticket's thread — allowed for its own
requester, its current assignee, or a caller holding its kind's manage
permission. Body: {"body": "..."}.

### `func (Handler) SetStatus`

SetStatus changes a support ticket's status. Requires support.manage.
Body: {"status": "..."}.

### `func (Handler) SetProperties`

SetProperties sets a support ticket's category and priority — the staff
triage step. Requires support.manage. Body: {"category": "...", "priority": "..."}.

## models.go

### `package`

Package tickets owns the shared "someone raises a request, staff or the
assigned party replies until it's resolved" core used by two different
audiences: general support tickets (kind=support, any org member, staff
triage via category/priority) and mentor-assignment tickets (kind=
mentorship, opened on course purchase or by request, claimed/hand-assigned
to a mentor). Both live in the shared conversations/messages tables
(backend/db/migrations/001_baseline.sql) via the kind/thread_type
discriminator — this package is the only place that talks to those tables
for ticket purposes. Kind-specific lifecycle (claim, hand-assign,
escalation, change-requests, mentor reports, certificates) stays in
internal/mentoring, built on top of this package's CRUD.

### `const KindSupport, KindMentorship`

Kind values — the conversations.kind discriminator this package accepts.
'direct' (ticket-independent mentor DMs) is intentionally excluded: it's
owned entirely by internal/mentoring and must never be reachable through
this package's ticket CRUD.

### `const StatusOpen, StatusInProgress, StatusAssigned, ...`

Status values. InProgress/Resolved are support-only; Assigned is
mentorship-only; Open/Closed are shared.

### `func IsValidStatus`

IsValidStatus reports whether status is a whitelisted value for kind.
conversations has no CHECK constraint on status, so this is the only guard.

### `const CategoryTechnical, CategoryBilling, CategoryAccount, ...`

Category values — support tickets only.

### `func IsValidCategory`

IsValidCategory reports whether category is one of the whitelisted values.

### `const PriorityLow, PriorityNormal, PriorityHigh`

Priority values — support tickets only.

### `func IsValidPriority`

IsValidPriority reports whether priority is one of the whitelisted values.

### `var threadType`

threadType maps a ticket kind to its messages.thread_type value
(CHECK-constrained to mentor_ticket|mentor_conversation|support_ticket —
mentor_conversation is the ticket-independent DM thread type, owned by
internal/mentoring, never used here).

### `var ManagePermission`

ManagePermission is the staff permission gating a kind's status/category/
priority writes and closing another party's ticket.

### `var QueuePermission`

QueuePermission is the (broader) permission to see a kind's full queue —
for support this is the same permission as ManagePermission; mentorship
splits the two so mentor/instructor/admin can see the queue without also
being able to hand-assign.

### `type Ticket`

Ticket is a single request, either kind. Fields meaningful to only one
kind are pointers: Subject/Category/Priority are support-only, CourseID/
PurchaseID/EscalationLevel are mentorship-only.

### `type TicketDetail`

TicketDetail is a ticket plus its full reply thread — the shape Get
returns, so a caller opening a ticket gets both in one round trip instead
of a second request to ListMessages.

### `type Filter`

Filter scopes List (the staff queue). Kind is required — never empty —
the one thing that keeps 'direct' DM threads out of every ticket query.

## repo.go

### `var ErrNotFound, ErrForbidden`

ErrForbidden is returned when a caller tries to view/reply to a ticket
that isn't theirs (not the requester, not the assignee) and they don't
hold its kind's manage permission.

### `func (Repo) tx`

tx runs fn inside a transaction, committing on success and rolling back on
any error fn returns.

### `type RowScanner`

RowScanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query).

### `const TicketColumns`

TicketColumns is the column list (in scan order) for a conversations row —
exported so internal/mentoring can reuse it in the bespoke UPDATE ...
RETURNING queries backing claim/hand-assign/close, which have precondition
semantics (must currently be 'open', etc.) too specific to live here.
The trailing scalar subqueries resolve requester_name, assignee_name and
course_title so queue and detail views show names instead of ids; they use
unqualified outer columns so the same list works in SELECT, INSERT ... RETURNING
and UPDATE ... RETURNING. assigned_at is set whenever assigned_to is first set
(claim, hand-assign, support status change) and cleared on reopen.

### `func ScanTicket`

ScanTicket scans a single conversations row (in TicketColumns order) into
a Ticket.

### `func (Repo) CreateWithMessage`

CreateWithMessage opens a new 'open' ticket and posts its first message
(the reporter's own description) atomically. Used by the support-ticket
creation path, where the reporter always supplies a first message.

### `func (Repo) CreateTx`

CreateTx opens a new 'open' ticket within an externally-managed
transaction and posts no first message — used by mentorship ticket
creation, which is either auto-triggered inside the purchase-confirmation
tx (no reporter-authored message exists yet) or student-initiated via
RequestMentor (same shape, no message either).

### `func (Repo) Get`

Get returns a single ticket by ID, scoped to orgID. Excludes kind='direct'
(ticket-independent mentor DMs) even though that kind lives in the same
table — this package's ticket CRUD must never reach those rows.

### `func (Repo) List`

List returns tickets for orgID matching f — the staff queue. f.Kind is
required.

### `func queryTickets`

queryTickets pages the ticket query sel (which must end in a WHERE) newest first.

### `func (Repo) ListMine`

ListMine returns every ticket userID has raised in orgID, most recent
first. kind nil returns both support and mentorship tickets together (the
merged "my tickets" view) — 'direct' is always excluded either way.

### `func (Repo) UpdateStatus`

UpdateStatus transitions a support ticket's status within orgID.
assignedTo is self-assigned to the acting staff member the first time
anyone touches an unclaimed ticket's status. resolved_at/closed_at are
stamped when the new status is resolved/closed respectively, and cleared
on any other status. Support-only — see Service.SetStatus.

### `func (Repo) UpdateProperties`

UpdateProperties sets a support ticket's category and priority within
orgID — the triage step a staff member performs after reading a ticket.

### `func (Repo) CreateMessage`

CreateMessage posts a new message on ticketID's reply thread.

### `type contact`

contact is an email notification recipient resolved from users/org_roles.

### `func (Repo) userContact`

userContact resolves userID's email/name for notification purposes.

### `func (Repo) manageContacts`

manageContacts returns every emailable user in orgID holding permission
code perm, resolved through authz's effective_permissions view (roles,
overrides, active membership only).

### `const emailSendHandler`

emailSendHandler mirrors handlers.HandlerEmailSend (internal/jobs/handlers)
— duplicated as a literal rather than importing that package, same
reasoning mentor_escalation.go gives for mentoringAssignTicketsPermission:
a cross-domain import for one constant isn't worth it, and jobs/handlers
doesn't (and shouldn't) depend back on tickets.

### `func (Repo) enqueueEmail`

enqueueEmail inserts an email.send notification job, deduplicated by
idempKey so a retried request never double-sends. messageID/inReplyTo are
RFC 5322 header values (already wrapped in "<...>") threading this email
into the ticket's conversation — see rootMessageID/childMessageID.

### `func (Repo) ListMessages`

ListMessages returns every message on ticketID's thread, oldest first.

## routes.go

### `type Router`

Repo is exported so internal/mentoring can build its ticket lifecycle
(auto-create on purchase, RequestMentor, claim/hand-assign/close) on
top of the same conversations/messages rows this package owns, instead
of duplicating the CRUD.

### `func New`

New wires the tickets package's repo/service/handler dependency graph.
authzSvc backs the per-kind manage/queue permission checks (support.manage,
mentoring.assign_tickets, mentoring.view_tickets). cfg backs the
created/reply email notifications (FrontendURL for ticket links,
EmailFrom's domain for Message-Id threading).

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the ticket API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware.

Raise a ticket, list your own — any authenticated org member.

Staff/mentor queue — gated per-kind (?kind=support|mentorship) by
QueuePermission, checked inside the handler since it depends on a
query param rather than a static route.

Ticket detail + reply thread — any authenticated org member; the
service verifies the caller is the ticket's own requester, its current
assignee, or holds its kind's manage permission.

Status/properties — support tickets only (mentorship tickets change
status through claim/assign/close/change-request-approval instead);
gated by support.manage, checked inside the handler.

## service.go

### `var ErrInvalid`

ErrInvalid signals a request that failed validation before reaching the
database.

### `func canAccess`

canAccess reports whether callerID may view/reply to t: its own
requester, its current assignee, or a caller holding t.Kind's manage
permission (canManage, resolved by the handler before calling in — Service
has no access to the authz package's permission check).

### `func (Service) Kind`

Kind returns ticketID's kind, scoped to orgID — used by the handler to
resolve which permission (support.manage vs mentoring.assign_tickets) an
id-scoped endpoint should check, before the endpoint's own call re-loads
and re-validates the ticket.

### `func (Service) CreateSupportTicket`

CreateSupportTicket validates and opens a new support ticket on behalf of
userID, with body as its first message — any org member may do this, no
permission required. category/priority are deliberately not
caller-supplied: triage is a staff judgment call made after reading the
ticket (see SetProperties), not something the reporter picks from a
dropdown, so a new ticket always starts other/normal.

### `func (Service) Get`

Get returns ticketID within orgID, plus its full reply thread, if callerID
is allowed to see it — its own requester, its current assignee, or a
caller who holds canManage. Returns ErrForbidden otherwise, ErrNotFound if
the ticket doesn't exist in orgID.

### `func (Service) ListQueue`

ListQueue returns every ticket of kind in orgID, optionally filtered by
status and/or assignedTo — the staff queue. Callers must already hold
kind's QueuePermission (checked by the handler).

### `func (Service) ListMine`

ListMine returns every ticket userID has raised in orgID, most recent
first. kind nil returns both support and mentorship tickets — the merged
student-facing "my tickets" view.

### `func (Service) SendMessage`

SendMessage posts a reply on ticketID's thread. Only the ticket's own
requester, its current assignee, or a caller holding canManage may post,
and only while the ticket isn't closed — there's nothing to discuss on a
closed ticket until staff/the assignee reopens it.

### `func (Service) ListMessages`

ListMessages returns the full reply thread for ticketID. Only the
ticket's own requester, its current assignee, or a caller holding
canManage may read it.

### `func (Service) SetStatus`

SetStatus transitions ticketID's status within orgID. Support-only —
mentorship tickets change status exclusively through claim/assign/close/
change-request-approval (internal/mentoring), which also maintain
invariants (e.g. status=assigned always has assigned_to set) this generic
setter doesn't enforce. Callers must already hold support.manage (checked
by the handler) — a reporter cannot self-close their own ticket through
this path, since "resolved" is a staff determination.

### `func (Service) SetProperties`

SetProperties sets a support ticket's category and priority within
orgID — the staff triage step. Support-only, same reasoning as SetStatus.

### `func threadDomain`

─── email notifications ────────────────────────────────────────────────────

Every email below goes out through the same email.send job path
jobs/handlers/mentor_escalation.go already uses (type "notification"), and
every one carries In-Reply-To/References back to rootMessageID(ticket) —
a synthetic id, never itself the Message-Id of a sent email — so a mail
client threads the confirmation, every staff alert, and every reply
notification for one ticket into a single conversation. Enqueue failures
are logged, never returned: a notification problem must never fail the
ticket write that triggered it.

threadDomain returns the domain portion of emailFrom ("mindforge.com" from
"noreply@mindforge.com"), used to build Message-Id values.

### `func childMessageID`

childMessageID is a real, unique Message-Id for one email about ticketID —
suffix distinguishes concurrent recipients of the same event (e.g. two
staff alerts sent for the same new ticket).

### `func (Service) notifyCreated`

notifyCreated emails the reporter a confirmation and every support.manage
holder an alert, for a just-created support ticket.

### `func (Service) notifyReply`

notifyReply emails the "other side" of a ticket's conversation after
senderID posts msg: the requester if staff/the assignee replied, or the
assignee — falling back to every manage-permission holder if the ticket is
still unclaimed — if the requester replied. Covers both kinds: mentorship
tickets only get escalation emails (jobs/handlers/mentor_escalation.go)
while unclaimed, so a reply on an already-assigned mentorship ticket would
otherwise notify no one.

## service_test.go

### `func TestMessageThreading`

Two recipients of the same event get distinct ids.

### `func TestIsValidStatus`

mentorship-only status

support-only status

support-only status
