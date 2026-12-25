# backend/internal/srs

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## daily.go

### `const SourceAIDaily, DailyCardCount, DailyCardCandidates, ...`

Daily AI cards: once a day, for each student who studied recently, an AI
call turns what they studied into DailyCardCount new flashcards (see
jobs/handlers/srs_daily.go). Cards are stored like any other card, so SM-2
scheduling and the review UI need nothing special.

SourceAIDaily is the srs_items.source_type of generated daily cards.

DailyCardCount is how many new cards a student gets per day.

DailyCardCandidates is how many cards the AI is asked for, so dropping
duplicates of existing cards still leaves DailyCardCount.

DailyDedupeWindow is how many of the student's latest cards are checked
(and shown to the AI) to keep new cards unique.

dailyAvoidShown is how many of those fronts are listed in the prompt.

### `func DailyPromptContext`

DailyPromptContext is the user prompt for the daily-cards call: what the
student studied, plus questions they already have so the AI picks new ones.

### `func ParseDailyCards`

ParseDailyCards turns the AI's JSON reply into at most DailyCardCount cards,
dropping blanks and any card whose front matches an existing front (or an
earlier card in the same reply) once case, spacing and punctuation are
ignored.

### `func normalizeFront`

normalizeFront lowercases and strips everything but letters and digits, so
"What is  TCP?" and "what is tcp" compare equal.

## drill_db_test.go

### `func TestGetDueCards_RanksLapsesUncapped`

GetDueCards ranks a card with repeated failed reviews above an equally
overdue clean card, excludes cards not yet due, and is not capped.

## handler.go

### `func (Handler) SetReviewHook`

SetReviewHook installs the post-review callback (see Repo.OnReview).

### `var writeDomainError`

writeDomainError maps domain errors to HTTP responses.

### `func (Handler) GetDueCards`

GetDueCards handles GET /api/srs/due.
Returns every card due today or earlier, weakest first.

### `func (Handler) GetStrugglingCards`

GetStrugglingCards handles GET /api/srs/struggling.
Returns up to 5 cards the student keeps failing, most failed first.

### `func (Handler) ReviewCard`

ReviewCard handles POST /api/srs/review.
Accepts a ReviewRequest, runs the SM-2 algorithm, persists the new schedule,
and returns the updated ReviewResult.

### `top of file`

decodeJSON decodes r.Body into dst. Writes 400 and returns false on error.

## models.go

### `type Card`

Card is one spaced-repetition flash card belonging to a user.

YYYY-MM-DD

Lapses is how many of this card's reviews were failures (quality <= 1).

### `type ReviewRequest`

ReviewRequest is the payload sent when a student reviews a card.
Quality maps to the SM-2 grades:

	0 = Again (complete blackout)
	1 = Hard  (incorrect but close)
	2 = Good  (correct with hesitation)
	3 = Easy  (perfect recall)

### `const ModeFlashcard, ModeMCQ, ModeFreeText`

Review modes recorded with an attempt.

self-graded: reveal the answer, rate it

picked one of several options

typed (or spoken) answer

### `type Attempt`

Attempt is how a review was answered. It is stored with the review in the
completions log so the student's actual answer survives the grade.

one of the Mode* constants; empty means flashcard

the option picked or the text typed; empty for flashcard

### `func (Attempt) Normalized`

Normalized returns the attempt with an empty mode defaulted to flashcard,
or ok=false when the mode is unknown.

### `type ReviewResult`

ReviewResult is returned after a card is reviewed.

### `type DueCardsResponse`

DueCardsResponse is the payload returned by GET /api/srs/due.

### `type CreateCardRequest`

CreateCardRequest is what other packages pass to create a card; there is no HTTP
route, so a client can never choose the annotation or question a card links to.

## problem.go

### `type Execer`

Problem revisions share the srs_items / completions tables with cards: one
srs_items row (subject_type 'problem', subject_id = topic tag) holds the next
due date, and one completions row per revision (seq = revision number).

Execer is the part of pgxpool.Pool / pgx.Tx the problem helpers need.

### `const ProblemDueSQL, ProblemReviewCountSQL, ProblemReviewsSQL`

Scalar subqueries over a user_topics row aliased "ut".

ProblemDueSQL is the next revision date, NULL when none is scheduled.

ProblemReviewCountSQL is the number of revisions done.

ProblemReviewsSQL is the dated revisions in order, never NULL.

### `func SetProblemDue`

SetProblemDue schedules the next revision of a problem; nil clears it.

### `func SetProblemDues`

SetProblemDues schedules the next revision of many problems at once; dues[i]
belongs to topicTags[i] and nil entries are skipped.

### `func AddProblemReview`

AddProblemReview records revision number seq, done at at.

### `func SetProblemReviewDate`

SetProblemReviewDate re-dates revision number seq.

### `func DeleteProblemReview`

DeleteProblemReview removes revision number seq.

### `func ClearProblems`

ClearProblems removes every revision and the due date of the given topic tags.

### `func DeleteTopics`

DeleteTopics removes the revisions and due dates every user holds on the given
topic tags, for when the topic itself is deleted.

## repo.go

### `type Repo`

OnReview, when set at startup, is told about every committed card review
(the knowledge ledger listens; it imports srs, so srs cannot import it).

### `var ErrNotFound`

ErrNotFound is returned when a card does not exist or does not belong to the
requesting user.

### `const cardSelect`

cardSelect is the shared SELECT for every card read. lapses (failed reviews,
quality <= 1) is computed per card here so ranking, the struggling list and
the JSON all use one definition. Callers append WHERE/ORDER BY.

### `const lapseWeight`

lapseWeight is how many overdue days one failed review is worth when
ranking due cards weakest-first.

### `const strugglingMinLapses, strugglingLimit`

strugglingMinLapses is the failed-review count that marks a card as a
persistent struggle.

strugglingLimit caps the struggling list.

### `func (Repo) GetDueCards`

GetDueCards returns every card due today or earlier, weakest first: overdue
days plus weighted lapse count, then lowest ease factor. Not capped; the
review UI decides how many to show.

### `func (Repo) GetStrugglingCards`

GetStrugglingCards returns up to strugglingLimit cards (due or not) the
student keeps failing, most failed first.

### `func (Repo) GetDueCardsBySource`

GetDueCardsBySource returns one page (limit, offset) of the cards due today
or earlier for the given user, restricted to one source_type, with the total
due count so the caller can page across it and a second list. Filtering
happens in SQL before the LIMIT; filtering GetDueCards' results in Go instead
would starve a source_type behind whichever cards sort first.

### `type rowQuerier`

rowQuerier is satisfied by both *pgxpool.Pool and pgx.Tx.

### `const insertCardSQL`

insertCardSQL inserts a card and returns the full row (a new card has no lapses).

### `func (Repo) CreateCard`

CreateCard inserts a new SRS card for the user and returns the full row.

### `func CreateCardTx`

CreateCardTx inserts a card inside the caller's transaction, so a card and
the annotation it revises commit or roll back together.

### `func CreateCardsTx`

CreateCardsTx inserts several cards in the caller's transaction with one
pipelined round trip (not one per card).

### `func DeleteUnreviewedByAnnotationTx`

DeleteUnreviewedByAnnotationTx removes the annotation's card unless the
student has already reviewed it; a reviewed card carries history worth
keeping.

### `func (Repo) UpdateCardAfterReview`

UpdateCardAfterReview writes the new SM-2 scheduling values after a review
and logs the review to completions (backs the /api/activity timeline) in
the same statement — a separate INSERT after this UPDATE could commit the
scheduling change while losing the history row on failure. nextDue is a
YYYY-MM-DD string; quality is the raw SM-2 grade in [0, 3]; attempt
(already Normalized) is stored beside it.

### `func (Repo) GetCard`

GetCard returns one card by ID, verifying it belongs to userID.

### `const maxDueCards`

ponytail: the handler truncates after loading every due card, so the response is
bounded but the query is not. Move the limit into SQL if backlogs reach thousands.

### `func MaybeCreateCard`

MaybeCreateCard creates an SRS card for a user+question pair only if one does
not already exist. It is called from the assessment package after a wrong
answer is recorded and must be safe to call with a nil questionID (in which
case the check is skipped and the card is always inserted).

### `func (Repo) RecentFronts`

RecentFronts returns the fronts of the user's newest cards, newest first —
the set a freshly generated card must not duplicate.

### `func (Repo) CountBySourceSince`

CountBySourceSince counts the user's cards of one source_type created at or
after since — the "already generated today" check for daily AI cards.

### `func (Repo) CreateCards`

CreateCards inserts all cards in one transaction, so a day's batch is
either fully stored or not at all.

## routes.go

### `const PermUse`

PermUse is the permission code gating the SRS card API and its MCP tools.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the SRS API onto the given router, gated on
content.srs — the same permission code the frontend's nav entry and
<AccessGate> already check, enforced again here since UI gates are UX, not
security. The caller is responsible for applying RequireAuth + RequireCSRF
before this.

## service.go

### `func SM2`

SM2 applies the SM-2 spaced-repetition algorithm and returns the new
scheduling values to persist on the card.

quality must be in [0, 3]:

	0 = Again — complete blackout; restart from scratch.
	1 = Hard  — incorrect but the answer was close.
	2 = Good  — correct with hesitation.
	3 = Easy  — perfect recall.

The function never panics; out-of-range quality values are clamped to [0, 3].

Again: full reset, ease factor unchanged.

Hard: reset repetition counter, penalise ease factor.

Good: advance the interval, keep ease factor.

3 = Easy

Easy: advance the interval, boost ease factor.

### `func ReviewCard`

ReviewCard runs the SM-2 algorithm against a card's current scheduling
state, persists the result, and returns the new schedule. Shared by the
HTTP handler (POST /api/srs/review) and the MCP mark_revision_result tool
so both paths reschedule identically without one calling the other over
HTTP.

## service_test.go

### `func TestSM2`

SM2 is pure, so it is checked here without a database (DB-backed review
behaviour lives in drill_db_test.go): its quality→schedule mapping is
exactly what gets persisted into completions on every review.

## service.go

### `const maxIntervalDays`

SM-2 multiplies the interval on every good answer. Without a cap, repeated "easy" answers overflow into dates Postgres rejects, so it stops at 3650 days.
