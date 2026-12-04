# backend/internal/revisionplan

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) Generate`

Generate requests a fresh (or regenerated) revision plan for the
authenticated student's completed course.

### `func (Handler) GetMine`

GetMine returns the authenticated student's revision plan for a course, or
null if they haven't requested one yet.

### `func (Handler) GetSkill`

GetSkill downloads the learner's course data as a zipped Agent Skill for an AI assistant.

headers are sent; a truncated zip fails to open rather than half-working

## models.go

### `package`

Package revisionplan generates an AI-built, per-(user, course) revision
plan once a learner finishes a course: ranked weak topics with a concrete
recommendation for each, grounded in that learner's actual performance
signals in the course (their knowledge-check accuracy per lesson and their
own free-text lesson reflections — see internal/courses' lesson_reflections
and lesson_check_attempts tables) rather than a generic "review everything"
list. Generation is async, mirroring internal/roadmap's shell-then-job
pattern: a row is created with status "generating" immediately, a
background job (internal/jobs/handlers/llm.go, task
"revision_plan_generate") does the AI call, and the row flips to "ready" or
"failed".

### `type Topic`

Topic is one weak-area entry in a RevisionPlan, ranked by Priority
(1 = revisit first, 5 = lowest priority). ModuleID links back to the
specific lesson this topic came from when the AI could attribute it to
one; it is nil when the AI named a broader theme spanning multiple lessons,
or when the AI's claimed module_id didn't match a real module in the
course (see ParseTopics — a hallucinated id is dropped, never inserted).

### `type CourseSignals`

CourseSignals is the aggregated per-user, per-course performance data fed
into the AI prompt — the only data the generator is allowed to reason from.

### `type ModuleSignal`

ModuleSignal is one lesson's worth of signal. Only lessons with at least
one knowledge-check attempt or a written reflection are included (see
Repo.GatherSignals) — untouched lessons carry no signal worth reporting.

distinct knowledge-check questions attempted in this lesson

distinct questions answered correctly at least once

total incorrect attempts across this lesson (retries signal struggle even if eventually correct)

## prompt.go

### `func ParseTopics`

ParseTopics parses the AI's JSON response into validated Topic rows ready
for Repo.ReplaceTopics. A topic missing a title, reason, or recommendation
is dropped rather than stored half-formed; priority is clamped to the 1-5
range the DB enforces. validModuleIDs is the exact set of module ids given
to the model in the prompt (see BuildPrompt) — a claimed module_id outside
that set is a hallucination and is nulled out rather than trusted, since it
would otherwise fail the topics table's FK (or worse, silently point at an
unrelated module if IDs were ever reused).

### `func BuildPrompt`

BuildPrompt turns aggregated CourseSignals into the user prompt for
ai.RevisionPlanSystemPrompt. Every module_id handed to the model here is
echoed back into validModuleIDs by the caller (see
jobs/handlers/llm.go's handleRevisionPlanGenerate) so ParseTopics can
reject anything the model didn't actually see.

## repo.go

### `func (Repo) IsCourseComplete`

IsCourseComplete reports whether userID has completed every module in
courseID — the gate Service.Generate checks before allowing a plan to be
requested, since a revision plan only makes sense once there's a full
course of performance signal to reason about.

### `func (Repo) CreateOrResetShell`

CreateOrResetShell creates the (user, course) plan row, or — if a plan was
already requested before (e.g. a previous failed attempt, or the learner
wants a fresh read after revisiting weak lessons) — resets it back to
"generating" in place. Existing topics are left untouched until the new
generation's ReplaceTopics call arrives, so a fetch mid-regeneration still
shows the previous plan rather than a hole.

### `func (Repo) GetByID`

GetByID fetches a plan by id, with no user ownership check — used by the
background job handler, which only has the plan id (job.EntityID).

### `func (Repo) GetForUser`

GetForUser returns userID's plan for courseID (with topics attached, once
ready), or ErrNotFound if they've never requested one.

### `func (Repo) MarkFailed`

MarkFailed records why generation failed so the frontend can show the
learner a reason and a retry action.

### `func (Repo) ReplaceTopics`

ReplaceTopics deletes any existing topics for planID and inserts the given
ones, then flips the plan to "ready" — all in one transaction, so a reader
never sees a plan marked ready with a half-inserted topic list.

### `func (Repo) GatherSignals`

GatherSignals reads userID's actual performance data for courseID — every
notes-type lesson's knowledge-check accuracy plus their own reflection —
restricted to lessons that have at least one of those two signals. This is
the only data BuildPrompt is allowed to hand the AI.

## routes.go

### `func New`

New wires the revisionplan package: a self-serve "I finished this course,
build me a revision plan from my actual performance" flow. Generation runs
async through the shared job queue (handlers.HandlerLLM, task
"revision_plan_generate" — see jobs/handlers/llm.go), same as
internal/roadmap, so the AI call never holds an HTTP request open.

## service.go

### `var ErrCourseNotComplete`

jobs.HandlerLLM is the shared LLM-task handler name (see
internal/jobs/types.go); referenced via the jobs package rather than
internal/jobs/handlers because handlers depends on this package.

### `func (Service) Generate`

Generate creates (or resets) the revision plan shell for userID's courseID
and enqueues async AI generation. Rejects with ErrCourseNotComplete unless
every module in the course is already marked completed for this user — a
revision plan only makes sense once there's a full course of performance
signal to reason about, and this check is server-side so a client can't
request one early by racing the completion check.

### `func (Service) Get`

Get returns userID's revision plan for courseID, if one has been requested.

## skill.go

### `type SkillCourse`

SkillCourse is the course header of a revision skill: what it is and where the learner stands.

### `type SkillModule`

SkillModule is one lesson with the learner's completion and knowledge-check result.

### `type SkillAnnotation`

SkillAnnotation is one thing the learner wrote or logged against a lesson: note, reflection, highlight or mistake.

### `type SkillData`

SkillData is everything RenderSkill turns into one markdown file.

### `func (Repo) SkillData`

SkillData loads a learner's whole picture of one course. ErrNotFound when they are not enrolled.

### `func SkillFilename`

SkillFilename is the download name for a course's revision skill.

### `type SkillFile`

SkillFile is one file of the skill folder, path relative to the zip root.

### `func RenderSkill`

RenderSkill lays the learner's course data out as an Agent Skill folder: a short SKILL.md with the
coaching instructions and reference files the assistant opens on demand.

### `func compactBody`

compactBody trims lesson text and squeezes blank-line runs so the file costs fewer tokens.
