# backend/internal/contentpipeline/canonical

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## course_meta.go

### `type CourseMeta`

CourseMeta holds the course-level fields no canonical document carries —
there is no "course" document kind, so title/description/difficulty/tags/
pricing live in one course.yaml per course directory instead.

SchemaVersion and Slug are set only by bundle course.yaml files; legacy
canonical course.yaml files omit both.

beginner|intermediate|advanced|expert

pointer: nil (unset) defaults to true, distinct from an explicit false

pointer: nil (unset) defaults to false, distinct from an explicit true

EnforceSequential locks each module until every earlier required one is complete.

Aliases record renamed stable keys (from_key is the retired key, to_key
the entity that replaces it); read by release.Build, never by the generator.

### `type Alias`

Alias maps a retired stable_key to the entity that replaced it.

### `func ParseCourseMeta`

ParseCourseMeta strictly parses course.yaml bytes (unknown keys and invalid
difficulty fail).

a mistyped key (enforce_sequental) must fail, not silently drop

### `func (CourseMeta) checkText`

checkText rejects control characters in every course-level field.

## doc.go

### `package`

Package canonical is the schema authority for the canonical course model
(lessons, quizzes, labs, recipes, ids, validation) that content bundles
decode into. The bundle reader and the SQL generator depend on this
package, so it stays a leaf: no
imports of other backend domain packages, content-agnostic (no
Kubernetes-specific logic).

## ids.go

### `var Namespace`

Namespace seeds every deterministic ID this package generates. It is a
fixed constant (not uuid.New()) so that regenerating fixtures from the same
canonical markdown always produces byte-identical UUIDs — required for the
generator's idempotent ON CONFLICT DO UPDATE fixture output described in
the content-pipeline plan.

### `func ID`

ID derives a stable UUID for an entity from its canonical id_key. suffix
disambiguates rows derived from the same id_key — e.g. a lab's own row vs.
its section vs. one of its tasks — so unrelated entities never collide even
when they share an id_key prefix.

Suffixes used by downstream consumers (the generator):

	"course"                 - courses row
	"section"                - course_sections row
	"module"                 - course_modules row
	"lab"                    - lab_definitions row
	"task:"+task.IDKey       - lab_tasks row
	"version"                - lab_task_versions row
	"assessment"             - assessments row
	"question:"+q.IDKey      - questions row
	"qversion:"+q.IDKey      - question_versions row
	"aq:"+q.IDKey            - assessment_questions row

### `func LabBlockID`

Platform lab-block ids: a block shipped in the repo (content/lab-blocks,
synced by `coursegen blocks sync`) has a UUIDv5 identity derived from its key
(and version), so recipes authored in canonical markdown can reference block
versions by id before the blocks are ever loaded into a database. labauthor
uses the same functions when it emits the sync SQL.

LabBlockID is the lab_blocks.id of a platform block key.

### `func LabBlockVersionID`

LabBlockVersionID is the lab_block_versions.id of a platform block version.

### `func LabRecipeID`

LabRecipeID is the lab_recipes.id of a canonical lab document's platform recipe.

## parse.go

### `type Document`

Document is the discriminated union of a canonical course (a bundle folder decodes into it): exactly one of
Lesson, Quiz, or Lab is set, matching Kind.

source file path for error messages; empty for bundle documents

set iff Kind == KindLesson

set iff Kind == KindQuiz

set iff Kind == KindLab

### `func (Document) Common`

Common returns the shared metadata of whichever document kind d holds (the
zero Common for an unknown kind).

### `func SplitFrontmatter`

SplitFrontmatter finds the leading "---" delimiter pair and splits raw into
the YAML frontmatter between them and the markdown body after the second
delimiter, trimmed of at most one leading newline (a blank separator line
between the closing delimiter and the body is conventional but optional).

## problem_prompt.go

### `const maxPracticeProblems`

maxPracticeProblems bounds one practice module's problem list.

### `func SplitProblemPrompt`

SplitProblemPrompt splits a practice problem prompt into the title (its
leading bold line, without an "Easy:"-style prefix) and the description.
ok is false when either part is missing.

## recipe.go

### `type RecipeSpec`

RecipeSpec is a platform lab's recipe (the `recipe:` file a `kind: lab`
document points at): a composition of pinned lab blocks
(docs/debug-labs.md Part 2 B5 "Platform course content"). The generator
emits it as an unpublished lab_recipes row; CI (`coursegen blocks verify --artifact`)
verifies it and `coursegen blocks import` publishes it on deploy.

### `type RecipeBlock`

RecipeBlock pins one block: "key@version", optionally in a pool or chained
after another fault, with params.

### `func LoadRecipe`

LoadRecipe reads and strictly parses a recipe file.

### `func (RecipeSpec) validate`

validate checks the recipe's shape (block resolution against the block store
happens at build time, where the validator runs on the real manifests).

### `func (RecipeSpec) Spec`

Spec converts the recipe to the stored lab_recipes.spec, pinning each block
to its deterministic platform version id.

## text.go

### `func isLineBreakRune`

Bundle content is untrusted and ends up in rendered SQL and lab shell
scripts. Single-line fields (titles, keys, slugs, paths, ...) may hold no
control character at all, so a value can never break out of a line-oriented
context; multi-line bodies may hold tab, LF and CR but no other control
character (NUL included).

### `func checkLine`

checkLine returns an error when s holds any control character or Unicode
line separator.

### `func checkBody`

checkBody returns an error when s holds a control character other than tab,
LF or CR.

### `type textCheck`

textCheck accumulates the first violation per field.

## text_test.go

### `func TestValidate_RejectsControlCharacters`

Bundle text is untrusted: single-line fields take no control characters,
bodies take no control characters but tab/LF/CR, starter paths stay inert.

## types.go

### `type Kind`

Kind discriminates the three canonical markdown document types.

### `type Common`

Common holds the frontmatter fields shared by every document kind.

stable string key, seeds a UUIDv5 — never changes once authored

course slug, e.g. "fast-kubernetes"

section slug

optional; nests this section under a group heading with siblings sharing the same value

position within the section

upstream filenames this content was derived from — required for coverage auditing

### `type Lesson`

Lesson maps to course_modules(type='notes'); Body becomes content_body.
ModuleType optionally overrides the default 'notes' type — currently only
'system_design' is allowed, for lessons that pair a design question's
guidance markdown with the whiteboard practice board.
Lab is optional: when present, renderLesson emits this lesson's notes
module AND the full lab row-set (lab_definitions/lab_tasks/
lab_task_versions/lab_task_version_items), with lab_definitions.module_id
pointing at this lesson's own module id — a hands-on lesson with inline
[[lab-task:N]] markers instead of a separate lab module in the section.

markdown body — not part of frontmatter, set by the parser after splitting

### `type QuizOption`

QuizOption is one answer choice on an mcq Question.

### `type QuizTestCase`

QuizTestCase is one coding test case on a coding Question.

### `type Question`

Question question types mirror backend/internal/assessment's questions.type
column: "mcq" | "coding" | "subjective" (see assessment.QuestionTypeMCQ etc
in backend/internal/assessment/models.go). Fields are grouped per-type below;
a field left zero-valued for a type it doesn't apply to is expected — the
generator reads only the fields relevant to Type when building
question_versions.content.

mcq only: multiple correct answers allowed

mcq only

coding only

coding only, keyed by language

coding only

### `type Quiz`

Quiz maps to questions + question_versions + assessments + assessment_questions
+ course_modules(type='assessment').

Practice renders a LeetCode-style course_modules(type='coding') module
instead of an assessment: unlimited submissions, no timer.

### `type LabFile`

LabFile is a starter file written into the lab container's workdir before
the student's first session.

relative path inside the lab container's workdir

### `type Task`

Task is one gradable step of a Lab.

VerifyTimeoutSeconds raises the verification exec cap above the 10 s
default for a task whose verifier runs a real workflow (e.g. push and
wait for CI). 0 = default; max MaxVerifyTimeoutSeconds.

SolutionScript is parsed for the generator's optional self-test mode only
(spins a disposable container, runs solution scripts through the real
tasks, confirms every verification_script passes before committing). It
must NEVER be written to any generated SQL/DB row or any
student/proxy-facing output — mirrors docs/labs.md's rule that
solution_script is never exposed.

### `type LabSpec`

LabSpec is every lab field that isn't document identity (id_key/course/
section/title/position/... — those live on Common). Shared verbatim
between a standalone `kind: lab` doc (Lab, below) and a `kind: lesson`
doc's optional nested `lab:` block (Lesson.Lab) — a hands-on lesson
attaches a lab directly to its own notes module instead of adding a
separate lab module to the section.

must be one of terminal|code|playground|guided|sandbox

container port of the lab's running app; 0 = no live preview pane

WorkspaceLayout selects how the student workspace is arranged: "split"
(default, task panel + terminal side by side) or "console" (terminal
docked to a draggable bottom/right edge panel instead). Empty defers to
the generator's default ("split").

RunScript is the student-visible sample-test command for sandbox labs
(the Run button); empty = no Run button. Unlike solution_script it IS
written to the DB, but its content never reaches the client.

Recipe (optional) is a path, relative to the document, to a lab-block
recipe file. A lab with a recipe is composed and built by the lab-authoring
pipeline (docs/debug-labs.md Part 2): its lab type, environment, setup and
tasks come from the lab kind, so lab_type/environment/tasks/files/setup_script
must be omitted. The generator emits the lab unpublished plus a platform
recipe row; CI verifies it and `coursegen blocks import` publishes it.

decoded from the bundle lab's recipe.yaml

### `type Lab`

Lab maps to lab_definitions + lab_tasks + lab_task_versions + publish +
course_modules(type='lab').

## validate.go

### `const MaxVerifyTimeoutSeconds`

labTaskMarkerPattern matches a `[[lab-task:N]]` marker paragraph inside a
lesson body (see frontend/lib/courses/markdown.ts's identical regex) — the
inline anchor that renders a LessonLabTaskCard for task N (1-based) of the
lesson's attached lab.
MaxVerifyTimeoutSeconds caps Task.VerifyTimeoutSeconds. Must equal
labs.MaxVerifyTimeoutSeconds (asserted in labs tests).

### `var validLabTypes, validWorkspaceLayouts, validQuestionTypes, ...`

Allowed enum values, mirrored from the real DB CHECK constraints
(backend/db/migrations/008_labs_core.sql lab_definitions.lab_type,
backend/internal/assessment/models.go QuestionType*) so this leaf package
never imports the domain packages that own those constraints.

validWorkspaceLayouts mirrors lab_definitions_workspace_layout_check
(backend/db/migrations/001_baseline.sql). Empty is also accepted here —
the generator defaults it to "split".

validLessonModuleTypeOverrides mirrors course_modules_type_check
(backend/db/migrations/011_system_design.sql) minus 'notes', which is
the Lesson default and never needs to be stated explicitly.

### `func (Common) context`

context identifies a document for error messages: prefer id_key (stable,
always intended to be present) and fall back to title so a document
missing id_key still produces a locatable error instead of an empty label.

### `func (Lesson) Validate`

Validate checks Lesson against the canonical schema rules. It returns a
joined error (errors.Join) covering every violation found, not just the
first, since this runs as a batch audit over dozens of authored files.

A lab attached to a lesson is reached via its first [[lab-task:N]]
marker's Launch-Lab hero (frontend/components/courses/module-notes.tsx
only renders it at the first marker's position) — a lab with tasks
but no marker in the body is silently unreachable in the app.

### `func (Quiz) Validate`

Validate checks Quiz against the canonical schema rules, including every
question's type-specific requirements. Returns a joined error covering
every violation found.

### `func (LabSpec) validate`

validate checks a LabSpec against the canonical schema rules, including the
publish-time invariants mirrored from docs/labs.md's "Required lab blocks
section unlock" rule (a required lab must have at least one non-optional
task, or it could never be completed). ctx identifies the owning document
(a standalone lab doc, or a lesson doc's attached lab) in error messages.
Returns the individual errors found — callers join them.

playground and sandbox labs may have zero tasks — free exploration; a
sandbox with tasks is graded via batch Submit instead of per-task Check.

### `var labFilePathRE`

labFilePathRE keeps a starter-file path inert in the unquoted shell lines
buildSetupScript writes: plain segments only, no spaces or metacharacters.

### `func (LabSpec) checkText`

checkText applies the control-character rules to every free-text field of
the lab and the shell-safety rule to starter-file paths.

### `func (Lab) Validate`

Validate checks Lab against the canonical schema rules. Returns a joined
error covering every violation found.

### `func (Document) Validate`

Validate dispatches to the concrete document's Validate method based on
Kind.
