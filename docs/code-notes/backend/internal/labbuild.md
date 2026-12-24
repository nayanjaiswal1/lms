# backend/internal/labbuild

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## api.go

### `type StartResult`

StartResult is the outcome of requesting a build.

Reused is true when the recipe already has a verified build for the same
hash (nothing new is queued). Queued is true for a freshly queued build;
neither means an in-flight build was found.

### `func (Service) StartBuild`

StartBuild validates a recipe and queues a build of it (docs/debug-labs.md B3).
A verified build for the same recipe hash AND lab runtime (image stamp) is
reused - a build verified by an older grader is not trusted; an in-flight one is
returned as-is; otherwise a new build is queued, subject to the per-instructor
daily limit.

### `func (Service) startBuild`

startBuild queues a build of a validated recipe, subject to the per-user daily limit.

### `type BuildView`

BuildView is the GET /builds/{id} payload: the build plus its variants.

NeedsReverify: the lab image changed since this build was verified. A lab
already published from it keeps working; building the recipe again
re-verifies it against the current runtime.

### `type VariantInfo`

VariantInfo is a built variant as the author sees it: its key and the
student brief (with captured output filled in once verified).

### `func (Service) View`

View loads a build with its variant keys.

## capacity.go

### `const validatePodsSemKey, verifySemKeyPrefix, podLeaseTTL, ...`

Validation sandboxes (a render, one verify run, a runtime probe: one Pod
each) are capped GLOBALLY by Config.ValidatePodsMax, and verify runs also per
org by Config.VerifyParallelPerOrg (docs/debug-labs.md B3: "the org
validation cap"). Both are Redis-backed counting semaphores
(ratelimit.Semaphore), so the caps hold across every worker replica. This is
deliberately different from LABS_CLEANROOM_MAX_CONCURRENT, which is a
per-process cap protecting the local node and stays in-process on purpose.

A full semaphore never blocks: the job returns jobs.RetryAfter, which frees
its worker slot and re-queues the SAME job row without consuming a retry.
Config.BuildDeadline bounds the total wait (deferBuild).

podLeaseTTL bounds how long a crashed worker can hold a slot; live
holders renew every ttl/3.

capacityBackoff is the delay before a job deferred for capacity runs again.

### `var errNoCapacity`

errNoCapacity means no validation sandbox slot was free (a full semaphore,
this replica's clean-room slots, or a cluster with no room for the Pod).

### `type podLease`

podLease holds one global validation-pod slot and, for verify runs, one of
the org's slots. Ctx is cancelled if either lease is lost.

### `func (podLease) Release`

Release frees every slot, innermost first. Call exactly once.

### `func (Service) acquirePod`

acquirePod takes a validation-pod slot (plus an org verify slot when orgID is
set). It returns (nil, nil) when either cap is full.

### `func (Service) deferBuild`

deferBuild re-queues the current pipeline job for later because validation
capacity is short, or, once the build has waited Config.BuildDeadline since
it was queued, fails it as an infra failure (rep keeps any partial results).

### `func (Service) failInfra`

failInfra fails a build for a platform reason (not the recipe: building again can succeed).

## capture.go

### `const appLogPath, pgLogPath, maxCaptureBytes, ...`

Captured placeholders ({{captured.trace}} etc. in a ticket) are filled from
the REAL app output of the broken run (docs/debug-labs.md B3): tickets show
real tracebacks, not authored imitations. The capture runs inside the
clean-room sandbox after the symptom probes have hit the broken app, reading
the supervised app's own log.

### `var captureScripts`

captureScripts maps a placeholder name to the trusted script that extracts it.

The last Python traceback in the app log, up to and including its exception line.

The tail of the app log.

The slowest recent statements the database logged.

### `type captureBox`

captureBox collects captured text from a run's after-grade hook.

### `func (captureBox) snapshot`

snapshot copies the captured text collected so far.

### `func (captureBox) hook`

hook is a labs.GradeTarget.AfterGrade that runs the requested capture scripts.

### `func cleanCapture`

cleanCapture strips terminal escapes and the workspace path prefix and
bounds the size, so a captured trace reads like the student's own.

### `func substituteCaptures`

substituteCaptures replaces {{captured.X}} placeholders in brief with fenced
blocks of the captured text. Unknown/uncaptured names are left in place and
reported.

## errors.go

### `var ErrBuildNotFound, ErrBuildInFlight, ErrNotVerified, ...`

Domain errors and their envelope codes. The lab-authoring codes
(recipe_invalid, block_yanked, ...) live in labauthor; these are the build
and publish ones.

ErrPlatformRecipe: platform recipes are verified in CI and imported on
deploy (ImportLabset), never built in the app.

### `const CodeBuildNotFound, CodeBuildInFlight, CodeNotVerified, ...`

Machine-readable codes in the API error envelope.

## handler.go

### `type Handler`

Handler serves the build/preview/publish endpoints under
/api/instructor/lab-authoring (docs/debug-labs.md B5).

### `func NewHandler`

NewHandler returns a Handler over svc.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the endpoints. Full paths are used (not r.Route) because
labauthor already owns the /api/instructor/lab-authoring subrouter.
Building and previewing need labauthor.compose; publishing additionally
needs courses.publish.

### `func (Handler) HandleImportLabset`

HandleImportLabset imports the CI-published labset for this environment's lab
runtime: POST /api/admin/lab-authoring/labset/import (super_admin). Idempotent;
the way to publish platform labs into any environment without kubectl access.

The import is file and S3 work that cannot join a DB transaction, so the
audit row follows it; an audit failure is reported rather than hidden.

### `func (Handler) HandleStartBuild`

HandleStartBuild: POST /recipes/{id}/builds -> 202 {build_id, status}. A
verified build of the same recipe hash is reused (200, reused=true).

### `func (Handler) HandleGetBuild`

HandleGetBuild: GET /builds/{id} -> status, live report and variant keys.

### `func (Handler) HandlePreview`

HandlePreview: POST /builds/{id}/preview-session {variant_key?} -> the
is_test lab session.

### `func (Handler) HandlePublish`

HandlePublish: POST /builds/{id}/publish {course_id, section_id, position,
is_required} - one transaction; omitted placement falls back to the recipe's
target_placement.

## import.go

### `var ErrLabsetRuntime, ErrLabsetIncomplete, ErrLabsetRecipe`

Labset import errors.

### `type ImportOptions`

ImportOptions tunes ImportLabset.

ExpectRuntimeID is the runtime stamp of the lab image this environment
runs (read from the image, never by starting a sandbox). Required.

Partial imports just the labset's recipes instead of requiring every
platform recipe (the authoring loop: one edited recipe on a dev box).
Deploys never set it.

### `type ImportedRecipe`

ImportedRecipe is one recipe's outcome.

ReusedBuild: an in-app build already holds this (recipe, hash, runtime)
verified slot, or a previous import created it.

Unchanged: the lab was already published from this build (no new version).

### `type ImportResult`

ImportResult summarises an import.

### `func NewImporter`

NewImporter is the Service subset ImportLabset needs: the database and the
private bundle store. It has no container runtime or Redis, so nothing an
import does can start a sandbox.

### `type importPlan`

importPlan is one checked labset recipe, ready to write.

### `func (Service) ImportLabset`

ImportLabset publishes a CI-verified labset (docs/debug-labs.md B5
"Platform course content"). Nothing is written unless everything checks out:
 1. every file matches the manifest's sha256 and the labset was verified
    against opt.ExpectRuntimeID;
 2. every platform recipe in the database has an entry (unless opt.Partial),
    and every entry is a platform recipe whose CURRENT spec resolves, still
    validates (no yanked block) and hashes to the verified hash;
 3. bundles and block payloads are uploaded (content-addressed, idempotent,
    before the transaction that references them);
 4. ONE transaction records a verified build per recipe (deterministic id;
    an existing verified build of the same recipe/hash/runtime is reused) and
    publishes it through publishLab, which writes the catalog row.

Re-importing the same labset changes nothing. Importing an older labset
rolls back: it cuts a new task version pointing at the older build. Running
sessions stay pinned to their task version either way.

### `func (Service) platformRecipes`

platformRecipes maps every platform recipe id to its org.

### `func (Service) planImport`

planImport checks one labset recipe against the database's current recipe
and collects the bundles it needs uploaded.

### `func (Service) recordImportedBuild`

recordImportedBuild inserts the verified build of a labset recipe under its
deterministic id with its variants and block usages, or reuses the verified
build that already holds the (recipe, hash, runtime) slot.

## import_db_test.go

### `type importFixture`

importFixture is a migrated test DB with the repo's platform blocks synced
and one platform recipe (a real recipe file) on an unpublished lab.

block version id -> payload

### `func (importFixture) addPlatformRecipe`

addPlatformRecipe inserts an unpublished lab and its platform recipe (the
shape the bundle publish generator emits) and returns (recipe id, lab id).

### `func (importFixture) writeLabset`

writeLabset writes a labset for the fixture's recipe through the same writer
the CLI uses. seed varies the bundle bytes so two labsets differ.

### `func TestImportLabset_PublishesAndIsIdempotent`

Every referenced object is in the store: variant bundles and block payloads.

Re-run: nothing new.

### `func TestStartBuild_RefusesPlatformRecipe`

Platform recipes have no in-app build path: CI + import only.

### `func (importFixture) requireNothingWritten`

requireNothingWritten: a refused import leaves no build, no publish, no catalog row.

## jobs.go

### `const gcRetentionDays`

gcRetentionDays is how long a failed or superseded, unpublished build (and
its variants) is kept before lab.build_gc deletes it. Its bundles are then
unreferenced and reclaimed by lab.bundle_gc.

### `type jobFunc`

jobFunc adapts a function to jobs.Handler.

### `func (Service) BuildJob`

BuildJob is the lab.recipe_build handler.

### `func (Service) VerifyJob`

VerifyJob is the lab.recipe_verify handler.

### `func (Service) BuildGCJob`

BuildGCJob is the lab.build_gc handler.

### `func (Service) DeadHook`

DeadHook fails a build whose pipeline job died after exhausting its retries,
so it never sits in rendering/verifying forever. A dead job is a platform
failure (the recipe's own faults fail the build without failing the job),
so the build is marked infra: the author sees it was not their recipe and
can simply build again.

### `func (Service) GCBuilds`

GCBuilds first fails stuck in-flight builds (in flight longer than
stuckBuildGrace with no live render/verify job, Repo.FailStuck), then deletes
unpublished builds older than gcRetentionDays that are failed, or verified
but superseded by a newer build of the same recipe. A build a lab or a task
version points at is never touched. Deleted bundle keys go to the
`lab_bundle_retired` tombstone table, and lab.bundle_gc deletes only
tombstoned keys: it never lists the bucket and deletes what no row
references. QA #816 found 190 of 238 referenced prod bundles gone after a
backend pointed at the wrong bucket ran the old list-and-diff GC.

ponytail: an upload that was never committed to a build row is no longer
reclaimed. If orphan uploads add up, tombstone the key when the upload
starts and clear it on commit.

## labset.go

### `const LabsetSchema, LabsetManifest, labsetBundles`

A labset is the release artifact of platform labs (docs/debug-labs.md B5
"Platform course content"): CI renders and verifies every platform recipe
offline (`coursegen blocks verify --artifact`), and each environment imports
the result (`coursegen blocks import`, ImportLabset) instead of building in
the app. Layout:

	manifest.json             LabsetManifest
	bundles/<sha256>.tar.gz   variant bundles + block payloads, content-addressed

The labset is SECRET: bundles carry graders and fix/cheat overlays and the
manifest carries root causes, fix and cheat diffs. Never publish or archive it.

### `var ErrLabsetCorrupt`

ErrLabsetCorrupt means a labset failed its own integrity check (unknown
schema, a file missing, extra or not matching its sha256).

### `type Labset`

Labset is manifest.json. It deliberately has no org, build, lab or task
version ids: the importer derives them from the target database.

Files is the sha256 of every file in the labset except manifest.json.

### `type LabsetRecipe`

LabsetRecipe is one verified platform recipe.

### `type LabsetVariant`

LabsetVariant is a lab_build_variants row with its bundles by sha256
(payload includes verify_bundle_*, captures and cheat_diffs, as stored).

### `func LabsetRecipeFrom`

LabsetRecipeFrom shapes a passing VerifyLocal result. blockVersionIDs are the
recipe's resolved blocks (lab_block_usages).

shaped by variantRowFrom

### `func (Report) Passed`

Passed reports whether every variant of a build verified.

### `func LabsetBundlePath`

LabsetBundlePath is a bundle's path relative to the labset root.

### `func WriteLabsetBundle`

WriteLabsetBundle writes data under dir as its content-addressed bundle.

### `func WriteLabsetManifest`

WriteLabsetManifest hashes every file already under dir into m.Files and
writes manifest.json. Call it last.

### `func ReadLabset`

ReadLabset parses dir's manifest and checks the labset is exactly what the
manifest says: every listed file present with its sha256, nothing extra.

### `const RuntimeStampPath`

RuntimeStampPath is where a lab image carries its runtime id; CI and the
import script read it with `docker run --entrypoint cat`, never from a pod.

### `func CopyLabsetBundle`

CopyLabsetBundle copies bundle sha from one labset-shaped directory (a labset
or a verify cache entry) to another, refusing content that does not match sha.

### `func (Labset) readBundle`

readBundle reads a bundle the manifest lists (ReadLabset verified it).

### `func hashTree`

hashTree returns sha256 of every regular file under dir except the manifest,
keyed by slash-separated relative path. Anything that is not a regular file
or directory (a symlink, a device) is rejected.

## labset_store.go

### `const LabsetKeyPrefix`

LabsetKeyPrefix is the private-store prefix CI publishes verified labsets
under, one object per lab runtime: labsets/<runtime_id>.tar.gz. Each
environment imports the object for ITS lab image's runtime, so dev, staging
and prod share one bucket-per-env layout with no kubectl access from CI.

### `const platformLabKind`

platformLabKind is the lab kind platform recipes are built for; its image
carries the runtime stamp a labset must match.

### `var ErrLabsetNotPublished`

ErrLabsetNotPublished means CI has not published a labset for this runtime.

### `func LabsetKey`

LabsetKey is the private-store key of the labset verified against runtimeID.

### `func PublishLabset`

PublishLabset validates the labset at dir and uploads it, replacing the
previous labset for the same runtime. The labset is secret (graders, fix and
cheat overlays): the store is the private bucket, never a public one.

### `func (Service) ImportPublishedLabset`

ImportPublishedLabset imports the labset CI published for THIS environment's
lab runtime (probed from the lab image, the same stamp builds use). Whole-set
imports only: ImportLabset still refuses a labset that does not cover every
platform recipe or was verified against another runtime.

## local.go

### `type LocalOptions`

LocalOptions tunes VerifyLocal.

Parallel bounds concurrent clean-room sandboxes (default 1).

OnRun, when set, is called after each finished run (progress output).

OnRendered, when set, receives each variant's renderer output files
(workspace.tar.gz, grader.tar.gz, verify.tar.gz, meta.json) before verification.

### `func VerifyLocal`

VerifyLocal renders and verifies a resolved recipe exactly like the
lab.recipe_build + lab.recipe_verify jobs (same renderer input, renderer,
verification matrix, clean-room grade and expectations), but with block
payloads read from the repo tree and no database, bundle store or metering:
the CI/authoring check behind `coursegen blocks verify`.

payloads maps a block version id to its payload tar.gz (labauthor.LoadedBlock.Payload).

It also returns every verified variant's artifact (row + bundles), shaped by
the same variantRowFrom/finalizeBrief the jobs use: the content of a CI labset.

### `func contentReport`

contentReport turns a content error into a failed report; anything else is returned.

### `func verifyRenderedLocal`

verifyRenderedLocal runs one rendered variant's whole matrix and returns its
artifact, with the captured output filled into the brief when it passed.

## pipeline_test.go

### `type fakeRuntime`

fakeRuntime counts validation sandbox starts. Any other runtime call panics
(nil embedded interface): these tests must never reach a real sandbox.

### `func fillPodSlots`

fillPodSlots holds every global validation-pod slot until the test ends.

### `func seedBuild`

seedBuild inserts an org, user, recipe and a build in status created age ago.

### `func TestRunBuildDefersWhenNoPodSlot`

Regression: every render started a validation Pod regardless of capacity,
holding a worker slot while it sat Pending. With no free pod slot the render
job must defer (RetryAfter: frees the slot, consumes no retry), start no
sandbox, and leave the build queued.

### `func TestDeferBuildPastDeadlineFailsAsInfra`

A build that waited longer than the deadline fails as an infra failure
instead of deferring forever.

### `func TestFailStuckOnlyFailsBuildsWithoutLiveJob`

Regression: builds whose job vanished (died before the dead hook ran, was
cancelled, or was never enqueued) stayed in flight forever, blocking every
new build of their hash. Only those are failed - never one with a live job
or one younger than the grace.

A finished job for the stuck build must not count as live.

lab.build_gc is FailStuck's periodic caller.

### `func TestDeadHookMarksInfra`

Regression: a dead pipeline job marked the build plainly failed, as if the
recipe were broken. It is an infra failure.

### `func TestRuntimeIDUsesLastKnownStampWithoutCapacity`

Regression: with no free CPU the runtime probe started a Pod that sat
Pending until the 120s sync job timed out. With no pod slot it must not
start a sandbox, and must fall back to the last known stamp.

### `func TestExecuteRunDefersUnschedulable`

A run whose sandbox the cluster could not schedule is deferred like a full
semaphore, not counted as a failed verification (which burns retries).

## publish.go

### `const defaultMaxDurationMinutes, previewLabSuffix, previewTitlePrefix, ...`

defaultMaxDurationMinutes is a published debug lab's session budget
(docs/debug-labs.md B4/§2: 90 minutes, org cap permitting).

### `type PublishReq`

PublishReq places a published lab in a course section.

### `type PublishResult`

PublishResult is what a publish returns.

### `type publishIn`

publishIn parameterises the single lab-versioning path shared by publish and
the instructor preview.

existing lab, or the deterministic preview id; "" = create a new lab

nil for previews

### `func (Service) publishLab`

publishLab creates or updates the lab row, syncs its live tasks, cuts a new
immutable task version tied to the build (unless this exact build is already
the published one), and publishes it - all inside the caller's transaction.
In-flight sessions are pinned to their task version and that version's build,
so nothing here can change a running session.

1. The lab row (locked, org-checked).

Labs published before the default existed carry 0 (free hints); 0 is never authored here.

deterministic preview id

2. Live tasks from the kind's templates (deterministic ids; stale tasks parked).

3. The task version. The same build already published = nothing to cut.

4. Publish.

The version pins the config the lab was just given (the insert above ran
before it, so the version trigger saw the previous values).

### `func catalogOf`

catalogOf derives the catalog tags of a recipe: stack (the app's, else the
first non-"any" block stack), category (the first non-app block's, else the
app's), effective difficulty, and the skills of the fault blocks (what the lab
teaches; app/data/check blocks carry shared plumbing skills that would make
every lab look alike). A recipe without fault blocks falls back to all blocks.

### `func (Service) Publish`

Publish publishes a verified build (docs/debug-labs.md B5): in ONE
transaction it checks the build is verified for exactly the recipe's current
hash, creates/updates the lab, cuts a task version, upserts the catalog tags,
links the recipe and - when a placement is given (or the recipe's
target_placement, for a new lab) - places it through library.AttachTx.

### `func placementFromRecipe`

placementFromRecipe fills a placement from lab_recipes.target_placement
({course_id, section_id, position}) when the request gave none.

### `func (Service) Preview`

Preview starts an instructor is_test session on a chosen variant of a
verified build, through the normal labs start path (docs/debug-labs.md B4
step 11). A hidden per-recipe preview lab carries the build; it is private
to the org's library and never listed in the catalog.

## render.go

### `type contentError`

contentError is a build failure caused by the recipe/blocks (an author can
fix it): the build is marked failed and the job succeeds. Anything else is an
infrastructure error and is returned so the job retries.

### `type blockPayload`

blockPayload is a block's unpacked payload and the directory name it is
placed under in the renderer's input.

### `func (Service) RunBuild`

RunBuild is the lab.recipe_build job body: render every variant of a queued
build in a validation sandbox, store the bundles, record the variants and
block usages in one transaction, and hand off to verification.
Safe to retry: status guards, content-addressed uploads and idempotent
inserts make a second run a no-op or a clean redo.

### `func (Service) renderWithLease`

renderWithLease renders b holding a validation-pod slot. No free slot, or a
cluster with no room for the sandbox, defers the job (deferBuild) instead of
holding a worker slot while a Pod sits Pending.

### `func (Service) loadPayloads`

loadPayloads downloads, sha256-verifies and unpacks every block payload.

text-only block: no payload

### `func newBlockPayload`

newBlockPayload unpacks the payload of the recipe's i-th block.

### `func buildRendererInput`

buildRendererInput assembles the renderer's stdin tar: spec.json + blocks/<dir>/<file>.

### `type renderedVariant`

renderedVariant is one variant's collected renderer output.

workspace.tar.gz, grader.tar.gz, verify.tar.gz, meta.json

### `func (Service) runRenderer`

runRenderer renders a build's variants in a validation sandbox, metering
the sandbox time against the org.

### `func renderInSandbox`

renderInSandbox starts a validation sandbox, streams the input to mf-build
and collects each variant's output directory back as a tar.

### `type meta`

meta is mf-build's meta.json.

### `func (Service) storeVariant`

storeVariant uploads a rendered variant's three bundles and returns its
lab_build_variants row.

### `type VariantArtifact`

VariantArtifact is a rendered variant: its lab_build_variants row and the
three bundles the row references by content address.

### `func variantRowFrom`

variantRowFrom checks a rendered variant's bundle budgets and shapes its
lab_build_variants row (bundle keys are content addresses, so they are known
before any upload). The one place a variant row is built: the build job
uploads the bundles (storeVariant), the offline path writes them to a labset.

### `func (VariantArtifact) setBrief`

setBrief sets the variant's brief and workspace bundle (the captured output
filled in after verification) and re-addresses the workspace key.

### `func (renderedVariant) checkBudgets`

checkBudgets enforces the workspace and grader bundle size limits.

## render_test.go

### `type memStore`

memStore is an in-memory storage.PrivateStore.

### `func testRendered`

testRendered is a renderer output with a captured-trace placeholder, a cheat
diff and no app ports.

### `func TestVariantRowFrom_MatchesJobPath`

The build job and the offline/labset path must produce the same row: both
go through variantRowFrom; storeVariant only adds the uploads.

## repo.go

### `type Repo`

Repo persists builds, variants and block usages (lab_builds,
lab_build_variants, lab_block_usages).

### `func NewRepo`

NewRepo returns a Repo over pool.

### `func (Repo) CreateBuild`

CreateBuild inserts a queued build. If the recipe already has an in-flight
build for the same hash, that build is returned with ErrBuildInFlight.

### `func (Repo) GetBuild`

GetBuild loads a build by id (ErrBuildNotFound).

### `func (Repo) GetBuildForOrg`

GetBuildForOrg loads a build only if its recipe belongs to orgID.

### `func (Repo) LatestBuild`

LatestBuild returns the newest build of a recipe for a hash and lab runtime, or (nil, nil).

### `func (Repo) SetJob`

SetJob records the enqueued job id.

### `func (Repo) Advance`

Advance moves a build to status `to` if it is currently in one of `from`.
It reports whether the transition happened, which is what makes the jobs safe
to retry: a retried job whose build already moved on simply does nothing.

### `func (Repo) SaveReport`

SaveReport stores the live report without changing status.

### `func (Repo) Finish`

Finish sets a terminal status (verified|failed) with its report, only from an
in-flight status (a verified build is never overwritten).

### `func (Repo) InsertVariants`

InsertVariants stores the rendered variants and the block versions used, and
moves the build rendering -> verifying, all in one transaction. Idempotent
(ON CONFLICT DO NOTHING), so a retried render job cannot duplicate rows.

### `func insertVariants`

insertVariants is InsertVariants inside the caller's transaction (the
labset importer writes a whole release in one).

### `func (Repo) ListVariants`

ListVariants returns a build's variants ordered by key.

### `type querier`

querier is what pgxpool.Pool and pgx.Tx share for reads.

### `func listVariants`

listVariants reads a build's variants through q (a pool, or the caller's
transaction so it sees rows that transaction wrote).

### `func (Repo) UpdateVariantBrief`

UpdateVariantBrief replaces a variant's workspace bundle and brief (the
captured trace was substituted after the broken run).

### `func (Repo) FailStuck`

FailStuck fails, as infra failures, in-flight builds older than grace that
have no live (pending/queued/running) render or verify job: their job died
before the dead hook ran, was cancelled, or was never enqueued (a crash
between CreateBuild and enqueue). Without this they would hold the in-flight
unique index for their recipe hash forever. A live job always exists while a
build is legitimately in flight (render enqueues verify, and a deferral
re-queues the same row, before the running job finishes), and the grace
covers CreateBuild -> enqueue, so a live build is never matched. Existing
partial report fields are kept. Returns the number of builds failed.

## runtime.go

### `const runtimeStampPath, unstampedPrefix, runtimeCacheTTL, ...`

runtimeStampPath is written by the lab image's Dockerfile: a sha256 over
the grader / renderer / entrypoint bundle, so it changes exactly when the
code that verifies a lab changes (nobody bumps it by hand).

unstampedPrefix identifies images that carry no stamp (other lab kinds):
identity falls back to the image reference.

runtimeCacheTTL bounds how long a probed stamp is trusted, i.e. how long
after an image rebuild a stale reuse is still possible.

runtimeLastKeyPrefix keeps the last successfully probed stamp for
runtimeLastTTL. It is used only when a fresh probe cannot run (no
validation capacity, unschedulable, probe error), so a full cluster
never stalls the pipeline on identity. A build labelled with a stamp
that has since changed is caught by the next successful probe
(BuildView.NeedsReverify).

runtimeProbeTimeout bounds a whole probe (Pod start + read) so a
caller with a short budget (an API request) is never consumed by it.

### `func (Service) runtimeID`

runtimeID returns the content identity of the image builds of kindName run in.

### `func (Service) probeRuntime`

probeRuntime reads the image's stamp in a throwaway validation sandbox,
holding a validation-pod slot (errNoCapacity when none is free).

## service.go

### `const renderExecTimeoutSeconds, renderJobTimeoutMS, verifyJobTimeoutMS, ...`

Timeouts and limits of the pipeline. They describe the pipeline's own
mechanics (sandbox exec budgets, job budgets), not tenant policy.

stuckBuildGrace: an in-flight build older than this with no live
render/verify job is failed (as infra) by lab.build_gc; the grace
covers the instant between CreateBuild and its job being enqueued.

### `type Config`

Config carries the operator-tunable limits.

BuildsPerUserDay caps builds an instructor may start per rolling day.

VerifyParallelPerOrg bounds concurrent verification sandboxes per org.

ValidatePodsMax bounds validation sandboxes (render, verify runs and
runtime probes together) across every worker and org.

BuildDeadline: a build still waiting for validation capacity this long
after it was queued fails as an infra failure.

### `func NewConfig`

NewConfig maps the operator settings (config.Config) to the pipeline's limits.

### `func (Service) RegisterJobs`

RegisterJobs registers the pipeline's job handlers, dead hooks and their
scheduling limits on reg. Render and verify jobs each hold a worker slot
while a sandbox runs, so they are capped at ValidatePodsMax running jobs per
handler (more could only wait for a pod slot) and can never starve the
pool. All three handlers are idempotent (status guards, content-addressed
uploads), so a shutdown requeues them without consuming a retry.

### `type Service`

Service is the build pipeline: API operations plus the job bodies.

### `func New`

New wires the pipeline. labsSvc supplies clean-room grading (and, on the API
side, preview session starts); lib may be nil in the worker process (publish
through the API only; the labset import never places a lab).

### `type resolved`

resolved is a recipe re-resolved and re-validated from a build's frozen spec.

### `func (Service) resolveSnapshot`

resolveSnapshot rebuilds the recipe from the frozen spec (never the live
recipe row) and re-runs the composition validator, including org scoping.

### `func variantSeed`

variantSeed derives a stable positive int64 seed for a variant.

### `func runSeed`

runSeed derives a hex grader seed (grade.sh accepts 8-64 hex chars).

### `func (Service) enqueue`

enqueue puts a pipeline job on the queue, one job row per (handler, build):
a busy pipeline defers that same row (jobs.RetryAfter) instead of enqueueing
another, so a duplicate idempotency key means it is already queued, which is
fine.

## tarutil.go

### `const maxTarFileBytes, maxTarTotalBytes, maxTarEntries`

Bounds for tars read from untrusted-ish sources (block payloads, sandbox
output). Renderer output is trusted code's, but is still bounded.

### `func packTarGz`

packTarGz writes entries (sorted by name for determinism) as a tar.gz.

### `func cleanTarName`

cleanTarName rejects absolute and escaping paths.

### `func readTar`

readTar reads regular files from a tar or tar.gz (detected by magic bytes)
into a map keyed by cleaned path. Directories are skipped; symlinks and other
special entries are rejected.

### `func replaceTarEntry`

replaceTarEntry returns tgz with the regular file `name` replaced by data,
preserving every other entry (headers included) and order.

## types.go

### `package`

Package labbuild is the lab-authoring build pipeline (docs/debug-labs.md
Part 2 B3/B5, Phase 1c-ii): it renders a recipe's variants in a sandbox,
verifies them through the same clean-room grader students use, and publishes
a verified build into a course as a normal versioned lab.

Flow: POST .../recipes/{id}/builds -> lab_builds row (queued) + job
lab.recipe_build (render: queued -> rendering -> verifying) -> job
lab.recipe_verify (verifying -> verified | failed) -> publish (one
transaction, only for a verified build whose recipe hash still matches).

Platform recipes (lab_recipes.is_platform, from course content) are NOT
built here: CI verifies them offline into a labset and each environment
imports it (labset.go, import.go). There is no in-app fallback.

### `const StatusQueued, StatusRendering, StatusVerifying, ...`

Build lifecycle (lab_builds.status CHECK).

### `const HandlerRecipeBuild, HandlerRecipeVerify, HandlerBuildGC`

Job handler names.

### `type Snapshot`

Snapshot is lab_builds.spec_snapshot: the recipe as it was when the build was
requested (a build freezes its inputs).

### `type Build`

Build is a lab_builds row.

RuntimeID is the lab-image stamp the build was made and verified against.

### `type Report`

Report is lab_builds.report: a structured account of the build so the
author can poll it live. Author-facing only; never sent to students.

Error is set when the build failed before/outside verification.

Infra marks a failure caused by the platform (no sandbox capacity, a
job that died or vanished, the pipeline deadline), not by the recipe.
Shown to the author: building again can succeed, while a content
failure needs the recipe or its blocks to change.

Issues are the composition validator's findings if validation failed.

Analysis summary.

RuntimeID: which lab-image runtime (grader bundle) verified this build.

Variants holds the per-variant verification matrix results.

### `type VariantReport`

VariantReport is one variant's verification outcome.

Pending lists matrix runs not yet executed because no verification slot
was free; the verify job defers itself (same job row) to finish them.

Captured is the real app output captured from the broken run, kept so a
deferred verify job can still fill the ticket.

### `type RunReport`

RunReport is one verification run: what was expected, what happened.

### `type SeedResult`

SeedResult is the grader output of one seed of a run, per mode.

### `type ModeResult`

ModeResult is one grade mode's verdict.

### `type CheckResult`

CheckResult is one named grader check (author-written messages only).

### `type VariantRow`

VariantRow is a stored lab_build_variants row (bundle keys, never bytes).

### `type VerifyBundle`

VerifyBundle names the overlay bundle stored in a variant's payload.

### `type Analysis`

Analysis re-exports the engine result the build stores.

## verify.go

### `var infraChecks`

infraChecks are grader checks that mean "the app never got far enough to be
graded"; an expected failure must come from a real probe/test, not from these.

### `var errRunBusy`

Verification runs take a validation-pod lease (capacity.go). Runs that
cannot get one stay pending, the completed runs are saved in the report, and
the verify job defers itself (deferBuild) to finish them later.

errRunBusy means a run could not get a sandbox: this replica's clean-room
slots are full (labs.ErrGradeBusy) or the cluster had no room for the Pod
(labs.ErrUnschedulable). The run is deferred like a full semaphore.

### `func (Service) RunVerify`

RunVerify is the lab.recipe_verify job body: run the kind's verification
matrix for every variant through the clean-room grader, fill the ticket's
captured placeholders from the broken run, and mark the build verified or
failed. A grading infrastructure error is returned (the job retries); a
failed expectation is a normal, reported outcome.

Some runs could not get a slot: come back later (same job row) with
the finished runs kept, or give up once the build deadline passed.

### `type variantBundles`

variantBundles are a variant's downloaded artifacts.

"fix-1.tgz", "cheat-0-0.tgz"

### `func overlaysFromVerifyTar`

overlaysFromVerifyTar unpacks a verify.tar.gz into overlay file -> tar.

### `func overlayFile`

overlayFile maps a labkinds overlay selector to its file in the verify bundle.

### `func (Service) verifyVariant`

verifyVariant runs the kind's matrix for one variant.

Runs finished in an earlier attempt of this job are kept, not redone.

### `func priorVariantReports`

priorVariantReports reads the per-variant results saved by an earlier attempt.

### `func (Service) fillCaptures`

fillCaptures substitutes the captured text into the brief and the workspace's
TICKET.md and re-uploads the workspace bundle.

### `func finalizeBrief`

finalizeBrief substitutes the captured broken-run output into a variant's
brief and its workspace's TICKET.md. Shared by the verify job and the offline
path. A placeholder that was not captured is a content error.

### `type gradeFunc`

gradeFunc grades modes in a clean room: labs.Service.GradeModesInCleanRoom
in the jobs, an uncapped labs.GradeModesInSandbox offline.

### `func executeRun`

executeRun grades one matrix run (all its seeds) and evaluates its expectations.

### `func evaluate`

evaluate checks a run's expectations against its results and fills
Expectations / Failures / Passed.

### `func hasRealFailure`

hasRealFailure reports whether a mode has at least one failed check that is
not an infrastructure check, optionally restricted to checks `match` accepts.
