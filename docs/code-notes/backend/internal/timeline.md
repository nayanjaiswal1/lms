# backend/internal/timeline

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## routes.go

### `func (Service) RegisterRoutes`

RegisterRoutes mounts GET /api/timeline. Like the calendar API it needs no
permission code beyond an authenticated active member: every source is the
caller's own rows.

### `func optTime`

optTime parses an optional RFC3339 query parameter; absent gives the zero time.

## service.go

### `package`

Package timeline builds the learner's compact daily feed: calendar events
(interviews, deadlines, study blocks), due revision cards and recent concept
activity, merged by time and capped to a token budget so an AI client can read
it in one call. It owns no table; every source is read user-scoped.

### `var ErrInvalid`

ErrInvalid marks a bad request parameter (kind, from/to).

### `const TypeEvent, TypeRevision, TypeSection, ...`

Item types in the feed.

### `var typePriority`

typePriority orders what the token cap keeps first (lower is kept first).

### `const MaxTokens, maxPerSource, defaultBefore, ...`

MaxTokens is the token budget of one feed, the same cap as a session plan.

maxPerSource bounds each SQL source before the token cap applies.

### `type Item`

Item is one line of the feed. Kind/Status/Company/Round are set on events only.

### `type Feed`

Feed is the response: items by time ascending, Truncated when the cap dropped some.

### `type Service`

Service reads the timeline sources.

### `func New`

New wires the timeline over the shared calendar service; know gates the
notebook sources (sections, attempts) behind the knowledge feature.

### `func (Service) Get`

Get returns the feed for [from, to] (zero values default to the last 7 and next
14 days). A non-empty kind keeps only calendar events of that kind.

ponytail: path-item revisions (paths.Repo.DueRevisions) are not merged; only card revisions from srs_items.

### `func Merge`

Merge keeps the items nearest to now within maxTokens (events first, then
revisions, sections, attempts) and returns them by time ascending, never nil.

the separating comma

### `func (Service) revisions`

revisions lists the user's cards due by `to`, newest-due first so the cap keeps
the cards due in or just before the window; an overdue card shows at the window
start. srs_items has no suspended/archived flag, so there is nothing to exclude.

### `func (Service) sections`

sections lists the notebook sections the user's AI saved in the window.

### `func (Service) attempts`

attempts lists the user's live concept attempts (voided ones are retractions) in the window.

### `func (Service) query`

query runs one source query ($1 user, $2 from, $3 to, $4 limit) and scans each row into an Item.

## service_db_test.go

### `func TestGet_SectionsFollowKnowledgeFeature`

Notebook sections are knowledge data: the feed omits them while the
knowledge_memory feature is off for the user, and shows them once it is on.

## service_test.go

### `func TestMerge_OrderCapAndEmpty`

A tiny budget keeps events before attempts, nearest to now first.
