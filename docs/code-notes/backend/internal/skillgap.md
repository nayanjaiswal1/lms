# backend/internal/skillgap

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `var defaultRecommendations`

defaultRecommendations is the static advice every report carries.
ponytail: model-generated recommendations (quota-metered) are a follow-up;
the gap report itself never depends on the AI.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts GET /api/me/skill-gap, gated on practice.use like the
other learner-progress reads. The caller applies RequireAuth first.

### `func (Handler) Get`

Get handles GET /api/me/skill-gap?goal=web_development. An unknown goal
yields an empty report, not an error.

### `func gapItem`

gapItem compares a target with the learner's evidence; ok is false when the
target is already met (gap <= 0).

### `func sortItems`

sortItems orders by gap descending, then skill name.

## level.go

### `package`

Package skillgap reports, per skill, how far a learner's demonstrated level
(from graded quiz/coding answers) is from the target level for a goal.

### `type Level`

Level is 1 (beginner) to 4 (expert); the same scale as skill_targets.target_level.

### `const MinEvidence`

MinEvidence is the graded-answer count below which a level is not trusted.

### `func LevelFromPct`

LevelFromPct converts a 0-100 correctness percentage to a Level
(>=85 expert, >=70 advanced, >=50 intermediate, else beginner).

### `const ConfidenceNone, ConfidenceLow, ConfidenceOK`

Confidence labels how much evidence backs a current level.

no graded answers for the skill

fewer than MinEvidence answers; treated as beginner

### `func Assess`

Assess returns the current level and confidence for correct/total graded answers.

## repo.go

### `func (Repo) Targets`

Targets returns the goal's targets: the org's own if it defined any for the
goal, else the platform defaults (org_id IS NULL).

### `func (Repo) Evidence`

Evidence counts the user's graded answers per skill, matching question tags
case-insensitively. Coding answers are graded into attempt_answers.is_correct
too, so one source covers quizzes and coding without double counting.

### `type Resource`

Resource is a course or practice problem that targets a skill.

"course" or "problem"

course id, or the published assessment id holding the problem

### `func (Repo) Resources`

Resources lists, within the caller's org: published courses tagged with the
skill that the user has not completed, then active coding problems tagged
with it at the target difficulty that sit in a published assessment.

### `func difficultyFor`

difficultyFor picks practice one notch below an expert target (expert is
built on advanced practice), else the target level itself.

## repo_db_test.go

### `func TestReportScopingAndOverride`

An org's own targets replace the seeded defaults for that goal only;
evidence is the caller's own graded answers matched on tags case-insensitively;
resources stay in the caller's org and skip completed courses.

Default targets apply to an org with none; an org override replaces them.

Evidence: 3 of 4 correct on a "Go"-tagged question for me; other user's answer ignored.

Resources: the advanced "Go" problem in a published assessment is offered
to orgA only; a completed course is skipped, an open one listed.
