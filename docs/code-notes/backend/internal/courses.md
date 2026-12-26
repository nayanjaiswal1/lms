# backend/internal/courses

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## check_attempt_db_test.go

### `func TestInsertCheckAttemptKeepsHistory`

TestInsertCheckAttemptKeepsHistory: the first submit creates the module's
knowledge-check assessment and question; every later submit (same question,
same student) adds another answer instead of failing on the per-attempt key;
a passed question is reported once; a changed lesson spec re-versions the
question instead of creating a second one.

## duration_db_test.go

### `func TestApplyCourseDurations`

Titles and schedules that already state a timeline become duration_days; a duration someone set is kept.

a bundle course keeps its authored title (it is the release content) and still gets its duration

## handler.go

### `const PermissionManageRefunds`

PermissionManageRefunds gates POST .../refund — mirrors
backend/db/migrations/024_receipts_refunds.sql.

### `const PermissionViewAnalytics`

PermissionViewAnalytics gates the instructor/org analytics endpoints.

### `const PermissionCreate, PermissionEdit, PermissionPublish, ...`

Course authoring codes. PermissionEdit also gates the drafts view of
bundles and the full tree of unpublished courses.

### `type CheckoutRequest`

500 MB

CheckoutRequest is what the courses handler asks a CoursePurchaser to
start. Provider selects which registered payments.Provider handles the
checkout ("" = the registry's default); CouponCode is optional and
re-validated/recomputed server-side regardless of what a client displayed.

### `type CheckoutSession`

CheckoutSession is the result of starting a checkout. Exactly one of
RedirectURL (a hosted checkout page, e.g. Stripe) or ClientParams (fields a
client-side SDK needs, e.g. Razorpay Checkout.js) is populated — unless
Status is already "completed" (a zero-total, fully-coupon-covered
purchase), in which case neither is, since there was nothing to redirect
the student to.

"pending" | "completed"

### `type PurchaseStatus`

PurchaseStatus is polled by the frontend's checkout return page — the
gateway redirect itself never grants access; only a webhook-confirmed
"completed" status (reflected here) does.

### `type Receipt`

Receipt is a completed purchase's receipt data. No tax breakdown or GSTIN
fields — the platform has no GST registration yet, so this is a plain
payment receipt, not a tax invoice (see docs/infrastructure.md Payments).
CourseTitle is deliberately absent: the page rendering a receipt already
has the course loaded from its own fetch, so this doesn't duplicate it.

### `type CoursePurchaser`

CoursePurchaser is the narrow capability the courses package needs from
mentoring.Service to run a paid-course purchase end to end. It is defined
here (rather than importing the concrete mentoring package) to avoid an
import cycle: mentoring imports courses for the Enrollment type and
CreateEnrollmentTx. Unlike the interface this replaced, the DTOs above are
concrete types owned by this package, so mentoring.Service (which already
imports courses) can implement this without any `any`-boxing.

### `type conflictError`

conflictError is satisfied by mentoring's ErrAlreadyPurchased (and any
future sentinel error that represents "this is a conflict, not a server
fault") without courses needing to import mentoring's concrete error type.

### `type refundClientError`

refundClientError is satisfied by mentoring's clientErr (via errors.As) —
a refund request the client can fix (e.g. the purchase isn't completed
yet), not a server fault — without courses needing to import mentoring's
concrete error type.

### `func NewHandler`

NewHandler wires the courses handler. coupons is imported directly (unlike
mentoring) since coupons is a leaf package — it depends on neither courses
nor mentoring, so courses -> coupons introduces no cycle, and PreviewCoupon
can call it without any interface-boxing indirection. rdb backs the
per-user coupon-attempt limit (see limitCouponAttempts) — the IP-keyed
RateLimit middleware cannot carry that, since every browser-facing call
arrives from the Next.js server on one shared address. authzSvc backs the
payments.manage_refunds gate on the refund route only (see routes.go).

### `func (Handler) recordAudit`

recordAudit writes the learner's own enrollment changes to the audit log so
admins can see them on the user's Audit tab. Best-effort: a logging failure
must never fail the enrollment itself.

### `func WriteModuleLocked`

WriteModuleLocked answers a ModuleLockedError. It is an httputil.ErrHook,
shared by every package that gates on CheckModuleAccess.

### `type courseCreateReq`

─── Course CRUD ──────────────────────────────────────────────────────────────

### `func (Handler) GetCourseBySlug`

GetCourseBySlug resolves a course by its URL slug for the current viewer,
folding in enrollment/progress/review — the single call the course detail
page needs instead of fetching the whole catalog to find one course by
slug plus several more per-course round trips.

### `func (Handler) ListCourses`

role=instructor means "courses I author" (pickers that list the caller's
own courses). The /courses/{slug}/edit* pages do not use it: they resolve
the slug with GET /api/courses/by-slug/{slug} (getCourseDetailBySlug),
which returns drafts to anyone holding courses.edit, and gate on the
permission code. Filtering by creator there 404'd editors on courses
someone else created and on any course past the first page of 20. Any other
value, including no role param, is the general browse listing, which
ListCourses restricts to published courses regardless of filter.Status.

### `func (Handler) ListPublicCourses`

ListPublicCourses serves the anonymous landing-page catalog. No auth and no
org scope — the repo only ever returns published courses with is_public set.

### `func (Handler) GetPublicCourseTree`

GetPublicCourseTree serves a public (is_public, published) course's full
section/module tree with no auth — backs the anonymous course-learning
flow (docs/anonymous.md). content_body comes back inline exactly like the
authenticated tree; the frontend only renders it for notes/system_design
modules and prompts sign-in for video/pdf/assessment/lab, since those need
a signed URL or a session tied to a real user that an anonymous visitor
doesn't have.

### `func (Handler) CreateSection`

─── Sections ─────────────────────────────────────────────────────────────────

### `type moduleCreateReq`

─── Modules ──────────────────────────────────────────────────────────────────

### `func validStorageKey`

validStorageKey reports whether key is an object key inside orgID's own
prefix. Keys minted by PresignedUploadURL/UploadAsset always are; anything
else would let an author point a module at another tenant's object.

### `func (Handler) checkModuleRefs`

checkModuleRefs records field errors for a storage_key outside the caller's
org prefix or an assessment_id that is not in the caller's org.

### `func (Handler) UpdateModule`

Lab modules are provisioned outside this endpoint (see ModuleTypeLab)
but must remain editable once they exist on a course.

### `func (Handler) UpdateModuleLabRequired`

UpdateModuleLabRequired toggles a lab module's per-placement Required flag.

	PATCH /api/modules/{moduleID}/lab-required

### `func (Handler) SetNotesModuleLab`

SetNotesModuleLab attaches (or, with a null lab_id, detaches) the lab a
notes lesson launches via its [[lab]] marker / right-rail hero.

	PUT /api/modules/{moduleID}/lab

### `func (Handler) GetUploadURL`

─── Upload ───────────────────────────────────────────────────────────────────

### `func (Handler) UploadAsset`

UploadAsset accepts a multipart/form-data upload ("file" field), stores it, and
returns { url, storage_key }. Used by the course-creation wizard for direct uploads.

## handler_ai.go


### `func writeOutlineError`

writeOutlineError maps outline generation failures onto the HTTP contract the
preview UI relies on. The domain sentinels are checked first so a bad input
or a malformed model reply never gets reported as an upstream outage.

Network or unknown upstream failure.

## handler_analytics.go

### `func boundedInt`

boundedInt reads an integer query param. Absent or empty yields def; a
present value that is not an integer in [min,max] records a field error and
yields def so the caller can keep validating the remaining params.

### `func analyticsCourseID`

analyticsCourseID returns the {courseID} path param, or writes a 404 when it
is not a UUID (indistinguishable from a course in another org).

### `func rejectInvalid`

rejectInvalid writes a 422 when any query param failed validation.

### `func (Handler) CourseAnalytics`

CourseAnalytics returns the funnel, per-lesson stats and enrollment trend for one course.

### `func (Handler) CourseHardQuestions`

CourseHardQuestions returns the course's lowest-scoring quiz questions.

### `func (Handler) CourseStudentRisk`

CourseStudentRisk lists a course's students, at-risk by default.

### `func (Handler) OrgCourseAnalytics`

OrgCourseAnalytics returns one summary row per course in the caller's org;
?mine=true limits it to courses the caller created.

### `func (Handler) OrgEnrollmentTrend`

OrgEnrollmentTrend returns org-wide daily enrollments.

## handler_anon.go

### `const maxAnonMigrateItems`

maxAnonMigrateItems bounds how many completed-module/note/reflection
entries one migration call processes — a real anonymous browsing session
on one course can't exceed the course's own module count by much, so this
is generous headroom against a malformed or malicious payload, not a real
usage limit.

### `func (Handler) MigrateAnonProgress`

MigrateAnonProgress folds the client-side progress an anonymous visitor
built up on a public course (docs/anonymous.md) into the now-authenticated
student's real account — the frontend calls this once, right after
login/register, with whatever it finds in localStorage. Enrollment and
module completion are done exactly as Enroll/UpdateProgress would do them
live, so XP/streak/course-completion rewards fire normally; both are
naturally idempotent (CreateEnrollment's ON CONFLICT DO NOTHING,
CompleteModule's wasAlreadyCompleted check), so calling this twice for the
same course is harmless.

Anonymous access was only ever offered for is_public courses — a
migrate call for anything else means the payload was tampered with or
the course changed since the browsing session, either way nothing to
import.

not a real, client-completable module in this course — skip rather than fail the whole batch

Best-effort: SaveLessonNote requires enrollment, which only happens
above for a free course — a note left on a paid is_public course
(an unusual combination) is skipped rather than failing the whole
migration over one item.

## handler_bundles.go

### `const maxBundleCourses`

maxBundleCourses caps one bundle's course list — a bundle is a curated
path, not a catalog dump, and the cap keeps the enroll-in-all insert small.

### `func (bundleReq) validate`

validate checks a create/update body and defaults an empty status to draft.

### `func (Handler) CreateBundle`

─── Instructor ───────────────────────────────────────────────────────────────

### `func (Handler) SetBundleCourses`

SetBundleCourses replaces the bundle's ordered course list in one call.

### `func (Handler) includeDrafts`

ListManagedBundles lists every bundle in the org, drafts included.
─── All authenticated users ─────────────────────────────────────────────────

includeDrafts reads ?include_drafts=true — the editor's view, drafts and
unpublished courses included — which only courses.edit holders may ask for.
Reports false after writing 403 when the caller may not.

### `func (Handler) ListBundles`

ListBundles handles GET /api/bundles[?include_drafts=true].

### `func (Handler) GetBundleBySlug`

GetBundleBySlug handles GET /api/bundles/by-slug/{slug}[?include_drafts=true].

## handler_notes.go

### `const maxLessonNoteLength`

maxLessonNoteLength bounds a student's personal note the same way
maxReflectionLength bounds the reflection box — long enough for real notes,
short enough to keep storage bounded.

### `func (Handler) SaveLessonNote`

SaveLessonNote handles PUT /api/modules/{moduleID}/notes
Creates or updates the authenticated student's personal note overlay for a
module. This is always source="manual" — the AI-written path is the
save_my_lesson_note MCP tool, which calls Service.SaveLessonNote directly.

### `func (Handler) GetMyLessonNote`

GetMyLessonNote handles GET /api/modules/{moduleID}/notes/me
Returns the authenticated student's existing note for a module, if any —
used to prefill the notes panel so revisiting a lesson shows what was
already written instead of a blank box.

## handler_reflections.go

### `const maxReflectionLength`

maxReflectionLength bounds the free-text reflection so a single student
can't write an unbounded blob into the DB — long enough for a genuine
paragraph of reflection, short enough to keep storage (and future
revision-plan/graph processing over this table) bounded.

### `func (Handler) SubmitReflection`

SubmitReflection records (or updates) the authenticated student's free-text
"what did you understand from this lesson" reflection for a notes module.
This is deliberately separate from the mcq/sql knowledge-check questions:
it's ungraded, always-available input captured once per module, meant as
raw signal for a future revision-plan / concept-dependency-graph feature —
the module-complete gate does not depend on it.

### `func (Handler) GetMyReflection`

GetMyReflection returns the authenticated student's existing reflection for
a module (or null if they haven't written one yet), used to prefill the
textarea on page load.

## handler_reviews.go

### `const maxReviewCommentRunes`

maxReviewCommentRunes bounds the optional written review.

### `func validateReview`

validateReview checks a submitted rating and optional comment, returning field errors (nil when valid).

### `func (Handler) SubmitReview`

SubmitReview creates or updates the authenticated student's star rating
for a course. Only enrolled students may rate — this keeps the aggregate
shown on course cards tied to verified course access.

### `func (Handler) GetMyReview`

GetMyReview returns the authenticated user's existing rating for a course,
so the client can pre-select their star choice. 404 if they haven't rated yet.

## handler_reviews_test.go

### `func TestValidateReview`

"" when valid

## handler_revision.go

### `const maxRevisionContentBytes`

maxRevisionContentBytes bounds the stored document (images and PDFs are links, so text stays small).

### `func validRevisionContent`

validRevisionContent requires a TipTap document: a JSON object of type "doc", within the size cap.

### `func (Handler) GetRevisionContent`

GetRevisionContent handles GET /api/courses/{courseID}/revision-content.
Enrolled learners and course staff read it; 404 means nothing written yet.

### `func (Handler) PutRevisionContent`

PutRevisionContent handles PUT /api/courses/{courseID}/revision-content (courses.edit).

## handler_student.go

### `var clientCompletableModuleTypes`

clientCompletableModuleTypes are module types whose "completed" status may
be set directly by the student's client. Lab and assessment modules are
deliberately excluded — those only complete via server-verified events
(lab.Service.VerifyTask, assessment.Service.Submit) that call
Service.CompleteModule themselves, so a client can never PATCH its way to
finishing a lab or assessment without actually doing it.

### `func (Handler) GetModuleContent`

GetModuleContent serves module content to enrolled students (or free-preview viewers).

### `func (Handler) Enroll`

Enroll enrolls the authenticated student in a free course.

### `func (Handler) StartCheckout`

StartCheckout begins a paid-course purchase: validates the course and any
coupon code, opens a checkout with the requested (or default) payments
provider, and returns what the frontend needs to send the student to
finish paying. It does NOT grant access — only a webhook-confirmed
purchase (see PurchaseStatus) does, since a real gateway confirms
asynchronously and the request/response here only starts that process.
Free courses must go through Enroll instead — that endpoint stays
402-blocked for paid courses, and this one is 400-blocked for free
courses, so each course only ever has one valid path to access.

Checkout is a coupon oracle too — it answers "is this code real?" just
as PreviewCoupon does, so it shares the same per-user attempt budget.

A coupon rejected at checkout-start is the client's problem to fix,
not a server fault — the code may have expired, been exhausted, or
been redeemed by this student between preview and purchase.

### `func (Handler) limitCouponAttempts`

limitCouponAttempts enforces a per-user budget on coupon-code guesses and
reports whether the caller should stop. Keyed on the user, not the client
IP: every browser-facing call reaches this service from the Next.js server,
so an IP-keyed limit would let one attacker exhaust the budget for the
entire user base while never singling themselves out (the same reasoning
behind auth.Handler.limitByAccount).

### `func (Handler) allowOrReject`

allowOrReject spends one unit of the user's budget in bucket and, when it is
exhausted, writes the 429 + Retry-After and returns true.

### `func (Handler) userRateLimit`

userRateLimit is middleware applying a per-user budget to a route group.

### `func writeCouponError`

writeCouponError maps the coupons package's sentinel errors to their HTTP
response and reports whether it recognized err — shared by PreviewCoupon
and StartCheckout so the two can never disagree about what "this coupon is
expired" looks like to a client.

### `func (Handler) PurchaseStatus`

PurchaseStatus is polled by the frontend's checkout return page after a
gateway redirect (or Checkout.js modal close) — the redirect itself never
grants access, only a webhook-confirmed "completed" status does, which may
arrive slightly after the redirect.

### `func (Handler) GetReceipt`

GetReceipt returns a completed purchase's receipt — the caller's own
purchase only (see mentoring.Service.GetReceipt), regardless of course.

### `func (Handler) RefundPurchase`

RefundPurchase reverses a completed purchase via the gateway and revokes
the enrollment it granted. Staff-only — gated by payments.manage_refunds
in routes.go; never self-serve, so a human always reviews the request
before money moves.

### `func (Handler) PreviewCoupon`

PreviewCoupon validates a coupon code against a paid course and returns the
discount it would apply — advisory only, re-validated and recomputed
server-side again at webhook confirmation, so a client can never trust
(or forge) the discount shown here into a lower actual charge.

### `func (Handler) MyEnrollments`

MyEnrollments returns a page of the courses the authenticated student is enrolled in.

### `func (Handler) ArchiveEnrollment`

ArchiveEnrollment hides or restores the caller's enrollment in My Courses; access and progress stay.

### `func (Handler) Unenroll`

Unenroll leaves a free course and deletes the caller's progress in it; a paid or group-assigned
enrollment is rejected with 409.

### `func (Handler) UpdateProgress`

UpdateProgress updates module progress for the authenticated student.
When a video/pdf/notes module is marked completed, XP is awarded and streak
is updated; if that finishes the entire course, course-completion XP fires
too. Lab and assessment modules reject a client-submitted "completed" status
— those only complete through server-verified events (see
clientCompletableModuleTypes).

SkipChecks is the learner's own "hide knowledge checks" preference
(client-side setting) — it only ever relaxes their own gate.

A notes lesson carrying a required lab completes through the lab
(finalizeTaskPass), never by a direct client call.

A notes module authored with an embedded ```knowledge-check block
(see contentpipeline/generator/render_lesson.go) can't be marked
complete until every required question has a recorded correct
attempt — checked server-side (not just the UI button's disabled
state) so a direct API call can't skip the questions, same
rationale as the clientCompletableModuleTypes check above.

### `func (Handler) GetMyProgress`

GetMyProgress returns the authenticated student's aggregate and per-module
progress in a course.

### `func (Handler) RecordCheckAttempt`

RecordCheckAttempt records one submit of an embedded lesson knowledge-check
question (right or wrong — every attempt is kept for future analytics).
MCQ answers are graded here, server-side, against the module's stored
answer key, so a client can't fake a pass. "sql" questions have no
server-side executor (see backend/internal/assessment/executor.go, which
has no "sql" language entry either) — ClientCorrect is trusted only for
that type, the same trust level the pre-existing sql-challenge lesson
segment already ships for SQL grading.

### `type checkAttemptResponse`

checkAttemptResponse is a recorded attempt plus, once it is correct, the
question's explanation (withheld from the lesson body until then).

### `func (Handler) GetMyCheckProgress`

GetMyCheckProgress returns the knowledge-check question IDs the
authenticated student has ever answered correctly for a module — used to
seed the frontend's Mark-Complete gate on page load without re-asking
already-passed questions.

### `func (Handler) GetNextTopic`

GetNextTopic serves the "what to learn next" card: the course the student
should pick up next, by rule (see Service.GetNextTopic). The optional `skip`
query param is a comma-separated list of course ids already shown.

### `func (Handler) GetAllProgress`

GetAllProgress returns all student progress for a course (instructor/mentor view).

## handler_translations.go

### `const maxTranslationBodyLength`

maxTranslationBodyLength matches the practical ceiling of an authored
lesson body; larger payloads are rejected before reaching the database.

### `var localePattern`

localePattern mirrors the CHECK constraint in migration 049 so a bad locale
is a 422 with a field message, not a database error.

### `func (Handler) ListModuleTranslations`

ListModuleTranslations serves the signed-in learner's and instructor's view
of a lesson's available languages.

A learner reads a lesson's translations only when they could read the lesson itself (enrolled or free preview).

### `func (Handler) ListPublicModuleTranslations`

ListPublicModuleTranslations backs the language switcher on anonymous
lessons (docs/anonymous.md); no auth, public + published courses only.

### `func (Handler) PutModuleTranslation`

PutModuleTranslation creates or replaces one language version of a lesson.

### `func (Handler) DeleteModuleTranslation`

DeleteModuleTranslation removes one language version of a lesson.

## knowledgecheck.go

### `type knowledgeCheckBlockSource`

A lesson's ```knowledge-check block is authored with its answer key
(`correct`) and per-question `explanation`. Neither may reach a learner
before they answer: mcq grading is server-side (RecordCheckAttempt), and the
explanation is returned with a correct attempt, or with a wrong one once the
learner has missed that question twice (`explainAfterWrongTries`): the first
miss gets a nudge to reread, the second gets the reasoning instead of leaving
them guessing. InsertCheckAttempt counts the wrong tries in the same
transaction as the insert. Learner-facing reads rebuild
every block from the allowlist views below instead of stripping known keys,
so a field added to the authoring format stays server-side by default.

ponytail: sql questions are graded in the browser (no server SQL executor),
so their starter/solution/explanation must ship; revisit when one exists.

### `func RedactKnowledgeChecks`

RedactKnowledgeChecks rebuilds every knowledge-check block of a lesson body
from the learner-safe allowlist. A block that cannot be parsed is dropped:
failing closed beats shipping an unreviewed answer key.

### `func knowledgeCheckExplanation`

knowledgeCheckExplanation returns the authored explanation of one question,
or "" when the body has none.

### `func redactModuleForLearner`

redactModuleForLearner applies RedactKnowledgeChecks to a module's body.

### `func redactTranslationsForLearner`

redactTranslationsForLearner is redactModuleForLearner for translations.

### `func (KnowledgeCheckQuestion) MarshalJSON`

MarshalJSON is the wire allowlist of a module's knowledge-check entry: the
id and type only, never the answer key. Storage and grading keep using the
full struct through storedKnowledgeCheck.

### `type storedKnowledgeCheck`

storedKnowledgeCheck has KnowledgeCheckQuestion's fields without its
MarshalJSON, for the persisted question version that grading reads back.

## knowledgecheck_db_test.go

### `func kcFixture`

kcFixture seeds a published, public course with one lesson carrying kcBody
and an enrolled learner.

### `func TestLessonReadsCarryNoKnowledgeCheckAnswerKey`

Every learner-facing read of a lesson (module fetch, course tree, public
tree, translations) serves the question but never its answer key or
explanation; the body around the block is untouched.

The sentinel is also an option id, so it appears once per block at most
as an option, never as the key.

### `func TestCorrectCheckAttemptReturnsExplanation`

A correct attempt returns the explanation withheld from the lesson body; a
wrong one does not.

### `func TestModuleTranslationsRequireLessonAccess`

A learner who is not enrolled (and the lesson is not a free preview) cannot read its translations;
the enrolled learner can.

## models.go

### `const StatusDraft, StatusReview, StatusPublished, ...`

ModuleTypeCoding modules hold LeetCode-style practice problems
(internal/codingpractice). The content pipeline creates them and only an
accepted submission for every problem completes them.

ModuleTypeLab modules are provisioned through the labs domain (see
db/fixtures + internal/labs), never created via the generic
CreateModule endpoint — only UpdateModule needs to recognize it so
existing lab modules stay editable.

### `func IsValidDifficulty`

IsValidDifficulty is the single source of truth for the allowed difficulty values.

### `type Course`

DurationDays is how many days the course runs or takes; nil = self-paced.

Instructor is the hover-card preview; only set by the catalog and
enrollment list queries, omitted elsewhere.

EnrollmentCount powers the catalog "popular" sort; only set by the list queries.

DisableCodeRun locks the in-lesson code runner for every code block in
this course — the instructor's kill switch when a language's Piston
execution isn't appropriate for the material (e.g. security exercises
that show exploit code students shouldn't get a free sandbox to run).
Static code blocks and the language switcher itself are unaffected.

DisableReflection hides the "Reflect" box on every notes lesson in this
course and lifts ModuleCompleteButton's gate on it — mirrors
DisableCodeRun (default false = reflection shown and required before a
notes lesson can be marked complete). Instructors flip this on for
courses where the free-form reflection doesn't fit (e.g. reference/skim
material).

DisableKnowledgeCheck hides the embedded knowledge check on every notes
lesson in this course and lifts its Mark Complete gate (UpdateProgress).

EnforceSequential locks each module until every earlier required module
is complete (see Service.CheckModuleAccess).

### `type CourseReview`

CourseReview is one student's star rating (1-5) for a course. A user may
have at most one review per course (see UNIQUE constraint) — resubmitting
updates the existing row rather than creating a new one.

optional written review; "" when none

### `type CourseSection`

optional group heading (canonical section_group); nil = ungrouped

### `type CourseModule`

LabID links a type='lab' module to its lab_definitions row (see
migration 044_course_library.sql). Resolution/completion go through
this, never lab_definitions.module_id, so one published lab can be
placed (referenced) in more than one module/course — see
labs.Repo.GetLabByModuleID.

LabIsRequired gates "required to complete this section" per placement
— the same lab can be required in one course and optional in another.

Locked marks a module hidden by an enforce_sequential course; set on read.

CopiedFromModuleID is set on a notes module inserted by
library.Service.Attach as a copy of another module's content_body
(docs/debug-labs.md L1 "Notes lesson: Copy"). nil for every other kind
of module, including referenced labs/quizzes.

Problems names what a type='coding' module holds, so the course outline can list them.

### `type ModuleProblem`

ModuleProblem is one practice problem as the course outline lists it.

### `type KnowledgeCheckQuestion`

KnowledgeCheckQuestion is one entry of a notes module's knowledge_check
jsonb column — the server-side grading/gating key for an embedded question
authored via a lesson's ```knowledge-check fenced block (see
contentpipeline/generator/render_lesson.go). Correct is populated only for
"mcq" questions; "sql" questions have no server-side executor to verify
against (see backend/internal/assessment/executor.go), so they carry no
answer key and stay client-graded like the pre-existing sql-challenge
lesson segment already does.

### `type LessonCheckAttempt`

LessonCheckAttempt is one row of lesson_check_attempts — a single submit of
one knowledge-check question, correct or wrong.

### `type LessonReflection`

LessonReflection is one student's free-text "what did you understand from
this lesson" reflection for a notes module — captured at the bottom of
every lesson page, below the mcq knowledge-check. Ungraded, one row per
(user, module); resubmitting replaces the previous answer rather than
accumulating a history, since only the student's current stated
understanding matters to a future revision-plan / concept-dependency-graph
reader, which does not exist yet — this table only captures the raw input.

Source distinguishes a student-typed reflection ("manual", the default)
from one written by their connected AI client via the log_understanding
MCP tool ("ai") — revisionplan can weight the two differently.

### `type LessonNote`

LessonNote is a student's personal, editable overlay on a lesson — separate
from the graded/ungraded module content itself. One row per (user, module);
saving replaces the previous note. Source distinguishes a manual edit from
one written by the student's connected AI client via the save_my_lesson_note
MCP tool.

### `type CourseDetailForViewer`

CourseDetailForViewer is CourseTree plus the caller's own relationship to
the course — enrollment status, progress, and star rating — folded into
one response. Backs GET /api/courses/by-slug/{slug}, so the course detail
page doesn't need to fetch the whole catalog + full enrollment list just
to resolve one course by slug, nor issue separate round trips for data
that's already scoped to (user, course). Progress and MyRating stay nil
when the viewer isn't enrolled, since neither concept applies yet.

published bundles this course is part of

### `type EnrollmentProgress`

EnrollmentProgress is one enrolled course's completion snapshot, embedded
directly on Enrollment so GET /api/enrollments/me returns everything the
dashboard needs in a single call instead of a per-course progress fetch
(see Repo.GetMyEnrollments's LATERAL join). LastActivityAt is the most
recent module_progress.updated_at for this user in this course — nil when
no module has been touched yet, in which case callers fall back to
EnrolledAt.

### `type CourseProgressSummary`

CourseProgressSummary is the response shape for GET /api/courses/{id}/progress/me —
aggregate completion plus the per-module rows the frontend needs to render
completion badges and resume-at-the-right-module navigation.

### `type LearningContext`

LearningContext is a single, pre-aggregated snapshot of where a student
currently stands — the answer to "what does my connected AI already know
without me re-explaining it." It exists because an MCP tool call only ever
returns what it's asked for; without one call that summarizes everything
relevant, an AI client would need to make several separate lookups (and
often wouldn't bother, defaulting back to asking the student to recap).

### `type CourseProgressBrief`

CourseProgressBrief is one enrolled course's completion state — enough to
answer "what am I enrolled in and how far along am I" without loading each
course's full section/module tree.

### `type ReflectionSummary`

ReflectionSummary is one lesson_reflections row with its lesson/course
title joined in, so a reader doesn't need a second lookup per reflection
to know what it's about.

### `type NextTopic`

NextTopic is the response shape for the "what to learn next" card
(GET /api/courses/next-topic and the get_next_topic MCP tool): one course,
chosen by rule from the student's own progress and interests, never at
random. Reason says which rule picked it.

set only when Reason is NextReasonContinue

### `type Bundle`

Bundle clubs several existing courses together in an order. It references
courses rather than copying them, so enrollment, progress and certificates
all stay per course — a bundle is a curated path plus one "enroll in all"
action (docs/courses.md "Bundles").

draft | published

### `type BundleCourse`

BundleCourse is one course inside a bundle plus the viewer's relationship
to it — enough to render the bundle page without a per-course round trip.

### `type BundleDetail`

BundleDetail is a bundle with its ordered courses. Progress aggregates
completed/total modules across every course in the bundle.

### `type BundleRef`

BundleRef is the minimal bundle identity shown as a "Part of" chip on a
course page.

### `type BundleEnrollResult`

BundleEnrollResult reports what "enroll in all" did: free courses are
enrolled in one transaction; paid ones are listed so the client can send
the student through each course's own checkout.

### `type InstructorPreview`

InstructorPreview is the student-safe slice of an instructor shown in the
course-card hover. Headline/Bio/ProfileSlug are nil unless the instructor
enabled a public profile.

## next_topic.go

### `const NextReasonContinue, NextReasonStart, NextReasonInterest, ...`

Why a NextTopic was picked.

an enrolled course the student has started but not finished

an enrolled course the student has not opened yet

a new course tagged with a stated topic interest

a new course at the student's next difficulty step

### `const maxNextTopicSkip`

maxNextTopicSkip caps the "already shown" ids a caller may pass.

### `func lastTouched`

lastTouched is when the student last worked on an enrollment.

### `func started`

started reports whether the student has done anything in the course.

### `func pickContinue`

pickContinue returns the started, unfinished enrolled course the student
touched most recently, skipping ids in skip. Unpublished and archived courses
are never suggested.

### `func pickStart`

pickStart returns the enrolled course the student has not opened yet,
most recently enrolled first, under the same exclusions as pickContinue.

### `func targetDifficultyRank`

targetDifficultyRank is one step above the hardest course the student has
completed (beginner when they have completed none), capped at advanced.

### `func rankNewCourses`

rankNewCourses orders candidates best-first: interest matches before the
rest, then the smallest gap to the target difficulty, then the higher
average rating. The sort is stable, so ties keep the caller's order.

### `func (Service) GetNextTopic`

GetNextTopic suggests what the student should learn next, by rule:
 1. the started, unfinished enrolled course they touched most recently;
 2. otherwise an enrolled course they have not opened yet;
 3. otherwise a course they haven't enrolled in, ranked by stated topic
    interest, then fit to their next difficulty step, then rating.

skipCourseIDs are courses already shown, so "show another" walks down the
ranking instead of repeating. Returns ErrNotFound when nothing is left.

## repo.go

### `type ModuleLockedError`

ModuleLockedError means an enforce_sequential course blocks the module until
BlockingModuleID is complete.

### `type ValidationError`

ValidationError is returned by Service methods that are reachable directly
from an MCP tool call — with no HTTP handler in front of them to pre-check
input — when a caller-supplied field would otherwise fail a DB CHECK
constraint. Handler-level pre-checks (e.g. CreateCourse's inline title/
difficulty validation) exist for immediate UI feedback; this is the
boundary-of-last-resort so a bad field from an AI client surfaces as a
clean 422 with a field name instead of a raw wrapped Postgres error
mapped to a generic 500 by writeDomainError's default case.

### `const courseRatingJoin`

courseRatingJoin aggregates course_reviews per course; joined wherever a
query needs avg_rating/review_count alongside the courses row (aliased c).

### `func (Repo) Pool`

Pool exposes the underlying connection pool for callers that need to build
middleware over the same database (e.g. Idempotency). Kept read-only by convention: use the Repo's own methods for
queries that belong to this domain.

### `func (Repo) CreateCourse`

CreateCourse inserts a new course and its default "Introduction" section
atomically inside a single transaction.

### `func (Repo) GetCourse`

GetCourse returns a single course by ID with org scope.

### `type CourseFilter`

CreatorID, when set (role=instructor on the handler), scopes the
listing to courses authored by this user — every status, including
drafts, is visible to its own author. When nil, this is the general
browse listing any authenticated user can call, so status is forced to
published below instead of trusting a caller-supplied Status — drafts
must never leak to non-authors here.

### `func (Repo) ListCourses`

ListCourses returns courses matching the filter for an org.

Instructor's own catalog — every status, including drafts, is
visible to the author; an explicit status filter narrows further.

General browse (students and anyone without role=instructor):
pin to published regardless of any status query param sent, so
drafts/in-review courses can never leak here.

### `func (Repo) attachInstructors`

attachInstructors fills Course.Instructor for every course in one batch
query (no N+1). Bio, headline and profile slug are only exposed when the
instructor opted into a public profile; the avatar and published-course
count are already visible on the catalog itself.

### `func (Repo) ListPublicCourses`

ListPublicCourses returns published courses whose instructors opted into
the public marketplace. No org scope — this backs the anonymous
landing-page catalog, so it must only ever expose opted-in rows.

### `func (Repo) UpdateCourse`

UpdateCourse updates mutable course metadata.

### `func (Repo) PublishCourse`

PublishCourse transitions a course from draft/review to published.

### `func (Repo) ArchiveCourse`

ArchiveCourse soft-archives a course.

### `func (Repo) GetCourseBySlug`

GetCourseBySlug returns a single course by slug with org scope — mirrors
GetCourse, letting a caller that only has a URL slug (the course detail
page) resolve it directly in SQL instead of fetching the whole catalog to
find the one matching row.

### `func (Repo) GetPublicCourseBySlug`

GetPublicCourseBySlug looks up a course for anonymous (no-auth) access —
visible only if published and is_public. Slug is only unique per-org in
the schema, so an org-less lookup could theoretically match more than one
course; ORDER BY + LIMIT 1 picks the oldest deterministically rather than
erroring, since a real slug collision across orgs isn't expected in this
single-tenant-per-deployment product.

### `func (Repo) GetPublicCourseTreeBySlug`

GetPublicCourseTreeBySlug is the anonymous counterpart to
GetCourseTreeBySlug — no org/user scoping, gated entirely by
GetPublicCourseBySlug's is_public/published filter.

### `func (Repo) GetCourseTree`

GetCourseTree loads a course with all its sections and modules in a single query.

### `func (Repo) GetCourseTreeBySlug`

GetCourseTreeBySlug is GetCourseTree's slug-keyed counterpart, used by the
course detail page's slug-resolution endpoint.

### `func (Repo) buildCourseTree`

buildCourseTree loads c's sections and modules — the shared body of
GetCourseTree and GetCourseTreeBySlug, which differ only in how c itself
was resolved (by id vs. by slug).

### `func (Repo) listCourseProblems`

listCourseProblems returns the live practice problems of a course by module.

### `func (Repo) CreateSection`

CreateSection inserts a course section.

### `func (Repo) GetSectionForOrg`

GetSectionForOrg returns a section only when its parent course belongs to orgID.

### `func (Repo) UpdateSection`

UpdateSection updates section title.

### `func (Repo) DeleteSection`

DeleteSection cascades to modules (FK ON DELETE CASCADE).

### `func (Repo) ReorderSections`

ReorderSections sets positions for all sections in a course in a single query.

### `func (Repo) CreateModule`

CreateModule inserts a course module in a section.
CreateModule inserts a module, leaving position unset so the
course_modules_lock_section_trigger (migration 013) assigns MAX+1 under
a per-section advisory lock — it serializes every insert path (this one,
proposal approval, course forking, the roadmap job), not just this one.

### `func (Repo) InsertModuleTx`

InsertModuleTx inserts a module inside an existing transaction, reusing
CreateModule's column list plus lab_id/lab_is_required/copied_from_module_id
— the one shared insert path library.Service.Attach and the builder's
publish-then-attach step both funnel through (docs/debug-labs.md L3), so a
lab/quiz/notes placement and a plain video/pdf/notes module always land in
course_modules the same way. m.Position is required (not auto-assigned):
the caller has already locked the section and shifted any positions >= it.

### `func (Repo) LockSectionForOrg`

LockSectionForOrg row-locks a section (and its parent course) for the
duration of tx, scoped to orgID — the first step of library.Service.Attach
(docs/debug-labs.md L3 step 1), so two concurrent attaches into the same
section can't both read the same "current module count" and pick
colliding insert positions.

### `func (Repo) ShiftModulePositionsTx`

ShiftModulePositionsTx bumps every non-deleted module in sectionID whose
position is >= fromPosition up by one, opening a gap for an insert at
fromPosition. Safe as a single bulk UPDATE only because
course_modules_section_id_position_key is DEFERRABLE INITIALLY DEFERRED
(migration 013) — the transient duplicate positions this creates mid-batch
are only checked at COMMIT, by which time the caller's own insert (at the
now-vacated fromPosition) has made every position unique again.

### `func (Repo) GetModule`

GetModule returns a single module; respects org scope via course FK.

### `func (Repo) GetModuleByAssessmentID`

GetModuleByAssessmentID returns the course module that embeds the given
assessment, if any. Standalone assessments not attached to a course module
return ErrNotFound — callers treat that as "nothing to auto-complete".

### `func (Repo) UpdateModule`

UpdateModule updates mutable module fields.

### `func releaseModuleAsset`

releaseModuleAsset gives key's bytes back to the org's storage quota once no
other module can still serve the file: a live module with the same key, or a
soft-deleted one that a content release still pins, keeps it. When dropping
the module itself (moduleGone), a release pinning it keeps the file too.
Returns the key to delete from object storage, or "" when it stays.

### `func (Repo) SetModuleLabRequired`

SetModuleLabRequired updates a lab module's per-placement Required flag
(course_modules.lab_is_required) — see module-editor.tsx's Required
toggle. Scoped to type='lab' modules only; the generic UpdateModule path
never touches lab_id/lab_is_required.

### `func (Repo) SetNotesModuleLab`

SetNotesModuleLab points a notes module at a published lab (or clears it
when labID is nil). The lab must be one the org may place: its own, or a
platform library lab — same visibility rule labs.Repo.GetLabByModuleID
applies when serving it back to learners.

### `func (Repo) SoftDeleteModule`

SoftDeleteModule sets deleted_at; the module remains in DB for progress integrity.
Its file's bytes go back to the org's storage quota in the same transaction
unless something still serves it; the returned key (empty if kept) is the
object for the caller to remove from storage.

### `func (Repo) ReorderModules`

ReorderModules sets positions for modules in a section in a single query.

### `func (Repo) CreateEnrollment`

CreateEnrollment enrolls a user in a course. Ignores duplicate (ON CONFLICT DO NOTHING).
A bundle course without a verified active release refuses (servable.ErrNotServable).

### `func (Repo) CreateEnrollmentTx`

CreateEnrollmentTx is the tx-aware counterpart of CreateEnrollment, used by
mentoring.Service.PurchaseCourse so the paid-course enrollment insert
stays identical to the free-course one (same ON CONFLICT DO NOTHING logic)
instead of being duplicated in another package.

### `func (Repo) RevokeEnrollmentTx`

RevokeEnrollmentTx removes a course enrollment within tx — the mirror of
CreateEnrollmentTx, used by mentoring.Service.Refund so a refunded
purchase also revokes the access it granted. A no-op if the student was
never enrolled (e.g. the enrollment was already removed by an admin).

### `func (Repo) IsEnrolled`

IsEnrolled checks if a user is enrolled in a course.

### `func (Repo) IsOrgStaff`

IsOrgStaff reports whether userID holds courses.edit in orgID (authors and
reviewers of course content), via the effective_permissions view.

### `func (Repo) UpsertReview`

UpsertReview creates or updates the student's star rating (and optional written review) for a course.

### `func (Repo) GetMyReview`

GetMyReview returns the authenticated user's existing rating for a course, if any.

### `func (Repo) UpsertReflection`

UpsertReflection creates or updates the student's free-text reflection for
a lesson module. One row per (user, module) — resubmitting replaces the
previous answer rather than accumulating a history, same rationale as
UpsertReview: only the current state matters to readers.

### `func (Repo) GetMyReflection`

GetMyReflection returns the authenticated user's existing reflection for a
module, if any — used to prefill the textarea so revisiting a lesson shows
what was already submitted instead of a blank box.

### `func (Repo) UpsertLessonNote`

UpsertLessonNote creates or updates the student's personal note overlay for
a lesson module. One row per (user, module) — saving replaces the previous
note, same rationale as UpsertReflection.

### `func (Repo) GetMyLessonNote`

GetMyLessonNote returns the authenticated user's existing note for a
module, if any — used to prefill the notes panel.

### `func (Repo) DeleteReflection`

DeleteReflection removes the student's reflection for a module, if any —
used to revert an MCP log_understanding call that created one where none
existed before.

### `func (Repo) DeleteLessonNote`

DeleteLessonNote removes the student's note for a module, if any — used to
revert an MCP save_my_lesson_note call that created one where none existed
before.

### `func (Repo) GetMyEnrollments`

GetMyEnrollments returns all courses a student is enrolled in within an
org, with course data and per-course progress joined in a single query
(via a LATERAL subquery over course_modules/module_progress) — callers
that need progress alongside enrollments (e.g. the dashboard) get it in
one round trip instead of one GetCourseProgress call per enrollment.
Newest enrollment first, one keyset page at a time (AllMyEnrollments for the whole set).

### `func (Repo) AllMyEnrollments`

AllMyEnrollments walks every page of GetMyEnrollments, for callers that rank or
dedupe against the learner's whole set.

### `func (Repo) SetEnrollmentArchived`

SetEnrollmentArchived hides (or restores) an enrolled course in the learner's My Courses.
Access and progress are untouched. ErrNotFound when the learner is not enrolled in the course.

### `func (Repo) Unenroll`

Unenroll removes a learner's own enrollment in a free course and deletes their module
progress, in one transaction. ErrNotFound when not enrolled; ErrConflict for a paid course
(a refund is the only way out) or an enrollment assigned through a group.

### `func (Repo) UpsertProgress`

UpsertProgress creates or updates module progress.

### `func (Repo) UpsertProgressCompleted`

UpsertProgressCompleted marks a module completed and reports whether it was
already completed beforehand (same pre-statement snapshot as the write, so
concurrent-request races can't both see "not completed"). The caller uses
wasAlreadyCompleted to skip re-awarding one-time completion XP when a
student unmarks and remarks a module complete.

### `const pinnedModuleFilter`

pinnedModuleFilter limits course_modules cm to the module set of the
enrollment's pinned release (manifest entities of kind module) when
enrollment e has release_id; legacy enrollments (NULL) are unchanged. Used by
every progress/completion query so the denominator is one definition.

### `func (Repo) GetCourseProgress`

GetCourseProgress computes the completion percentage for a user in a course.
An enrollment pinned to a release counts that release's modules, so a later
release adding modules never lowers an existing learner's completion.

### `func (Repo) InsertCheckAttempt`

InsertCheckAttempt records one lesson knowledge-check attempt (correct or
wrong) — the append-only history the course analytics and revision plan
read, and the source UpdateProgress checks before allowing a gated notes
module to be marked complete. Lesson questions live in
course_modules.knowledge_check, so the module's knowledge_check assessment
and its question rows are created on first use (and re-versioned when the
lesson's spec for a question changes). Every submit is its own evaluated
attempt with one answer, which is what keeps the history append-only under
attempt_answers' one-answer-per-question-per-attempt key.

Serialises first-use creation and attempt numbering for this module.

The course's creator authors the generated rows, as they authored the
lesson's questions.

Archived keeps these system-managed rows out of the org's question bank.

### `func (Repo) GetPassedQuestionIDs`

GetPassedQuestionIDs returns the distinct knowledge-check question IDs the
user has ever answered correctly for the given module.

### `func (Repo) GetModuleProgressForCourse`

GetModuleProgressForCourse returns the per-module progress rows for a user
in a course, so callers can look up completion status by module_id.

### `func (Repo) GetAllStudentProgress`

GetAllStudentProgress returns progress rows for all enrolled students (instructor view).

### `func (Repo) ForkCourse`

ForkCourse copies a course (with sections and modules) under a new creator.

### `func copySectionsAndModules`

copySectionsAndModules copies every section and (non-deleted) module from
fromCourseID into toCourseID, preserving position order.

group_title is copied too so a fork keeps the source course's nested section headings.

lab_id/lab_is_required are copied too — a forked lab module used to
reference nothing (lab_definitions was keyed by module_id, which a
fork always changes), leaving every forked lab dead. See L0 in
docs/debug-labs.md and 044_course_library.sql's relink backfill for
courses forked before this fix shipped.

Practice problems hang off the module id, which a copy changes. The
copied module is the one at the same position in the new section.

### `func (Repo) GetRecentReflections`

GetRecentReflections returns a user's most recently updated
lesson_reflections across every course, newest first, with the
lesson/course title already joined in — the "what have I recently
understood or struggled with" feed behind get_learning_context.

### `const maxNextTopicCandidates`

─── Next-topic discovery ─────────────────────────────────────────────────────

maxNextTopicCandidates bounds the catalog slice ranked in Go per request.
ponytail: newest 200 free courses; push scoring into SQL if a catalog outgrows it.

### `func (Repo) ListNextTopicCandidates`

ListNextTopicCandidates returns orgID's published, free courses (the same
visibility rule ListCourses uses) minus excludeCourseIDs, newest first with
id as tiebreak so the order is stable. Paid courses are excluded: a
suggestion must never route an unpurchased course into a checkout flow.

### `func (Repo) GetTopicsInterest`

GetTopicsInterest returns the student's stated topic interests from
onboarding (user_profiles.topics_interest) — empty if they never set any or
have no profile row at all, never an error for that case, since "no stated
interest" is a normal, common state, not a failure.

### `func (Repo) AssessmentInOrg`

AssessmentInOrg reports whether assessmentID belongs to orgID.

### `func (Repo) BlockingModuleID`

BlockingModuleID returns the first required module before moduleID, in
section then module order, that userID has not completed ("" when none).
Every module is required except a lab module whose placement is optional.

### `func (Repo) IsSequential`

IsSequential reports whether the course enforces module order.

## repo_analytics.go

### `const defaultTrendDays, minTrendDays, maxTrendDays, ...`

RiskInactive / RiskLowProgress are the values of StudentRisk.RiskReasons.

RiskFilterAtRisk / RiskFilterAll are the accepted StudentFilter.Risk values.

### `type Funnel`

Funnel counts enrolled students by the furthest progress stage they reached.

### `type LessonStat`

LessonStat is one lesson's reach, completion and drop-off versus its predecessor.

### `type HardQuestion`

HardQuestion is a quiz question ranked by how rarely it is answered correctly.

### `type StudentRisk`

StudentRisk is one enrolled student with the reasons they are flagged.

### `type StudentFilter`

StudentFilter narrows CourseStudents.

### `type CourseSummary`

CourseSummary is one row of the org-wide course table.

### `type TrendPoint`

TrendPoint is the number of enrollments on one UTC day.

### `const courseProgressCTE`

courseProgressCTE derives per-enrollment progress for course $1 in org $2.
enrollments.completed_at is never written, so "completed" means every
non-deleted module is completed; a course with no modules has no completers.
last_active is the later of enrollment and the newest module_progress touch.

### `func (Repo) ownsCourse`

ownsCourse reports ErrNotFound unless the course belongs to orgID. Every
per-course analytics query calls it first so a foreign course ID can never
surface another tenant's numbers.

### `func (Repo) CourseFunnel`

CourseFunnel returns the completion funnel for one course.

### `func (Repo) LessonStats`

LessonStats pages the course's lessons in course order with reach and
drop-off, and returns the total lesson count. drop_off is how many more
students completed the previous lesson than this one, floored at 0; it is
computed over the whole course before paging, so a page's first lesson
still compares against the lesson before it.

### `func (Repo) HardestQuestions`

HardestQuestions ranks the course's quiz questions (assessment modules and
knowledge checks) by ascending correct rate, counting only evaluated answers
from students enrolled in this course. The rate is per submitted answer, not
per student. Returns the page and the total number of qualifying questions.

### `func (Repo) CourseStudents`

CourseStudents lists enrolled students who are still active org members,
least recently active first. With Risk=at_risk only students who are not
finished, past the inactivity grace period since enrollment, and either
inactive or below MaxProgressPct are returned.

### `func (Repo) EnrollmentTrend`

EnrollmentTrend returns exactly `days` zero-filled daily enrollment counts
ending today, for one course (courseID != nil) or the whole org, with days
cut at midnight in loc (the viewer's timezone).

### `func (Repo) CourseSummaries`

CourseSummaries pages the org's courses (newest first) and attaches
per-course enrollment, completion, average progress and 7-day activity.
total is 0 when offset is past the last row. A non-nil creatorID limits the
page to courses that user created (the instructor's "my courses" view).

## repo_analytics_db_test.go

### `func (analyticsFixture) student`

student creates a user, org membership (with status) and enrollment whose
enrolled_at is daysAgo days in the past.

### `func (analyticsFixture) progress`

progress marks a module with a status last touched daysAgo days ago.

### `func TestCourseAnalytics`

Same quiz reused by a lesson of course 2.

Questions: q1 hard (1/5 correct), q2 easy (4/5), q3 under min_answers.

enrolled only in course 2: must not count in course 1

3 of 6 enrolled

A page's first lesson still compares against the lesson before it.

## repo_bundles.go

### `const bundleColumns`

bundleColumns selects a Bundle row (aliased b) with its course count.

### `func (Repo) CreateBundle`

CreateBundle inserts a new bundle. A slug collision (Slugify's random
suffix makes this near-impossible) surfaces as ErrConflict.

### `func (Repo) UpdateBundle`

UpdateBundle replaces a bundle's editable metadata.

### `func (Repo) DeleteBundle`

DeleteBundle hard-deletes a bundle. It owns no student data (enrollments
live on the courses), so nothing is lost beyond the grouping itself.

### `func (Repo) ListBundles`

ListBundles returns an org's bundles, newest first. publishedOnly is the
student browse listing; the instructor management listing passes false.

### `func (Repo) GetBundleDetail`

GetBundleDetail loads a bundle (by id or slug, whichever key is set) with
its ordered courses and userID's enrollment/progress in each. Student
callers pass publishedOnly=true: a draft bundle is then ErrNotFound and
unpublished courses inside a published bundle are hidden.

### `func bundlePct`

bundlePct rounds to one decimal, matching the per-course SQL ROUND(…, 1).

### `func (Repo) SetBundleCourses`

SetBundleCourses replaces a bundle's course list with courseIDs in that
order — one call covers add, remove and reorder. Every course must belong
to the bundle's org; duplicates are rejected by the caller.

Row lock serializes concurrent replacements of the same bundle's list.

### `func (Repo) EnrollInBundle`

EnrollInBundle enrolls userID in every published free course of a
published bundle in one statement (existing enrollments are left alone),
and reports the paid courses the student still has to buy one by one.

### `func (Repo) GetBundlesForCourse`

GetBundlesForCourse returns the published bundles a course belongs to, for
the course page's "Part of" chip.

## repo_bundles_test.go

### `func TestBundles`

TestBundles covers the two paths where a mistake leaks access: enroll-in-all
must only grant free published courses (paid ones reported, never enrolled),
and the student view must hide draft bundles and unpublished courses.

## repo_db_test.go

### `func seedCourseFixture`

seedCourseFixture inserts the minimum org/user/course rows a DB-backed
courses test needs — organizations.slug/name, users.email/name, and
courses.org_id/creator_id/title/slug all have NOT NULL or CHECK
constraints that a bare INSERT would trip.

## repo_enrollment_archive_db_test.go

### `func TestEnrollmentArchiveAndUnenroll`

Archiving hides an enrollment from the default list but keeps it (and its progress); unenrolling is
only for free, non-group courses and deletes the progress with the enrollment.

## repo_fork_lab_db_test.go

### `func TestForkCourse_KeepsLabLink`

TestForkCourse_KeepsLabLink is the regression check for the bug
docs/debug-labs.md L0 describes: ForkCourse (via copySectionsAndModules)
used to copy every course_modules column except lab_id, so a forked lab
module resolved no lab at all. It now copies lab_id/lab_is_required
straight across — a forked lab module still points at the SAME
lab_definitions row as the original (labs are referenced, not copied; see
docs/debug-labs.md L1).

## repo_module_position_test.go

### `func TestCreateModule_ConcurrentInsertsGetUniquePositions`

TestCreateModule_ConcurrentInsertsGetUniquePositions is the regression
check for the race that let two concurrent CreateModule calls into the
same section both compute the same MAX(position)+1 and collide on the
deferred course_modules_section_id_position_key constraint at commit
(migration 013's course_modules_lock_section_trigger). Every writer path
funnels through this same trigger, so exercising it via CreateModule
covers the fix for all of them.

## repo_public_test.go

### `func seedPublicCourseFixture`

seedPublicCourseFixture inserts one org/user plus a course row the caller
controls status/is_public on, so tests can exercise every combination of
the anonymous-visibility gate (docs/anonymous.md).

### `func TestGetPublicCourseTreeBySlug`

TestGetPublicCourseTreeBySlug exercises the anonymous course-learning
endpoint's access gate directly against the database — the one place a
mistake would leak a draft or private course to an unauthenticated visitor.

## repo_revision.go

### `type RevisionContent`

RevisionContent is the author-written revision document of a course.

### `func (Repo) GetRevisionContent`

GetRevisionContent returns the course's revision document, or ErrNotFound when none is written yet.

### `func (Repo) PutRevisionContent`

PutRevisionContent replaces the course's revision document. ErrNotFound when the course is not in the org.

## repo_revision_db_test.go

### `func TestRevisionContentUpsertAndScope`

The revision document is one row per course: a second save replaces the first, a missing one is ErrNotFound,
and a course outside the org cannot be written.

## repo_translations.go

### `type ModuleTranslation`

ModuleTranslation is one language version of a lesson's body
(course_modules.content_body). Only the body is translated — see
migration 049_module_translations.sql.

### `func (Repo) ListModuleTranslations`

ListModuleTranslations returns every translation of a lesson in the caller's
org, ordered by locale. An empty slice (not ErrNotFound) means the lesson
exists but is untranslated; ErrNotFound means it isn't visible to the org.

### `func (Repo) ListPublicModuleTranslations`

ListPublicModuleTranslations is the anonymous counterpart of
ListModuleTranslations, gated by the same published + is_public filter as
GetPublicCourseBySlug, and by the module belonging to that course.

### `func (Repo) UpsertModuleTranslation`

UpsertModuleTranslation creates or replaces one language version. The
INSERT ... SELECT joins through courses so a module outside the caller's org
(or soft-deleted) inserts nothing and surfaces as ErrNotFound.

### `func (Repo) DeleteModuleTranslation`

DeleteModuleTranslation removes one language version; ErrNotFound when it
doesn't exist or the module isn't in the caller's org.

## repo_translations_test.go

### `func TestModuleTranslations`

A module id from a different course must not be readable through this slug.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the courses API onto the given router.
Caller has already applied RequireAuth + RequireCSRF middleware.

─── Course/section/module authoring ──────────────────────────────────────

A draft outline for review — no rows are created.

─── Authors + mentors: progress overview ─────────────────────────────────

─── Permission-gated: issue a refund ─────────────────────────────────────
payments.manage_refunds, not an org role — admin-triggered only, never
self-serve (see mentoring.Service.Refund).

─── Permission-gated: instructor & org analytics ─────────────────────────
courses.view_analytics, rate-limited per user — the queries aggregate a
whole course's enrollment.

─── All authenticated users: browse, enroll, learn ──────────────────────

### `func (Handler) RegisterPublicRoutes`

RegisterPublicRoutes mounts routes that require no authentication. The
handler only returns published courses explicitly opted in via is_public.

## service.go

### `type AssetQuota`

AssetQuota counts uploaded course files against the org's plan limit
(orgstorage.Ledger). Reserve returns an *orgstorage.LimitError over the limit.

### `func (Service) DeleteAssetObject`

DeleteAssetObject removes a released file from object storage. The quota is
already given back, so a failure only leaves an orphan object: it is logged.

### `func (Service) CompleteModule`

CompleteModule marks a module completed for a user and awards the module
(and, if this finishes the course, course-completion) XP. This is the single
path that writes a "completed" module_progress row — used both by the
client-facing progress endpoint (self-paced content: notes, video, pdf) and
by server-verified completion events (lab session finished, assessment
passed), so a client can never fabricate completion of verified work.

A module already marked completed (student unmarked it, then remarked
it complete) must not re-award XP/streak/badges — those are one-time
per module, not per completion event.

### `func (Service) CompleteModuleForAssessment`

CompleteModuleForAssessment completes the course module wrapping the given
assessment, if one exists. Standalone assessments (not embedded in a course)
are a no-op — there is no module to mark complete.

### `func (Service) GetCourseDetailForViewer`

GetCourseDetailForViewer resolves a course by its URL slug and folds in
the caller's own relationship to it — enrollment, progress, and star
rating — into one response. Replaces the old frontend pattern of fetching
the whole catalog + full enrollment list just to find one course by slug,
then issuing two more separate per-course round trips for data that's
already scoped to (user, course).

Redaction happens after the enrollment check below; until then the
unredacted tree is only held in memory, never returned.

Every read below is keyed by (user, course) only, so each stage runs
concurrently — serially these six round trips made this endpoint the
slowest call on every lesson navigation.

### `func (Service) GetCourseTree`

GetCourseTree returns a course's tree as the viewer is entitled to see it
(see restrictTreeForViewer).

### `func (Service) restrictTreeForViewer`

restrictTreeForViewer enforces course entitlement on a loaded tree. Authors
(creator or org staff) and enrolled learners see everything. Everyone else
gets ErrNotFound for an unpublished course, and for a published one only the
structure plus free-preview lesson bodies: paid lesson content, storage keys,
knowledge-check answers and assessment/lab links are stripped.

### `func redactTreeForLearner`

redactTreeForLearner removes every lesson's knowledge-check answer key.

### `func (Service) lockTree`

lockTree strips content from every module after the learner's first
incomplete required module when the course enforces order, so a locked day's
body, lab and assessment links never reach the client.

### `func (Service) GetModuleContent`

GetModuleContent verifies access and returns module content + presigned URL when needed.

### `func (Service) checkEnrolled`

checkEnrolled returns ErrForbidden unless the user is enrolled in the
module's course (or the module is a free preview) — the same rule
GetModuleContent applies, factored out so other per-module student actions
(lesson notes, AI-logged understanding) share one authorization path.

### `func (Service) checkUnlocked`

checkUnlocked returns ModuleLockedError when the course enforces order and an
earlier required module is incomplete. Authors and org staff are exempt so
they can preview every day.

### `func (Service) CheckModuleAccess`

CheckModuleAccess is the exported gate for other packages (labs): enrolled
(or free preview) and unlocked.

### `func (Service) GetMyLessonNote`

GetMyLessonNote returns the caller's personal note for a module, requiring
the same enrollment as viewing the lesson itself.

### `func (Service) GetMyReflection`

GetMyReflection returns the caller's existing reflection for a module, if
any, requiring the same enrollment as viewing the lesson itself — mirrors
GetMyLessonNote. Used to capture the before-state of an MCP
log_understanding call so it can be reverted.

### `func (Service) SaveLessonNote`

SaveLessonNote creates or updates the caller's personal note for a module.
source is "manual" for the in-app Edit/Update button, "ai" when written by
the caller's connected MCP client via the save_my_lesson_note tool.

### `func (Service) LogUnderstanding`

LogUnderstanding records what the caller's connected MCP client observed
they understood (or struggled with) about a module, into the same
lesson_reflections row the in-app "Reflect" box writes to, tagged
source="ai" so revisionplan can weight it separately from a student's own
words.

### `func (Service) GetLearningContext`

GetLearningContext builds the single pre-aggregated snapshot behind the
get_learning_context MCP tool (and the equivalent in-app endpoint): every
enrolled course's progress plus the student's most recent lesson
reflections. It exists so a connected AI client can front-load "where does
this student currently stand" in one call instead of piecing it together
from several, which in practice means it either doesn't bother and asks
the student to recap, or makes several round-trips before it can respond
usefully.

GetMyEnrollments already joins per-course progress in one query, so no
need for a per-enrollment GetCourseProgress round trip here.

### `const MaxPresignedUploadBytes`

MaxPresignedUploadBytes is the size ceiling enforced by the upload policy.

### `func (Service) PresignedUploadURL`

PresignedUploadURL returns a POST-policy upload target (url + form fields)
and the resulting storage key for a course asset.
sizeBytes is what the client will upload: it is reserved against the org's
storage limit now and caps the policy, so the object cannot exceed it.

### `func (Service) UploadAsset`

UploadAsset stores an uploaded file and returns its public URL and storage key.

### `func (Service) discard`

discard undoes a reservation whose upload did not happen.

### `var ErrUnsupportedMime`

ErrUnsupportedMime means the declared or sniffed type is not in mimeExtMap.

### `func CheckUploadMime`

CheckUploadMime allowlists claimed against mimeExtMap and, when head (the
first bytes of the file) is given, requires the sniffed type to match it.
Returns the canonical MIME type to store.

### `func Slugify`

Slugify produces a URL-safe slug with a random suffix to avoid collisions.

## service_sequential_db_test.go

### `func TestCheckModuleAccess_Sequential`

Flag off: nothing locked.

### `func TestSoftDeleteModule_ReleasesStorageOnLastUse`

A module's file goes back to the org's storage quota when the last module
serving it is deleted, and not before.

## lesson_helpfulness.go

### `func rateHelpfulness`

The percentage and the flag are only set once a lesson has `helpfulMinVotes`
(5) votes, so one early thumbs-down does not flag a lesson. Flag threshold is
`helpfulFlagBelow` (60%). The SQL ordering in `Repo.LessonHelpfulness` repeats
the same integer formula so pages sort the same way the flag reads.

### `func TestRateHelpfulnessFlagsOnlyWithEnoughVotes`

Below the vote minimum there is no percentage; at the minimum the flag turns
on under 60% and off at exactly 60%.

## geo_rules.go

### `func (Service) geoDenied`

One rules query covers every course asked about, so a bundle costs the same as one course. Courses with no
rules return early, before the staff and enrolment lookups. Staff (`courses.edit`) skip the check, and so do
learners already enrolled in that course. The country comes from the request context, which `geo.Middleware`
fills.

### `func (Service) EnrollInBundle`

Refused courses go to `Repo.EnrollInBundle` as `excluded`. They are left out of both the free enrolment
insert and the "requires purchase" list, and are returned as `geo_restricted_course_ids`.

## geo_rules_db_test.go

### `func TestGeoRulesGateLearnersButKeepEnrollees`

Covers: a course without rules is open; allow, unknown (closed policy) and block refusals; the lists are
replaced, not merged; an enrolled learner passes; another org can neither read nor set the rules.

## related.go

### `func rankRelatedCourses`

Every signal is divided by its maximum among the candidates, so one org's numbers never need a fixed scale;
a max of 0 gives 0, never NaN. Ties break by title so the list is stable between requests.
`TestRankRelatedCourses` covers both weightings, the cold-start case and the limit;
`TestRelatedCoursesScopeAndFallback` (DB) covers org scope, drafts, enrolled and source exclusion.

### `func (Service) courseSimilarity`

Embeds the source and every candidate through `embedcache`, which only calls the provider for texts whose hash
changed (rule 4: cached first). Any failure logs and returns nil so the caller ranks without similarity;
`ErrUnavailable` (no provider configured) is expected and not logged.

## handler.go (course by id or slug)

### `if uuid.Validate(courseID) != nil`

`/api/courses/{x}` accepts a slug as well as an id: QA #816 hit it with a slug and got a 500.

## video_store.go

### `func NewVideoStore`

Two signing clients on the same private bucket: one for the browser-facing endpoint, one for the internal endpoint so
`Probe` does not leave the cluster. `EnsureBucket` of the kit's public client must never run on this bucket: it sets a
public-read policy. A bucket that cannot be created is logged, not fatal: the rest of the platform must still start.

### `func probeURL`

A ranged GET instead of an S3 HEAD: one request gives size, type and the first bytes, and the kit has no `Stat`.
Transport errors are replaced by a plain message because Go puts the full signed URL in them.
`ponytail:` belongs in the kit's storage client once it grows a `Stat`.

## video.go

### `func isVideoKey`

`orgs/<org>/videos/...` says which bucket holds the object. Clients can never set such a key (`CreateModule` and
`UpdateModule` refuse it), and `UpdateModule` keeps the current one because the editor does not send it.

### `func looksLikeVideo`

The object's Content-Type is whatever the uploader claimed, so the first bytes decide. QuickTime (`qt  `) has the MP4
layout but most browsers do not play it. `ponytail:` container check only; codecs are checked by the author's browser,
which must read the duration before the upload starts.

### `const videoFailedRetention`

A failed object is deleted at once and again a day later: the presigned POST stays valid for 30 minutes, so a late or
repeated upload could put it back.

### `func (Repo) settleVideoUpload`

Only the row still in `uploading` can settle, under a row lock, so the browser's call and the sweep cannot both attach.
Starting a new upload marks older unfinished ones failed; otherwise the sweep could attach an old file over a new one.

## watch.go

### `const watchCompleteWatched`

45%: at 2x speed a full viewing takes 50% of the length in real seconds; the rest is slack for lost heartbeats.
Reaching 90% alone is not enough, because dragging the slider does that.

### `func (Repo) recordWatch`

Watched time is capped by the time since the last heartbeat (60 s for the first), so retries are harmless.
A completed lesson keeps its status when it is watched again; only the position moves.
Free-preview viewers who are not enrolled are not recorded.

## captions.go

### `func (Service) CaptionBody`

Editors who are not enrolled can read captions so the preview on the edit page shows them.
