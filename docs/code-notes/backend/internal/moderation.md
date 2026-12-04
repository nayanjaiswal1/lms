# backend/internal/moderation

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## counts_db_test.go

### `func TestReportCounts`

ReportCounts zero-fills every status, counts only the caller's org, and
reports pending + reviewing as open.

## handler.go

### `const PermissionModerate`

PermissionModerate gates the staff queue (view every report, resolve it)
— mirrors backend/db/migrations/023_content_reports.sql.

### `func (Handler) CreateReport`

CreateReport lets any authenticated org member flag a piece of content.
Body: {"content_type": "...", "content_id": "...", "reason": "...", "description": "..."}.

### `func (Handler) ListReports`

ListReports returns every report in the org, optionally filtered by
?status= and/or ?content_type=. Staff-only — gated by content.moderate in
routes.go.

### `func (Handler) ReportCounts`

ReportCounts returns the org's report count per status and the open
(pending + reviewing) total — a cheap badge/dashboard read. Staff-only —
gated by content.moderate in routes.go.

### `func (Handler) Resolve`

Resolve transitions a report's status, and takes down the underlying
content if the resolution is 'removed'. Staff-only — gated by
content.moderate in routes.go. Body: {"status": "...", "resolution_note": "..."}.

## models.go

### `package`

Package moderation lets any org member flag a specific piece of
user-generated content (a wiki page, a course module) as illegal,
infringing, or abusive, and gives staff holding content.moderate a queue
to review and resolve those flags. See
backend/db/migrations/023_content_reports.sql.

### `const ContentWikiPage, ContentCourseModule`

ContentType values — mirrors content_reports.content_type.

### `func IsValidContentType`

IsValidContentType reports whether contentType is one of the whitelisted
content_reports.content_type CHECK values.

### `const ReasonIllegal, ReasonCopyright, ReasonSpam, ...`

Reason values — mirrors content_reports.reason.

### `func IsValidReason`

IsValidReason reports whether reason is one of the whitelisted
content_reports.reason CHECK values.

### `const StatusPending, StatusReviewing, StatusRemoved, ...`

Status values — mirrors content_reports.status.

### `func IsValidStatus`

IsValidStatus reports whether status is one of the whitelisted
content_reports.status CHECK values.

### `type Report`

Report is a single content flag. Matches content_reports.

## repo.go

### `var ErrNotFound, ErrContentNotFound`

ErrContentNotFound is returned when content_id doesn't resolve to a
real, non-deleted row of content_type — a report cannot be filed
against content that doesn't exist.

### `var contentOrgQueries`

contentOrgQueries resolves the tenant a piece of content belongs to, and
doubles as the existence check — a deleted or nonexistent row returns no
org, which the caller treats as "content not found". Each query also
requires the row not already be soft-deleted (where applicable).

Mentor content: mentor_id resolves via conversations.assigned_to, which has org_id

User content: user_id resolves via org_members to find their org(s)

### `func (Repo) ContentOrgID`

ContentOrgID returns the org a live piece of content belongs to, or
ErrContentNotFound if contentType/contentID doesn't resolve to one.

### `var softDeleteQueries`

softDeleteQueries takes down the underlying content when a report is
resolved as 'removed' — the same deleted_at column each content type
already uses for its own delete/unpublish flow, not a new mechanism.

### `func (Repo) TakeDownContent`

TakeDownContent soft-deletes contentID, mirroring the content type's own
deleted_at convention. A no-op if it's already gone.

### `func (Repo) CreateReport`

CreateReport files a new 'pending' report.

### `func (Repo) GetReport`

GetReport returns a single report by ID, scoped to orgID.

### `const maxReportsListLimit`

maxReportsListLimit caps the staff queue — an org can accumulate years of
reports, and this is a most-recent-first feed with no page UI yet.

### `func (Repo) ListReports`

ListReports returns orgID's reports, most recent first, optionally
filtered by status and/or content_type — the staff queue.

### `func (Repo) StatusCounts`

StatusCounts returns orgID's report count per status, every status
present (zero-filled) — one GROUP BY over idx_content_reports_org_status.

### `func (Repo) Resolve`

Resolve transitions a report's status within orgID and records who
resolved it and why.

## routes.go

### `type Router`

Router wires the content-moderation HTTP API.

### `func New`

New wires the moderation package's repo/service/handler dependency graph.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the moderation API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware.

File a report — any authenticated org member.

Staff queue — gated by content.moderate.

## service.go

### `var ErrInvalid`

ErrInvalid signals a request that failed validation before reaching the database.

### `func (Service) CreateReport`

CreateReport validates and files a report against contentID on behalf of
reporterID — any org member may do this, no permission required. The
report's org is derived from the content itself (not the caller's claim),
so a report always lands in the same tenant the content actually belongs
to.

A caller may only report content in their own tenant; anything else is
indistinguishable from a missing id (no cross-tenant existence oracle).

### `func (Service) ListReports`

ListReports returns orgID's reports, optionally filtered. Callers must
already hold content.moderate (checked by route middleware).

### `func (Service) ReportCounts`

ReportCounts returns orgID's report count per status plus the open
(pending + reviewing) total. Callers must already hold content.moderate.

### `func (Service) Resolve`

Resolve transitions reportID's status within orgID. Callers must already
hold content.moderate (checked by route middleware). Marking a report
'removed' also takes down the underlying content — the point of the
resolution, not a separate step staff has to remember.
