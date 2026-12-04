# backend/internal/tasks

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `var writeDomainError`

writeDomainError maps domain errors to HTTP responses.

### `func (Handler) GetNow`

decodeJSON decodes r.Body into dst. Writes 400 and returns false on error.

GetNow handles GET /api/tasks/now.

### `func (Handler) GetInbox`

GetInbox handles GET /api/tasks/inbox.

### `func (Handler) GetPlanToday`

GetPlanToday handles GET /api/tasks/plan/today.

### `func (Handler) GetDecayed`

GetDecayed handles GET /api/tasks/archive/decayed.

### `func (Handler) GetWeeklyRecap`

GetWeeklyRecap handles GET /api/tasks/recap/weekly.

### `func (Handler) GetDayPlan`

GetDayPlan handles GET /api/tasks/plan/day.

?tz= is the client's UTC offset in minutes east of UTC; malformed or
out-of-range (beyond UTC±14:00) values fall back to a UTC day window.

### `func (Handler) CaptureTask`

CaptureTask handles POST /api/tasks.

### `func (Handler) GetOpen`

GetOpen handles GET /api/tasks/open - every not-yet-done task, oldest first.

### `func (Handler) PostPlanToday`

PostPlanToday handles POST /api/tasks/plan/today.

### `func (Handler) StuckTask`

StuckTask handles POST /api/tasks/{id}/stuck.

### `func (Handler) ProposeBreakdown`

ProposeBreakdown handles POST /api/tasks/{id}/breakdown.

### `func (Handler) ConfirmBreakdown`

ConfirmBreakdown handles POST /api/tasks/{id}/breakdown/confirm.

### `func (Handler) PatchTask`

PatchTask handles PATCH /api/tasks/{id}.

### `func (Handler) PutEnergy`

PutEnergy handles PUT /api/tasks/me/energy.

### `func (Handler) GetBoard`

GetBoard handles GET /api/tasks/board.

### `func (Handler) CreateLink`

CreateLink handles POST /api/tasks/{id}/links.

### `func (Handler) DeleteLink`

DeleteLink handles DELETE /api/tasks/links/{linkID}.

### `func (Handler) ListTemplates`

ListTemplates handles GET /api/tasks/templates.

### `func (Handler) CreateTemplate`

CreateTemplate handles POST /api/tasks/templates.

### `func (Handler) InstantiateTemplate`

InstantiateTemplate handles POST /api/tasks/templates/{id}/instantiate.

## models.go

### `type Energy`

Energy is the user's current self-reported energy level.

### `type ChipKind`

ChipKind categorizes a Chip shown alongside a captured task.

### `type Chip`

Chip is a small parsed-attribute badge rendered on a task card.

### `type TaskStatus`

TaskStatus is the lifecycle state of a Task.

### `var OpenStatuses`

OpenStatuses are the not-yet-done, not-abandoned lifecycle states.

### `type TaskKind`

TaskKind distinguishes a to-do from a shopping/errand (buy) item.

### `type Task`

Task is one item in the user's unified task store (What Now?, Plan Day, board, diary).

SourceEntryID is the diary entry an AI pass captured this task from
(nil for manually created tasks).

ScheduledStart is the RFC3339 start time of this task's time block on
the Plan Day timeline. Empty when the task is unscheduled.

Board fields (Linked Task Board): free-form tags, general notes (also
holds template-instantiated Q&A), and the 2x2 matrix axes. Urgency and
Importance are independently optional — a task missing either stays
list-only in the board UI, never forced into a quadrant.

Links is populated by the service layer (batched from task_links), not
scanned directly off tasks.

Internal fields — not exposed on the wire, used to drive PickNow/sweep/recap.

### `type NowResponse`

NowResponse is returned by GET /tasks/now.

### `type PatchResult`

PatchResult is the PATCH /tasks/{id} response: the updated task, plus —
when the patch completed it — the tasks that completion unblocked.

### `type StuckReason`

StuckReason is why the user is stuck on a task.

### `type StuckResolution`

StuckResolution is the canned response to a stuck report.

### `type BreakdownStep`

BreakdownStep is one proposed step of a task breakdown.

### `type BreakdownProposal`

BreakdownProposal is the fixed 3-step breakdown template for a task.

### `type PlanToday`

PlanToday is today's planned task list.

### `type WeeklyRecap`

WeeklyRecap summarizes the last 7 days of activity.

### `type TaskPatch`

TaskPatch is a partial update to a Task. Nil fields are left unchanged.

Pinned promotes (true) or un-promotes (false) the task as the hard
"do this now" override for PickNow. See service.go PickNow.

ScheduledStart is an RFC3339 timestamp to schedule the task's time
block; an empty string clears it (unschedules), same NULLIF convention
as Deadline. Nil leaves it unchanged.

Board fields — nil leaves unchanged, empty string on the pointer
fields clears (same NULLIF convention as Deadline/ScheduledStart).

### `type DayPlan`

DayPlan is the Plan Day view for one calendar day: tasks already time-
blocked that day, plus the unscheduled backlog ranked by plan_position.

### `type PlanTodayRequest`

PlanTodayRequest is the body for POST /plan/today.

### `type CaptureRequest`

CaptureRequest is the body for POST /tasks.

### `type StuckRequest`

StuckRequest is the body for POST /tasks/:id/stuck.

### `type EnergyRequest`

EnergyRequest is the body for PUT /me/energy.

### `type NowQuery`

NowQuery holds the parsed query params for GET /tasks/now.

### `type BoardResponse`

─── Linked Task Board ──────────────────────────────────────────────────────

BoardResponse is returned by GET /api/tasks/board — a flat list of every
non-decayed task (including done ones, struck through client-side, never
removed). Quadrant bucketing for the matrix view is a frontend concern so
there is only one server shape to keep in sync with the list view.

### `type Quadrant`

Quadrant is a derived (never stored) label for the 2x2 matrix view —
urgency+importance on the Task remain the source of truth.

### `type LinkTargetType`

LinkTargetType is what a TaskLink points at.

### `type TaskLink`

TaskLink is a one-directional link from a task to another task, a note
(diary or learning-journal entry), or a project — rendered as a clickable
chip under the source task.

### `type TaskLinkCreateRequest`

TaskLinkCreateRequest is the body for POST /api/tasks/{id}/links.

### `type TemplateFieldKind`

TemplateFieldKind is the input type rendered for one template field.

### `type TemplateField`

TemplateField is one question/field in a saved template's form.

### `type TaskTemplate`

TaskTemplate is a saved, reusable field set (e.g. the "stuck protocol").
Instantiating one only reads it — it is never mutated by use.

### `type TemplateCreateRequest`

TemplateCreateRequest is the body for POST /api/tasks/templates.

### `type TemplateInstantiateRequest`

TemplateInstantiateRequest is the body for POST /api/tasks/templates/{id}/instantiate
— field id -> the value the user filled in.

## repo.go

### `var ErrNotFound`

ErrNotFound is returned when a task does not exist or does not belong to
the requesting user.

### `func (Repo) GetTask`

GetTask returns one task by ID, verifying it belongs to userID.

### `func (Repo) ListByStatuses`

ListByStatuses returns every task for userID whose status is in statuses.

### `func (Repo) ListBoardTasks`

ListBoardTasks returns every task for the Linked Task Board: everything
except decayed (abandoned, housekeeping-only) tasks. Done tasks are
included — the board renders them struck through, never removes them.

### `func (Repo) ListPlanned`

ListPlanned returns planned tasks ordered by plan_position (nulls last,
then created_at) for today's plan.

### `func (Repo) ListScheduledForDay`

ListScheduledForDay returns planned tasks whose scheduled_start falls in
[dayStart, dayEnd), ordered by scheduled_start, for the Plan Day timeline.

### `func (Repo) ListPlannedUnscheduled`

ListPlannedUnscheduled returns planned tasks with no scheduled_start,
ordered by plan_position (nulls last, then created_at) — the Plan Day
backlog, ranked the same way the Shelf's Today list already is.

### `const maxCompletedTasksLimit`

ListCompletedTasks returns every 'done' task for userID, newest completion
first — backs the learning journal's day-timeline merge (see
journal.Handler.ListEntries), which projects each into a read-only entry
on the day it was completed.
maxCompletedTasksLimit caps the journal timeline's merged-in completed-task
feed — a long-time user accumulates years of done tasks, and the caller
(journal.ListEntries) has no independent limit param for this branch.

### `func (Repo) ListDoneIDs`

ListDoneIDs returns the set of task IDs with status 'done', used to check
whether a task's dependencies have all been completed.

### `func (Repo) InsertTask`

InsertTask creates a new task and returns the full row.

### `func (Repo) InsertTaskTx`

InsertTaskTx is InsertTask inside the caller's transaction.

### `func (Repo) CompleteTx`

CompleteTx marks one of userID's tasks done inside the caller's
transaction, stamping completed_at. Returns ErrNotFound for a foreign or
missing id.

### `func (Repo) UpdateTask`

UpdateTask writes back the full row for t (an in-memory-merged Task).
Callers are expected to load, mutate, then call UpdateTask — no dynamic
SQL builder, matching the store.ts Object.assign merge pattern.

### `func (Repo) UpdateTaskTx`

UpdateTaskTx is UpdateTask scoped to an in-flight transaction.

### `func (Repo) DeleteTask`

DeleteTask removes a task (used when a breakdown replaces its parent).

### `func (Repo) InsertBreakdownStep`

InsertBreakdownStep inserts one chained breakdown step (used by
ConfirmBreakdown inside a transaction).

### `func (Repo) WithTx`

WithTx runs fn inside a transaction.

### `func (Repo) DeleteTaskTx`

DeleteTaskTx is DeleteTask scoped to an in-flight transaction.

### `func (Repo) SweepDecayed`

SweepDecayed marks inbox/planned tasks untouched for 14+ days as decayed.

### `type WeeklyStats`

WeeklyStats counts completions/revivals/releases and throughput over the
last 7 days for the weekly recap and PickNow's tired-brain scoring.

### `func (Repo) GetWeeklyStats`

GetWeeklyStats aggregates the last 7 days of task activity for userID.

### `func (Repo) GetUserState`

GetUserState returns the user's energy state, defaulting to EnergySharp
when no profile row exists yet or none was ever set.

### `func (Repo) UpsertUserState`

UpsertUserState sets the user's energy state.

### `const taskLinkColumns`

─── Task Links ─────────────────────────────────────────────────────────────

### `func (Repo) ListLinksForTasks`

ListLinksForTasks returns every link whose source is one of taskIDs,
grouped by source_task_id — one batched query to avoid N+1 when rendering
the board list.

### `func (Repo) CreateLink`

CreateLink inserts a new task link. Returns ErrNotFound if sourceTaskID
does not belong to userID (checked by the caller via GetTask beforehand;
this insert also carries a FK on source_task_id as a backstop).

### `func (Repo) DeleteLink`

DeleteLink removes a user-owned link. Returns ErrNotFound if it does not
exist or belongs to another user.

### `const templateColumns`

─── Task Templates ─────────────────────────────────────────────────────────

### `func (Repo) ListTemplates`

ListTemplates returns every template owned by userID, newest first.

### `func (Repo) GetTemplate`

GetTemplate returns one template by ID, verifying it belongs to userID.

### `func (Repo) CreateTemplate`

CreateTemplate saves a new reusable field set. Never called again by
instantiate — the saved row is read-only from that point on.

## repo_db_test.go

### `func seedUser`

seedUser inserts the minimum users row tasks.user_id's FK requires.

### `func TestInsertAndUpdateScheduledStart`

TestInsertAndUpdateScheduledStart exercises InsertTask/UpdateTask/GetTask
and ListScheduledForDay (repo.go) against a real database. service_test.go's
TestApplyPatchScheduledStart only checks the in-memory merge that syncs
scheduledStart -> ScheduledStart; it never reaches UpdateTask's actual
column write or scanTask's read-back formatting, which is the code path
that shipped the "new calendar events landed in the backlog" bug this test
guards against regressing.

pgx scans timestamptz into the driver's local time.Location, so the
offset in the RFC3339 string legitimately varies by host — compare the
instant, not the literal text.

## routes.go

### `const PermUse`

PermUse gates the whole task surface (What Now?, Plan Day, board, diary checklist).

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the task endpoints under /api/tasks, gated on
content.tasks. The caller applies RequireAuth + RequireCSRF first.

Linked Task Board — flat/matrix view over the same tasks data,
plus links (task -> task/note/project) and reusable templates.

## service.go

### `const planCap, pinDuration, maxPlanTaskIDs, ...`

maxPlanTaskIDs bounds POST /plan/today (the cap plus room for reorder slack).

maxCaptureLen bounds the raw quick-capture text.

### `type Service`

Service holds the deterministic task business logic (What Now?) — a direct port
of frontend/lib/tasks/store.ts. No AI calls: parsing is regex, scoring is
a fixed table, and breakdown/stuck resolutions are canned templates.

### `type ParsedCapture`

ParsedCapture is parseCapture's return shape in store.ts (everything but
id/status/createdAt, which the repo assigns on insert).

### `func ParseCapture`

ParseCapture extracts duration, deadline, and #category from raw capture
text and flags vague phrasing — same 3 regexes and vague-phrase list as
store.ts's parseCapture, applied in the same order (duration, deadline,
category) so overlapping matches behave identically.

### `func scoreCandidates`

scoreCandidates mirrors store.ts's pickNow scoring table exactly: paused
resumable tasks, deadline proximity, planned bonus, and energy-dependent
sharp/tired adjustments.

### `func (Service) PickNow`

PickNow picks the primary task + up to 2 alternatives. A task with
pinned_until still in the future (see Part 3 promote-to-Now) is forced as
primary ahead of the score sort; otherwise the highest-scoring candidate
wins, tie-broken by oldest createdAt.

### `func applyPatch`

applyPatch merges a TaskPatch onto t, matching store.ts's
Object.assign(t, patch) semantics field-by-field, plus the Part 3 pin
toggle (default 4h expiry when pinned=true, cleared when pinned=false).

Keep the exported wire field in sync — it is only populated by the
repo scan, so without this the PATCH response would omit the new
schedule and clients would file the task as unscheduled.

### `func (Service) PatchTask`

PatchTask applies a partial update. A status change runs that transition's
side effects: done stamps completed_at and reports the tasks it unblocked,
paused/done drop any pin, and leaving decayed marks the task revived.

### `func applyTransition`

applyTransition stamps the side effects of moving t out of status from.

### `func (Service) unlockedBy`

unlockedBy returns the open tasks that depended on doneID and now have
every dependency done.

### `func (Service) StuckTask`

StuckTask applies one of the 4 canned resolutions from store.ts's
stuckTask — deterministic templates, not AI calls.

### `func (Service) ProposeBreakdown`

ProposeBreakdown returns a fixed 3-step template — not an AI call.

### `func (Service) ConfirmBreakdown`

ConfirmBreakdown deletes the parent task and inserts the confirmed steps
as a dependency chain (each depends on the previous), all in one
transaction.

### `func (Service) GetDayPlan`

GetDayPlan returns the Plan Day view for dateStr ("2006-01-02"): tasks
time-blocked that day, plus the unscheduled backlog ranked by
plan_position. Falls back to today when dateStr is empty or unparseable.

tzOffsetMin is the client's UTC offset in minutes east of UTC (JS:
-Date.getTimezoneOffset()). The day window must be the *client's*
midnight-to-midnight: with a plain UTC window, a block at 01:00 in a
positive-offset zone is stored on the previous UTC day and silently
vanishes from the day it was created on.

### `func (Service) PostPlanToday`

PostPlanToday sets the chosen tasks to planned (persisting plan_position
from array order, per Part 3 reorder support) and demotes any
previously-planned task that was dropped from the selection.

### `func (Service) GetBoard`

─── Linked Task Board ──────────────────────────────────────────────────────

GetBoard returns every non-decayed task with its links attached, for the
board's flat list view. Quadrant bucketing for the matrix tab happens
client-side off the same Urgency/Importance fields.

### `func (Service) CreateLink`

CreateLink links sourceTaskID (which must belong to userID) to another
task, note, or project. No existence check against the target table —
a link to a since-deleted target just becomes a dead chip.

### `func (Service) InstantiateTemplate`

InstantiateTemplate loads a template (read-only — it is never mutated by
use) and creates a new inbox task whose Body is the filled Q&A. The only
genuinely new "compose" endpoint; everything else on the board rides the
existing PatchTask/InsertTask paths.

## service_test.go

### `func TestApplyPatchScheduledStart`

DB test infra now exists via internal/testdb (see
repo_db_test.go in this package) — this file predates it and stays
pure-Go on purpose, as the one runnable check for the new ScheduledStart
branch, not a new test pattern.

The exported wire field must be synced too — it is otherwise only
populated by the repo scan, and a stale value here made PATCH responses
omit the schedule (new calendar events landed in the backlog).

## transition_db_test.go

### `func TestPatchStatusTransitions`

TestPatchStatusTransitions: completing a task through PATCH stamps
completed_at and reports what it unblocked; patching a decayed task back to
inbox revives it; an unknown status is rejected.

InsertTask leaves depends_on to UpdateTask
