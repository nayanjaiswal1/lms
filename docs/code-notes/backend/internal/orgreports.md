# backend/internal/orgreports

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `const Permission`

Permission gates every report route.

### `const exportsPerHour`

exportsPerHour bounds CSV exports per user: each one scans the org's learners.

### `type Handler`

Handler serves the report routes.

### `func NewHandler`

NewHandler builds the handler.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the org report routes under /api/org/reports.

### `func (Handler) exportCSV`

Checked before any byte is written: a streamed 200 cannot be un-sent.

## engagement.go

### `func (Service) Revenue`

Refunds follow `billing.RefundedCentsSQL`, shared with course analytics.
The instructor share sums every instructor on the course and leaves out affiliate commission. A failed payout releases
its earnings (`billing.SettlePayout`), so that money shows as not paid yet. Not paid yet goes negative when a sale is
refunded after its payout: the instructor owes it back from later sales.

### `func (Service) InstructorRevenue`

Same figures, cut to one instructor: only sales that credited them, and only their own earnings in the share and payout
columns, so a co-instructor's amounts never show. Served at GET /api/me/earnings/courses for any signed-in user, like
the other /api/me/earnings routes: there is no earnings permission code, the caller's id from the token is the limit.

## performance.go

### `const performanceRows, minQuestionLearners`

Fixed top-10 lists, so there is no paging. A question needs 5 learners before it can be called hard.

### `func (Service) Performance`

Counts learners, not answers: retrying a question does not make it look harder. Request rate, 5xx rate and p95 latency
are in Grafana (`grafana/dashboards/mindforge-overview.json`), not here.

## skills.go

### `package`

A skill is a question tag, as in `skillgap`, so both features read the same evidence. Progress is read from marked
answers by the month they were submitted; no history table is needed because answers are never overwritten by later
attempts. Only evaluated attempts count, so half-marked ones do not move the figures.
ponytail: aggregates the org's answers for up to 12 months on every page; move to a monthly rollup when an org's page
gets slow.

### `func skillChange`

Compares the first and last month with at least `skillgap.MinEvidence` answers. Fewer answers swing the percentage too
much to call it progress, so the change is null.

### `func (Service) MySkills`

Leaves out assessments with `show_results` off: a percentage would give away marks the teacher has hidden.

### `func WriteSkillsCSV`

Reads the first page before writing anything, so a bad filter still returns a proper error status.

## report.go

### `package`

Package orgreports answers org admins' "how are my learners doing" questions:
a filterable, keyset-paged learner progress table, the same rows as a
streamed CSV, and a per-course completion funnel. Every query is scoped to
the caller's org; group and course filters from another org are not found.

### `var ErrNotFound`

ErrNotFound is a group or course that does not exist in the caller's org.

### `var ErrBadFilter`

ErrBadFilter is a filter value the API rejects (bad range).

### `var ErrBadCursor`

ErrBadCursor is a page cursor that does not decode to a name and user id.

### `const exportBatch`

exportBatch is how many rows one keyset page of the CSV export reads.

### `const filterListMax`

filterListMax caps the group and course pickers.
ponytail: one unpaged list per picker; past 500 groups or courses per org
switch the picker to a searchable, paged endpoint.

### `type Filter`

Filter narrows the learner table. Zero values mean "no filter". Group
includes its sub-groups. From and To are inclusive calendar days.

### `type Row`

Row is one learner. Percent complete covers the enrolled courses in scope
(all of the org's, or the filtered course). Assessment figures cover
attempts in the date range on assessments of courses the learner is enrolled
in, so a learner with no courses has no best score (QA #794: lesson knowledge
checks and loose quizzes used to show 100% next to 0 courses); the platform records no per-lesson reading time,
so assessment time is the only time measure.

### `type FunnelModule`

FunnelModule is how many enrolled learners finished one module.

### `type Funnel`

Funnel is one course's completion funnel across the org's active learners.

### `type Option`

Option is an id and label for a filter picker.

### `type Options`

Options feeds the group and course pickers.

### `type Service`

Service reads the reports.

### `func NewService`

NewService builds the reports service.

### `type args`

args collects positional query arguments and returns each one's placeholder.

### `func (Service) validate`

validate checks the filter's range and that its group and course belong to orgID.

### `type Page`

Page is one page of learner rows and the cursor of the next one.

### `func encodeCursor`

encodeCursor is the name and user id of the last row, base64url. The name is
lowercased by Postgres when compared, never in Go, so the cursor and ORDER BY
fold case the same way for every script.

### `func (Service) Learners`

Learners returns one keyset page of the learner table sorted by name
(case-insensitive, then user id), so the table reads alphabetically across pages.

### `func dayEnd`

dayEnd is the exclusive upper bound that makes To an inclusive day.

### `func learnerSQL`

learnerSQL builds the learner SELECT ending in a WHERE; Learners appends the
name keyset and ORDER BY.

### `var csvHeader`

csvHeader is the column order of the export, matching the table.

### `func (Service) ExportCSV`

ExportCSV streams the learner table as CSV, one keyset page at a time so
memory stays flat for any org size. Validation happens before the first byte;
an error after that point can only truncate the stream.

### `func (Service) Funnel`

Funnel is courseID's completion funnel over the org's active learners.

### `func (Service) Options`

Options lists the org's groups and courses for the filter pickers.

## report_db_test.go

### `type fixture`

l1 is enrolled and active; l2 is neither

### `func seed`

A foreign-org learner enrolled in a foreign course must never appear.

### `func TestLearners_ScopeFiltersAndPaging`

The date range keeps only learners with activity inside it.

Name keyset paging visits every learner once, in the same order as one full page.
A learner whose only attempt is on an assessment outside their courses has no best score.
