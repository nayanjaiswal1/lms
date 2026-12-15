# backend/internal/feedback

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## feedback_db_test.go

### `func TestSubmitKinds`

TestSubmitKinds: a rating and an experience report on the same subject are
separate rows, each read back by its kind, and each kind only accepts its
own answer.

## helpful_db_test.go

### `func TestLessonHelpfulOnlyEnrolledAndOneVote`

A learner not enrolled in the lesson's course is refused (ErrForbidden); an
enrolled learner's second vote replaces the first, leaving one row.

## helpful_test.go

### `func TestValidateAnswerHelpful`

Kind `helpful` takes only `helpful` (and a comment), needs it unless skipping,
and no other kind accepts `helpful`.

## service.go

### `func (Service) Submit` (lessons)

Subject `module` (a lesson) is paired with kind `helpful` both ways. The vote
is refused unless the caller is enrolled in the course that owns the lesson,
in the caller's org (`Repo.EnrolledInModuleCourse`), so the author-side
aggregate only counts real learners.

## handler.go

### `func (Handler) SubmitFeedback`

SubmitFeedback handles POST /api/feedback (body: SubmitRequest) — creates or
updates the caller's rating or experience report, or an explicit skip, for
a course, assessment, lab, mentor or mentor session.

### `func (Handler) ListFeedback`

ListFeedback returns recent public reviews (rating + comment) for a
subject — e.g. the "Recent feedback" list on a mentor profile page.
Optional ?limit= query param, clamped server-side.

### `func (Handler) GetMyFeedback`

GetMyFeedback handles GET /api/feedback/{subjectType}/{subjectID}/me?kind=
(kind defaults to rating) — the caller's own answer. Responds 200 with a
null feedback field (not 404) when they haven't answered or skipped yet,
the frontend's signal to show the prompt.

## models.go

### `type Kind`

Kind enumerates the kind of feedback. Must stay in sync with the
feedback.kind CHECK constraint in backend/db/migrations/025_full_schema_consolidation.sql.

### `type Experience`

Experience is the answer to an experience report ("did anything go wrong?").
Must stay in sync with the feedback.experience CHECK constraint (migration 066).

### `func IsValidKind`

IsValidKind reports whether k is a whitelisted feedback kind.

### `type SubjectType`

SubjectType enumerates the kinds of entities a learner can leave feedback
on. Must stay in sync with the feedback.subject_type CHECK constraint
(migration 066).

### `func IsValidSubjectType`

IsValidSubjectType reports whether st is one of the whitelisted subject
types the feedback table accepts.

### `type Feedback`

Feedback is a single learner's rating/comment (or explicit skip) for a
course, assessment, lab, mentor or mentor session: a 1-5 rating (kind
rating) or an experience answer (kind experience), plus optional comment.

### `type SubmitRequest`

SubmitRequest is the body of POST /api/feedback. Kind defaults to rating.
A rating needs Rating (1-5), an experience report needs Experience; either
may instead be skipped. Comment is always optional.

### `type PublicReview`

PublicReview is one written review of a subject, shown to any org member
browsing that subject (e.g. the "Recent feedback" list on a mentor
profile) — reviewer identity included, since feedback here is always
within-org (an org member's own colleagues/mentors), never a public
stranger-facing listing. Only feedback with both a rating and a comment
qualifies; a bare star rating with no text isn't a "review".

## repo.go

### `func (Repo) Upsert`

Upsert records (or updates) userID's feedback of req.Kind for a subject.
A skip sets skipped_at; a later real answer overwrites it and clears it.

### `func (Repo) ListPublic`

ListPublic returns the most recent written reviews (rating + comment, both
required) for a subject, newest first — the reviewer's current name and
role at read time, not as of when they wrote it.

### `func (Repo) GetMine`

GetMine returns userID's own feedback of one kind for a subject.
Returns ErrNotFound if they have neither answered nor skipped it yet.

## routes.go

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the feedback API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware, so any
authenticated org member (student/instructor/admin/mentor) can submit and
read their own feedback — there is no extra role gate here.

Ratings and experience reports share one resource, told apart by kind.

## service.go

### `var ErrInvalid`

ErrInvalid signals a request that failed validation before reaching the
database (unknown subject type, missing rating, out-of-range rating).

### `var ErrForbidden`

ErrForbidden signals the caller isn't eligible to rate this subject (only
enforced for subject_type=mentor today — see MentorshipVerifier).

### `type MentorshipVerifier`

MentorshipVerifier is the narrow capability feedback needs from the
mentoring package to gate mentor ratings: a student may only rate a mentor
who has actually been assigned to them at some point. Declared here
(rather than importing mentoring directly) so feedback stays a leaf
dependency — mentoring.Service satisfies this interface structurally.

### `func (Service) Submit`

Submit validates and persists userID's feedback for a subject: exactly one
answer for its kind (a 1-5 rating, or an experience value) unless skipped,
in which case no answer. Rating a mentor additionally requires that mentor
to have actually mentored userID.

### `func validateAnswer`

validateAnswer enforces one answer matching the kind, or none when skipping.

### `func (Service) GetMine`

GetMine returns userID's own feedback of one kind for a subject.

### `const defaultReviewLimit, maxReviewLimit`

defaultReviewLimit/maxReviewLimit bound the ?limit= query param on
ListPublic — a caller passing 0 or omitting it gets the default; anything
above the max is clamped rather than rejected, since there's no harm in a
caller asking for "too many" reviews.

### `func (Service) ListPublic`

ListPublic returns the most recent written reviews for a subject, visible
to any authenticated org member (same no-extra-gate policy as Submit/GetMine).
