# backend/internal/interviewprep

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Handler`

Service is exported so it can be shared with the mcpconnect package's
interview-prep tools — the same instance a student's connected AI calls
enforces the identical validation and daily rate limit as this handler,
rather than either side re-implementing those rules.

## models.go

### `type Plan`

Plan is one self-serve interview-prep run — either a lightweight "quick"
practice session (technology/difficulty, one round, no report) or a full
"targeted" mock test derived from a job title/JD (conceptual + coding
rounds, aggregate readiness report).

### `type TestCase`

TestCase is one input/expected-output pair for a generated coding item.
Hidden cases are stripped before the item is sent to the student.

### `type CodingRunResult`

CodingRunResult mirrors assessment.RunResult's shape closely enough for the
frontend to render, without importing assessment's full type for a JSON blob.

passed | failed | error

### `type CodingItem`

CodingItem is one AI-generated coding problem, frozen as JSON on the round row.

### `type Round`

Round is one stage of a plan. Conceptual and behavioral rounds delegate to a
practice session (PracticeSessionID — a practice session is its
assessment_attempts row, see practice.Repo.CreateSession); coding rounds are
self-contained (items JSONB).

### `type Report`

Report is the once-generated, cached-forever aggregate readiness summary.

## repo.go



### `func (Repo) GetPlan`

GetPlan fetches a plan owned by userID, including its rounds ordered by stage.

### `func (Repo) ListPlans`

ListPlans returns the user's plans, most recent first, without round detail.

### `func (Repo) GetRoundForUser`

GetRoundForUser fetches a round, verifying it belongs to a plan owned by userID.

### `func (Repo) SaveRoundItems`

SaveRoundItems persists the (possibly partially-submitted) items array and,
when completed is true, flips the round to completed with the given score.

### `func (Repo) SaveReport`

SaveReport stores the aggregate report exactly once. If another request has
already written it (report IS NOT NULL), this is a no-op — the caller should
re-fetch the plan rather than trust its own in-memory report.

## report.go

### `var ErrRoundsIncomplete`

ErrRoundsIncomplete is returned when GetReport is called before both rounds
have been completed — there is nothing to aggregate yet.

### `var ErrNoReportForQuickPlan`

ErrNoReportForQuickPlan is returned for quick plans, which never generate a
report — that's the defining cost difference from targeted plans (targeted
always pays for one summarization call regardless of round count; quick
never does).

### `func (Service) GetReport`

GetReport returns the plan's aggregate readiness report, generating it (once)
the first time both rounds are completed, and returning the cached copy on
every call after — mirrors the "AI called once" rule used by revision plans.

primary is the conceptual (technical) or behavioral (non-technical) round —
always present, always order_index 0. secondary is the coding round, only
present for technical plans; non-technical plans are single-round.

The primary round has no explicit "submit round" step of its own — it is
complete once every generated question has been answered in its linked
practice session (matching how the practice UI itself treats a session as
done: all items answered, regardless of whether AI feedback finished).

Lost the race to a concurrent request — return whatever it wrote.

### `func scoreConceptualItems`

scoreConceptualItems computes the average score percentage from a practice
session's per-item AI feedback, the skill tags implied by the round (the
session's technology field, split back into skills), and whether every
question has been answered yet. Pure function — no I/O — so it and
createRevisionCards can both operate on one already-fetched session.

### `func (Service) createRevisionCards`

createRevisionCards turns the weak spots from this plan into SRS flashcards
so the student can drill exactly what they got wrong via the existing
spaced-repetition review queue (/review) instead of a bespoke revision UI.
Conceptual items score below 70%; coding items that were attempted and
failed. Best-effort: a card-creation failure is logged, not fatal — the
report itself must still be returned even if revision-card seeding fails.

### `func splitSkills`

splitSkills merges coding-item-level pass/fail with the conceptual round's
whole-session skill list (conceptual items carry no per-item skill tag, only
the practice session's joined "technology" field) into deduped strong/weak sets.

## report_test.go

### `func TestSplitSkills`

never attempted counts as weak

"Go" already strong from coding, must not duplicate

conceptualPct=75 (>=60) puts conceptual-only skills in strong.

## routes.go

### `func New`

New wires the interview-prep package: a self-serve "paste a job title/JD,
get a scored mock test" flow. It deliberately reuses two existing engines
rather than reimplementing them — practiceSvc for the conceptual round
(question generation + AI answer grading) and executor for running/grading
the generated coding round (same Piston/Judge0 executor the assessment
package already wires up).

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the interview-prep API, gated on practice.use — it
burns the same LLM and code-executor quota the practice domain does.

## service.go

### `const codingTimeLimitMs, codingMemoryLimitKb`

Limits for running a coding item's submitted code. Plans can no longer be created (the create endpoint, MCP action and generation code were removed); existing plans stay readable and answerable.

### `type Service`

practiceRepo is a second, read-only handle onto the practice package's own
tables (same pool, no shared mutable state) — needed to read back a
conceptual round's per-item AI feedback for the final report. practice.Service
only exposes session creation/answer submission, not a read API, so this
mirrors the same "construct a second cheap stateless client" approach used
for assessment.CodeExecutor rather than growing practice's public surface.

pool is used directly (not through repo) only to call srs.MaybeCreateCard,
a package-level helper in internal/srs that takes a pool rather than a
repo — the same pattern already used by the assessment package.

### `const codingLevel`

codingLevel is the ladder rung a solved coding item evidences: apply.



### `func (Service) ListPlans`

ListPlans and GetPlan thinly wrap the repo so external callers (the MCP
tools in mcpconnect) go through Service like every other interview-prep
operation, rather than reaching into a separate *Repo dependency for just
these two reads.

### `func (Service) GetRoundSession`

GetRoundSession and SubmitRoundAnswer expose round 1 (conceptual or
behavioral — every plan type has one) through Service, the same as the
coding round's SubmitCodingItem. Without these, a caller that only sees
Plan/Round JSON has nothing but an opaque practice_session_id for round 1:
no question text, no way to answer it, and no way to read the AI feedback
that ultimately feeds GetReport's readiness score. The in-app frontend
reaches the practice package directly for this (components/interview-prep/
round-list.tsx -> getPracticeSession); this gives the same access to
callers (like the MCP tools) that only ever go through interviewprep.Service.





### `func (Service) SubmitCodingItem`

─── Coding round submission ──────────────────────────────────────────────────

SubmitCodingItem runs the student's code for one item and stores the result.
When every item in the round has been attempted, the round is marked completed.

### `func (Service) noteCoding`

noteCoding records the run as a hit or miss on the item's skill. A resubmit of
different code is a new attempt; the same code replays onto the same row.
