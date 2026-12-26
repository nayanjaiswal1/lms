# backend/internal/contentpipeline/generator

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## allowlist_test.go

### `func TestCourseLabImagesAreInDevAllowlist`

Dev org allowed_images is all-or-nothing (labs.Service.StartSession), so a
course lab on an image missing from dev_seed.sql fails to start with "This
lab is not available for your organization." This pins the two together.

## generator.go

### `package`

Package generator renders canonical course documents (backend/internal/contentpipeline/canonical,
decoded from a content bundle) into idempotent SQL matching MindForge's courses/labs/assessment
schema exactly — the render stage of the content pipeline: bundle -> canonical -> SQL -> DB.

### `const PlatformOrgID, PlatformAuthorID, seededStudentID`

PlatformOrgID is the first-party org that owns every platform course; the
seeded MindForge dev IDs below are the defaults for Options (first-party output is
loaded into a database seeded by backend/db/fixtures/dev_seed.sql or platform-author.sql).
Tenant ingest always passes its own org/creator and never reaches these.

course creator_id / created_by (platform-author.sql, dev_seed.sql)

student@sadhaklab.in, auto-enrolled

### `type Options`

Options parameterises Render. The zero value is the first-party fixture
output (seeded org/instructor, auto-enrolled dev student, pruning of
removed rows) and must stay byte-identical to the baseline.

owning org; empty = seeded dev org

creator_id / created_by; empty = seeded instructor

IDNamespace is prepended to every stable key before canonical.ID, so a
tenant import derives ids from (org, key) and can never collide with, or
overwrite, first-party rows. Empty for first-party content.

Additive output only upserts: no dev-student enrollment and no pruning
DELETEs (the ingest service soft-deletes removed rows itself).

LabVersion > 0 emits lab_task_versions with that version number as
insert-only rows (ids derived from it), so a release never rewrites a
version running sessions pin; quiz output likewise cuts question versions
numbered by it (attempts pin theirs). 0 keeps the first-party in-place
version 1.

### `func namespaceDocs`

namespaceDocs returns copies of docs whose id_keys carry ns. Task and
question keys are only ever used as suffixes of their parent's key, so
prefixing the parent is enough.

### `const Version`

Version identifies the SQL rendering. Bump it whenever Render's output for
the same canonical input changes; it is recorded in release manifests.

### `func ValidateSectionGroups`

ValidateSectionGroups checks that every document sharing a (course, section)
pair — the same grouping Render uses to build one course_sections row per
section (see sectionsBySlug in render.go) — declares the same
section_group. Render itself just takes the first value it sees per
section and ignores the rest (same as it already does for section_title),
so a typo'd or half-updated section_group on one document would silently
detach it from its siblings' group heading instead of erroring — this
catches that at Load time instead.

bundle documents have no source file

## generator_test.go

### `func TestRender_Idempotent`

fresh structs, same content

### `func TestRender_MutableTablesUseOnConflict`

Each INSERT statement (text up to the next INSERT INTO) must carry its own ON CONFLICT.

### `func TestRender_CourseMetaDefaultsWhenEmpty`

is_free defaults true

### `func TestRender_PrunesRemovedTasksAndQuestions`

Tasks/questions removed from a document must be pruned on reseed, and
surviving tasks parked off their positions before the upsert, or a new task
landing on an old task's position violates UNIQUE(lab_id, position).

### `func TestRender_SectionGroupTitle`

A section's group_title comes from the first document seen for that
section (same first-wins rule already used for section_title), and is
NULL when no document sets section_group.

### `func TestRender_PrunesRemovedSectionsAndModules`

A section/module removed from the canonical markdown (merged lesson,
deleted quiz, etc.) must actually disappear from course_sections/
course_modules on reseed instead of lingering forever, and existing rows
must be parked off their positions before the per-course upserts run so a
new row landing on a stale row's position doesn't violate
UNIQUE(course_id/section_id, position).

### `func TestValidateSectionGroups_MismatchErrors`

section_group must agree across every document in the same (course,
section) — Render (like it already does for section_title) only takes the
first value it sees and silently ignores the rest, so a mismatch has to be
caught before rendering or an author's typo would silently detach a section
from its intended group.

### `func TestRender_LabModuleSatisfiesLabModuleHasLab`

A type='lab' module must carry lab_id in the same INSERT: baseline's
lab_module_has_lab CHECK ((type='lab') = (lab_id IS NOT NULL)) is not
deferrable, so a lab row without lab_id aborts the whole fixture.

### `func TestRender_WrappedInSingleTransaction`

A fixture must be one transaction: course_modules.lab_id is DEFERRABLE
INITIALLY DEFERRED and its module row precedes the lab_definitions row, so
autocommit runners (plain `psql < file`) would fail the FK at the first module.

### `func TestDollarQuote_ContentCannotCloseLiteral`

Bundle content is untrusted: a body holding the closing delimiter must stay
inside its literal instead of ending it and running the rest as SQL.

### `func TestRender_TenantNamespaceAdditive`

A tenant import must derive every id from (namespace, key), attribute rows
to the tenant, and emit neither the dev-student enrollment nor pruning.

The only delete is a removed quiz question nobody has answered yet.

### `func sqlLineStarts`

sqlLineStarts walks rendered SQL the way Postgres lexes it (single
quotes, dollar quotes, -- comments) and returns the first line of every
token run that starts a line outside a literal or comment.

### `func TestRender_HostileValuesNeverEscapeLiterals`

A bundle value must never break out of its literal or comment: with a
payload (line breaks, NUL, quotes, a dollar-quote closer) in every free-text
field, each line that Postgres would see as code still starts with an
expected statement keyword.

## json_shapes.go

### `type taskSnapshotJSON`

taskSnapshotJSON mirrors backend/internal/labs/models.go's TaskSnapshot —
the exact shape frozen into lab_task_versions.tasks JSONB at publish time.
solution_script is deliberately absent: it must never reach this shape.

### `type mcqOptionJSON`

mcqOptionJSON mirrors the "options" entries inside an mcq question's
question_versions.content (see backend/db/fixtures/k8s_02_questions_q1q2.sql).

### `type mcqContentJSON`

mcqContentJSON mirrors an mcq question's question_versions.content.

### `type codingTestCaseJSON`

codingTestCaseJSON mirrors a coding question's test_cases entries.

### `type codingContentJSON`

codingContentJSON mirrors a coding question's question_versions.content.
TimeLimitMs/MemoryLimitKb have no canonical-markdown source field (the
schema doesn't expose per-question overrides yet), so the renderer applies
the same fixed defaults the hand-written k8s fixtures used.

### `type subjectiveRubricCriterionJSON`

subjectiveRubricCriterionJSON mirrors one entry of a subjective question's
rubric.

### `type subjectiveContentJSON`

subjectiveContentJSON mirrors a subjective question's
question_versions.content. Canonical markdown has no word_limit/rubric
fields yet, so the renderer synthesizes a single-criterion rubric from the
question's Explanation and a fixed default word limit.

### `type knowledgeCheckSourceJSON`

knowledgeCheckSourceJSON mirrors the authoring shape inside a lesson's
```knowledge-check fenced block (see parseKnowledgeCheck in
render_lesson.go). Only id/type/correct are read out of it — prompt,
options, starter, and solution text stay in the lesson's raw markdown body
and are parsed client-side, exactly like the pre-existing sql-challenge
segment already does.

### `type knowledgeCheckEntryJSON`

knowledgeCheckEntryJSON mirrors one entry of course_modules.knowledge_check
— the server-side grading/gating key for one embedded question. Correct is
omitted for "sql" questions: there is no server-side SQL executor (see
backend/internal/assessment/executor.go's judge0LanguageIDs/pistonLanguages,
which have no "sql" entry either), so sql questions can't be verified
server-side and carry no answer key here.

## render.go

### `type sectionMeta`

sectionMeta accumulates a course section's identity the first time any
document in that section is seen, so it only needs to be inserted once.

optional; empty means ungrouped (course_sections.group_title NULL)

### `func Render`

Render renders every document (already loaded, validated, and sorted by
Load) into one idempotent SQL script: one INSERT/UPDATE block per course,
section, and module, using deterministic canonical.ID-derived UUIDs so
re-running Render on unchanged input produces byte-identical SQL, and
re-running it on edited input updates existing rows via ON CONFLICT ...
DO UPDATE rather than duplicating them.

One transaction per file: course_modules.lab_id is DEFERRABLE INITIALLY
DEFERRED and the module row is written before its lab_definitions row, so
a runner in autocommit mode (plain `psql < file`) fails the FK check at
the first module. Wrapping here makes every runner safe.

additive scripts run inside the caller's transaction

### `func renderCourse`

Comments never carry bundle values: a line break in one would end the
comment and run the rest of the value as SQL.

Collect and order sections.

This run's full generated id set for the course — everything the
pruning DELETEs at the end keep, and everything not in it gets removed.

Park every existing row for this course above the low target positions
this run is about to assign, so the upserts below never collide with a
stale row that's still present (it's only deleted at the very end,
after modules have been re-homed onto their live sections) — same fix
as render_lab.go's lab_task position parking.

Auto-enroll the seeded dev student in every generated course.

Prune sections/modules this course no longer authors — a merged or
removed lesson/lab/quiz must disappear on reseed, not linger forever
(upserts above never delete). Modules first: every surviving module
was just re-homed onto its live section by the upserts above, so by
the time stale sections are deleted next, no live module can still be
pointing at one.
A pruned module's own lab (lab_definitions.module_id has no cascade) goes
with it, but only when no learner session ever used it: a lab with
history keeps the delete failing loudly instead of erasing that history.
course_modules.lab_id is ON DELETE RESTRICT (checked immediately even
though DEFERRABLE), so the stale modules are un-linked from their lab first.

### `func titleCase`

titleCase turns a kebab-case slug ("fast-kubernetes") into a display title
("Fast Kubernetes"). Used only as a sensible default course title derived
from the slug the canonical markdown declares — this package has no
separate "course" document kind to source a title from.

## render_lab.go

### `const defaultMaxDuration, defaultMaxResets, labFileHeredocTag, ...`

minutes

### `func renderLab`

renderLab emits the linking course_modules(type='lab') row, then delegates
to renderLabRows for the rest. Mirrors the 4-step shape of
backend/db/fixtures/k8s_08_lab1.sql exactly, with canonical.ID-derived
UUIDs in place of the old ad-hoc hex ones.

must match renderLabRows' own derivation below

0. Linking course_modules row, already carrying lab_id/lab_is_required
   so lab_module_has_lab (migration 044_course_library.sql) holds for
   generated fixtures too. course_modules.lab_id is DEFERRABLE
   INITIALLY DEFERRED specifically for this: the lab_definitions row it
   points at doesn't exist until renderLabRows runs below, in the same
   generated script/transaction (see that migration's header comment).

### `func renderLabRows`

renderLabRows emits, in FK-safe order, everything a lab needs once its
linking course_modules row already exists: the lab_definitions row
(unpublished), the lab_tasks rows, the lab_task_versions snapshot, the
lab_task_version_items rows, and finally the publish UPDATE.

moduleID may belong to a course_modules row of ANY type — lab_definitions
has no type constraint on module_id — which is what lets a `kind: lesson`
doc attach a lab directly to its own notes module (see renderLesson) rather
than requiring a separate `kind: lab` module in the section.

Versioned (tenant) output cuts one immutable version per release; the
first-party path keeps its single in-place version 1 (baseline parity).

1. lab_definitions (unpublished; published_version_id set by the
   UPDATE at the end once lab_task_versions exists).

1b. Prune and park existing task rows before the upserts below. A task
    removed from the markdown would otherwise stay in the lab forever
    (upserts never delete), and because both tables are UNIQUE on
    position, a new task id landing on an old task's position would
    fail the whole script. Parking survivors at position+100000 lets
    the upserts reorder freely without transient unique violations.

Park live positions; prune stale rows only in first-party output
(lab_task_completions cascade from the items, so additive never deletes).

versioned items are insert-only: never touch a version sessions may pin

2. lab_tasks (live editable copy).

solution_script is intentionally never referenced above or
below — it must never reach lab_tasks, lab_task_versions, or
any other emitted row.

3. lab_task_versions — dev/seed-time convenience: this UPSERTs version 1
   in place on every regenerate rather than cutting a new version each
   time. That is safe ONLY because seed/dev databases have no in-flight
   student sessions at generate time; production content edits must
   still go through the real POST /instructor/labs/:id/publish endpoint,
   which correctly cuts a new immutable version per docs/labs.md.

a version is immutable once cut; sessions pin it

The version carries the runtime config sessions pin (image, scripts,
limits); lab_definitions keeps only the current copy.

The in-place version 1 mirrors the lab's config (the insert trigger
only fills it on first creation).

3b. lab_task_version_items — the rows sessions actually read.
    Repo.GetPublishedVersion selects from this table (the tasks JSONB
    above is legacy), and it returns ErrNotFound on zero rows, which
    404s every student-facing lab endpoint. A generated lab without
    these rows is invisible in the app even though it "loaded fine".

4. Publish. Guard matches k8s_08_lab1.sql exactly: only fires while
   published_version_id is still NULL (first generate). Once set, the
   id is stable across regenerates anyway (both are deterministic
   derivations of idKey), and the guard also means a real instructor
   publish that later points published_version_id at a genuinely newer
   version is never clobbered back to v1 by a subsequent
   release render.

activating a release points new sessions at its version

### `func buildSetupScript`

buildSetupScript prepends one heredoc write per spec.Files entry (so
multi-file starter projects exist in the container workdir at session
start) to the author's own setup_script.

Lab containers run with --cap-drop ALL and this script runs as the image
user (labuser), so files it writes are already labuser-owned; the explicit
chmod 666 / 777 keeps them editable even if a script runs as another user.
Every written file gets chmod 666 and every directory this script
creates gets chmod 777 — otherwise starter files are read-only to the
student in the terminal and the file-explorer PUT endpoint alike.

### `func heredocTag`

heredocTag returns labFileHeredocTag, extended with digits until no file
content has a line equal to it: a content line equal to the tag would end the
heredoc early and run the rest of the content as shell. Content that never
collides keeps the plain tag, so first-party output is unchanged.

### `func parentDirs`

parentDirs returns every directory prefix of a workdir-relative file path,
shallowest first ("a/b/c.py" -> ["a", "a/b"]), so buildSetupScript can
mkdir each level before the heredoc write and chmod it student-writable.

### `func notInClause`

notInClause renders " AND <col> NOT IN (...)" for a prune DELETE, or ""
when ids is empty (the DELETE then removes every row, which is correct:
the document now declares none).

## render_lesson.go

### `var KnowledgeCheckBlockPattern`

KnowledgeCheckBlockPattern matches a lesson's ```knowledge-check fenced
JSON blocks. A lesson may author more than one — e.g. one small check
placed after each ## concept heading, rather than a single block batching
every concept at the end — and every block found is merged into one
course_modules.knowledge_check array.

### `func parseKnowledgeCheck`

parseKnowledgeCheck extracts the server-side grading/gating key
(id/type/correct per question) out of every ```knowledge-check fenced
block in a lesson body, if any. Returns an empty (non-nil) slice when the
lesson has no such block, so the caller always emits a valid `[]` jsonb
literal rather than a bare/untyped empty array. Errors if two blocks in the
same lesson declare the same question id — a likely copy-paste mistake
when authoring one block per concept — since a duplicate id would grade
one question against the other's answer key.

### `func renderLesson`

renderLesson emits the course_modules row for a Lesson doc — type='notes'
unless the frontmatter's `type:` override names another allowed type (see
canonical.validLessonModuleTypeOverrides).

Learners reach a module's lab through course_modules.lab_id
(labs.Repo.GetLabByModuleID, migration 044) — without this link the
lab_definitions row above exists but the lesson can't launch it.
lab_id is DEFERRABLE INITIALLY DEFERRED, so ordering vs. the lab row
doesn't matter inside the generated transaction.

## render_practice.go

### `func renderPractice`

renderPractice emits a LeetCode-style practice module: the course_modules row
first (coding_problems references it), then its problems. A problem the
document no longer declares is retired, never deleted, in both render modes,
so submission history survives a republish.

## render_quiz.go

### `func renderQuiz`

renderQuiz emits, in FK-safe order: the linking course_modules(type=
'assessment') row is emitted LAST here because assessments.id must exist
first for course_modules.assessment_id to reference it (the reverse
dependency direction from lab's module-before-definition ordering) — so
this function emits assessments + questions + assessment_questions first,
then the linking module row.

Release output cuts one immutable question version per release (version
number = release seq) and repoints the live link at it; in-flight attempts
keep the version their answer rows pinned. First-party output keeps its
single in-place version 1 (baseline parity).

1. questions + question_versions, one pair per authored question.

a version is immutable once cut; attempts pin it

2. assessments.

3. assessment_questions links. Prune links to questions the document no
   longer declares first — upserts never delete, so a removed question
   would otherwise stay in the live quiz.

attempt_answers cascade from assessment_questions, so a removed question
leaves the live quiz only while no attempt has answer rows for it.
ponytail: a removed question that already has attempts stays in the live
quiz (ceiling: no retired flag on assessment_questions yet).

Kept removed questions and dropped ones change the sum: total_points
must equal what the live quiz now holds.

4. Linking course_modules row — inserted after assessments so its
   assessment_id FK target already exists.

## render_recipe_lab.go

### `func renderRecipeLabRows`

renderRecipeLabRows emits a recipe lab (docs/debug-labs.md Part 2 B5
"Platform course content"): the lab_definitions row UNPUBLISHED (lab type,
image and setup script come from the lab kind) and a platform lab_recipes row
pinned to the recipe's blocks. It emits no tasks, task version or publish:
CI verifies the recipe (a labset) and `coursegen blocks import` publishes the lab
through the same publish path instructors use, which creates the tasks and
the task version from the kind. The recipe row is an idempotent upsert; its
revision only moves when the spec actually changes.

must match renderLab's module link

Only first-party (un-namespaced) recipes are platform recipes; ingest rejects tenant ones.

## sql.go

### `func sqlString`

sqlString returns s as a single-quoted SQL string literal with embedded
single quotes doubled.

### `func sqlStringArray`

sqlStringArray returns items as a Postgres TEXT[] literal, e.g. ARRAY['a','b'].

a bare ARRAY[] has no type inside a multi-statement script

### `func sqlNullableString`

sqlNullableString returns "NULL" for an empty string, or a quoted literal
otherwise — for optional TEXT columns authored as an empty canonical field.

### `func sqlNullableInt`

sqlNullableInt renders 0 as NULL (the column's "use the default" value).

### `func dollarQuote`

dollarQuote wraps content in a Postgres dollar-quoted string literal,
avoiding single-quote escaping for long bodies (markdown, scripts, JSON).
The tag is extended with digits until neither "$tag$" nor a "$tag" suffix
(which would fuse with the closing delimiter) occurs in content: bundle
content is untrusted, and a body containing the closing delimiter would
otherwise end the literal early and run the rest as SQL. Content that never
collides keeps the plain tag, so first-party output is unchanged.

### `func sqlJSONB`

sqlJSONB marshals v to compact JSON and returns it as a dollar-quoted JSONB
literal (dollarQuote(...)::jsonb).

## render_quiz.go

### `func renderQuestionCategory`

The question bank groups by category, so every publish puts the quiz questions of a course under one category with its name. Only questions without a category are touched: an author who moved a question keeps that choice.
