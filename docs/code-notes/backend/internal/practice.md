# backend/internal/practice

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## models.go

### `type AIFeedback`

PointsHit / PointsMissed name the key points the answer got right or wrong;
they feed the knowledge ledger and cost no extra LLM call.

### `type Question`

Question is a generated question and the knowledge point it tests. It is also
the JSON shape the LLM returns and the one stored in attempt_answers.answer.

### `type PracticeItem`

concept/point the question was generated for

## repo.go

### `type QuestionBank`

QuestionBank is one previously-generated set of questions for a
(technology, difficulty, category) key, shared across all users who
request that combo — see generateQuestions' cache-first logic.

### `func (Repo) tx`

tx runs fn inside a transaction, rolling back on error and committing on success.

### `func (Repo) CreateSession`

Ephemeral assessment: type='practice', title=technology||' practice'.
The slug is unique per (org, slug), so it carries a random suffix.

the attempt is the session

### `func (Repo) GetSession`

Default; would need to be stored separately if needed

Default

### `const insertItemSQL`

insertItemSQL creates one practice question end to end. The schema models a
question as questions -> question_versions -> assessment_questions (which
owns the ordering `position`) -> attempt_answers, so a generated question
text becomes an interview_prep question with a single version; the text is
also kept in the answer JSON, which is where reads and the AI review job
find it. $1 org, $2 user, $3 text, $4 answer JSON, $5 assessment, $6 attempt,
$7 position.

### `const itemColumns, itemFrom`

itemColumns / itemFrom are the shared read shape of one practice item: the
answer row joined to its assessment_questions row for position + created_at.

### `func (PracticeItem) hydrate`

hydrate fills the fields derived from the stored answer JSON and feedback.

### `const maxBanksPerLookup`

─── Question bank (shared cache) ──────────────────────────────────────────

maxBanksPerLookup bounds how many banks one selection reads.

### `func (Repo) LookupQuestionBanks`

LookupQuestionBanks returns the fresh banks for the given key, least used
first (rotation, so a hot combo doesn't always hand every user the same set),
or an empty slice on a cache miss — a miss is a normal outcome, not a failure.

### `const maxSeenFingerprints`

maxSeenFingerprints bounds the seen-question set one selection reads.

### `func (Repo) SeenFingerprints`

SeenFingerprints is every question this user has been served (practice items)
or been asked elsewhere (ledger q_fp), as content fingerprints.

### `const practiceTitleSuffix`

─── Attempt status mapping ────────────────────────────────────────────────

practiceTitleSuffix turns a technology into the ephemeral assessment's title.

### `func attemptStatusFor`

attemptStatusFor maps a practice session status to assessment_attempts.status.

### `func sessionStatusFromAttempt`

sessionStatusFromAttempt is the inverse of attemptStatusFor.

## repo_db_test.go

### `func TestRepo_SessionItemsRoundTrip`

Practice items live in attempt_answers, which has no ordering column of its
own: position comes from the linked assessment_questions row. These tests
run the real schema end to end.

A second session for the same technology must not collide on the slug.

## routes.go

### `type Router`

Router mounts the practice HTTP API. Service is exported so other packages
(e.g. interviewprep, which delegates its conceptual round to a practice
session) can be handed the concrete *Service — mirrors mentoring.Router.

Session creation and listing are no longer routed here directly: every
practice session is created through interviewprep.CreatePlan now (quick or
targeted mode), which wraps it in a Plan. Only the endpoints the round-
answering UI hits directly (fetch one session, answer an item, mark status)
stay public.

### `const PermUse`

PermUse is the permission code gating the practice API and every flow that
spends practice/LLM quota (e.g. interview prep).

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the practice API, gated on practice.use — the same
permission code the frontend's nav entry and <AccessGate> already check,
enforced again here since UI gates are UX, not security.

## service.go

### `const questionBankMaxAgeDays, questionBankCanonicalSize, maxPointsPerAnswer`

questionBankMaxAgeDays bounds how stale a shared bank can be before a
fresh LLM generation replaces it.

questionBankCanonicalSize is generated on a cache miss — larger than
any single request needs, so the same bank row serves a range of
question_count values by slicing.

maxPointsPerAnswer caps the ledger rows one graded answer can write.

### `var difficulties`

difficulties is the ladder an exhausted bank climbs one rung of.

### `func (Service) GetSession`

GetSession thinly wraps the repo so external callers going through Service
(e.g. interviewprep, which delegates its conceptual/behavioral round to a
practice session) don't need a separate *Repo dependency for this one read.

### `func (Service) CreateSession`

category is CategoryTechnical or CategoryBehavioral — it picks both the
question-generation prompt here and the grading rubric in reviewAnswer,
so a behavioral round reuses this exact same engine end to end, just
steered by a different pair of prompts.

### `func questionBankKey`

questionBankKey normalizes technology for cache lookups so "Go", " go ",
and "GO" all hit the same shared bank row.

### `func nextDifficulty`

nextDifficulty is the rung above d; the top rung stays put.

### `func unseen`

unseen keeps the first occurrence of each question the user has not seen,
and marks what it keeps as seen so the same question never repeats within
one selection either.

### `func (Service) unseenFromBanks`

unseenFromBanks returns the cached questions at one difficulty the user has
not seen, and whether any bank exists there (false means a genuine cold miss,
true with too few questions means the user exhausted it).

### `func (Service) pickQuestions`

pickQuestions is cache-first and never serves a question the user has seen.
Banks at the requested difficulty serve first; when the user has used them
up it moves one level up, and only if that is still short does it generate
once and cache the result for every later user. Generation is shareable
across users (unlike per-answer feedback), which keeps LLM cost flat as
traffic grows.

A failed seen-lookup fails the request: serving a repeat is the bug being prevented.

Non-fatal: this session still gets its questions; the next request regenerates.

### `func (Service) SubmitAnswer`

SubmitAnswer saves and grades one answer; source is the knowledge-ledger
source (knowledge.SourcePractice or SourceRound) the result is recorded under.

The item may already have an answer (user_answer IS NULL guard in SaveAnswer).
Return the existing item with its cached feedback rather than a 404.

The answer is the user's own text: without AI consent it is saved but never sent to the model.

Feedback is already stored (shouldn't happen on a freshly saved answer, but
guard defensively in case of concurrent requests).

Feedback failure is non-fatal; item is saved, feedback_at stays NULL.

### `func (Service) noteKnowledge`

noteKnowledge writes what the grader already said into the ledger. Only
technical answers name knowledge points; behavioral ones are skipped.

The grader named no points: the question's own point takes the overall result.

### `func limitPoints`

limitPoints trims grader-supplied labels to what the ledger accepts.
