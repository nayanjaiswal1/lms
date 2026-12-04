# backend/internal/assignments

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## assignments_db_test.go

### `type fixture`

a is in group; b joins later; outsider is in the other org

### `func TestCreate_EnrolsSubtree`

Assigning enrols the whole group subtree (courses) or subscribes it (paths) in the same transaction.

### `func TestInheritance_NewMemberGetsAssignments`

A member who joins the group later inherits its assignments, for courses and paths.

### `func TestTenantIsolation`

Another org's group, course or assignment is never found, never listed and never reported.

### `func TestReport_StatesAndCSV`

Completed / in progress / not started / overdue are counted per recipient, and the CSV carries the same rows.

The deadline passes: only the learner who has not finished is overdue.

### `func TestMyAssignments`

A learner sees their own open assignments only, soonest due first; finished ones drop off.

### `func TestReminders_IdempotentWindows`

The job notifies once per learner and kind: nothing before the window, nothing for a finished learner,
nothing on a re-run, and an overdue notice after the deadline.

## handler.go

### `const Permission`

Permission gates every admin route.

### `const exportsPerHour`

exportsPerHour bounds CSV exports per user: each one scans an assignment's recipients.

### `type Handler`

Handler serves the assignment routes.

### `func NewHandler`

NewHandler builds the handler.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts /api/org/assignments (admin) and /api/me/assignments (any signed-in learner).

Any member sees their own assignments; the query only reads rows for the caller in their org.

### `func errMessage`

errMessage is the text after "assignments: invalid: ".

### `func (Handler) exportCSV`

Checked before any byte is written: a streamed 200 cannot be un-sent.

## reminders.go

### `const NotifTypeDue, NotifTypeOverdue, dueKeyFmt, ...`

Notification types and dedupe-key prefixes. One reminder and one overdue
notice exist per (assignment, learner); the dedupe key makes a re-run, a
retried job or two overlapping runs send nothing twice.

reminderBatch is how many notices one query hands out; every notified row
drops out of the next query, so the loop ends when none are left.

overdueWindow stops a first run from flooding learners with notices for
deadlines that passed long ago.

### `type Reminders`

Reminders sends the "due soon" and "overdue" notifications from the jobs system.

### `func NewReminders`

NewReminders builds the reminder sender.

### `func (Reminders) Run`

Run sends every notice that is owed at now and returns how many it sent.
It is idempotent: a learner who has finished, was already told, or whose
assignment is not yet in its reminder window gets nothing.

### `func (Reminders) pending`

pending returns up to reminderBatch learners who still owe a notice for pred.

## report.go

### `const exportBatch`

exportBatch is how many recipients one keyset page of the CSV export reads.

### `type Recipient`

Recipient is one person's progress on one assignment.

### `func (Service) Get`

Get returns one assignment of the org with its progress totals.

### `func (Service) Recipients`

Recipients returns one keyset page of the people an assignment covers with
their progress, newest member first. An assignment of another org is not found.

### `func (Service) ExportCSV`

ExportCSV streams an assignment's recipients as CSV, one keyset page at a
time. The assignment is checked before the first byte; a later error can only
truncate the stream.

### `type Mine`

Mine is one assignment as its recipient sees it.

### `func (Service) MyAssignments`

MyAssignments lists the open (not completed) course and path assignments of
the user in the org, due soonest first, undated ones last.

## service.go

### `package`

Package assignments lets an org assign a course or learning path to groups
or people with an optional due date, and tracks who has finished. Assigning
enrols (courses) or subscribes (paths) the recipients in the same
transaction; members who join the group later inherit it through
groups.EnrollInGroupCourses. Reminder and overdue notifications run from the
jobs system (see Reminders).

### `var ErrNotFound, ErrInvalid, ErrNotServable`

ErrNotFound is an assignment, content or assignee that is not in the caller's org.

ErrInvalid is a request the API rejects; the message is safe to show.

ErrNotServable is a course that learners cannot open yet (no verified release).

### `const ContentCourse, ContentPath, AssigneeUser, ...`

Content and assignee kinds.

### `const MaxAssignees, DefaultRemindDays, MaxRemindDays, ...`

Limits.

MaxAssignees is how many people or groups one request may assign to.

DefaultRemindDays is the reminder lead time when none is given.

MaxRemindDays is the longest reminder lead time.

myLimit caps the learner's own list.
ponytail: no paging; a learner with more than 100 open assignments sees the 100 most urgent.

### `type Service`

Service reads and writes assignments.

### `func NewService`

NewService builds the service.

### `type CreateInput`

CreateInput is one assign request.

### `type Assignment`

Assignment is one row of the admin list, with its recipients' progress.

### `type Option`

Option is an id and label for a picker.

### `type Options`

Options feeds the assign form's pickers.

### `const pickerMax`

pickerMax caps each picker.
ponytail: one unpaged list per picker; past 500 entries switch it to a searchable, paged endpoint.

### `func (Service) Create`

Create assigns the content to every assignee and enrols or subscribes the
recipients, all in one transaction. Assigning again updates the due date and
reminder. It returns the ids of the assignments, in assignee order.

### `func (Service) checkContent`

checkContent verifies the course or path belongs to the org (a path may also
be a system path) and, for a course, that learners can open it.

### `func enrol`

enrol enrols or subscribes the recipients of one assignee now.

### `func (Service) Update`

Update changes an assignment's due date and reminder. A nil due clears it. A
due date that is not the stored one must be in the future.

### `func (Service) Delete`

Delete removes an assignment. Recipients stay enrolled with their progress;
only the requirement and its due date go away.

### `func (Service) List`

List returns one keyset page of the org's course and path assignments, newest
first, each with its recipients' progress.

### `func (Service) listWhere`

listWhere is List, narrowed to one assignment when id is not empty.

### `func (Service) fillCounts`

fillCounts adds the recipients' progress totals to the listed assignments.

### `func (Service) Options`

Options lists the org's groups, active members, courses and paths for the assign form.

## state.go

### `const StateNotStarted, StateInProgress, StateCompleted`

Progress states of one recipient on one assignment.

### `const progressJoin`

progressJoin adds each recipient's progress on the assigned content. The
alias l must expose user_id, content_type and content_id. It yields cp
(course) and pp (path) rows of total, done and touched counts.

  - course: modules not deleted; done = completed modules. enrollments.completed_at
    is never written, so a course is complete when every module is.
  - path: items; done = items the learner solved and confirmed on that path
    (user_problem_progress + path_item_acks, the same rule as the Learn hub).

### `const totalExpr, doneExpr, stateExpr`

totalExpr, doneExpr and stateExpr read the columns progressJoin produces.

### `func recipientsCTE`

recipientsCTE is the CTE chain, ending in prog, that expands the assignments
selected by pred (a predicate on the alias ca) into one row per active org
member who has to do them, with their progress state:

	prog(assignment_id, org_id, content_type, content_id, due_at, remind_days_before,
	     user_id, total, done, state)

A group assignment covers the students of the group's whole subtree; a
learner in two sub-groups still counts once. Members who are not active in the
assignment's org are not recipients. pred must be self-contained (its own
parameters); the caller starts the statement with "WITH RECURSIVE " + this.
