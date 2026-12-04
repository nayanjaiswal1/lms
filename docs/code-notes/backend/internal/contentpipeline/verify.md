# backend/internal/contentpipeline/verify

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## cache.go

### `func SpecHash`

SpecHash hashes everything about a container lab that a run depends on besides its image and the verifier: the
whole spec and the seeds. The lab's stable key is excluded, so renaming a lab does not re-run it.

### `var keyParts`

keyParts names the dot-separated parts of a LabKey after the "lab-<spec hash>" head, in order.

### `func LabKey`

LabKey is the cache key of one container lab: its spec hash, the runtime class and content id of the one image it
runs in, and the verifier's checker id. A LabSpec names no other image (nested images are preload tarballs inside
the environment image, so they are part of its id), so rebuilding an unrelated image keeps the hit.

### `type DirCache`

DirCache keeps one JSON file per passed lab under Dir (shared across processes; writes are atomic).

### `func (DirCache) Get`

Get returns the result stored under key.

a torn or foreign file is a miss; the next Put replaces it

### `func (DirCache) Put`

Put stores r under key.

best-effort: gone after a successful rename

### `func (DirCache) missReason`

missReason says why key is not cached: which parts differ from the closest recorded pass of the same lab content.
It only explains a miss, so an unreadable directory is the same as no record.

## dbclaimer.go

### `const MaxPendingPerTenant`

MaxPendingPerTenant bounds one tenant's queued + running jobs.

### `var ErrBacklog, ErrDuplicate`

ErrBacklog means the tenant already has MaxPendingPerTenant live jobs.

ErrDuplicate means the release already has a queued or running job.

### `type DBClaimer`

DBClaimer is the multi-replica Claimer over content_verify_jobs (migration
043). A Job's Payload is the release id (text form of a uuid) and its
TenantID the org id. Every claim runs under one advisory lock so the
per-tenant running cap cannot be overshot by concurrent workers; the
SKIP LOCKED row lock keeps a claimed row away from other transactions.

staleAfter reclaims a 'running' job whose worker vanished (crash,
partition): it is failed so the tenant's slot frees. It must exceed the
queue's job timeout.

### `func (DBClaimer) Enqueue`

rolled back: the row above is not kept

### `func (DBClaimer) Claim`

Claim picks the queued job of the tenant served least recently among tenants
below tenantCap running jobs (FIFO within a tenant).

### `func (DBClaimer) Complete`

Complete records the outcome. A job already reclaimed as stale keeps its
failed state.

## dbclaimer_db_test.go

### `func (claimEnv) release`

release inserts a draft release of a fresh course of org and returns its id.

### `func TestDBClaimerDedupeBacklogAndTenantCap`

Tenant cap: A has two queued jobs but only one may run; B's job is served next.

## doc.go

### `package`

Package verify proves that the labs of a content bundle are gradable before
the bundle is ingested.

What each lab kind checks (every check runs in a throwaway sandbox on a
network-less runtime, over three fixed seeds, with TZ=UTC and, when the
image ships faketime, a frozen clock):

  - terminal, guided, sandbox (container labs): setup_script and starter
    files are applied, then
    untouched: every verification_script must FAIL on the pristine starter;
    solve:     each task's solution_script runs in order and that task's
    verification_script must then PASS;
    cheat:     every verification_script must FAIL on an empty sandbox (no
    setup, no starter files), i.e. it cannot be satisfied by doing nothing.
  - recipe labs (debug labs built from lab blocks): need the block tree, so
    they are reported as skipped here; Recipe verifies them (fix passes,
    untouched and cheat fail) via labbuild.VerifyLocal.
  - code labs (graded by the Piston executor, not a container) and labs with
    no gradable task: reported as skipped.

Skipped labs are listed in Result.Skipped, never counted as verified;
LabResult.SkipKind says which other check covers one.

First-party runs cache each passed container lab (DirCache, LabKey). The key
holds the lab's own image id, its runtime class and the checker id: a hash of
this package's source closure (scripts/checker-id.sh), so editing the
verifier or the sandbox code invalidates old passes without a version bump.

## images.go

### `const classRunc, classSysbox, classRootlessDind`

Runtime classes: how a lab image's sandbox is isolated. A pass under one class does not carry to another.

### `type Image`

Image is the resolved lab image behind a bare environment name.

docker content id ("sha256:..."): sandboxes start from it, so a retag mid-run changes nothing

runtime class

### `func isNested`

isNested reports whether image runs a nested daemon (Docker or Kubernetes labs).

### `func ResolveImages`

ResolveImages resolves each environment name to its image id and runtime class. pinned holds ids already known
(the output of the `docker build` that produced the image); every other name is read from the local daemon.

### `func NewDockerRuntime`

NewDockerRuntime is the first-party verification runtime for images: sandboxes on the routed no-egress network,
and the nested-daemon images under the same hardened profile the platform starts them with, so they boot instead
of running as a plain container that has no dockerd. Profiles are keyed by image id because sandboxes start by id.

## queue.go

### `type Job`

Job is one queued verification, owned by a tenant.

opaque to the queue (e.g. a release id)

### `type Claimer`

Claimer is the queue's storage. Claim must atomically pick the next job
whose tenant has fewer than tenantCap claimed jobs, and be fair: among
eligible tenants it serves the one served least recently, FIFO within a
tenant, so a tenant with a deep backlog cannot starve the others. It returns
(nil, nil) when nothing is eligible. DBClaimer is the production implementation
(SELECT ... FOR UPDATE SKIP LOCKED); MemClaimer is for unit tests only.

Complete releases the job's tenant slot; jobErr is recorded as its outcome.

### `type QueueOptions`

QueueOptions configures a Queue. Zero values take the defaults.

concurrent jobs overall (default 1)

concurrent jobs per tenant (default 1)

per-job context deadline (default 10 min)

idle wait between claims (default 1 s)

OnDone, when set, sees every finished job and its error (nil = ok;
context.DeadlineExceeded = timed out).

### `type Queue`

Queue runs claimed jobs through a handler with a per-tenant cap and a
per-job timeout.

### `func (Queue) Submit`

Submit validates and enqueues a job.

### `func (Queue) Run`

Run works the queue until ctx is canceled, then waits for running jobs.

### `func (Queue) exec`

The parent may be canceled (shutdown); completion must still release the slot.

### `type MemClaimer`

MemClaimer is an in-process Claimer for unit tests. Its state lives in this
process, so production uses DBClaimer.

tenant -> FIFO

job id -> tenant

tenant -> claim sequence of its last claim

## queue_test.go

### `func TestQueueTenantCapAndFairness`

Enqueue before workers start so the claim order is deterministic.

### `func TestMemClaimerFairAcrossTenants`

With free capacity, a tenant with a deep backlog must not be served again
before another tenant that has been waiting.

### `func TestQueueJobTimeoutKillsJobAndFreesSlot`

a hung verification

same tenant, cap 1

## recipe.go

### `const RecipeTimeout`

RecipeTimeout bounds one recipe's whole render + matrix.

### `func Recipe`

Recipe renders and verifies a resolved lab-block recipe (fix passes,
untouched and cheat variants fail) exactly like the lab.recipe_build and
lab.recipe_verify jobs, against the local block payloads. A recipe that did
not resolve (analysis nil) yields a failed report carrying issues.

## verify.go

### `var DefaultSeeds`

DefaultSeeds are the seeds every lab is verified under (exported to scripts
as MF_VERIFY_SEED).

### `const frozenTime, stepTimeoutSec`

frozenTime is the clock faketime pins scripts to when the image has it.

stepTimeoutSec bounds one setup/solution/verification exec.

### `type Options`

Options tunes VerifyBundle.

default DefaultSeeds

Images resolves each lab environment to the image its sandboxes start from (by id). Nil starts them by
environment name (the tenant verifier, which never caches).

LabCache keeps each passed container lab under LabKey, so editing one lab of a large bundle re-runs only
that lab. Needs Images and CheckerID; ignored for tenant bundles (untrusted, and shared across tenants).

CheckerID identifies the verifier's own source (scripts/checker-id.sh), so a pass never outlives the code
that produced it.

Tenant verifies an untrusted tenant bundle under invariant 5: every lab
must have a gradable task and be proven by a container run. Recipe labs
are failures and the only permitted skip is a code lab (graded by the
code executor, no container), which is recorded as Exempt. First-party
bundles (Tenant false) keep recipe labs verified by coursegen blocks verify.

OnLab, when set, receives each lab's result as it finishes.

### `type SkipKind`

SkipKind says which other check, if any, covers a lab the verifier did not run.

### `const SkipRecipe, SkipCode, SkipNoGrader`

verified by `coursegen blocks verify`

graded by the code executor

covered by nothing: a first-party release refuses it

### `type LabResult`

LabResult is one lab's outcome.

why the lab was not verified

Exempt marks a skip that a tenant release may carry (code labs only).

How this run got the outcome (progress output only, never stored): a cache hit, or why the lab ran and for how long.

### `type Result`

Result is a bundle's verification outcome.

Images maps each environment the container labs ran on to the image id their sandboxes started from; a
first-party release is only attested when those are the images the platform serves.

Tenant records that the result was produced under the tenant rules
(Options.Tenant); only such a result may release tenant content.

### `func (Result) Passed`

Passed reports whether no lab failed. First-party skips are not failures but
are not verified either (see Skipped); in a tenant result any skip that is
not Exempt fails the result.

### `func (Result) Skipped`

Skipped lists the keys of labs that were not verified.

### `func Load`

Load reads a bundle from a .tgz archive or a course folder and builds it
(validation, manifest, digest).

### `func VerifyBundle`

VerifyBundle verifies every lab of the bundle b (built from tree t) on rt.
The runtime must support network-less sandboxes (labs.IsolatedStarter);
otherwise it fails before touching anything. A lab-cache hit makes no runtime
call. Infrastructure errors are returned (and never cached); a lab that is
simply wrong is a failure in the Result.

### `func runContainerLab`

runContainerLab fills lr for one container lab, from the lab cache or by running it, and records its image in res.
The returned error is a cancelled run or a broken cache, never a failing lab.

a passed lab: no failures and no skip

A lab whose sandbox cannot run is a failing lab, not a reason to drop the other labs' results.

### `func LabSpecs`

LabSpecs maps each lab's stable key to its spec.

### `func verifyContainerLab`

verifyContainerLab runs untouched, solve and cheat for each seed in sandboxes of image and stops
at the first seed with failures. A non-nil error is infrastructure only.

### `func withSandbox`

withSandbox runs fn in a fresh isolated sandbox. The untouched and solve
phases get the lab's setup and starter files; cheat gets an empty sandbox.

A setup_script may be a readiness probe for an app the image's runner starts in the background
(preview labs), so a non-zero exit is retried for a bounded time before it counts as a failure.

### `func (sandbox) run`

run executes a task script with the seed and (if the image ships faketime)
a frozen clock. exec replaces the shell when faketime exists, otherwise the
script runs inline under TZ=UTC.

### `func (sandbox) mustFail`

mustFail requires every verification_script to fail in this sandbox.

### `func (sandbox) solve`

A student types the solution in the terminal, which opens in the lab workspace: relative paths must resolve there.

Systems converge: a pod is Running, a dev server has reloaded, a process has started some moments after the
solution returns. The check gets a bounded time to see the solved state before it counts as a failure.

## verify_test.go

### `type fakeRT`

fakeRT is a scripted sandbox runtime: no Docker. A sandbox is "prepared"
when it got the lab's setup/starter files, and "solved" once a
SOLUTION_MARK script ran in it. A VERIFY_MARK script passes when solved, or
(per flag) in an untouched prepared sandbox or in an empty one.

nil: any call outside the ones below panics

the exact solution scripts run

the image reference each sandbox was started from

### `func TestVerifyBundle`

substring of the failure, "" = pass

3 seeds x (untouched, solve, cheat)

### `func TestVerifyBundleLabCacheKey`

A passed lab is cached on disk under its own image and the checker id: rebuilding another image keeps the hit,
while rebuilding its own image or changing the verifier runs it again. Sandboxes start from the resolved id.

### `func TestVerifyBundleRequiresIsolation`

A runtime that cannot cut the network must be refused, never run with it on.

### `func TestVerifyBundleTenantUngradableLabFails`

Invariant 5: a tenant lab with nothing to grade fails; first-party skips it.

### `func TestVerifyBundleTenantCodeLabSkipIsExempt`

A code lab is the only permitted tenant skip, and it is exempt.

### `func TestVerifyBundleTenantIgnoresLabCache`

Tenant content is untrusted and verified under other rules: it never reads or writes the shared lab cache.

### `func TestVerifyBundleRunsSolutionsFromTheWorkspace`

A student types the solution in a terminal that opens in the workspace, so relative paths in solutions only
resolve when the verifier runs them from there.
