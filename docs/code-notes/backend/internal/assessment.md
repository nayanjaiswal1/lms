# backend/internal/assessment

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## attempt_answer_key_db_test.go

### `func answerKeyFixture`

answerKeyFixture seeds an MCQ assessment (show_results on) and one attempt
of a learner in the given status, with the answer rows CreateAttempt seeds.

### `func TestQuizFetchBeforeSubmitHasNoAnswerKey`

Fetching the quiz to take it exposes no correct flag and no explanation.

### `func TestAttemptResultReviewOnlyAfterSubmit`

The result endpoint of an attempt still being taken must not hand out the
review (correct answers + explanations); once submitted it does.

## eval_bridge.go

### `type EvalQuestionRow`

EvalQuestionRow is the exported alias for evalQuestionRow.
It is used by the jobs/handlers package to call EvalQuestion without
duplicating the type definition.

### `type CandidateContext`

CandidateContext is the exported alias for candidateContext.
It is used by the jobs/handlers package to call EvalQuestion without
duplicating the type definition.

### `func EvalQuestion`

EvalQuestion is the exported wrapper around the package-private evalQuestion.
It evaluates a single subjective question via the LLM, applies injection
defences, and returns a fully populated EvaluationResult.

### `func EvalOverall`

EvalOverall is the exported wrapper around the package-private evalOverall.
It calls the LLM for a holistic interview readiness summary after all
per-question evaluations are complete.

### `func BuildSkillScores`

BuildSkillScores derives per-skill composite averages from per-question results
for O(1) trend queries. Called by the jobs/handlers package after all per-question
evaluations are complete.

## evaluator.go

### `type candidateContext`

candidateContext holds the non-PII profile data sent to the LLM.

### `type evalQuestionRow`

evalQuestionRow is the minimal shape loaded for each subjective question before evaluation.

### `type llmQuestionResponse`

llmQuestionResponse mirrors the per-question JSON schema returned by the LLM.

ignored — recomputed

### `type llmOverallResponse`

llmOverallResponse mirrors the overall JSON schema returned by the LLM.

### `func computeComposite`

computeComposite derives a composite score from the 7 dimensions with equal weights.
The LLM's self-reported composite is never trusted.

### `func clampScore`

clampScore enforces [0, 100].

### `func clampAll`

clampAll clamps every dimension in a response to [0, 100].

### `func applyInjectionPenalty`

applyInjectionPenalty caps all scores at 60 when injection was detected and
every score is suspiciously high (≥ 95), indicating a successful manipulation.

### `func validateEvalResponse`

validateEvalResponse checks that required qualitative fields are non-empty
and that at least one score dimension is > 0 (detecting a null/zero response).

### `func BuildQuestionPrompt`

BuildQuestionPrompt constructs the user prompt for a single subjective question.

### `func BuildOverallPrompt`

BuildOverallPrompt constructs the user prompt for the holistic summary call.

### `type EvaluationResult`

EvaluationResult holds the parsed, validated, server-recomputed scores for one question.

### `func evalQuestion`

evalQuestion calls the LLM for a single subjective question, validates the response,
and applies the injection defence layers. Retries once on invalid JSON.

Retry once on malformed JSON.

Layer 3: clamp, recompute composite, injection penalty.

Ensure non-nil slices for consistent DB writes.

### `func evalOverall`

evalOverall calls the LLM for the holistic summary after all per-question evals.

## executor.go

### `const maxStdoutBytes, maxStderrBytes`

maxStdoutBytes and maxStderrBytes cap the amount of output stored per test
case to prevent oversized payloads from filling the DB or response body.

### `type CaseResult`

─── Executor contract ───────────────────────────────────────────────────────

CaseResult is the outcome of running one test case.

omitted for hidden cases by the caller

accepted | wrong_answer | runtime_error | compile_error | tle

### `type RunResult`

RunResult aggregates a full execution across all test cases.

passed | failed | error

### `type CodeExecutor`

CodeExecutor runs a source submission against a set of test cases and reports
per-case pass/fail. Implementations must be safe for concurrent use.

Available reports whether the executor is wired to a backing engine.

### `func NewExecutor`

NewExecutor selects the executor implementation from configuration.
Piston takes priority when PISTON_URL is set; Judge0 is used when only
JUDGE0_URL is set. When neither is configured, coding grading is deferred
to manual instructor review — MCQ grading is unaffected.

### `type unavailableExecutor`

─── Unavailable executor ────────────────────────────────────────────────────

### `var judge0LanguageIDs`

─── Judge0 executor ─────────────────────────────────────────────────────────

judge0LanguageIDs maps MindForge language keys to Judge0 CE language IDs.
These are stable IDs in the Judge0 community edition image.

### `func (judge0Executor) Run`

Run executes the submission once per test case (wait=true) and tallies the
weighted pass count. A compile error short-circuits the whole run.

Judge0 compile error (status 6) aborts the whole submission.

3 = Accepted (stdout matches expected_output)

### `func cpuLimitSeconds`

─── helpers ─────────────────────────────────────────────────────────────────

### `func RunDeadline`

RunDeadline derives a context deadline from the executor's per-run budget so a
hung engine cannot block an HTTP handler indefinitely.

### `var pistonLanguages`

─── Piston executor ─────────────────────────────────────────────────────────

pistonLanguages maps MindForge language keys to Piston runtime names.
Piston uses language name + version "*" to select the latest installed runtime.

### `type pistonRunOutput`

Piston's own classification, e.g. "TO" (time limit), "RE", "SG", "OL"; empty on success.

### `func (pistonExecutor) Run`

A non-zero compile exit code means compile error.

A timeout also arrives as a SIGKILL with no exit code, so it is checked first.

Piston does not expose per-run timing

## executor_piston_test.go

### `func TestPistonStatusMapping`

The bodies are what Piston returns: a timeout and a crash both fail without a clean exit,
and only its status field tells them apart.

## executor_sandbox.go

### `type SandboxRuntime`

SandboxRuntime is the subset of labs.ContainerRuntime this package needs to
grade a submission by actually running it. Defined locally rather than
importing internal/labs: neither package imports the other today, and this
interface is narrow enough that *labs.DockerContainerService (and the
Kubernetes runtime behind the same labs.ContainerRuntime interface) already
satisfy it structurally with no wrapper needed.
Grading images are plain language runtimes with no background services to
come up, so unlike a lab sandbox there is nothing to wait for between Start
and the first Exec — which is why this interface needs neither
labs.ContainerRuntime's readiness probe nor its setup step.

### `type sandboxExecutor`

sandboxExecutor grades a submission by running it for real inside an
ephemeral Docker (or Kubernetes) container, instead of the stdio
Piston/Judge0 diff path. Selected per-question via CodingContent.Runtime —
see Service.executorFor.

### `func NewSandboxExecutor`

NewSandboxExecutor wraps a container runtime as a CodeExecutor. rt may be
nil (e.g. no Docker/K8s available in this deploy) — Available() reports
false and grading falls back to "pending manual review", same as an
unconfigured Piston/Judge0 executor.

### `const sandboxResultPath`

sandboxResultPath is the fixed path a question's VerifyCommand must write
its JUnit XML report to, e.g.
"pytest --junitxml=/tmp/mindforge-grade-result.xml -q test_app.py" or
"vitest run --reporter=junit --outputFile=/tmp/mindforge-grade-result.xml".

### `func (sandboxExecutor) Run`

Run starts a fresh container from content.SandboxImage, writes the
candidate's submission plus every server-only verification file into it,
runs VerifyCommand once, and parses the JUnit XML it produces into
per-test-case results. lang is accepted to satisfy the CodeExecutor
interface but sandbox grading is language-agnostic — the image and
VerifyCommand already encode the runtime.

container start/write overhead on top of the verify budget

Container teardown must not be cut short by the grading deadline.

### `func (sandboxExecutor) writeFile`

writeFile injects body into the container at filePath. Candidate source and
test fixtures can contain arbitrary shell metacharacters, quotes, and
backticks, so the content is base64-encoded on the Go side and decoded
inside the container rather than interpolated into a shell heredoc.

### `func shellQuote`

shellQuote wraps s in single quotes for safe use inside a `bash -c` script,
escaping any single quotes in s itself. Mirrors the escaping already done in
labs.DockerContainerService.Exec/Start for setup scripts.

### `type junitTestsuites`

─── JUnit XML parsing ────────────────────────────────────────────────────────

A bare <testsuite> root (no wrapping <testsuites>) is also valid JUnit —
unmarshaled into the same struct via junitTestcases below when Suites is empty.

### `func parseJUnit`

parseJUnit maps a JUnit XML report (as emitted by `pytest --junitxml` or
`vitest run --reporter=junit`) into a RunResult, matching each <testcase
name="..."> to the TestCase whose ID equals that name so Hidden/Weight carry
over. Test cases present in expected but missing from the report (e.g. a
crash before pytest could collect them) are recorded as failed rather than
silently dropped, so a candidate can't score points by crashing the harness.

## executor_sandbox_test.go

### `func TestParseJUnit_VitestBareTestsuiteRoot`

vitest's junit reporter emits a bare <testsuite> root (no wrapping
<testsuites>) when there is only one suite — the parser must handle both.

### `func TestParseJUnit_MissingTestFailsClosed`

A test the question expects but the report never mentions (e.g. the
candidate's code crashed before pytest could even collect it) must be
recorded as failed, not silently dropped from scoring.

## grading.go

### `type mcqAnswer`

mcqAnswer is the student's MCQ selection payload.

### `type codingAnswer`

codingAnswer is the student's coding submission payload.

### `func GradeMCQ`

GradeMCQ exports gradeMCQ for other domains that grade the same MCQContent/
answer wire format (e.g. internal/certificates' final-test attempts) —
reuse the scoring rules here instead of re-implementing them.

### `func GradeCoding`

GradeCoding exports gradeCoding for the same cross-domain reuse as GradeMCQ.

### `func gradeMCQ`

gradeMCQ scores a single MCQ answer against its version content.

Single-select: full points only if the one correct option is the sole selection.
Multi-select:  proportional credit = (correctChosen − incorrectChosen) / totalCorrect,

	clamped to [0,1], so guessing every option cannot pass.

misconfigured question grades as zero, never panics

### `func gradeCoding`

gradeCoding runs the submission through the executor resolved for this
question's content (see Service.executorFor — stdio Piston/Judge0 by
default, or the Docker sandbox executor when content.Runtime == "sandbox")
and scores by weighted test-case pass ratio. When the resolved executor is
unavailable it returns ungraded so the caller can leave the answer pending
for manual review.

## grading_queue.go

### `const defaultGradingQueueLimit, maxGradingQueueLimit`

Attempts have no dedicated "pending manual grading" status. The truthful
equivalent is a submitted (or eval_failed) attempt that still has at least
one answer no grader has scored (attempt_answers.evaluated_at IS NULL):
coding answers whose executor was unavailable, and subjective answers
whose AI evaluation failed. A staff score override sets evaluated_at, so
the attempt leaves the queue once every answer is scored. Attempts in
'evaluating' are excluded — the AI evaluator still owns them.

### `type GradingQueueItem`

GradingQueueItem is one attempt awaiting a staff grade.

### `func (Repo) GradingQueue`

GradingQueue returns the oldest-first top `limit` attempts in orgID that
still have ungraded answers, plus the total count. When groupIDs is non-nil
the queue is limited to attempts by students of those groups (the
mentor scope); an empty non-nil slice yields nothing.

### `func (Handler) GetGradingQueue`

GetGradingQueue returns the caller's attempts awaiting a staff grade.
Callers without groups.manage see only attempts by students of
groups they mentor (same scope as the other results routes).

	GET /api/assessments/grading-queue?limit=10

## grading_queue_db_test.go

### `func TestGradingQueue_Scoping`

The grading queue holds submitted/eval_failed attempts with an answer no
grader has scored; an unscoped caller sees the whole org's, a mentor only
attempts by students of groups they mentor.

attempt seeds a learner in groupID with one attempt in status whose
single answer is graded or not.

fully graded: not pending

evaluated: not pending

AI still owns it

### `func TestReviewQueue_Scoping`

The interview review queue (review_required evaluations) follows the same
mentor scope: unscoped sees the org, a mentor only their groups' students.

## grading_test.go

### `func rawJSON`

rawJSON marshals static test fixtures where an error is not possible.

### `func TestGradeMCQ`

nil → no answer submitted

Two options on a single-select question must not award credit.

1 of 2 correct, 0 wrong → ratio 0.5, not fully correct.

2 correct + 1 wrong → (2-1)/2 = 0.5.

Explicit empty slice (not nil raw message) must score 0 without panicking.

2 correct + 2 wrong → ratio 0, clamped, never negative.

### `func TestGradeCoding_EmptyTestCases`

A coding question with no test cases must return 0 points without panicking.

### `type fakeExecutor`

fakeExecutor returns a fixed run result for coding-grade tests.

### `func always`

always adapts a fixed CodeExecutor to gradeCoding's resolve signature —
production code resolves per-question via Service.executorFor, but these
unit tests always want the one fakeExecutor regardless of content.Runtime.

### `func TestGradeCoding_WeightedPass`

t1 (w1) passes, t2 (w3) fails → 1/4 of points.

1/4 * 8

## group_e2e_test.go

### `func seedOrg`

seedOrg inserts a minimal organization into pool.

### `func seedGroupOrg`

seedGroupOrg returns a repo on a fresh isolated database plus one org in it.

### `func seedUser`

seedUser inserts a minimal user row (users are only tied to an org through
org_members / group_members).

### `func seedGroup`

seedGroup inserts a group (optionally under parentID) directly.

### `func TestAssignGroupCourse_EnrollsSubtreeStudents`

Assigning a course to a group enrolls the students of its whole subtree in
the same call (not mentors), and a student who joins a child later through
an accepted invitation is enrolled too.

Progress and analytics of the parent cover the subtree's students and the course.

Accepting an invitation into the section enrolls via the ancestor's course.

## handler.go

### `type Handler`

Handler exposes the assessment domain over HTTP. It owns the service and repo.

authzSvc is set by RegisterRoutes; it flushes cached permission sets
when a group invitation creates an org membership.

### `func NewHandler`

NewHandler builds the assessment HTTP handler and its dependency graph.
coursesSvc completes the course module wrapping a passed assessment (if any) —
see courses.Service.CompleteModuleForAssessment. groupsSvc scopes mentors to
their groups.

### `var domainErrors`

─── shared helpers ──────────────────────────────────────────────────────────

### `var writeDomainError`

writeDomainError maps domain/service errors to HTTP responses.

### `func slugify`

slugify produces a URL-safe slug and appends a short random suffix to avoid
per-org collisions on similar titles.

### `func contains`

chiURLParam reads a path parameter; thin wrapper kept for call-site brevity.

### `type categoryRequest`

─── Categories ──────────────────────────────────────────────────────────────

### `func (Handler) ListQuestionUsage`

ListQuestionUsage returns every (question, assessment) pin in the org, so the
question bank UI can group questions by the test/course they're actually
used in.

### `type questionRequest`

─── Questions ───────────────────────────────────────────────────────────────

### `func (questionRequest) validate`

validate checks the question request and normalises gradable content. For MCQ
it assigns option IDs and requires at least one correct answer; for coding it
requires at least one test case and assigns case IDs.

### `func (Handler) UpdateQuestion`

Type cannot change after creation; load existing to fix it for validation.

## handler_analytics.go

### `func (Handler) AssessmentAnalytics`

AssessmentAnalytics returns aggregate performance for one assessment (staff).

### `func (Handler) ListAssessmentAttempts`

ListAssessmentAttempts returns the staff result table for an assessment.

### `func (Handler) AttemptProctoringLog`

AttemptProctoringLog returns the full anti-cheat event log for an attempt
(staff review). Scoped to the caller's org via the attempt's assessment.

Joined in for the staff-side breadcrumb ("Assessments / {title} /
Proctoring") — Attempt itself carries only assessment_id, not a title.

### `func (Handler) MyAnalytics`

MyAnalytics returns the authenticated learner's personal performance summary.

### `func (Handler) OrgAnalytics`

OrgAnalytics returns the organisation-wide assessment overview (staff).

## handler_assessment.go

### `type assessmentRequest`

─── Assessment CRUD ─────────────────────────────────────────────────────────

### `func (assessmentRequest) proctoringConfig`

proctoringOrDefault overlays the request's proctoring onto the safe default.

### `func generateShortCode`

generateShortCode returns a 10-char URL-safe alphanumeric code.

### `func (Handler) UpdateAssessment`

An assessment moved into hiring scope after creation needs a public
short_code too — CreateAssessment only generates one at creation time.
The repo only applies this candidate when the row doesn't already have
one (see UpdateAssessment's COALESCE), so it's a no-op otherwise.

### `func (Handler) GetAssessment`

GetAssessment returns the full staff view including answer keys (server side).

### `func (Handler) AutoSelectAssessmentQuestions`

AutoSelectAssessmentQuestions lets a hiring admin bulk-attach a random pool
of questions matching a category/difficulty/tag filter instead of adding
them one at a time via AddAssessmentQuestion — e.g. "3 intermediate React
questions" or "2 DSA questions from the Algorithms category".

### `func (Handler) SetAssessmentStatus`

SetAssessmentStatus handles POST /api/assessments/{assessmentID}/status —
every lifecycle transition, publishing included (Service.SetStatus).
Returns the updated assessment.

### `type assignmentRequest`

─── Assignments ─────────────────────────────────────────────────────────────

## handler_attempt.go

### `func (Handler) ListMyAssessments`

─── Student: assigned list ──────────────────────────────────────────────────

ListMyAssessments returns assessments assigned to the authenticated student
with their attempt progress.

### `type attemptPayload`

attemptPayload is the response shape for starting or resuming an attempt.
SessionToken is returned once here and must be echoed back on every
mutating call (save answer, run code, record event, submit) — it proves
this device is the attempt's current active session. Opening the attempt
again (another tab, another device) rotates it and supersedes this one.

### `func (Handler) StartAttempt`

StartAttempt creates or resumes the student's attempt and returns the
sanitized question set plus proctoring policy.

### `func (Handler) ResumeAttempt`

ResumeAttempt returns the current state of an owned in-flight attempt.

### `func (Handler) SaveAnswer`

SaveAnswer stores a draft answer mid-attempt. For subjective questions the
client sends transcript; for MCQ/coding it sends the answer JSON payload.

### `func (Handler) SubmitAttempt`

SubmitAttempt grades and finalizes the attempt. Returns 202 when the attempt
contains subjective questions that require AI evaluation.

Sync graded path (MCQ/coding): award XP, complete the embedding module.

### `func (Handler) OverrideAnswerScore`

OverrideAnswerScore lets staff manually adjust one auto-graded answer's
score during hiring-assessment review — e.g. a sandbox-graded FastAPI/React
submission passed its tests but a reviewer wants to dock points for code
quality, or a borderline failure deserves partial credit. Recomputes the
attempt's aggregate score/percentage/passed from the answers table.

### `func (Handler) awardAttemptXP`

awardAttemptXP awards XP for a synchronously graded passed attempt, stores the
reward result in the DB, and returns the attempt with RewardResult populated.
All errors are logged and swallowed — reward failures must not break the response.

Perfect score bonus: additional XP + badge check.

Streak update — every passed quiz counts as a learning activity.

### `func (Handler) completeEmbeddingModule`

completeEmbeddingModule marks the course module wrapping this assessment
(if any) completed once the attempt has passed. Non-fatal: a course-module
linkage failure must not break the attempt response the student is waiting on.

### `func (Handler) enqueueEval`

enqueueEval enqueues an eval.subjective job via the Job Management System.
Errors are logged but not returned — the attempt is already saved and can be
retried manually or via the admin jobs UI.

Load the attempt to get orgID for quota enforcement and tenant isolation.

non-fatal: attempt is saved, eval will be retried manually

### `func (Handler) RunCode`

RunCode executes the student's current code against the coding question's
sample (non-hidden) test cases for pre-submit feedback. It never touches
grading — final scoring only happens in SubmitAttempt.

### `func (Handler) RecordEvent`

RecordEvent ingests a proctoring signal. If a hard cap is breached and
auto-submit is on, the attempt is force-submitted and the response signals it.

### `func attemptReviewable`

attemptReviewable reports whether an attempt has ended, so its correct
answers may be shown. An allowlist: a status added later stays hidden.

### `func (Handler) GetAttemptResult`

GetAttemptResult returns the graded result for an owned attempt. Per-question
review (correct answers, explanations) is included only when the assessment
permits showing results.

The review carries correct answers and explanations, so it exists only
once the attempt is over; an open attempt has its answer rows seeded.

## handler_dashboard.go

### `func (Handler) GetGroupAnalytics`

GetGroupAnalytics returns the full teacher-dashboard payload for one
group: class health, roster, chapter mastery heatmap, weakest/strongest
chapter ranking, an estimated blockers breakdown, and the
progress-vs-engagement scatter.

## handler_group.go

### `func (Handler) AcceptInvitation`

A check made while the user was not yet a member may have cached an
empty permission set for this org.

## handler_import.go

### `func (Handler) HandleImportParse`

10MB

HandleImportParse handles POST /api/groups/{groupID}/import/parse — a
multipart Excel upload. Parses and validates only; nothing is persisted.

### `func (Handler) HandleImportValidate`

HandleImportValidate handles POST /api/groups/{groupID}/import/validate —
re-runs validation/status-detection on admin-edited rows (JSON body).

### `type groupImportConfirmRequest`

groupImportConfirmRequest is the body for POST /import/confirm.

### `func (Handler) HandleImportConfirm`

HandleImportConfirm handles POST /api/groups/{groupID}/import/confirm.
Assigns the group-level courses/mentors synchronously, queues the reviewed
rows as pending import work, and enqueues the background job that creates
invitations / adds existing members.

### `func (Handler) HandleImportReport`

HandleImportReport handles GET /api/groups/{groupID}/import/report.

## handler_interview.go

### `func (Handler) HandleGetEvaluationStatus`

HandleGetEvaluationStatus is a lightweight poll endpoint. The client calls
this every few seconds after a 202 response from SubmitAttempt until
has_result is true, then fetches the full evaluation.

### `func (Handler) HandleGetEvaluation`

HandleGetEvaluation returns the complete AI evaluation for an owned attempt.
Only available once status is 'evaluated'.

### `func (Handler) HandleCompareEvaluations`

HandleCompareEvaluations returns two evaluations side-by-side for the owner.
Used by the frontend attempt comparison view.

### `func (Handler) HandleStudentProgress`

HandleStudentProgress returns the student's readiness trend and skill
breakdown for the interview progress dashboard.

### `func (Handler) HandleSkillTrends`

HandleSkillTrends returns the rolling average and latest score per skill for
the authenticated student.

### `func (Handler) HandleReviewQueue`

HandleReviewQueue returns the paginated list of flagged attempts for staff
(assessments.view_results). Callers without groups.manage see
only attempts by students of groups they mentor.

## handler_offline_tests.go

### `func (Handler) CreateOfflineTestScores`

CreateOfflineTestScores handles the "Enter Scores" submission — a test
name, date, max score, and one score per student.

YYYY-MM-DD

### `func (Handler) CreateTestTemplate`

CreateTestTemplate handles saving a reusable offline-test name + default
max score for the org's "use existing template" dropdown.

### `func (Handler) ListTestTemplates`

ListTestTemplates returns every reusable offline-test template for the org.

### `func (Handler) ListOfflineTests`

ListOfflineTests returns every classroom test entered for this group.

### `func (Handler) GetOfflineTest`

GetOfflineTest returns one test's metadata and every student's score.

### `func (Handler) UpdateOfflineTestScore`

UpdateOfflineTestScore edits a single student's score within a test.

## handler_public.go

### `type publicTestInfo`

─── Public hiring assessment handlers (no auth required) ────────────────────

### `func (Handler) GetPublicTest`

GetPublicTest returns metadata for a published hiring assessment.
GET /api/p/{code}

### `const maxPublicStartBytes, maxPublicSubmitBytes, maxPublicNameLen, ...`

publicSubmitGrace absorbs network latency and clock skew between the
candidate's last click and the server deadline.

publicTokenTTLAfterEnd is how long after the attempt's time limit the
token still opens the result page.

### `func attemptToken`

attemptToken reads the candidate token from the X-Attempt-Token header. The
legacy URL-path form is still accepted for one release and logged.

### `func tokenExpired`

tokenExpired reports whether the attempt token has outlived started_at +
duration + 24h.

### `func (Handler) StartPublicAttempt`

StartPublicAttempt creates a candidate session and returns questions.
POST /api/p/{code}/start

### `func (Handler) SubmitPublicAttempt`

SubmitPublicAttempt grades the answers and marks the session complete.
POST /api/p/{code}/submit with X-Attempt-Token

The token must belong to this test (it is otherwise valid for any code),
and the server enforces the time limit the client only displays.

### `func (Handler) GetPublicResult`

GetPublicResult returns a submitted candidate session, scored only when the
test shows results.
GET /api/p/{code}/result with X-Attempt-Token

### `func publicResultBody`

publicResultBody is what a candidate may see of a submitted attempt. The
score and verdict are omitted entirely unless the test shows results.

### `func validatePublicCandidate`

validatePublicCandidate bounds and checks the candidate's self-reported
identity before it is stored as PII.

### `func (Handler) OverridePublicCandidateScore`

OverridePublicCandidateScore lets staff manually adjust a hiring candidate's
total score — e.g. spot-checking a sandbox-graded FastAPI/React submission's
code quality on top of its pass/fail result. PATCH /api/assessments/{assessmentID}/candidates/{candidateID}/override

### `func (Handler) GetPublicCandidates`

GetPublicCandidates pages the candidate attempts of a hiring assessment (staff).
GET /api/assessments/{assessmentID}/candidates

Verify org ownership.

## ids.go

### `func newID`

newID returns a 32-char random hex identifier. Used for client-side stable IDs
on MCQ options and coding test cases (DB primary keys use gen_random_uuid()).

crypto/rand failure is not recoverable at request scope; surface a
constant marker rather than panicking the handler goroutine.

### `func shortID`

shortID returns an 8-char random suffix for slug disambiguation.

## import_excel.go

### `var fixedImportHeaders`

fixedImportHeaders are the recognized column headers (case-insensitive);
any other header becomes an other_fields key on MemberDetailRow.

### `func ParseStudentExcel`

ParseStudentExcel reads the first sheet of an uploaded roster and returns
one MemberDetailRow per non-blank data row. It does not validate or
classify rows — see Repo.ValidateAndStatusRows for that.

## import_excel_test.go

### `func TestValidateAndStatusRows_RequiredFieldsAndDuplicates`

case-insensitive duplicate

## list_questions_db_test.go

### `func TestListAssessmentQuestions_ReadsQuestionVersions`

Questions are snapshotted through assessment_questions.version_id ->
question_versions; a reader on any other table silently drops every question
and Start attempt answers "Add at least one question first."

## mentor_scope.go

### `const PermManageBatches`

PermManageBatches is the course / offline-test authoring code on a group.
Mentor scoping itself is lifted by groups.manage (groups.Service.MentoredIDs).

### `func mentorGate`

mentorGate lets unscoped callers (group managers) through and, for a
mentor-scoped one, requires visible to accept the request's resource given
the ids of the groups they mentor (descendants included).

### `func mentorAssessmentScope`

mentorAssessmentScope: a mentor may only open assessments assigned to a
group they mentor. Apply to routes carrying {assessmentID}.

### `func mentorAttemptScope`

mentorAttemptScope: a mentor may only open attempts made by students of a
group they mentor. Apply to routes carrying {attemptID}.

## mentor_scope_db_test.go

### `func newMentorFixture`

newMentorFixture: mentorA mentors groupA (which has childOfA below it);
mentorB mentors groupB.

Unreachable Redis: the permission cache misses and falls through to the DB.

## models.go

### `const QuestionTypeMCQ, QuestionTypeCoding, QuestionTypeSubjective, ...`

─── Enumerations (mirror the DB CHECK constraints) ──────────────────────────

### `var ValidDifficulties, ValidParentTypes`

ValidDifficulties / ValidParentTypes back validation without scattering literals.

### `const FullscreenExitPause, FullscreenExitContinue, FullscreenExitAutoSubmit`

─── Proctoring configuration ────────────────────────────────────────────────

Fullscreen exit action values — what happens when the student exits fullscreen
while RequireFullscreen is true.

freeze timer; student must re-enter to resume

hide questions but timer keeps running

immediately submit the attempt

### `type ProctoringConfig`

ProctoringConfig is the anti-cheat policy stored on each assessment.
Zero value is not the intended default; always build via DefaultProctoring then
overlay caller-supplied fields so an omitted field keeps its safe default.

pause | continue | auto_submit

0 = unlimited

0 = unlimited

hard-submit when a hard cap is hit

show camera & mic preflight step

show secondary phone camera step

### `func DefaultProctoring`

DefaultProctoring returns the platform's safe default proctoring policy.

### `type MCQOption`

─── Question content payloads (question_versions.content) ───────────────────

MCQOption is a single choice. IsCorrect is server-only and is stripped before
any student-facing serialization (see toStudentView).

### `type MCQContent`

MCQContent is the gradable payload for an MCQ question version.

### `type TestCase`

TestCase is one coding test case. Hidden cases are never sent to students.

### `type CodingContent`

CodingContent is the gradable payload for a coding question version.

Runtime selects the grading engine: "" (or "stdio") runs the existing
Piston/Judge0 stdin/stdout diff path via TestCase.Stdin/Expected. "sandbox"
runs the submission in a real Docker container (see executor_sandbox.go) —
in that mode Stdin/Expected are unused and TestCase.ID must instead match a
JUnit <testcase name="..."> emitted by VerifyCommand, so Hidden/Weight still
apply per named test. SandboxImage/SubmitPath/VerifyFiles/VerifyCommand are
only meaningful when Runtime == "sandbox"; VerifyFiles/VerifyCommand are
server-only and must be stripped before sending content to students, same as
MCQOption.IsCorrect.

VerifyCommand must write its JUnit XML report to the fixed path
/tmp/mindforge-grade-result.xml, e.g.
"pytest --junitxml=/tmp/mindforge-grade-result.xml -q test_app.py" or
"vitest run --reporter=junit --outputFile=/tmp/mindforge-grade-result.xml".

### `const RuntimeSandbox`

RuntimeSandbox marks a CodingContent as graded by executing real code in a
Docker container rather than the stdio Piston/Judge0 diff path.

### `type SubjectiveContent`

SubjectiveContent is the AI-graded payload for a subjective question version.
ReferenceAnswer and ExpectedTopics are server-only — never sent to students.

### `type Category`

─── Domain rows ─────────────────────────────────────────────────────────────

### `type Question`

current version content (server view)

### `type QuestionUsage`

QuestionUsage is one (question, assessment) pin — a question can be pinned
into several assessments, so a question's usage is a list, not a single
value. CourseID/CourseTitle carry the same course_modules back-reference as
Assessment.CourseID, resolved for the assessment side of the pin.

### `type Assessment`

CourseID/CourseTitle are resolved from course_modules.assessment_id (the
actual course-embedding link — parent_type/parent_id above are just a
self-reported tag and are never set when a module embeds an assessment).
Nil when the assessment isn't used as any course module's content.

### `type Attempt`

ActiveSessionToken locks the attempt to whichever device most recently
opened it (see RotateSessionToken). Never serialized — it is only ever
returned once, inline in the attempt-start/resume payload.

## offline_test_templates_e2e_test.go

### `func TestTestTemplate_CreateAndList`

TestTestTemplate_CreateAndList exercises the reusable offline-test
template repo methods end to end: creating a template, listing it back for
the org, and confirming it stays org-scoped.

A second, unrelated org must never see the first org's templates.

### `func TestTestTemplate_InvalidMaxScoreRejected`

TestTestTemplate_InvalidMaxScoreRejected proves the max_score > 0 CHECK
constraint (007_offline_test_templates.sql) surfaces as ErrInvalidScore.

### `func TestCreateOfflineTestScores_WithTemplateID`

TestCreateOfflineTestScores_WithTemplateID proves a valid templateID is
recorded on the newly created offline assessment, and that a templateID
from another org is rejected rather than silently ignored or cross-tenant
leaked.

A template from a different org must be rejected, not silently linked.

## public_attempt_db_test.go

### `func TestPublicAttemptLifecycle`

The anonymous hiring flow against the real schema: start, resume by token,
submit, staff override, paged staff list.

## public_attempt_json_test.go

### `func TestPublicAttemptJSONHidesSessionToken`

The staff candidate list serialises PublicAttempt: the session token must never be in it.

## public_result_db_test.go

### `func TestPublicResultsHonourShowResults`

Neither public endpoint may hand a candidate their score or verdict when the
test hides results, including on a repeated submit.

## reaper.go

### `func (Handler) AutoSubmitExpiredAttempts`

AutoSubmitExpiredAttempts force-submits every in-progress attempt whose time
limit has passed, up to limit per call. Called by the assessment.expire_attempts
background job (mirrors labs.Service's lab.expire_sessions reaper). Answers
saved before expiry are already frozen — SaveAnswer rejects writes once
expires_at has passed — so this only finalizes what was already locked in;
it does not let a late run change what gets graded.

Reuses the same Submit + post-processing path as a manual SubmitAttempt call
(enqueue eval for subjective attempts, otherwise award XP and complete the
embedding course module) so an abandoned attempt is graded and reported on
exactly like one the student submitted themselves.

## repo.go

### `type Repo`

Repo is the data-access layer for the assessment domain. Every method that
reads or writes tenant data takes an orgID and filters on it, so a caller can
never reach another organisation's rows.

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `var ErrNotFound, ErrNotDraft, ErrConflict, ...`

Domain errors surfaced by the repo and service; handlers map these to HTTP codes.

ErrNotFound — row does not exist or is not visible to the org.

ErrNotDraft — a structural edit was attempted on a non-draft assessment.

ErrConflict — a uniqueness or state-transition rule was violated.

ErrInvalidScore — a score fell outside 0..max_score.

### `func (Repo) tx`

txFunc runs fn inside a transaction, committing on nil error and rolling back
otherwise. Used for multi-table writes (question + version, attempt finalize).

## repo_analytics.go

### `type AssessmentAnalytics`

AssessmentAnalytics summarises performance across all attempts of an assessment.

### `type QuestionStat`

QuestionStat is the correctness rate for one question in an assessment.

### `func (Repo) AssessmentAnalytics`

AssessmentAnalytics computes aggregate stats for one assessment within the org.

Guard org ownership.

Score distribution buckets (0-20 … 80-100).

Per-question correctness.

Attempts with any critical proctoring event.

### `type StudentAnalytics`

StudentAnalytics is a learner's personal performance summary.

### `type OrgAnalytics`

OrgAnalytics is the organisation-wide assessment overview.

### `func (Repo) OrgAnalytics`

mentorGroupIDs, when non-nil, scopes every figure to those groups: their
assigned assessments, their students' attempts and the groups themselves.

### `type AttemptRow`

AttemptRow is a compact attempt record for staff result tables.

page cursor key; not serialised

### `func (Repo) ListAssessmentAttempts`

ListAssessmentAttempts returns one page of an assessment's attempts, newest first (staff view).

## repo_assessment.go

### `const courseLinkJoin`

courseLinkJoin resolves the course a assessment is actually embedded in, via
the course_modules.assessment_id back-reference (not the self-reported
parent_type/parent_id columns, which the course builder never sets). Shared
by every query that scans through scanAssessment.

### `type AssessmentFilter`

AssessmentFilter narrows a staff assessment listing.

### `func (Repo) ListAssessments`

Lesson knowledge checks are created by courses.InsertCheckAttempt, not authored here.

### `func (Repo) SetStatus`

SetStatus transitions the assessment lifecycle. publishedAt is set when moving
into a live state for the first time.

### `type AssessmentQuestion`

─── Assessment questions ────────────────────────────────────────────────────

AssessmentQuestion is the ordered join row plus the pinned version content.

### `func (Repo) AddQuestion`

AddQuestion pins the current version of a question into the assessment and
recomputes total_points. Only draft assessments may be edited.

### `func (Repo) AutoSelectQuestions`

AutoSelectQuestions attaches up to count questions matching f (typically
CategoryID/Difficulty/Tags) picked at random from the active question bank,
reusing ListQuestions' filter and AddQuestion's single-question insert (and
its position-sequencing/recomputeTotals) rather than duplicating either.
Each pick is its own small transaction via AddQuestion — if one insert fails
partway through (e.g. the assessment stops being a draft mid-loop), the
questions already attached stay attached and totals stay consistent; the
caller gets back exactly what succeeded plus the error.

ListQuestions caps at 200; pick count at random from that pool

### `func (Repo) RemoveQuestion`

RemoveQuestion detaches a question and recomputes totals (draft only).

### `type AssessmentQuestionFilter`

AssessmentQuestionFilter narrows an attached-questions listing. All fields
are optional — the zero value lists every attached question, unfiltered,
matching the previous unconditional behavior.

### `func (Repo) ListAssessmentQuestions`

ListAssessmentQuestions returns the ordered questions with pinned content,
narrowed by f. Filtering/search/ordering all happen in this query so
callers never re-filter or re-sort the result client-side.

### `func (Repo) ListAttemptQuestions`

ListAttemptQuestions returns the questions an attempt was started with, with
the content version each answer row pinned (attempt_answers.version_id), so
resuming after the assessment was repointed at a newer release still shows
what the student began with. Questions added to the assessment since are not
part of the attempt and are not returned.

### `func recomputeTotals`

recomputeTotals refreshes total_points and the derived type (mcq/coding/mixed).

### `type Assignment`

─── Assignments ─────────────────────────────────────────────────────────────

Assignment is who must take an assessment.

### `func (Repo) CreateAssignments`

CreateAssignments inserts assignments for multiple assignees in one transaction,
verifying org ownership of the assessment once before any writes.

Guard org ownership once for the whole batch.

### `func (Repo) IsUserAssigned`

IsUserAssigned reports whether the user may take the assessment.
Access is granted if any of these conditions hold:
 1. The user has a direct or group assignment in content_assignments.
 2. The assessment is linked to a course module and the user is enrolled in that course.

### `func scanAssessment`

scanAssessment maps a row (from QueryRow or Rows) into an Assessment, decoding
the proctoring JSONB. The column order must match the SELECT lists above.

## repo_attempt.go

### `type AssignedAssessment`

AssignedAssessment is an assessment visible to a student plus their progress.

### `func (Repo) ListAssignedForUser`

ListAssignedForUser returns assessments the user must take (assigned directly or
via group) that are in a takeable state, with the user's attempt summary.

### `func (Repo) CountFinalAttempts`

CountFinalAttempts counts a user's spent attempts (anything past in-progress).

### `func (Repo) FindActiveAttempt`

FindActiveAttempt returns an in-flight attempt id for resume, if any.

### `func (Repo) CreateAttempt`

CreateAttempt inserts a started attempt with its snapshot and seeds blank
answer rows for each question, all in one transaction.

### `func (Repo) GetAttempt`

GetAttempt loads an attempt scoped to org and (optionally) owner.

### `func (Repo) GetAssessmentTitle`

GetAssessmentTitle returns just the title of an assessment, for callers
(like the proctoring log view) that need to label an attempt without
pulling the full Assessment row via GetAssessment.

### `func (Repo) RotateSessionToken`

RotateSessionToken generates a fresh opaque token and stores it as the
attempt's sole active session, superseding whatever device held the
previous token — that device's next write is rejected until it reopens the
attempt. Called every time StartAttempt/ResumeAttempt hands the attempt to
a device, which is the only place a session begins.

### `type ExpiredAttemptRef`

ExpiredAttemptRef is the minimal identity needed to force-submit an
abandoned attempt — Service.Submit re-fetches the full row internally.

### `func (Repo) ListExpiredInProgressAttempts`

ListExpiredInProgressAttempts returns up to limit in-progress attempts whose
time limit has passed. Backs the assessment.expire_attempts background job —
without it, an abandoned attempt (student closes the tab and never submits)
stays "in_progress" forever: never graded, never counted toward
attempts_used, invisible to instructor reporting.

### `func (Repo) SetAttemptRewardResult`

SetAttemptRewardResult persists the reward outcome (XP, badges, level-up) for a
completed attempt. Non-fatal callers should log errors but not propagate them.

### `func (Repo) SaveAnswer`

SaveAnswer upserts a student's answer for one question during an attempt.
transcript is non-nil only for subjective questions.

### `type AnswerRow`

AnswerRow is a stored answer joined to its pinned question content for grading.

### `func (Repo) ListAnswersForGrading`

ListAnswersForGrading returns every answer of an attempt with the question type
and pinned content needed to evaluate it.

### `type AttemptQuestionContent`

AttemptQuestionContent is the pinned question type + content for one question
within a specific attempt, scoped by the attempt_answers join so a caller
cannot fetch content for a question that does not belong to their attempt.

### `func (Repo) GetAttemptQuestionContent`

GetAttemptQuestionContent loads the pinned type + content for one question of
an attempt. Returns ErrNotFound if the (attemptID, assessmentQuestionID) pair
does not exist — the same scoping guarantee SaveAnswer relies on.

### `type GradedAnswer`

GradedAnswer is the evaluation result for one answer.

### `func (Repo) FinalizeAttempt`

FinalizeAttempt writes per-answer grades and the attempt's aggregate result in
one transaction, moving the attempt to the given final status.

Batch-update all graded answers in a single statement using unnest
instead of one UPDATE per answer (N+1).

### `func (Repo) OverrideAnswerScore`

OverrideAnswerScore lets staff manually adjust one auto-graded answer's
score (e.g. spot-checking a sandbox-graded FastAPI/React submission's code
quality on top of its pass/fail test result) and recomputes the attempt's
aggregate score/percentage/passed from the answers table — reusing the same
sum-of-points-awarded arithmetic FinalizeAttempt already establishes,
instead of re-deriving the scoring formula here.

### `func (Repo) RecordCodingSubmission`

RecordCodingSubmission persists a coding execution result linked to an answer.

### `type ReviewItem`

ReviewItem is the per-question breakdown shown to a student after grading or
to staff when inspecting an attempt. Correct answers and explanations are
resolved from the pinned version content.

### `func (Repo) AttemptReview`

AttemptReview assembles the per-question review for a finished attempt.

Batch-load the latest coding submission for every answer in one query,
avoiding a per-answer N+1. We use DISTINCT ON to get only the most recent
row per answer, ordered by created_at DESC.

### `func orEmptyJSON`

─── Anti-cheat events ───────────────────────────────────────────────────────

orEmptyJSON guarantees a non-NULL jsonb payload for NOT NULL columns whose
caller may pass an omitted (nil) value.

### `func (Repo) InsertEvent`

InsertEvent appends a proctoring event to the attempt's log.

### `type EventTally`

EventTally is a per-type count of proctoring events for an attempt.

### `func (Repo) TallyEvents`

TallyEvents counts events grouped by type for an attempt.

### `type ProctoringEvent`

ProctoringEvent is one row in the attempt event log, for review screens.

## repo_dashboard.go

### `type ClassHealth`

─────────────────────────────────────────────
Teacher dashboard analytics — class health, roster (via GetGroupProgress),
chapter mastery heatmap, weakest/strongest chapter ranking, an estimated
blockers breakdown, and a progress-vs-engagement scatter. All scoped to a
group's assigned courses (content_assignments) so numbers only reflect what this
class is actually working through.
─────────────────────────────────────────────

ClassHealth summarises a group's roster into the three engagement buckets.

### `func computeClassHealth`

computeClassHealth buckets an already-fetched roster — no separate query,
it reuses the same Status field GetGroupProgress already computes per row.

### `const MasteryMastered, MasteryNeedsPractice, MasteryNeedsReview, ...`

Chapter mastery status — driven entirely by average hint usage.

### `type ChapterMasteryCell`

ChapterMasteryCell is one (student, chapter) cell in the heatmap grid.

### `func (Repo) ChapterMastery`

ChapterMastery returns one row per (student, chapter) pair across every
section of every course assigned to the group, so the frontend can render
a dense grid without reshaping a sparse list itself.

### `type ChapterHintStat`

ChapterHintStat ranks one chapter by class-wide average hint usage —
the weakest/strongest chapter bar chart.

### `func (Repo) ChapterHintRanking`

ChapterHintRanking returns every chapter in the group's assigned courses,
ordered weakest (highest avg hints) first.

### `type BlockerBucket`

BlockerBucket is one bucket of the blockers breakdown.

### `type BlockersBreakdown`

BlockersBreakdown approximates *why* students are stuck from hint-request
escalation level (1/2/3+), since the app captures no direct signal for the
reason behind a hint request. Estimated is always true — the frontend must
disclose this is an approximation, not a real classification.

### `func (Repo) BlockersBreakdown`

BlockersBreakdown counts hint interactions by escalation level for the
group's students: level 1 → Question Understanding, 2 → Concept
Application, 3+ → Calculation Errors.

### `type EngagementPoint`

EngagementPoint is one student's plot on the progress-vs-engagement
scatter (days active × problems solved).

### `func (Repo) EngagementScatter`

EngagementScatter returns one point per student: how many distinct days
they showed activity (any xp_event on this group) against how many
problems they've solved (passed lab tasks in the group's courses + passed
assessment attempts, mirroring GetGroupProgress's tests_passed scoping).

### `type GroupAnalytics`

GroupAnalytics is the single composite payload behind the group's
Progress and Analytics tabs — one fetch instead of five.

### `func (Repo) GroupAnalytics`

GroupAnalytics assembles the full teacher-dashboard payload for one group.

## repo_eval.go

### `func (Repo) SaveEvaluation`

─── Evaluation writes ────────────────────────────────────────────────────────

SaveEvaluation persists a single per-question or overall EvaluationResult.
Uses ON CONFLICT DO NOTHING so retried jobs skip already-written rows safely.

### `type EvaluationStatus`

─── Evaluation reads ─────────────────────────────────────────────────────────

EvaluationStatus is the lightweight poll response returned to the client.

evaluating | evaluated | eval_failed

### `func (Repo) GetEvaluationStatus`

GetEvaluationStatus returns the attempt's current eval state for client polling.

### `type FullEvaluation`

FullEvaluation is the complete evaluation for one attempt returned to the client.

### `type EvaluationRow`

EvaluationRow is a single row from interview_evaluations, client-facing.

### `func (Repo) GetEvaluation`

GetEvaluation returns the full evaluation for an attempt (all scopes).

### `func (Repo) SavedQuestionResults`

SavedQuestionResults returns the per-question evaluations an earlier run of
this attempt already saved, by question id, so a retry does not pay for them again.

### `type SkillScore`

─── Skill scores ─────────────────────────────────────────────────────────────

SkillScore is one row in interview_skill_scores.

### `func (Repo) SaveSkillScores`

SaveSkillScores persists one row per skill per attempt.
ON CONFLICT DO NOTHING guards against retries re-writing rows.

### `type SkillTrend`

SkillTrend is the per-skill trend returned to the student dashboard.

### `func (Repo) GetSkillTrends`

GetSkillTrends returns the rolling avg + latest score for each skill for a user.
Weak: rolling avg < 60 over last 10 attempts. Strong: rolling avg > 80.

### `func (Repo) FlagIfAnomaly`

─── Anomaly detection (Layer 4) ─────────────────────────────────────────────

FlagIfAnomaly sets review_required=true on the evaluation row when the score is
more than 40 points above the user's rolling average AND the response was flagged
for injection. Both conditions must be true to prevent false positives.

Rolling avg over last 10 evaluated attempts for this user.

### `type ReviewQueueItem`

─── Review queue (staff) ─────────────────────────────────────────────────────

ReviewQueueItem is one row in the instructor's flagged-attempts list.

### `func (Repo) GetReviewQueue`

GetReviewQueue returns attempts with at least one review_required=true
evaluation. When groupIDs is non-nil only attempts by students of those
groups are returned (the mentor scope); an empty non-nil slice yields none.

### `type StudentProgress`

─── Progress ─────────────────────────────────────────────────────────────────

StudentProgress is the readiness summary for the student's progress dashboard.

### `func (Repo) GetStudentProgress`

GetStudentProgress loads readiness trend data for the student dashboard.

### `func (Repo) LoadSubjectiveAnswers`

─── Evaluation questions loader (N+1 prevention) ────────────────────────────

LoadSubjectiveAnswers loads all subjective questions + transcripts for an attempt
in one query. Returns evalQuestionRow slice ready for the evaluator.

### `func (Repo) LoadCandidateContext`

LoadCandidateContext loads the non-PII profile data for the LLM prompt.
Returns empty struct when no onboarding profile exists.

non-fatal: eval proceeds without candidate context

### `func (Repo) SetAttemptEvalStatus`

─── Status updates ───────────────────────────────────────────────────────────

SetAttemptEvalStatus transitions an attempt to evaluating, evaluated, or eval_failed.

### `func (Repo) RecoverStuckAttempts`

RecoverStuckAttempts finds attempts stuck in 'evaluating' older than stuckAfter,
resets them to 'submitted', and returns their IDs for re-queuing.

### `func (Repo) GetEvalEmailInfo`

GetEvalEmailInfo returns the user email, display name, and assessment title
needed for the evaluation-complete notification. Non-fatal caller — always
log-and-skip on error rather than failing the eval pipeline.

### `func nullIfZero`

─── helpers ─────────────────────────────────────────────────────────────────

## repo_group.go

### `var groupStudentIDsSQL, groupSubtreeIDsSQL, groupAncestorIDsSQL, ...`

Subtree-aware SQL fragments shared by the group progress / analytics /
dashboard queries. All take the group id as $1 and are composed from the
groups package CTEs (the one definition of "this group and its subtree").

groupStudentIDsSQL: text user ids of the students in $1's subtree.

groupSubtreeIDsSQL: ids of $1 and every descendant.

groupAncestorIDsSQL: ids of $1 and every ancestor — the groups whose
course assignments apply to $1.

groupCourseIDsSQL: ids of the courses assigned to $1 or an ancestor.

### `const groupInOrgSQL`

groupInOrgSQL guards a query to a group of the caller's org ($1 group, $2 org).

### `const StatusOnTrack, StatusNeedsSupport, StatusNotEngaged`

Engagement status thresholds — a student's completion ratio
(courses_completed / courses_enrolled) buckets them for the class health
widgets and the roster status badge. Zero attempts is always not_engaged
regardless of ratio (an enrolled-but-untouched student isn't "on track").

completion > 70%

completion 40-70%

completion < 40%, or zero attempts

### `func MemberStatus`

MemberStatus classifies a student's progress ratio into the three health
buckets. attempts counts any signal of activity (tests passed, hints used,
or courses touched) — a student with zero attempts is not_engaged even if
their (0/0) ratio would otherwise be undefined.

### `func (Repo) AssignGroupCourse`

AssignGroupCourse assigns a course to a group and, in the same transaction,
enrolls every student of the group's subtree in it.

### `func (Repo) CreateGroupInvitations`

jobID is the group_import job that triggered these invitations, if any —
nil for invitations created synchronously outside a job (e.g. BulkInvite).
It lets the invite history UI group invitations sent together into one unit.

Pre-generate all tokens before opening the transaction so crypto work
doesn't hold a DB connection longer than necessary.

Collect parallel slices for unnest — one DB round-trip for all rows.

### `func (Repo) ListGroupInvitations`

ListGroupInvitations returns one page of a group's invitations, newest first.

### `func (Repo) AcceptInvitation`

Only a new membership gets the mapped role; an existing one keeps
whatever label and roles it already has.

Enroll the new student in the courses already assigned to the group
or an ancestor; a course assigned earlier would otherwise never reach
someone who accepts afterwards.

### `func (Repo) GetGroupProgress`

GetGroupProgress returns the roster (students of the group's subtree) with
each student's course/test progress plus hint usage, XP, and last-active
timestamp scoped to this group — the data behind the Progress tab roster
table and the class health widgets (both derived from Status, computed here
in Go).

## repo_import.go

### `const RowStatusNew, RowStatusExistingActive, RowStatusPendingInvite, ...`

Row status values computed by ValidateAndStatusRows for the review/preview
step. These describe what an import will DO with a row, distinct from
group_member_details.status which tracks what the background job DID.

### `type MemberDetailRow`

MemberDetailRow is one parsed/validated row of an Excel roster upload.

### `func (Repo) ValidateAndStatusRows`

ValidateAndStatusRows checks required fields/email format, flags duplicate
emails within the file, and classifies every remaining row as new /
existing_active / pending_invite against the org and group. Used for both
the initial parse-preview and re-checks after the admin edits rows.

### `func (Repo) ActiveMemberUserIDs`

ActiveMemberUserIDs returns a map of email -> user_id for every email in
emails that belongs to an active member of orgID.

### `func (Repo) ExistingInvitationEmails`

ExistingInvitationEmails reports which of emails already have a
group_invitations row for groupID (used to label a re-upload as "resent"
rather than "invited").

### `func (Repo) UpsertGroupMemberDetails`

UpsertGroupMemberDetails persists the reviewed rows as pending import work.
Rows still marked invalid or duplicate_in_file are skipped — the caller
must have resolved those before confirming. A per-row roll-number conflict
(partial unique index) surfaces as ErrConflict.

### `type PendingImportRow`

PendingImportRow is the minimal projection the background job needs to act
on a row queued by UpsertGroupMemberDetails.

### `func (Repo) GetPendingImportRows`

GetPendingImportRows returns rows awaiting processing by the group_import.students job.

### `func (Repo) MarkImportRowStatus`

MarkImportRowStatus updates the outcome status (and optional error) for a
set of group_member_details rows by email.

### `func (Repo) GetGroupOrgAndName`

GetGroupOrgAndName resolves the org and display name for a group, used by
the import job to scope queries and build the invitation email.

### `type ImportReport`

ImportReport summarizes a group's current roster import outcome for the
completion screen — it reflects the whole group, not a single run, since
group_member_details rows are upserted by (group_id, email).

## repo_offline_tests.go

### `type TestTemplate`

─────────────────────────────────────────────
Classroom Test Assessment Engine — manual entry for offline/paper tests.
A "test" is a name + date, not a reusable catalog entity in itself: every
score row entered in one "Enter Scores" submission shares a generated
test_id so the set is addressable for viewing/editing later.
TestTemplate (below) is the reusable piece: a saved name + default max
score a teacher can pick from instead of retyping it per group — it never
carries a rubric field because nothing in this flow has one to template.
─────────────────────────────────────────────

TestTemplate is a saved offline-test name + default max score a teacher
can reuse across groups instead of retyping the same pair every time —
see 007_offline_test_templates.sql.

### `func (Repo) CreateTestTemplate`

CreateTestTemplate saves a new reusable offline-test name + default max
score for the org.

### `func (Repo) ListTestTemplates`

ListTestTemplates returns every reusable test template for the org, most
recently created first — the "use existing template" dropdown's data
source.

### `type OfflineTestScoreEntry`

OfflineTestScoreEntry is one student's score within a single "Enter
Scores" submission.

### `func (Repo) CreateOfflineTestScores`

CreateOfflineTestScores inserts one score row per entry, all sharing a
freshly generated assessment_id (an offline assessment), in a transaction
so the submission is all-or-nothing. templateID, if non-nil, must name a
test_templates row belonging to orgID; it is recorded on a newly created
offline assessment as test_template_id (purely informational — it doesn't
change any of testName/maxScore, which the caller still supplies
explicitly, letting a teacher start from a template and still edit it for
this one entry).

Find or create an offline assessment for this group+testName

Create a new offline assessment

### `type OfflineTestSummary`

OfflineTestSummary is one row in the classroom tests list view.

### `func (Repo) ListOfflineTests`

ListOfflineTests returns one summary row per offline assessment entered for the group.

### `type OfflineTestScoreRow`

OfflineTestScoreRow is one student's score within one test — the
view/edit detail for a single test_id.

### `type OfflineTestDetail`

OfflineTestDetail is one test's full metadata plus every student's score.

### `func (Repo) GetOfflineTestScores`

GetOfflineTestScores returns one test's metadata and per-student scores.

track which rows we've scanned for header info

Only set header fields once per test

Only add scores for users with attempts

### `func (Repo) UpdateOfflineTestScore`

UpdateOfflineTestScore edits a single student's score within a test.
The table's CHECK constraint rejects a score outside 0..max_score.

## session_token.go

### `func storedSessionTokens`

`assessment_attempts.active_session_token` holds the SHA-256 of the token, so a database leak hands out no live
attempt. These are the stored values a presented token may match: its hash, and (ponytail: no migration, so pods of
the previous release keep working during a rolling update) the token itself for attempts started before hashing.
A presented value as long as a hash is only ever compared by its own hash, otherwise a leaked hash would work as a
token through that fallback. Drop the fallback once no attempt from before the change is in use.

## repo_public.go

### `type PublicAttempt`

PublicAttempt is a candidate's anonymous test session for a hiring assessment.

Never serialised: it authorises saving and submitting the attempt. The start
endpoint hands it to the candidate explicitly; staff must never see it.

pagination cursor

### `func scanPublicAttempt`

identity is NULL once retention has purged the candidate.

### `func (Repo) CreatePublicAttempt`

CreatePublicAttempt starts a candidate session, enforcing maxAttempts per
email for the assessment. A per-(assessment, email) advisory lock makes the
count-then-insert atomic so parallel requests cannot overshoot the cap.

Anonymous attempt: user_id is NULL, anonymous_identity holds name/email/phone as jsonb

### `func (Repo) FinalizePublicAttempt`

FinalizePublicAttempt persists an already-graded candidate result. Grading
itself (MCQ + coding, the latter needing the executor the repo layer has no
access to) happens in Service.SubmitPublicAttempt — this only writes the
outcome, mirroring how FinalizeAttempt is the persistence tail of the
authenticated finalizeSubmit.

### `func (Repo) OverridePublicAttemptScore`

OverridePublicAttemptScore lets staff manually adjust a hiring candidate's
total score. public_attempts has no per-question breakdown (see
PublicAttempt) so, unlike OverrideAnswerScore, this replaces the aggregate
score/percentage/passed directly rather than recomputing from a sum.
orgID scopes the update through assessments so staff can only override
candidates within their own org.

### `func (Repo) ListPublicAttempts`

ListPublicAttempts pages the candidate attempts of an assessment, newest first (staff view).

## repo_question.go

### `func (Repo) CreateCategory`

─── Categories ──────────────────────────────────────────────────────────────

### `func (Repo) CreateQuestion`

─── Questions ───────────────────────────────────────────────────────────────

CreateQuestion inserts the question and its first version in one transaction.

### `func (Repo) UpdateQuestion`

UpdateQuestion writes metadata and, when content is non-nil, appends a new
version and bumps current_version atomically.

### `func (Repo) GetQuestion`

GetQuestion returns the question with its current version content.

### `type QuestionFilter`

QuestionFilter narrows a question-bank listing.

ExcludeAssessmentID, when set, drops questions already pinned to that
assessment — lets the "add from bank" list exclude attached questions
in the same query instead of the caller diffing two lists client-side.

### `func (Repo) ListQuestions`

ListQuestions returns metadata rows (no content) matching the filter.

### `func (Repo) ListQuestionTags`

ListQuestionTags returns every distinct tag used by the org's active
question bank, for populating tag-filter dropdowns dynamically — tags are
free-form per question, not a fixed enum, so there is no static option list.

### `func (Repo) ListQuestionUsage`

ListQuestionUsage returns one row per (question, assessment) pin across the
org, so callers can group the question bank by the test — and, transitively,
the course — each question actually belongs to.

### `func (Repo) ArchiveQuestion`

ArchiveQuestion soft-deletes by flipping status to archived.

## routes.go

### `func New`

New builds the fully-wired assessment handler from the shared pool, config, and jobs registry.
jobRegistry is used by SubmitAttempt to enqueue eval.subjective jobs via the Job Management System.
coursesSvc lets a passed assessment complete the course module that embeds it.
groupsSvc resolves group access and mentor scoping for every group-scoped route and results query.
sandboxRuntime is the same labs.ContainerRuntime the labs domain uses (Docker or
Kubernetes, chosen once at startup — see internal/api/router.go); it grades
"sandbox" runtime coding questions (real FastAPI/React execution) by running
them in the same container infrastructure labs already uses. May be nil in
deploys with no container runtime configured — sandbox questions then grade
as pending manual review, same as an unconfigured Piston/Judge0 executor.

### `const groupPath`

groupPath is the URL prefix of every group-scoped module route.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the assessment API onto the given router. The caller is
responsible for applying RequireAuth + RequireCSRF before this; here we add
per-group permission guards on top.

Authoring groups — assessments.manage_questions (categories, question bank),
assessments.manage_batches (group courses, offline test scores and
templates), groups.manage (bulk invite/import),
assessments.create/edit/publish (assessment lifecycle, assignments, grading
overrides). The seeded mentor role holds none of these.
Results group — assessments.view_results: read-only results, progress, and
analytics views; callers without groups.manage are scoped to the groups
they mentor (and their descendants).
Student group — any authenticated org member: take tests, view own results.

─── Question bank (assessments.manage_questions) ─────────────────────────

Question categories

Question bank

─── Group modules ────────────────────────────────────────────────────────
Group-scoped routes are registered with flat /api/groups/{groupID}/… paths
(never r.Route/Mount on that prefix: chi would panic against the core
groups routes). Every one carries a RequireAccess guard on top of its
permission code.

Invitations and bulk import (groups.manage + manager access).

Courses and offline-test scores: authoring (assessments.manage_batches) on a group the caller mentors.

Progress, analytics and offline-test results (assessments.view_results).

Offline test templates — reusable name + default max score

─── Assessment lifecycle (assessments.create / edit / publish) ───────────

Authors who can create assessments must be able to list and open them, even without edit.

GET routes here return assessment definitions (incl. question/answer
content), which view_results (results, not definitions) doesn't cover.

Assignment (who takes the assessment) — authoring, not results review

Grading-outcome overrides — mutate a score/answer verdict, not a view.

─── Results: read/view + mentoring-roster management ─────────────────────

Analytics + results review (view-only)

Interview evaluation — staff review queue (mentor-scoped inside the handler)

Dashboard: attempts with answers still awaiting a staff grade
(mentor-scoped inside the handler).

─── Student: take tests ──────────────────────────────────────────────────

Invitation accept/decline — any authenticated user (students accepting
group invitations must reach this endpoint before they are org members).

Interview evaluation — students poll for their own eval status and results

### `func (Handler) RegisterPublicRoutes`

RegisterPublicRoutes mounts routes that do not require authentication.

Hiring / public assessment routes — no auth, keyed by short_code.

## sanitize.go

### `type StudentQuestion`

StudentQuestion is the safe, gradable-content-stripped view served to a test
taker. It never contains correct flags, explanations, or hidden test cases.

### `func toStudentView`

toStudentView converts a stored question into the sanitized student payload.
shuffleOptions randomises MCQ option order when the assessment requests it.

reference_answer and expected_topics are server-only — never exposed to students.

### `func StudentCodingView`

StudentCodingView is the learner-safe form of a coding payload. Only sample
(non-hidden) cases are exposed; hidden cases, VerifyFiles and VerifyCommand
stay server-side (the map is an explicit allowlist, so new server-only
CodingContent fields are safe by default).

### `func (CodingContent) SampleOnly`

SampleOnly returns the content with its hidden test cases removed.

## sanitize_transcript.go

### `type injectionPattern`

injectionPattern describes a single injection detection rule.

### `var injectionPatterns`

Base64 blob ≥ 40 chars: [A-Za-z0-9+/]{40,}={0,2}

### `func SanitizeTranscript`

SanitizeTranscript applies the 6-layer input sanitation pipeline (Layer 1):
  - Caps input at maxTranscriptBytes characters
  - NFKC-normalises Unicode (homoglyph guard)
  - Strips ASCII control characters (except newlines and tabs)
  - Scores injection patterns; sets flagged=true when score ≥ threshold
  - Escapes XML delimiters so they cannot break the prompt fence

Returns (cleaned, flagged, injectionScore).

1. Length cap — truncate at rune boundary to avoid splitting multi-byte chars.

2. NFKC normalise (collapses homoglyphs, compatibility forms, etc.).

3. Strip control characters except \t (U+0009) and \n (U+000A).

4. Score injection patterns.

5. Escape XML delimiters so they cannot break the prompt fence.
   < → ‹  > → ›  (Unicode angle quotation marks, visually similar)

### `func truncateToBytes`

truncateToBytes cuts s to at most n bytes at a valid UTF-8 rune boundary.

Walk backwards from n until we're at the start of a rune.

## service.go

### `type Service`

Service holds the assessment domain's business logic. It coordinates the repo,
the code executor(s), and the grading/proctoring rules.

stdio Piston/Judge0 diff path — the default

Docker/K8s container path, used when a question sets Runtime == RuntimeSandbox

### `func NewService`

NewService wires the service with its data and execution dependencies.
sandboxExec may be a executor whose Available() reports false (e.g.
NewSandboxExecutor(nil)) in deploys with no container runtime configured —
sandbox questions then grade as "pending manual review", same as an
unconfigured stdio executor.

### `func (Service) executorFor`

executorFor picks the grading engine for a coding question: the Docker/K8s
sandbox when the question opts in via Runtime, otherwise the stdio
Piston/Judge0 executor that has always graded coding questions.

### `var ErrNotAssigned, ErrNotOpen, ErrNoAttemptsLeft, ...`

Business-rule errors distinct from data errors, mapped to 4xx by handlers.

### `func checkSession`

checkSession verifies the caller's session token is still the attempt's
active one. It does not check ownership — callers must do that separately.
The stored value is a hash: see session_token.go.

### `func (Service) SetStatus`

─── Lifecycle (staff) ───────────────────────────────────────────────────────

Publish validates the assessment is takeable and transitions it. A scheduled
window (starts_at in the future) moves to 'scheduled'; otherwise 'published'.
SetStatus applies a lifecycle transition. "published" runs Publish's checks
(and may land on scheduled); the others are set directly.

### `func (Service) StartAttempt`

─── Attempt lifecycle (student) ─────────────────────────────────────────────

StartAttempt resumes an in-flight attempt or creates a new one. It enforces
assignment, the open window, and the per-user attempt cap.

Resume a live attempt if one exists. Opening it here — from this device —
rotates the session token, superseding whatever device previously held
it (see RotateSessionToken).

### `func (Service) ResumeAttempt`

ResumeAttempt returns the current state (questions + saved answers) of an
owned attempt, enforcing ownership and expiry.

Pass the already-loaded attempt to avoid a second GetAttempt call inside attemptState.

### `func (Service) attemptState`

attemptState loads sanitized questions for an in-flight attempt in snapshot order.
It accepts the already-loaded Attempt so callers that fetched it themselves do not
pay for a second DB round-trip.

### `func (Service) SaveAnswer`

SaveAnswer stores a draft answer for an in-flight, owned, non-expired attempt
opened by the device holding sessionToken. For subjective questions the
caller passes transcript; for MCQ/coding, answer.

### `func (Service) RunSample`

RunSample executes a student's in-progress code against only the non-hidden
(sample) test cases of a coding question, for pre-submit feedback. It never
runs hidden cases and never affects grading — final scoring still happens
exclusively in Submit via gradeCoding.

Only non-hidden cases are ever run here — hidden cases stay server-side
and are only exercised during final grading in Submit.

### `func (Service) SubmitPublicAttempt`

SubmitPublicAttempt grades a no-auth hiring candidate's answers and
persists the result. MCQ is graded inline; coding questions are
graded through the same per-question executor selection the
authenticated flow uses (executorFor).
Subjective questions remain unsupported here (no AI eval queue for
candidates without accounts — cost control, see docs/anonymous.md) and are
still excluded from scoring, counted only toward max_score.

Coding questions grade concurrently, one goroutine per question: a sandbox
grade (container start + write files + run pytest/vitest + teardown) can
take several seconds each, and the server's fixed 30s WriteTimeout
(cmd/server/main.go) would otherwise abort the whole request — grading N
coding questions sequentially scales wall-clock time with N, concurrently
it scales with the slowest single question. A hiring assessment realistically
holds a handful of questions, so no worker-pool cap is needed here.

### `func (Service) Submit`

Submit is the student-facing entry point: it verifies the caller still
holds the attempt's active device session before grading. System-triggered
submissions (expiry reaper, proctoring auto-submit) have no device session
to check and call finalizeSubmit directly instead.

### `func (Service) finalizeSubmit`

finalizeSubmit grades every answer and finalizes the attempt. autoSubmitted
marks a proctoring-forced or expiry-forced submission. Returns
needsEval=true when the attempt contains subjective answers — the caller
must enqueue an eval job and return 202.

leave answer ungraded for manual review

Only route to the AI evaluator when the student provided a non-blank
transcript. A blank answer is scored 0 immediately — no job needed.

Subjective questions pend AI evaluation; coding with no executor pends manual grading.

handler will transition to 'evaluating' after enqueue

Create SRS cards for every MCQ or coding question the student got wrong.
Errors are non-fatal: the attempt is already finalized and the student can
always create cards manually from the review screen.

### `func (Service) maybeCreateSRSCards`

maybeCreateSRSCards fires-and-logs SRS card creation for each wrong answer.
It is called after a successful FinalizeAttempt; failures are logged but do
not affect the attempt result.

Build a lookup of graded results by answer ID.

Only MCQ and coding questions get SRS cards; subjective are AI-graded
asynchronously and not suitable for front/back flash cards.

### `func srsBack`

srsBack extracts a human-readable "back" for the flash card from the question
content. For MCQ it uses the explanation; for coding it uses the problem prompt.

Fallback: list the correct options.

### `func (Service) RecordEvent`

RecordEvent appends a proctoring signal and, when a hard cap is breached and
auto-submit is enabled, force-submits the attempt. Returns whether the attempt
was force-submitted so the client can react.

ignore late events on a closed attempt

This device already proved it holds the active session above —
finalizeSubmit skips the (now redundant) session check.

### `func assertOpen`

─── helpers ─────────────────────────────────────────────────────────────────

assertOpen verifies the assessment is currently takeable.

### `func breachedHardCap`

breachedHardCap reports whether a hard proctoring threshold has been exceeded.

### `func buildStudentViews`

buildStudentViews maps questions to sanitized views, ordered by the snapshot.

## service_test.go

### `func TestBreachedHardCap`

MaxTabSwitches=3, MaxFocusLoss=5

## sanitize.go (option order)

### `func optionSeed`, `func shuffleFor`

Option order is seeded from the attempt id, so a resumed attempt and its review show the same order the
learner answered in (QA #816). `orderReview` replays the attempt snapshot's question order and the same
option shuffle onto the review; it never reshuffles. Marks for review (`PUT /api/attempts/{id}/marks`) are
stored per answer row so a resume restores them.

## handler_analytics.go

### `func (Handler) ListMyAssessmentAttempts`

The learner's own attempts for one assessment, for the score history on a quiz lesson. It reuses the staff
attempt list with a user filter, so both views agree on the columns.
