# backend/internal/certificates

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `type Handler`

set by RegisterRoutes

### `func (Handler) UpsertFinalTest`

UpsertFinalTest handles PUT /api/courses/{courseID}/final-test

### `func (Handler) GetFinalTest`

GetFinalTest handles GET /api/courses/{courseID}/final-test — one resource
whose fields depend on the caller: instructors+ get the authoring view
(answers included); anyone else needs content.certificates and gets the
student view.

### `func (Handler) SubmitAttempt`

SubmitAttempt handles POST /api/courses/{courseID}/final-test/attempt

### `func (Handler) ListMyCertificates`

ListMyCertificates handles GET /api/certificates/me

### `func (Handler) GetMyCertificateForCourse`

GetMyCertificateForCourse handles GET /api/courses/{courseID}/certificates/me
— the caller's own certificate for one course, if any. Scoped to (user,
course) rather than ListMyCertificates' full-list-then-filter, for callers
(the course detail page) that only need one course's certificate.

### `func (Handler) VerifyCertificate`

VerifyCertificate handles GET /api/certificates/{uuid} — public, no auth. A revoked
certificate answers 410 Gone with the same body (status "revoked", revoked_at), so the
public page can still say when it was revoked; the frontend fetch accepts 410
(`apiGetPublic` option `accept`). The page shows a QR code of its own URL and, for a valid
certificate, an Add-to-LinkedIn link (`frontend/lib/certificates/linkedin.ts`).

### `func (Handler) RevokeCertificate`

RevokeCertificate handles POST /api/certificates/{id}/revoke — an org member
holding courses.edit revokes a certificate issued in their org.

### `func (Handler) IssueCertificate`

IssueCertificate handles POST /api/courses/{courseID}/certificates/issue —
mentor/instructor/admin manual award for a specific student.

Live permission set, not the JWT's org_role claim: a demoted admin's
stale token must not skip the mentor-assignment check.

### `func (Handler) ClaimCertificate`

ClaimCertificate handles POST /api/courses/{courseID}/certificates — creates
the caller's own threshold-based certificate if they are eligible.
Idempotent: returns the existing certificate once issued, null while not
yet eligible.

### `func (Handler) UpsertCertificateThreshold`

UpsertCertificateThreshold handles PUT /api/courses/{courseID}/certificate-threshold
— instructor authoring of the threshold-based auto-issue configuration.

### `func (Handler) GetCertificateThreshold`

GetCertificateThreshold handles GET /api/courses/{courseID}/certificate-threshold —
instructor authoring read.

## models.go

### `type Question`

Question is one entry in a FinalTest's Questions array — a discriminated
union over the same MCQ/coding content shapes the assessment domain
already uses, so grading (assessment.GradeMCQ/GradeCoding) and the wire
format are identical across both features rather than a third invention.

"mcq" | "coding"

### `type FinalTest`

FinalTest is the one-per-course configuration an instructor authors.

### `type Attempt`

Attempt is one learner's graded submission.

### `const IssueTypeFinalTest, IssueTypeManual, IssueTypeThreshold, ...`

Certificate issue-type values — how a given row came to exist.

learner passed the course's final test

a mentor/instructor/admin awarded it directly

learner crossed the course's configured completion threshold

IssueTypeProjectCompletion is Project Workspace's additive sibling
(contract-phase5.md 5b): a project owner awarding a member a
certificate for their work on a completed Project Workspace project,
never tied to a course_id (see project_id below).

### `type Certificate`

Certificate is the issued, publicly-verifiable record of completion — via
a passed final test, a mentor's manual award, a crossed completion
threshold (see IssueType), or (additively) a completed Project Workspace
project. Exactly one of CourseID/ProjectID is set, never both — enforced
by the certificates_course_xor_project CHECK (migration 041).

Note is only set for IssueTypeProjectCompletion — the issuing owner's
short write-up of the member's contribution (contract-phase5.md's
IssueCertificateRequest.ExperienceNote).

### `type CertificateView`

CertificateView is what the "my certificates" list and the public
verification page render — the course/learner names a bare Certificate
row doesn't carry.

RevokedAt is set when the certificate was revoked; the reason stays
internal. Not serialised on the learner/admin views.

### `const StatusValid, StatusRevoked`

Public verification statuses.

### `type PublicCertificate`

PublicCertificate is the minimal no-auth verification payload: no internal
user, course or attempt IDs.

StatusValid | StatusRevoked

### `type RevokeCertificateRequest`

RevokeCertificateRequest is the body of POST /api/certificates/{id}/revoke.

### `type UpsertFinalTestRequest`

─── Request / Response ───────────────────────────────────────────────────────

UpsertFinalTestRequest is the instructor authoring payload — PUT semantics,
one final test per course.

### `type IssueCertificateRequest`

IssueCertificateRequest is the mentor/instructor/admin manual-award
payload for POST /api/courses/:id/certificates/issue.

### `type UpsertCertificateRuleRequest`

UpsertCertificateRuleRequest is the instructor authoring payload for the
threshold-based auto-issue rule — PUT semantics, one rule per course.

### `type SubmitAttemptRequest`

SubmitAttemptRequest carries one raw answer payload per question ID —
{"selected":[...]} for mcq, {"language":..,"code":..} for coding, matching
assessment.GradeMCQ/GradeCoding's expected wire format exactly.

### `type SubmitAttemptResponse`

SubmitAttemptResponse returns the graded attempt plus the certificate, if
this submission just earned one.

### `type StudentQuestion`

StudentQuestion is a Question with every server-only grading field
stripped — never send MCQOption.IsCorrect, hidden TestCase content, or
CodingContent.VerifyFiles/VerifyCommand to the client.

### `type StudentFinalTest`

StudentFinalTest is what GET /api/courses/:id/final-test returns — no
answer keys, no hidden test cases.

## repo.go

### `func (Repo) GetFinalTestByCourse`

─── Final tests ──────────────────────────────────────────────────────────────

### `func (Repo) UpsertFinalTest`

UpsertFinalTest creates or replaces the one final test a course may have.

### `func (Repo) CountAttempts`

─── Attempts ─────────────────────────────────────────────────────────────────

### `func (Repo) CreateAttemptCapped`

CreateAttemptCapped counts the learner's attempts and inserts the new one in
a single transaction that holds a row lock on the final test, so concurrent
submissions serialize and cannot exceed maxAttempts. Returns
ErrAttemptsExhausted when the cap is already reached.

### `func (Repo) GetCertificateForCourse`

─── Certificates ─────────────────────────────────────────────────────────────

GetCertificateForCourse returns the learner's existing certificate for a
course, if one was already issued (a passed learner may retake nothing —
this is the idempotency check before issuing a second one).

### `func (Repo) IssueCertificate`

IssueCertificate inserts a new certificate row, or returns the learner's
existing one if a concurrent caller already issued it (the partial unique
index uq_certificates_user_course makes this race-free). attemptID is set
only for the final-test path (nil for manual/threshold); issuedBy is set
only for the manual path (nil otherwise).

### `func (Repo) GetCertificateForProject`

GetCertificateForProject returns the member's existing project-completion
certificate for projectID, if one was already issued — the idempotency
check IssueProjectCompletion runs before inserting a second one. Additive
sibling of GetCertificateForCourse; never touches course_id.

### `func (Repo) IssueProjectCertificate`

IssueProjectCertificate inserts a project-completion certificate row —
additive sibling of IssueCertificate for Project Workspace
(contract-phase5.md 5b); never writes course_id.

### `func (Repo) GetByUUID`

GetByUUID is the public, no-auth verification lookup.

### `func (Repo) Revoke`

Revoke marks a course certificate in orgID revoked. ErrNotFound when it does
not exist in that org, ErrAlreadyRevoked when already revoked; the update is
conditional so concurrent revokes cannot overwrite the first reason.

### `func (Repo) UpsertCertificateThreshold`

─── Certificate threshold (stored in courses.certificate_threshold_percent) ─────

UpsertCertificateThreshold sets the certificate threshold percentage for a course.

## repo_race_test.go

### `func TestIssueCertificate_ConcurrentIssuesOnce`

TestIssueCertificate_ConcurrentIssuesOnce guards the duplicate-certificate
race: simultaneous issuance for the same learner+course must yield exactly
one row, and every caller must get that same certificate back.

## repo_revoke_test.go

### `func TestRevoke`

TestRevoke guards the revocation rules: org-scoped, one-shot (409 on repeat,
first reason kept), visible to public verification, hidden from the
learner's own list.

## routes.go

### `type Router`

Router wires the certificates domain into the main chi router.

### `func New`

New builds the certificates Router. coursesRepo backs the enrollment/
completion gate and course-existence check; executor grades coding
questions via the same Piston/Judge0 path assessment attempts use;
mentorAuth/purchases back the mentor-manual and threshold-auto-issue
paths respectively (both satisfied by *mentoring.Service — see
backend/internal/api/router.go).

### `func (Router) Service`

Service exposes the underlying Service — internal/workspace's Phase 5
project-completion certificate issuance (service_feedback.go) needs it
directly, the same accessor pattern gitlab.Router/workspace.Handler use.

### `const PermCertificates`

PermCertificates gates the student-facing certificate routes.

### `const PermCoursesEdit`

PermCoursesEdit gates certificate authoring and unscoped manual awards, the
same code courses' own module CRUD uses.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the authenticated routes under the caller's group.
Authoring is gated on courses.edit; student-facing reads/writes are gated
on content.certificates — the same permission code the frontend's nav
entry and <AccessGate> already check.

Manual award — a mentor may only issue for their own assigned student
(enforced in the service, since middleware can't see the mentor/student
pairing); courses.edit holders may issue for anyone enrolled.

Readable by instructors (authoring view) and content.certificates holders
(student view); the handler picks the view.

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts the no-auth certificate verification endpoint.

## service.go

### `type MentorAuthChecker`

MentorAuthChecker is the narrow capability certificates needs from the
mentoring package to gate manual issuance: a mentor may only award a
certificate to a student they have actually been assigned to, past or
present. Mirrors feedback.MentorshipVerifier — same shape, same reason
(avoids certificates -> mentoring -> courses import cycle risk).

### `type PurchaseChecker`

PurchaseChecker is the narrow capability certificates needs to gate
threshold-based auto-issue on paid courses: has this learner completed a
purchase for this course.

### `func (Service) UpsertFinalTest`

─── Instructor authoring ──────────────────────────────────────────────────────

### `func (Service) GetFinalTestForEdit`

GetFinalTestForEdit returns the full, unstripped FinalTest (including
correct answers) for the instructor authoring form — never expose this via
a student-facing route.

### `func (Service) completionGate`

─── Student flow ──────────────────────────────────────────────────────────────

completionGate confirms the learner is enrolled and has completed every
module in the course — reuses the existing enrollment/progress tracking
rather than introducing a second completion signal.

### `func (Service) SubmitAttempt`

SubmitAttempt grades every question inline (MCQ synchronously, coding via
the injected executor — same Piston/Judge0 path assessment attempts use),
then issues a certificate the first time a learner passes. A learner who
already has a certificate for this course is not re-issued a second one on
a later passing attempt (IssueCertificate is idempotent per user+course).

### `func (Service) GetMyCertificateForCourse`

GetMyCertificateForCourse returns the caller's own certificate for one
course, or nil if none has been issued yet — a normal state, not an error.
Scoped to (user, course) via the repo's existing GetCertificateForCourse
query, for callers (the course detail page) that only need to know about a
single course instead of ListMyCertificates' full list filtered client-side.

### `func (Service) IssueByMentor`

─── Mentor manual issuance ────────────────────────────────────────────────────

IssueByMentor lets a mentor (for their own assigned student), or an
unscoped caller — one holding courses.edit — (for any enrolled student),
directly award a
certificate — a deliberate human override that bypasses the final-test
and threshold gates entirely. Idempotent: a student who already has a
certificate for this course gets the existing one back rather than a
second row.

### `func (Service) IssueProjectCompletion`

─── Project Workspace manual issuance (additive) ──────────────────────────────

IssueProjectCompletion awards a Project Workspace completion certificate —
the additive project-workspace sibling of IssueByMentor (contract-
phase5.md 5b). The caller (workspace.Service.IssueCertificate) has already
verified the project is completed and that the caller is its owner; this
only handles idempotency (a member who already has one gets it back
rather than a duplicate row) and the insert.

### `func (Service) GetCertificateForProject`

GetCertificateForProject exposes the project-completion lookup to callers
outside this package (internal/workspace's BuildMemberReport) that only
need to know whether — and under what cert_uuid — one was already issued.

### `func (Service) UpsertCertificateThreshold`

─── Threshold-based auto-issue ────────────────────────────────────────────────

UpsertCertificateThreshold sets the certificate threshold percentage for a course.

### `func (Service) GetCertificateThreshold`

GetCertificateThreshold returns the certificate threshold percentage for a
course, or nil (not an error) when the course has no threshold configured —
a normal state, not a fault.

### `func (Service) CheckThresholdIssue`

CheckThresholdIssue evaluates whether userID now qualifies for this
course's threshold-based certificate — enrolled, progress at or above the
configured threshold, and (for paid courses) a completed purchase on
record — and issues one if so. Returns (nil, nil) whenever the learner
isn't eligible yet, no rule is configured, or a certificate already
exists; safe to call on every course-page load.

### `func toStudentQuestions`

─── helpers ─────────────────────────────────────────────────────────────────

toStudentQuestions strips every server-only grading field before a
question set is sent to the client — MCQOption.IsCorrect, hidden
TestCase.Stdin/Expected, and CodingContent's VerifyFiles/VerifyCommand.

## service_test.go

### `func TestToStudentQuestions_StripsGradingFields`

TestToStudentQuestions_StripsGradingFields guards the one thing this
function must never regress on: leaking an answer key or grading secret to
the client that will take the test.
