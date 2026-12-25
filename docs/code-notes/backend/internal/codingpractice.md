# backend/internal/codingpractice

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## bookmarks.go

### `func (service) setBookmarks`

setBookmarks applies a batch of bookmark changes (problem id → bookmarked) in
one transaction. Every problem passes the same lesson gate as running it.

## handler.go

### `type budget`

budget is one per-user rate limit. Run and Submit each have their own, so
trying code against the samples never uses up the right to submit it.

### `type Handler`

Handler is the HTTP surface of the practice problems.

### `func New`

New wires the handler to the shared courses service and the configured code executor.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the practice-problem API. The caller applies RequireAuth + RequireCSRF.

### `func execute`

execute is the shared boundary of Run and Submit: validate, rate limit, grade.

## service.go

### `package`

Package codingpractice serves LeetCode-style practice modules
(course_modules.type = "coding"): a problem list, sample runs and unlimited
graded submissions. It is not an assessment: no attempts and no timer.

### `const statusAccepted, statusWrongAnswer, statusCompileError, ...`

runStatusError is what the executor reports for a run that never reached
the test cases (a compile error).

listLimit matches the content pipeline's cap on problems per module.

### `type LastSubmission`

LastSubmission lets the editor restore the code the learner last submitted.

### `type Problem`

Problem is the learner view: hidden test cases are never part of Content.

### `type Submission`

Submission is one row of a learner's history for a problem.

### `type SubmitResult`

SubmitResult is the outcome of grading against every test case.

### `func (service) problem`

problem loads a live problem and enforces the lesson gate, which is also the
tenant scope: CheckModuleAccess only finds modules of the caller's org.

### `func (service) execute`

The learner only sees "not available", so the cause is logged here.

### `func (service) run`

run executes the sample cases only; nothing is saved.

### `func (service) submit`

submit grades every case, saves the submission and completes the lesson once
every live problem in it has an accepted submission. An accepted verdict awards problem_solved XP,
once per problem (DedupeKey "cp:<problem_id>"), scoped to the learner's org and course.
points_earned is the XP this submission actually added (0 on a repeat solve).

### `func estimateSuccess`

estimateSuccess is the learner's chance of solving a problem, from their own submissions on the
other problems of the same coding lesson: accepted / all, with confidence min(attempts/20, 0.95)
(#342). Practice problems carry no topic tags, so the lesson (one subject per coding module) is
the topic. No submissions there yet gives no estimate rather than a fake 0%.

### `func (service) standing`

standing compares an accepted run with every other learner's best accepted run of the same
problem, in the same org and language (runtimes across languages are not comparable): the share
of those solvers that were slower, and, when the executor reported memory, that used more memory.
memory_kb is NULL on rows from before migration 088, so the memory share counts only solvers
with a recorded value. Below minStandingSolvers (5) other solvers a share is omitted: with two
solvers "beats 50%" says nothing.

### `func verdictOf`

verdictOf is accepted when every case passes, else the first failing case's status.

### `func redactHidden`

redactHidden drops hidden-case output: a program can echo its stdin, so the
output would leak the hidden input.

## run_cache.go

Practice "Run" results (sample cases only, never Submit, which grades hidden cases and records
runtime) are cached in Redis for an hour (#312). The key is a SHA-256 of a JSON array of release
version (APP_VERSION, which changes when the Piston runtimes are reinstalled on deploy), org, user,
language, code, the cases and the limits: JSON keeps field boundaries, and the org and user in the
key mean cached output and stderr are never served to another learner or tenant. A result with a
time-limit case is not cached (timing, not code, decided it). `mindforge_code_run_cache_total`
counts hit / miss / skip; hit rate = hit / (hit + miss).

ponytail: "deterministic" is a word-list heuristic (random, time, date, now, network, threads, async...)
that skips caching when the source mentions one; a program that is nondeterministic without any of
those words could be served a cached result for up to an hour. Run it with a different source
(any edit) to bypass. Upgrade path: have the executor report a determinism flag.

## contest*.go

Contests reuse the practice judge (`gradeCode`/executor) but store attempts in `contest_submissions`, so contest runs never mark course progress. See [docs/contests.md](../../../contests.md).

- `contest_board.go` `buildBoard` is pure and ranks in memory. The board loads every participant's attempts up to the cutoff. ponytail: an O(attempts) scan per board request; cache the computed board in Redis keyed by contest and cutoff if contests grow past a few thousand submissions.
- `contest.go` `boardCutoff`: a frozen board is computed with attempts before `ends_at - freeze`, not by hiding rows, so ranks stay consistent.
- `contest_finalize.go` grants rewards before the results transaction. Badge grants and the XP dedupe key are idempotent, so a retry after a partial failure is safe.
- `handler.go` `executeWith` takes the error writer, so practice and contest routes share the request decoding, size check and rate limit.

## `help.go` (hints and editorial, #787)

- `revealHint` takes the index the learner asks for and only moves the counter when that index is the next one, so two concurrent "next hint" calls reveal one hint and a repeat of the same index is a no-op.
- `editorial` is the only place that returns the text. Reading it before an accepted submission stamps `helped_at`, which the list shows as solved with help. Reviewers (`courses.edit`) read it without being stamped.
- `giveUp` is refused before 3 attempts; the count comes from `coding_problem_submissions`, never from the client.
- `xpAfterHints` caps the total hint penalty at 50% whatever the authored percentage.
