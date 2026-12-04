# backend/internal/contentrelease

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## activate.go

### `func (Service) Activate`

Activate materialises a verified release of an org-owned course into the
live tables: additive upsert by id, removed modules soft-deleted, renamed
modules' learner rows moved, courses.source='bundle' and
courses.active_release_id set. The DB holds one materialised release per
course. Activating the already-active release changes nothing.

### `type pinWrite`

pinWrite records the org's pin in the activation transaction. release nil
means "track latest".

### `func (Service) activate`

track marks the track-latest path: under the course lock the activation is
skipped when an explicit verified pin exists or rel is no longer the latest
verified release, so a slow verify can never override a pin or a newer release.

### `type activation`

activation is a release loaded, re-verified and rendered, ready to apply.

i18n is the release's translated lesson bodies, materialised into
module_translations (the table the learner translation endpoints read).

### `func (Service) prepare`

prepare loads the release's blobs and renders its upsert script. It does no
writes, so callers run it before opening a transaction when they can.

### `func (Service) courseCreator`

courseCreator reads the creator of an existing org-owned course.

### `func labVersion`

labVersion numbers the lab and question versions a release cuts. Backfill
adopts a first-party course's legacy rows (in-place version 1, 0) as release
#1, and a bootstrapped first-party course starts the same way; every later
release cuts versions by its seq.

### `func (Service) render`

render turns an already loaded and digest-checked bundle into its activation.
creator is the course's creator_id; versions are cut as labVersion says.

Ids derive under the manifest's namespace: an org's own for tenant bundles,
empty only for a first-party course (platform org). Anything else is
refused: an un-namespaced tenant release would derive, and upsert over,
first-party row ids.

a tenant bundle cannot publish itself beyond its org

### `func translationsOf`

translationsOf lists a bundle's i18n files as module_translations rows; ns
is the id namespace ("" for first-party content).

### `func (activation) apply`

apply materialises the release inside tx (and records pin when non-nil).

FOR SHARE blocks a concurrent yank until this commits, so a yanked release is never activated.

Additive: a translation dropped from a later release stays until an
author removes it; a lesson without one falls back to its default body.

A hidden stub becomes visible on its first activation only.

### `func explicitPin`

explicitPin returns the org's pinned release of the course while it is still
verified (nil: tracking latest, no pin, or the pinned release was yanked).

### `func trackSuperseded`

trackSuperseded re-reads, under the course lock, what the track-latest path
decided before it took the lock.

### `func (Service) loadBundle`

loadBundle rebuilds the release's file tree from blob storage, re-verifying
every blob against the manifest's sha256 and the whole tree against the
release digest, so tampered or swapped storage is never materialised.

### `func (Service) trackLatest`

trackLatest activates the latest verified release of an org-owned course
unless the org holds an explicit verified pin. The decision is re-checked
under the course lock (see activate), so it is safe against concurrent pins
and verifies. No verified release is a no-op.

## approval.go

### `const MaxApprovalCommentBytes`

MaxApprovalCommentBytes bounds an approval or rejection comment.

### `const ApprovalRequired, ApprovalOff`

Org setting org_settings.content_approval.

### `var ErrNotApproved, ErrSelfApproval`

ErrNotApproved: the org requires approval and this release has no approval
for its exact digest. HTTP 409.

ErrSelfApproval: a submitter may not approve their own release unless they
are the org's only content.approve holder. HTTP 409.

### `type Notifier`

Notifier writes in-app notifications inside the caller's transaction.

### `func (Service) WithNotifier`

WithNotifier makes Submit and the decisions notify the people involved.

### `const approvalOKSQL`

approvalOKSQL is the one definition of "may be served under the org's approval
policy", over a content_releases row r joined to its course c: first-party
releases (no id namespace) are exempt, so is an org that switched approval
off, otherwise an approved row for this release's exact digest must exist.

### `func approvedOrNotRequired`

approvedOrNotRequired returns ErrNotApproved unless the org's policy lets
the release be served (see approvalOKSQL).

### `func (Service) Submit`

Submit asks the org's approvers to approve a verified release. Re-submitting
a pending or rejected release refreshes the request; an approved one is left
as is. Approvers (content.approve holders other than the submitter) are notified.

already approved (or yanked in between): nothing to request

### `func (Service) Approve`

Approve approves the pending request of a verified release and, for an org
tracking latest, serves it. The submitter may not approve their own request
unless they are the org's only content.approve holder. Approving an
already-approved release only retries serving it.

### `func (Service) Reject`

Reject declines the pending request; a comment says why.

### `func (Service) decide`

decide records an approve or reject under a row lock and returns the course id.

### `type PendingApproval`

PendingApproval is one request awaiting a decision.

### `func (Service) ListPending`

ListPending pages the org's pending approval requests, newest first.

## approval_db_test.go

### `func (env) verified`

verified returns a verified release of org A that was not auto-activated
(approval is required, so MarkVerified's track-latest skips it).

### `func TestUnapprovedReleaseIsNotServed`

With approval required, an unapproved release is never served by activate,
pin or track-latest; approving it (bound to its digest) serves it.

### `func TestNewDigestNeedsItsOwnApproval`

A re-upload with new content is a new release with a new digest: the earlier
approval does not carry over, the approved release keeps being served, and
an approval row naming another digest cannot be stored.

### `func TestYankIgnoresApproval`

Yank is never gated: an unapproved release can be yanked, and yanking the
active release does not fall back to an unapproved one.

### `func TestSelfApprovalOnlyForSoleApprover`

The submitter cannot approve their own request unless they are the only approver.

### `func TestApprovalOverHTTP`

Approvals are tenant-scoped and permission-gated at the HTTP boundary; every
decision lands in the append-only audit trail.

## approval_http_db_test.go

### `func (httpEnv) orgPath`

The publish flow end to end over HTTP, with approval required.

### `func (httpEnv) importRelease`

importRelease uploads the bundle as admin and returns the created release.

### `func TestPublishFlowOverHTTP`

import -> verify -> submit -> approve by another admin -> pin; only then is
the course served to a learner.

### `func TestUnapprovedReleaseCannotBePinnedOverHTTP`

Pin is refused with 409 for a release that was never submitted (the UI is
not the gate), one still pending, and one rejected with a comment; the
track-latest pin does not serve it either. Every decision is audited.

### `func TestReuploadAfterApprovalNeedsNewApprovalOverHTTP`

A re-upload with new content is a new, unapproved release: the earlier
approval does not carry, and the approved one keeps being served.

### `func TestApprovalFlowIsTenantScopedOverHTTP`

Another org's admin cannot submit, pin, or list this org's work by id, and
naming this org's path as an outsider is refused outright.

### `func TestImportPermissionDoesNotApproveOverHTTP`

content.import lets a user submit but not decide: approving needs its own
content.approve code.

### `func TestApprovalSettingFlipOnlyBlocksNewPinsOverHTTP`

With approval off a verified release pins freely; turning approval on later
blocks only releases pinned from then on, not the one already served.

### `func TestYankWorksOnUnapprovedAndPendingOverHTTP`

Yank is never gated: it works at once on a release that was never submitted
and on one with a pending request, which then leaves the pending list.

## attestation_test.go

### `func TestAttestationCheck`

The publish gate: only skips another stage covers are attested, and the labs must have run on the served images.

substring of the refusal, "" = accepted

## backfill.go

### `type BackfillResult`

BackfillResult reports what Backfill did. Counts are the pre-backfill row
counts of the tables the course owns; After may only be larger (learner
traffic during the run), never smaller, or Backfill aborts.

this call inserted the release (false: reused, or already backfilled)

course was already served from this release: nothing changed

before

after (never smaller than Counts)

enrollments pinned to the release

lab sessions pinned to the release

module_translations rows replaced by the bundle text (AdoptBundle only), as locale/moduleID

AdoptBundle only: the rows whose columns differed and were rewritten from the bundle

### `var countQueries`

countQueries are the learner- and content-owned tables Backfill must leave
untouched; each takes the course id as $1.

### `func checkNoShrink`

checkNoShrink fails when any owned table lost rows. Growth is allowed:
learners keep enrolling and progressing while Backfill runs.

### `func (Service) Backfill`

Backfill moves a legacy first-party course onto release #1 of its bundle
without touching a single content or learner row. tree is the course's
converted bundle built with NO id namespace, so every id equals the legacy id.

In one transaction under the course lock (FOR NO KEY UPDATE, so enrollments
keep flowing; lock and statement timeouts bound the wait) it:
 1. proves the DB EQUALS the bundle (proveEquals): the course is owned by the
    platform org, the live id sets of sections, modules, labs, lab tasks and
    quiz questions are exactly the bundle's, no bundle row is soft-deleted,
    and every column of every rendered INSERT matches the DB row. The
    content SQL is never applied;
 2. stores and verifies the blobs, records the release as verified and its
    blob refs (first-party content is verified by CI `coursegen blocks
    verify`; the schema has no verified-by column, so status 'verified' is
    the record);
 3. inserts bundle translations that are absent (existing ones must already
    equal the bundle, else abort, unless AdoptBundle says the bundle wins) and sets courses.source='bundle' and
    active_release_id;
 4. re-counts every owned table (none may shrink; the pre-existing
    module_progress ids must all remain) and, last, pins enrollments and lab
    sessions that still have no release. A session keeps its own
    task_version_id, so running sessions are unchanged.

Any mismatch rolls everything back. A course already served from this
release is a no-op. Unbackfill reverses it (releases are kept).

### `func (Service) BackfillDryRun`

BackfillDryRun runs every check and write of Backfill but rolls the
transaction back and uploads no blob: nothing persists. The result describes
what a real run would do.

### `func (Service) backfill`

Cheap pre-check so a missing or foreign course never uploads blobs.

NO KEY UPDATE: conflicts with other writers of the course row but not with
the FOR KEY SHARE every enrollment insert takes through its foreign key.

inserted below, once the proof passed

The bundle wins over a stale legacy seed: rewrite the differing rows with the additive
render (an upsert Activate also uses), then prove again so extra or deleted rows still abort.

Last, so rows inserted by traffic that slipped in during the run are pinned too.

Only release_id is written: task_version_id of a running session stays.

deferred Rollback discards everything

### `func checkPlatformOrg`

checkPlatformOrg refuses a course that is not owned by the platform org:
Backfill renders with first-party defaults and must never claim a tenant's course.

### `func (Service) verifyBlobs`

verifyBlobs reads every uploaded blob back and checks its size and sha256, so
a release is never committed over a missing or truncated object.

### `var errColumnsDiffer`

errColumnsDiffer marks proveEquals failures that are only differing column values (fixable by AdoptBundle).

### `var liveSets`

liveSets scope the rows the course owns right now, per table the bundle
renders; $1 is the course id. Soft-deleted rows are not live.

A debug (recipe) lab's tasks are published by the platform lab import (`coursegen blocks import`), not by the
bundle, so a live course legitimately holds tasks the bundle does not render for them.

### `var recipeLabColumns`

lifecycleColumns are rendered as initial values only and then owned by the
platform (publishing a lab sets them), so a live course legitimately differs.
recipeLabColumns are the lab_definitions columns the platform lab import
(labbuild publish) writes for a debug (recipe) lab, so they are not compared
for one: the bundle never owns them.

### `func isRecipeLab`

isRecipeLab reports whether a rendered row is a debug (recipe) lab_definitions row.

### `type tupleGroup`

tupleGroup is the rendered rows of one table that share one column list.

compared columns: every INSERT column except now()

### `func proveEquals`

proveEquals proves the DB already holds exactly what the rendered additive
script describes, without applying it:
  - the course row and its modules are rendered at all;
  - live id sets (liveSets) equal the bundle's: an extra DB row (say a module
    an admin added) aborts with the ids listed;
  - no rendered row is soft-deleted in the DB;
  - every column of every rendered tuple equals the DB column. The tuples are
    loaded into a constraint-free temp copy of the target's type (rolled back with the
    savepoint), so values are compared as the database types them. A column
    whose value is now(), or that is a lifecycle column, is skipped:
    it is time or runtime state, not content.

savepoint: drops the temp tables

### `func anyDiffers`

anyDiffers is the SQL condition "some column of t differs from r".

### `func difference`

difference returns the members of a that are not in b, sorted.

### `func sample`

sample renders at most five items for an error message.

### `func proveTranslations`

proveTranslations checks the course's module_translations against the bundle
and returns the ones to insert and, when adopt is set, the differing ones to
replace. A row already present must equal the bundle; without adopt a
different one is a hand edit Backfill must never overwrite, so it aborts.

### `func (Service) IsLegacy`

IsLegacy reports whether the first-party course still serves from the legacy
tables (it exists and has no bundle release yet), i.e. Backfill has work to do.

### `func (Service) Unbackfill`

Unbackfill reverses Backfill for a first-party course: it serves the legacy
tables again (source='legacy', no active release) and clears the release pins
of its enrollments and lab sessions. Releases and blobs are kept, so a later
Backfill reuses them. A course that is not a bundle course is a no-op.

It is exact only before release #2: once a later release exists, enrollments
and sessions may be pinned to it and the legacy tables may no longer match,
so Unbackfill refuses (ErrInvalid). Translations Backfill inserted equal the
bundle's and are left in place: they are the content the legacy seed carries.
dry runs every check and write, then rolls back.

### `func insertVerifiedRelease`

insertVerifiedRelease records b as a verified release of a first-party course
with its blob refs. First-party content is verified by CI (`coursegen blocks
verify`), not by the tenant verify queue; the schema has no verified-by
column, so status 'verified' is the record. The row is inserted as draft and
promoted so the guard trigger stamps verified_at.

### `var BackfillOrder`

BackfillOrder is the M7 order in which first-party courses move onto
bundles: smallest first, largest and labs-heaviest last. Defined once for the
`mf backfill` CLI and its test.

## backfill_db_test.go

### `type legacyEnv`

running lab session

its task_version_id

### `func seedLegacy`

seedLegacy puts a disposable database into the state of a database seeded
before bundles existed: dev_seed.sql, then each course rendered the way the
retired *.generated.sql fixtures were (zero Options: seeded org and author,
dev-student enrollment, pruning, in-place lab version 1, no id namespace,
not additive). Bundles reproduce the old fixtures' ids and row hashes
(drift.TestBundlesMatchBaseline), so this is the legacy state.

### `func legacyGit`

legacyGit loads the legacy state of the git course (seedLegacy) into a
disposable database and adds learner rows: progress, an extra enrollment, a running lab session and a
certificate.

### `func seedLearners`

seedLearners adds learner rows to an already seeded course: progress for two
users, enrollments, a certificate and (when the course has labs) a running
lab session.

### `func (legacyEnv) state`

state is everything Backfill must leave identical.

### `func (legacyEnv) publish`

publish releases tree as the course's next release with a passing attestation for its digest.

### `func TestBackfillLegacyCourseChangesNoRows`

M6 pilot: moving the legacy git course to release #1 touches no content or
learner row; it only flips the source, sets the active release and pins
existing enrollments and sessions. A running session keeps its task version.

Top-10 #1: running it again changes nothing.

### `func TestBackfillAbortsWhenDBDiffersFromBundle`

A DB whose rows differ from the bundle (a stale legacy seed) aborts the whole
backfill: nothing is pinned, no release is recorded.

### `func TestBackfilledCourseRemovedModuleKeepsProgress`

Top-10 #3: a later release without a module soft-deletes it; its progress
rows stay, and an enrollment pinned to release #1 still counts it.

### `func TestPublishFirstPartyEditAndAddModule`

PublishFirstParty: editing a lesson and adding a module of a backfilled course
makes release #2 active with the new content, while the certificate, progress,
a learner pinned to release #1 (still 100%) and a running lab session's task
version are untouched. Republishing the same bundle is a no-op; a missing or
wrong attestation releases nothing.

### `func TestUnbackfillRestoresLegacyBehaviour`

Rollback: Unbackfill serves the legacy tables again, keeps the releases, and
a later Backfill reuses release #1.

### `func TestBackfillAllCoursesInPlanOrder`

M7 for all 11 courses, seeded in the legacy state (seedLegacy): the backfill of each course in
plan order changes no content or learner row, every course ends on a bundle,
a second pass reports Already everywhere and Unbackfill restores legacy.

### `func TestBackfillDryRunPersistsNothing`

--dry-run proves the whole backfill and persists nothing.

### `func TestBackfillProofRequiresDBEqualsBundle`

The DB must EQUAL the bundle: a module an admin added (not in the bundle), a
rendered row that is soft-deleted, and a column the upsert would never touch
(courses.is_free) each abort with nothing recorded.

### `func TestBackfillTranslations`

Backfill inserts missing translations, never overwrites a different one
(abort), and Unbackfill leaves the inserted ones (identical to the bundle).

### `func TestBackfillAdoptBundleRewritesDifferingColumns`

A stale legacy title is rewritten from the bundle only when the bundle is
authoritative; otherwise the backfill aborts.

### `func TestBackfillIgnoresPlatformImportedDebugLabTasks`

A debug lab's tasks come from the platform lab import, so tasks the bundle
does not render for them do not block Backfill.

### `func TestBackfillRefusesTenantOwnedCourse`

A course not owned by the platform org is never backfilled.

### `func TestUnbackfillRefusesAfterLaterReleaseAndDryRun`

Unbackfill is exact only before release #2, and --dry-run changes nothing.

### `func TestCheckDriftReportsLiveRowsThatDifferFromActiveRelease`

CheckDrift reads only bundle courses: a legacy course is not checked, a
backfilled or published one is clean, and a hand edit of a live row (or a
legacy re-seed overwriting it) is reported.

### `func TestPublishBootstrapEmptyDatabaseEqualsLegacyBaseline`

Replaces the old blank-database fixture test. A fresh database has no legacy seed: bootstrap creates every first-party
course as release #1 through the normal activation. The result must equal what
the legacy fixtures plus Backfill produce (same content and version rows, drift
check clean), carry the platform lab recipes, and a second run is a no-op.

## drift.go

### `type DriftReport`

DriftReport is the outcome of CheckDrift.

bundle courses compared

one line per course whose live rows differ from its active release

### `func (Service) CheckDrift`

CheckDrift compares, read-only, every source='bundle' course's live rows with
its active release: the same column-complete proof Backfill uses
(proveEquals) plus module_translations. A hand edit, a missed seed overwrite
or a half-applied release shows up as a Mismatch entry; an infrastructure
failure (database, blob storage) is returned as an error.

### `func (Service) checkCourseDrift`

proveEquals stages the rendered rows in temp tables (CREATE TABLE AS is
refused in a READ ONLY transaction), so this is an ordinary transaction
that is never committed: no persistent row is ever written.

Activation is additive, so translations beyond the bundle's are allowed;
a missing or different one is drift.

## handler.go

### `const MaxRequestBytes, ImportSemaphoreKey, maxConcurrentImports, ...`

MaxRequestBytes is the hard cap on an import request body: the archive
cap plus room for the multipart framing.

ImportSemaphoreKey is the Redis key of the cross-replica cap on ingests in flight.

maxConcurrentImports bounds archives being parsed and stored at once
across all replicas (each holds up to MaxArchiveBytes plus its expansion in memory).

importLeaseTTL bounds how long a crashed replica can hold an import slot.

An org may start orgImportLimit imports per orgImportWindow.

uploadField is the multipart field holding the .tgz written by `mf build`.

### `const PermissionImport, PermissionRead, PermissionApprove`

Permission codes (migration 039).

PermissionApprove (migration 044) decides release approval requests.

### `type Handler`

Handler serves the tenant content-release API.

### `var domainErrors`

message = the validation detail

### `var gzipMagic`

gzipMagic is the first two bytes of every gzip stream (the .tgz bundle format).

### `func (Handler) Import`

Import ingests an uploaded bundle as a draft release. Re-uploading a bundle
the org already holds returns the existing release (200).

### `func (Handler) List`

List pages the org's releases, optionally of one course (?course_id=).

### `func (Handler) Verify`

Verify queues the release's verification (202 with the job status; poll
GET .../verify). A release that is already verified answers 200 directly.

### `func (Handler) VerifyStatus`

VerifyStatus reports the release's latest verification job: state, and once
finished the per-lab result or the failure.

### `func (Handler) Yank`

Yank withdraws a release; see Service.Yank for what happens to the active one.

### `func (Handler) Pin`

Pin makes the org serve one verified release of a course, or (null) the latest.

### `func (Handler) Submit`

Submit asks the org's approvers to approve a verified release.

### `func (Handler) Approve`

Approve approves a pending request (comment optional).

### `func (Handler) Reject`

Reject declines a pending request; the comment is required.

### `func (Handler) ListPending`

ListPending pages the org's pending approval requests.

## handler_db_test.go

### `type httpEnv`

user ids in org A

admin of org B

### `func setupHTTP`

Unreachable Redis: every permission check reads the database.

### `func (env) addOrgUser`

addOrgUser creates an active org member holding the given system roles.

### `func TestImportRejectsBadUploads`

A body past the hard cap is refused without being buffered.

### `func TestReleasesAreTenantScopedOverHTTP`

Tenant B's own endpoints neither list nor yank tenant A's release.

Naming tenant A in the path as an outsider is refused outright.

The owner yanks it; a blank reason is a 400.

### `func TestImportIsRateLimitedPerOrgAndGlobally`

Imports are capped per org and across the server; both answer 429.

## learner_leak_http_db_test.go

### `var secretSentinels`

secretSentinels are the grader/solution material of the seeded lab.

### `func TestLabFetchForLearnerCarriesNoGraderMaterial`

A learner enrolled in a tenant-imported course fetches its lab both ways:
the task text is served, none of the grader, hint/explanation context, setup
or run script, nor the image name.

### `func TestReleaseListCarriesNoBundleContent`

The release endpoints an org member with content.read can reach return the
release row only, never bundle blob content (lessons, lab scripts, graders).

A member without content.read gets nothing at all.

## lifecycle.go

### `func softDeleteRemoved`

softDeleteRemoved hides modules of the course that the manifest no longer
lists (deleted_at, rows and learner progress kept), unpublishes their labs,
and restores modules that came back (re-publishing their labs).

### `func (Service) MarkVerified`

MarkVerified moves an org's draft release to verified once res is a passing
result for exactly this release digest. It is idempotent for a release that
is already verified.

A tenant release is only released by a result produced under the tenant
rules (no skipped non-exempt lab, no recipe lab, every lab gradable).

The status change and the activation are separate steps: if activation
fails the release stays verified-but-inactive, and calling MarkVerified
or Verifier.Start again retries it (trackLatest is idempotent).

### `func (Service) Yank`

Yank withdraws a draft or verified release of the org; it is never served
again. Yanking the course's active release re-materialises the latest other
verified release in the same transaction; with none left the course is
unpublished (active_release_id cleared, status draft), so it takes no new
enrollments or lab sessions. Running sessions and existing enrollments keep
their rows. Yanking a yanked release is a no-op.

ponytail: the replacement's blobs are downloaded while this tx and the course lock are held; yanking an active release is rare and rendering outside would race a concurrent yank of the replacement. Ceiling: very large bundles hold the lock for the download time.

### `const MaxYankReasonBytes`

MaxYankReasonBytes bounds a yank reason.

### `func (Service) ListReleases`

ListReleases pages the org's releases newest first, optionally of one course.

### `func (Service) Pin`

Pin makes orgID serve releaseID of courseID (a verified release), or, with
releaseID nil, track the latest verified release. Pins apply to the owning
org only: a course another org owns (or that does not exist) is ErrNotFound,
so a pin that could never be honoured is never stored and nothing about
foreign courses leaks. The chosen release is materialised in the same
transaction as the pin.

Track latest: clear the pin first, then activate whatever is latest
under the course lock (a verify finishing in between does the same).

### `func latestVerified`

latestVerified is the highest-seq verified release of an org-owned course that
the org's approval policy lets it serve, ignoring pins.

## pin_db_test.go

### `func TestEnrollmentPinKeepsCompletionStable`

An enrollment pins the release active at enrol time and counts that
release's modules: a later release adding a module never drops a finished
learner below 100% (certificate eligibility reads the same progress), while
a legacy (release_id NULL) enrollment keeps counting the live module set.

legacy enrollment: no pin.

### `func TestActivateMaterialisesTranslationsWithFallback`

A bundle's i18n/<lang>/<lesson key> files are served from module_translations
for that language; a lesson with no translation yields an empty list (the
reader falls back to the default body), never an error.

Re-pack with an i18n file for lesson a only.

### `func TestIngestRejectsNonPlatformImage`

A tenant bundle may only use platform lab images; the same lab passes for a first-party Build.

first-party Build does not enforce the allowlist

## pinned_content_db_test.go

### `func TestSessionLabConfigIsPinnedToItsVersion`

A running session reads its setup/run scripts and limits from the task
version it pinned, so re-activating a newer release never changes them.

A session started now takes release 2's version.

### `func TestQuizAttemptKeepsItsVersionAcrossActivation`

An attempt started on release 1 is graded against release 1 even after
release 2 changes the answer key; a removed question leaves the live quiz only
when no attempt answered it, and total_points follows the live questions.

Release 2: q1's key flips to B, q2 is dropped, q3 is new.

Release 3 drops q3 (never attempted): it leaves the quiz; total follows.

### `func TestYankBlocksConcurrentSessionStart`

A session insert racing a yank either sees the release verified and commits
before the yank, or waits on the yank and is refused: never a session on a
yanked release.

## publish.go

### `type Attestation`

Attestation is the proof that a first-party bundle may be released.

  - Result is the `mf verify --out` result for exactly the bundle's digest;
    it must have passed. It proves every container lab of the bundle.
  - BlocksVerified says CI's `coursegen blocks verify` stage succeeded. The
    verifier skips recipe and code labs; those are covered by that stage, so a
    result with such skips only attests the bundle together with
    BlocksVerified. CI passes it only after the stage passed. A lab skipped
    for any other reason is verified by nothing and is never attested.
  - ServedImages, when set (CI always sets it), maps each lab environment to
    the image id the lab registry serves: the result must have run on exactly
    those images.

### `func (Attestation) check`

check reports why a does not attest the bundle with this digest, or nil.

### `type PublishOptions`

PublishOptions tunes PublishFirstParty.

DryRun runs everything but rolls back and uploads no blob.

Bootstrap lets a course that does not exist at all (an empty database)
start on release #1 through the normal activation, owned by the platform
org and authored by the platform author. A course that exists but is not
on a bundle is still refused: Backfill adopts it.

### `type PublishResult`

PublishResult reports what PublishFirstParty did.

a release was activated (false: the course already serves this digest)

the release row was inserted by this call

### `func (Service) PublishFirstParty`

PublishFirstParty releases a bundle of a backfilled first-party course: when
the course's active release already has the bundle's digest it is a no-op;
otherwise the bundle becomes the next release (verified only with a passing
Attestation for this exact digest) and is activated in the same transaction
under the course lock: additive upsert, per-release lab versions, removed
modules soft-deleted, aliases followed. Enrollments and lab sessions keep
their pinned release. A course not yet on a bundle (Backfill first) or not
owned by the platform org is refused, unless opts.Bootstrap and the course
does not exist at all: it is then created by the activation itself (release
#1, in-place lab versions like a backfilled course) and needs the platform
org and platform author rows (backend/db/fixtures/platform-author.sql).

Cheap pre-checks so a foreign, unbackfilled or unattested bundle uploads nothing.

already served: nothing to attest or change

Re-checked under the lock: another publisher may have created it meanwhile.

The course row must exist before its release (foreign key), and its real
columns come from the bundle: run the additive upsert once to create the
course; apply below repeats the same idempotent upsert.

deferred Rollback discards everything

### `func checkPlatformPrerequisites`

checkPlatformPrerequisites refuses a bootstrap on a database that lacks the
platform org or the platform author every first-party course references.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the content-release API. The parent router must
already have RequireAuth and RequireCSRF applied. Every route acts on the
org in the path, so access is checked against that org's permissions.

## security_db_test.go

### `func TestHostileTitlesAreRejectedAndInertInSQL`

A title with a line break must be rejected at Build; and even rendered
directly (bypassing Build) and executed, it never touches other tables.

### `func TestIngestRejectsKeysOutsideCourseSlug`

Course B may not reuse course A's stable keys: they would derive A's row ids.

the rejected ingests must not even add a course stub for "other"

### `func TestIngestRejectsRecipeLabs`

Invariant 5: recipe labs are platform content.

### `func TestMarkVerifiedRequiresTenantResult`

MarkVerified only accepts a result produced under the tenant rules.

### `func TestSameKeysAcrossOrgsAreIsolated`

Two orgs importing the same stable keys get disjoint row ids, and activating
a new release for one never touches the other's rows.

### `func TestTenantCannotReachFirstPartyRows`

A tenant bundle that reuses first-party stable keys derives other ids, and a
tenant release whose manifest lost its namespace cannot be activated: it
would upsert over the first-party rows.

releases are immutable in the DB; bypass that trigger to simulate a corrupted manifest

### `func TestIngestRejectsSeparatorInKeys`

":" in a key is the canonical.ID row-kind separator; tenant keys may not use it.

## service.go

### `package`

Package contentrelease is the tenant-facing service over content_releases:
it ingests a bundle archive into a draft release (blobs + additive course
rows), moves releases through verified/yanked, and resolves which release a
tenant is served. Migration 037 owns the immutability and transition rules;
this package never works around them.

### `const MaxArchiveBytes`

MaxArchiveBytes caps a submitted archive (compressed) before it is parsed;
the expanded tree is capped separately by bundle.MaxTreeBytes.

### `var ErrTooLarge, ErrNotFound, ErrInvalidTransition, ...`

ErrInvalid marks input the caller can fix: a bundle that fails
validation or a missing/blank request field. HTTP 400.

### `type Release`

Release is one content_releases row without its manifest.

### `type IngestResult`

IngestResult reports the release and whether this call created it.

### `type Service`

nil: no notifications (CLI)

Backfill rewrites differing rows and translations from the bundle instead of aborting

### `func (Service) AdoptBundle`

AdoptBundle makes Backfill treat the bundle as authoritative over a stale
legacy seed: a row whose column values differ, or a differing
module_translations row, is rewritten from the bundle (reported in
BackfillResult.Rewrote / Adopted) instead of aborting. Extra or deleted rows
still abort.

### `func ReadCapped`

ReadCapped reads r fully, failing with ErrTooLarge past MaxArchiveBytes.

### `func Namespace`

Namespace is the id namespace of a tenant's imports: ids derive from
(org, key), so they can never equal a first-party id or another tenant's.

### `func (Service) FindByDigest`

FindByDigest returns the org's own release with this digest. It joins
through courses.org_id so one org can never learn another org's digests.

### `func checkImages`

checkImages rejects a tenant bundle whose labs run an image outside the
platform allowlist (labimages), so a tenant cannot pull an arbitrary image
into the lab runtime. First-party manifests (no namespace) are not checked.

### `func checkTenantBundle`

checkTenantBundle enforces the tenant-only rules on an untrusted bundle:
  - every entity and alias key lives under "<course slug>/", so two courses
    of one org can never derive the same row id and overwrite each other;
  - no recipe labs: those are platform content (is_platform recipes verified
    by coursegen blocks verify), and a tenant must not mint them.

":" joins a key to its row-kind suffix in canonical.ID, so a key holding
one could derive another row's id inside the org.

### `func (Service) Ingest`

Ingest validates archive, stores its blobs and, in one transaction, records
a draft release with its blob refs and makes sure a course row exists for the
slug. It never changes live content: an existing course is left untouched and
a missing one is created as a hidden (draft) stub. Live rows change only in
Activate. Re-ingesting a digest the org already holds returns that release.
ErrSlugTaken is returned when the slug belongs to a course this org does not
own as a bundle course.

validation + canonical-form check; the digest is recomputed, never trusted

Cheap pre-check so a repeat never re-uploads; the in-tx check is authoritative.

lost a race the advisory lock should have prevented; still correct

### `func lockCourse`

lockCourse serialises ingests and activations of one course.

### `func checkSlug`

checkSlug fails with ErrSlugTaken when the slug is held by a course other
than this org's own bundle course: a legacy course of the org, or a public
published course of another org (private courses of other orgs are never
revealed; their slugs live in their own namespace).

### `func planBlobs`

planBlobs lists each distinct file once under its content-addressed key.

Sorted so concurrent ingests lock shared blob rows in one global order.

### `func (Service) reserveBlobs`

reserveBlobs records the blob rows (gc_marked_at NULL, freshly pinned)
before any bytes are uploaded, so a crash between upload and the release
transaction leaves a tracked row for the GC instead of an invisible object.

### `func (Service) putBlobs`

putBlobs uploads each blob under its content-addressed key. Upload is
idempotent, so re-sending a known blob is harmless.

### `func moduleIDs`

stable key -> namespaced module id

### `func followAliases`

followAliases moves learner-owned rows from a renamed module's old id to the
new one. Only module aliases are followed (a from_key's kind is unknown once
it is gone, so the to_key's kind decides). A row is skipped when the learner
already has one on the new module, so no unique constraint can fail.

every statement is bounded to a from-module that belongs to this course

## service_db_test.go

### `func archive`

archive builds a bundle of lessons (stable key -> body) with optional aliases.

### `func setup`

The approval gate has its own tests (approval_db_test.go); every other test runs with it off.

### `func (env) ingestLive`

ingestLive ingests, verifies (track-latest activates) and returns the release.

### `func TestIngestLeavesLiveRowsAloneAndActivateIsIdempotent`

track latest -> activates

Ingesting a new release does not touch live rows until it is activated.

### `func TestIngestSlugTaken`

org-b's private course never blocks or leaks

### `func TestTenantsDoNotSeeOrDedupeEachOther`

same bytes: own course + release, not B's

### `func TestRenameFollowsAliasAndRemovalSoftDeletes`

a -> a2 (alias), b removed.

A removed module that returns is restored, not duplicated.

### `func TestPinTrackYankLifecycle`

stays draft

Pins apply to the owning org only; a foreign or unknown course is a plain 404.

### `func TestConcurrentVerifyAndPinRespectPinAndLatest`

A pin and a verify finishing at the same time, and two verifies finishing at
the same time, must end in the state a serial order would give: the explicit
pin wins over a later verify; otherwise the highest verified seq is active.

Two drafts verified concurrently on a fresh course (org B).

### `func TestVerifiedButNotActivatedHealsOnRetry`

A verify whose activation failed leaves the release verified but inactive;
verifying again (the retry the API offers) activates it.

### `func labArchive`

labArchive is a one-lab bundle whose task description is desc.

### `func labArchiveWith`

labArchiveWith is a one-lab bundle with the given task, setup and run script.

### `func TestLabVersionsAreImmutablePerRelease`

Re-activating release 1 points new sessions back at its (unchanged) version.

### `func TestYankActiveReleaseRematerialisesOrUnpublishes`

A learner already enrolled keeps their enrollment through every yank.

New entry points are closed, existing enrollments are not touched.

A new verified release brings the course back.

### `type fakeIsolatedRuntime`

fakeIsolatedRuntime satisfies the capability checks of Verifier.Available;
tests using it never run a lab.

### `func TestIngestRejectsBundleFailingSecurityLint`

The same course without the script, and with it only inside a code fence, ingests.

## verifier.go

### `var ErrNoVerifyRuntime`

ErrNoVerifyRuntime means the server has no sandbox runtime that can start
network-less, disk-capped containers, so a bundle cannot be verified here.

### `var ErrVerifyBacklog`

ErrVerifyBacklog means the org already has the maximum number of queued or
running verifications. HTTP 429.

### `const verifyWorkers, verifyJobTimeout, verifyStaleGrace`

verifyStaleGrace is added to the job timeout before a 'running' job whose
worker vanished is reclaimed.

### `type VerifyStatus`

VerifyStatus is the persisted state of a release's latest verification job.
Passed, Labs and Skipped are set once the job is done.

queued, running, done, failed

### `type jobResult`

jobResult is the persisted outcome of a finished verification (the result column).

### `type Verifier`

Verifier verifies draft releases of tenants through a DB-backed verify.Queue,
so one tenant can never occupy more than its share of the sandbox host and
jobs survive restarts and span replicas. Start only enqueues; Run is the
worker loop and must be running in some replica for jobs to progress.

Results are not cached across jobs: a cached result keyed by digest would be
shared between tenants, and an already-verified release is never re-run.

### `func NewVerifier`

NewVerifier builds a Verifier over rt (nil, without labs.IsolatedStarter, or
without an enforced storage quota: every Start fails with ErrNoVerifyRuntime).
Zero opts take the defaults.

### `func (Verifier) Service`

Service is the release service this verifier marks releases through.

### `func (Verifier) Run`

Run works the queue until ctx is canceled, then waits for running jobs
(which are failed with the cancellation and can be re-queued).

### `func (Verifier) Available`

Available reports whether the runtime can verify untrusted bundles: it must
start network-less sandboxes and enforce a per-container disk quota.

### `func (Verifier) Start`

Start queues the verification of an org's draft release. It returns the
release's status at once: queued for a new or already-queued job, done for a
release that is already verified (its activation is retried, so a release
verified but never activated heals on the next call).

### `func (Verifier) Status`

Status reports the latest verification job of an org's release.

### `func (Verifier) run`

run is the queue handler: verify the release's stored bundle on the runtime,
persist the result on the job and, on a pass, mark the release verified.
Infrastructure failures return an error (job state failed).
