# backend/internal/library

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## errors.go

### `var ErrNotFound, ErrInvalidKind, ErrItemNotEligible`

ErrNotFound covers both "the section doesn't exist in this org" and
"the source item doesn't exist / isn't eligible" — writeDomainError
maps both to 404, same as every other domain here.

ErrInvalidKind is returned for a kind outside {lab, quiz, notes} —
"debug" ships with the Phase 1 builder (docs/debug-labs.md L6).

ErrItemNotEligible is returned when the source item exists but fails
an Attach eligibility check: an unpublished lab/quiz, or a non-notes
module passed as kind=notes.

## handler.go

### `type Handler`

Handler exposes the library domain over HTTP.

### `func NewHandler`

NewHandler builds the library HTTP handler.

### `func WriteError`

WriteError maps library/labs/courses placement and lab-start errors to the
API envelope. Exported so build publish/preview (which place and start labs
through this package) report them identically.

### `func (Handler) HandleList`

HandleList serves GET /api/library.

### `func (Handler) HandlePreview`

HandlePreview serves GET /api/library/{kind}/{id}/preview.

### `func (Handler) HandleTry`

HandleTry serves POST /api/library/{kind}/{id}/try — starts an is_test lab
session, same as an instructor's own "test my lab" button.

### `type attachReqBody`

attachReqBody is the wire shape of POST /api/sections/{sectionID}/library-items.

### `func (Handler) HandleAttach`

HandleAttach serves POST /api/sections/{sectionID}/library-items.

## models.go

### `package`

Package library implements "Add from library" — Part 3 of
docs/debug-labs.md: a course-builder search over the org's (plus
platform-shared) labs, quizzes, and notes lessons, with one shared insert
path (Attach) that places a reference or a copy into a course section.

It imports courses, labs, and assessment rather than living inside any of
them because labs already imports courses (for CompleteModule) — a
course_modules insert helper reused by both couldn't live in either
package without an import cycle. See docs/debug-labs.md L0.

### `const KindLab, KindDebug, KindQuiz, ...`

Kinds of item the library can list/attach. KindDebug is a lab whose
lab_type belongs to a pluggable lab kind (backend/internal/labkinds) — it is
still a lab_definitions row, placed/previewed/tried exactly like KindLab,
but listed separately so it can carry stack/category/difficulty filters.

### `func isLabKind`

isLabKind reports whether kind resolves to a lab_definitions row.

### `type Item`

Item is one row of the unified library listing — a lab, a quiz, or a notes
lesson, projected to a common shape. Mode tells the picker UI whether
"Add" will reference the source (lab/quiz) or copy it (notes) — see
docs/debug-labs.md L1.

"reference" | "copy"

### `type ItemPage`

ItemPage is a cursor-paginated page of Item — the same envelope shape as
kit/pagination's other callers (orgs members/invites).

### `type ListFilter`

ListFilter narrows GET /api/library.

empty = all kinds

Stack/Category/Difficulty filter labs by lab_catalog_meta (empty = any).

### `type AttachReq`

AttachReq is library.Service.Attach's input — docs/debug-labs.md L3.

Position is the 0-based index to insert at; existing modules at or
after it shift down by one. nil = append after the section's last
module (Phase A's course-builder integration always appends — see
docs/debug-labs.md's L5 deviation note in the final report; a future
per-slot "+" UI would pass an explicit index here without any backend
change).

Title overrides the placed module's title (defaults to the source
item's own title) — lets an instructor rename a placement without
renaming the shared source.

IsRequired only applies to kind=lab; ignored for quiz/notes.

## repo.go

### `type Repo`

Repo executes the library domain's own query: the unified search over
lab_definitions, assessments, and notes-type course_modules. Every other
operation (Attach's eligibility checks and insert) reuses courses/labs/
assessment's own repos directly — see Service.

### `func (Repo) List`

List returns a cursor-paginated page of library items visible to orgID —
its own published labs plus platform-shared ones, its own published
quizzes, and its own notes lessons. No new table: this queries
lab_definitions, assessments, and course_modules directly (docs/debug-labs.md
L4).

## routes.go

### `func New`

New wires the full library dependency graph and returns the HTTP handler.
coursesRepo/labsRepo/labsSvc/assessmentRepo are the already-constructed
instances internal/api/router.go builds for the courses/labs/assessment
domains themselves — library reuses them rather than standing up a second
copy (labsSvc in particular is stateful: warm pool, container runtime,
Redis client).

### `func (Handler) Service`

Service exposes the library service (the single placement path) to build publish.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the library API. Every route uses the same
courses.edit guard courses' module routes use
(docs/debug-labs.md L4) — placing library content is an authoring action,
not a student-facing one, even for the read-only list/preview/try
endpoints (a student doesn't get a library picker of its own in Phase A).

## service.go

### `type Service`

Service implements Attach (the one shared insert path — docs/debug-labs.md
L3) plus the read paths (List/Preview/Try) behind it. It holds its own
Repo for the union search query, and reuses courses/labs/assessment's own
repos/service directly for everything else rather than re-implementing
their access rules.

### `type imagePolicy`

imagePolicy is the part of labs.Service placement needs: the org's lab
image allowlist.

### `func (Service) List`

List returns the paginated library listing for orgID, validating the
requested kinds (empty/invalid entries are dropped rather than erroring —
a stale filter chip in the UI shouldn't 400 the whole search).

### `func (Service) Preview`

Preview returns the student-safe projection for one item — the same shape
its normal "view" endpoint would return (docs/debug-labs.md L4).

### `func (Service) Try`

Try starts a student ("is_test") session for a lab/debug item, reusing the
exact StartSession path an instructor's own lab test button already goes
through — no separate try-session code (docs/debug-labs.md L4). Quiz/notes
have no "session" concept, so Try only applies to kind=lab.

### `func (Service) Attach`

Attach runs docs/debug-labs.md L3's one shared insert path: lock the
section, check the actor can edit the course (same org — the rule
CreateModule's route middleware + org-scoped queries already apply),
check the item is eligible for its kind, shift positions, insert, audit
log, commit.

### `func (Service) AttachTx`

AttachTx is the single insert path, run inside the caller's transaction (and
not committed here). Attach wraps it in its own transaction; build publish
calls it inside the transaction that creates the lab, so a lab is published
and placed atomically.

1+2. Lock the section; its own org-scoped query IS the "actor can edit
this course" check (the same rule CreateModule's route already applies
via GetSectionForOrg — org membership + the instructor route guard).

3. Per-kind eligibility + build the module to insert.

Position: append after the section's current last module when the
caller didn't ask for a specific index (Phase A's course-builder
integration always appends — see AttachReq.Position's doc comment).

4. Shift positions >= the insert point (safe: course_modules_section_id_position_key is DEFERRABLE INITIALLY DEFERRED).

5. Insert through the shared column-list path.

6. Audit log, same table/shape orgs.writeAuditLog uses, written inside
this tx so it commits atomically with the insert.

### `func (Service) resolveAttachModule`

resolveAttachModule runs the per-kind eligibility check (docs/debug-labs.md
L3 step 3) and returns the course_modules row to insert, with
CourseID/SectionID/Type set and Position left zero (Attach fills it in
after computing/shifting).

The same allowlist StartSession enforces, so the instructor learns
at placement that students could never launch it.

### `func mapNotFound`

mapNotFound normalizes courses/labs/assessment's own ErrNotFound into
library's, so handler.go only has one sentinel to map to 404 regardless of
which domain's lookup missed.

## service_db_test.go

### `type libraryFixture`

libraryFixture is the minimum org/user/course/section rows every Attach
test needs, plus one published, org-visible lab ready to place.

### `type allowImages`

allowImages is an imagePolicy that allows every image except those listed.

### `func TestAttach_InsertsLabModuleAndShiftsPositions`

TestAttach_InsertsLabModuleAndShiftsPositions is the regression check for
docs/debug-labs.md L3 steps 4-5: attaching at an existing position shifts
every module at or after it down by one, and the new module lands at
exactly the requested position with lab_id/lab_is_required set.

Two pre-existing modules at position 0 and 1.

"Second" must have shifted from 1 to 2; "First" stays at 0.

### `func TestAttach_AppendsWhenPositionOmitted`

TestAttach_AppendsWhenPositionOmitted covers the nil-Position "append at
end" default the frontend picker always uses in Phase A.

### `func TestAttach_CrossOrgSectionRejected`

TestAttach_CrossOrgSectionRejected confirms an actor from another org
can't attach into a section it doesn't own — LockSectionForOrg's org-scoped
query is the "actor can edit this course" check (docs/debug-labs.md L3
step 2).

### `func TestAttach_CrossOrgLabRejected`

TestAttach_CrossOrgLabRejected confirms a lab owned by another org (and not
library_visibility='platform') cannot be attached even into a section the
actor genuinely owns.

### `func TestAttach_RejectsLabImageTheOrgDisallows`

Placing a lab whose image the org's allowlist refuses fails at placement,
not at a student's first launch.
