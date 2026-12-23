# backend/internal/jobs

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## admin_audit_db_test.go

### `func TestAdminJobMutationsAreAudited`

Every platform-admin job mutation writes its audit row in the same
transaction; a refused one (wrong state, unknown job) writes none.

not cancellable

audited

cancelled: not retryable

audited

## annotation_card.go

### `const TaskAnnotationCardGenerate, TaskMistakeCardGenerateLegacy`

TaskAnnotationCardGenerate is the llm.task name that rewrites the
templated SRS card of a mistake or highlight annotation into an
AI-authored one.

TaskMistakeCardGenerateLegacy is the pre-generalisation name of the same
task; the worker still accepts it so jobs queued before the rename drain.

### `func EnqueueAnnotationCard`

EnqueueAnnotationCard queues the one AI call that polishes the card linked to
annotationID. Callers commit the annotation and its templated card first, so
a failed or skipped AI call leaves a working card behind. The job carries the
org of the request that created it (`llm.OrgFrom(ctx)`, set by the LLM quota
middleware and MCP auth), so the worker attributes its AI usage and failures to
that org on /platform/ai-usage/orgs instead of "No organization".

## capacity_test.go

### `func TestClaimOneCappedSkipsHandlerAtCap`

Regression: a burst of long-running lab build jobs (no org, so no per-org
cap) could occupy every worker slot. With a per-handler cap, a capped
handler at its limit is skipped and another handler's job is claimed even
though the capped one has higher priority.

### `func TestClaimOneCappedIsExactUnderConcurrentClaims`

Regression: the cap's count and the claim were separate steps, so workers
claiming at the same instant could all pass the count and overshoot it.
Twenty concurrent claimers against a cap of 2 must leave exactly 2 running.

### `func executeInterrupted`

executeInterrupted claims a job of handler, runs it in a worker whose
context is cancelled mid-handler (a shutdown), and returns the job's status
and retry_count afterwards.

### `func TestShutdownRequeuesResumableJobWithoutRetry`

Regression: a job interrupted by shutdown (deploy, air reload) was left
running for the orphan reaper, whose Fail consumed a retry - two reloads
killed a healthy lab build. A resumable handler is requeued at once without
consuming a retry.

### `func TestShutdownLeavesNonResumableJobForReaper`

Control: a handler not marked resumable keeps the conservative path (left
running for the orphan reaper).

## cron_db_test.go

### `func TestCronFiresOnce`

A cron firing is queued exactly once: the template row never runs itself, and
dispatching the same due time again adds nothing.

registers

not due yet

as if next_run_at was never saved

### `func TestCronScheduleSync`

A schedule changed in code reaches the stored row and pulls the next run
forward; a second live row for the same handler is refused.

## dead_hooks_test.go

### `func TestFail_AnyDeadHooksFireAndPanicDoesNotAffectFail`

TestFail_AnyDeadHooksFireAndPanicDoesNotAffectFail proves OnAnyDead hooks run
alongside the per-handler hook with full retry info, and that a panicking
hook never makes Fail error or stops the other hooks.

## e2e_test.go

### `func setupTestDB`

─── DB setup ────────────────────────────────────────────────────────────────

### `func createTestOrg`

─── Helpers ─────────────────────────────────────────────────────────────────

createTestOrg inserts a minimal organization and registers a cleanup. Returns the org UUID.
The slug must satisfy the constraint ^[a-z0-9][a-z0-9\-]{1,61}[a-z0-9]$.
We produce "ta" + last-12-digits of UnixNano which is 14 chars total — always valid.

Cascade on organizations removes jobs and org_settings automatically,
but we do it explicitly to keep test isolation clear.

### `func setQuota`

setQuota upserts the jobs namespace of org_settings and registers no
additional cleanup because the row is cascade-deleted when the org is deleted.

### `func setupRegistry`

setupRegistry builds a Registry pre-loaded with the given handlers.

### `type fakeHandler`

fakeHandler is a Handler whose error value is fixed at construction time.

### `func enqueueForOrg`

enqueueForOrg enqueues a job scoped to orgID using a fresh single-handler registry.

### `func resetRunAt`

resetRunAt forces a job's run_at to now so ClaimOne can pick it up immediately
after a Fail call (which adds an exponential-backoff delay to run_at).

### `func jobStatus`

jobStatus fetches only the status and retry_count of a job from the DB.

### `const workerID`

workerID is a fixed test worker name so ClaimOne calls are attributable.

### `func TestE2E_EnqueueAndClaim`

─── Tests ───────────────────────────────────────────────────────────────────

TestE2E_EnqueueAndClaim verifies the happy path: enqueue → claim → complete.

### `func TestE2E_RetryOnFailure`

TestE2E_RetryOnFailure verifies exponential-retry and eventual dead transition.
max_retries=2: first fail → queued (retry_count=1), second fail → dead.

First claim + fail — should re-queue with retry_count=1.

Reset run_at so ClaimOne can see it immediately (Fail adds backoff delay).

Second claim + fail — retry_count+1 = 2 = max_retries → dead.

### `func TestE2E_IdempotentEnqueue`

TestE2E_IdempotentEnqueue verifies that a second enqueue with the same
idempotency key returns ErrDuplicateKey and leaves exactly one row in the DB.

### `func TestE2E_QuotaEnforcement`

TestE2E_QuotaEnforcement verifies that ClaimOne respects max_concurrent for
low-priority (P4) jobs and returns nil once the quota is saturated.

max_concurrent=2 so the third P4 claim must be blocked.

First two claims must succeed.

Third claim must be blocked: two P4 jobs are running for this org, quota=2.

Cleanup: complete the two running jobs so their rows can be deleted cleanly.

### `func TestE2E_PriorityBypassesQuota`

TestE2E_PriorityBypassesQuota verifies that a P2 (PriorityHigh) job is claimed
even when the org's concurrent quota is already saturated by P4 jobs.
ClaimOne's SQL bypasses the quota check for priority <= 2.

Enqueue and claim two P4 jobs to fill the quota.

Enqueue the high-priority job after quota is saturated.

priority=2, bypasses quota

P2 job must be claimed despite the concurrent limit being full.

Cleanup running jobs.

### `func TestE2E_OrphanRecovery`

TestE2E_OrphanRecovery verifies that a job whose job_run heartbeat has gone
stale is re-queued and has its retry_count incremented when Fail is called
with the orphan error (mimicking what the scheduler's reapOrphans does).

Insert a job directly in 'running' state.

Insert a job_run with a stale heartbeat (5 minutes ago).

Run the same orphan detection query the scheduler uses (threshold: 2 minutes).

Verify our test job was detected.

Reap: call Fail for each orphan just like the scheduler does.

Job must now be re-queued with retry_count incremented to 1.

### `func TestE2E_CancelJob`

TestE2E_CancelJob verifies that a queued job can be cancelled and will not
be returned by a subsequent ClaimOne call.

ClaimOne must not return the cancelled job.

Either nil (no other jobs) or a job with a different ID.

Cleanup any accidental claim.

### `func TestE2E_TenantIsolation`

TestE2E_TenantIsolation verifies that GetByID scoped to orgA cannot retrieve
a job belonging to orgB, while the same call scoped to orgB succeeds.

orgA must not see orgB's job.

orgB must see its own job.

### `func TestE2E_ForceRetry`

TestE2E_ForceRetry verifies that a dead job can be force-retried, resetting
its status to queued and its retry_count to 0.

max_retries=1: first fail has retry_count=0 → 0+1=1 = max_retries → dead immediately.

ForceRetry must reset the job to queued with retry_count=0.

### `func TestE2E_ListWithCursor`

TestE2E_ListWithCursor verifies cursor-based pagination over a set of 5 jobs:
page 1 (limit=2) → page 2 (limit=2) → page 3 (limit=2, returns 1 job, no cursor).

Explicit, distinct created_at values make the ordering deterministic.

Page 1: limit=2.

Page 2: limit=2, starting after page 1.

Page 1 and page 2 must be disjoint.

Page 3: limit=2, starting after page 2 — only 1 job left, no cursor.

All 5 jobs must appear exactly once across all three pages.

## errors.go

### `type PermanentError`

PermanentError marks a handler error as certain to fail again on retry —
bad SMTP credentials, a recipient the mail relay rejected outright, a
malformed payload. jobs.Fail moves a job straight to dead status on a
PermanentError regardless of retries remaining, instead of spending the
retry budget (with its exponential backoff) re-attempting an outcome that
cannot change. Handlers signal this by returning jobs.Permanent(err)
instead of a plain error.

### `func Permanent`

Permanent wraps err so jobs.Fail treats it as non-retryable.

### `type RetryAfterError`

RetryAfterError asks jobs.Fail to re-queue the job no sooner than After,
without consuming a retry or sending it to dead. For conditions that are
neither the job's fault nor permanent — a provider throttle, an open
circuit breaker, an exhausted per-org send quota — where waiting is the
correct response and burning the retry budget would kill a healthy job.

With RetryAfter nothing bounds how often a job can be deferred; a relay that
throttles forever keeps its jobs queued (visible via the breaker, logs and
the queued-job TTL sweep) rather than dropping them. RetryAfterLimited bounds
it for conditions that may never clear.

max runs within deferralLookback before the error counts as a plain failure; 0 = unbounded

### `func RetryAfter`

RetryAfter wraps err so jobs.Fail defers the job by at least d.

### `func RetryAfterLimited`

RetryAfterLimited is RetryAfter for at most limit runs; after that the job
spends its normal retry budget and can go dead. Runs are counted from the
job's recent history, not its age, so delayed and manually retried jobs get
the same allowance. limit*d must stay below deferralLookback.

## handler_http.go

### `type HTTPHandler`

HTTPHandler wires all job-management HTTP routes.

### `func NewHTTPHandler`

NewHTTPHandler creates an HTTPHandler.

### `func (HTTPHandler) RegisterRoutes`

RegisterRoutes mounts all job routes. The parent router must already have
RequireAuth and RequireCSRF applied.

── Org admin routes ─────────────────────────────────────────────────────

── Super admin routes ───────────────────────────────────────────────────

### `func (HTTPHandler) handleOrgListJobs`

─── Org admin handlers ───────────────────────────────────────────────────────

GET /api/orgs/{id}/jobs

### `func (HTTPHandler) handleOrgGetJob`

GET /api/orgs/{id}/jobs/{jobID}

### `func (HTTPHandler) handleOrgCancelJob`

POST /api/orgs/{id}/jobs/{jobID}/cancel

Cancel returns a non-sentinel error when the job is in the wrong state.

### `func (HTTPHandler) handleOrgRetryJob`

POST /api/orgs/{id}/jobs/{jobID}/retry

Verify org ownership and that the job is in a retryable state.

### `func (HTTPHandler) handleOrgPatchJob`

PATCH /api/orgs/{id}/jobs/{jobID}

### `func (HTTPHandler) handleOrgStats`

GET /api/orgs/{id}/jobs/stats

### `func (HTTPHandler) handleAdminListJobs`

─── Super admin handlers ─────────────────────────────────────────────────────

GET /api/admin/jobs

### `func (HTTPHandler) handleAdminListWorkers`

GET /api/admin/jobs/workers

### `func (HTTPHandler) handleAdminStats`

GET /api/admin/jobs/stats

### `func (HTTPHandler) handleAdminUpdateQuota`

PATCH /api/admin/orgs/{id}/job-quotas

### `func (HTTPHandler) handleAdminPauseAll`

POST /api/admin/orgs/{id}/jobs/pause-all

### `func (HTTPHandler) handleAdminForceRetry`

POST /api/admin/jobs/{jobID}/force-retry

### `func (HTTPHandler) handleAdminGetJob`

GET /api/admin/jobs/{jobID}

### `func (HTTPHandler) handleAdminCancelJob`

POST /api/admin/jobs/{jobID}/cancel

### `func mapError`

─── error mapping ────────────────────────────────────────────────────────────

### `func (HTTPHandler) audited`

audited runs a platform-admin job mutation and its platform audit row in one
transaction. fn returns the audit entry to record once the change succeeded;
any error rolls everything back and is returned unchanged.

## quota.go

### `func CheckEnqueueQuota`

CheckEnqueueQuota returns ErrQuotaExceeded if the org has too many pending+queued jobs.

### `func EnforcePriorityFloor`

EnforcePriorityFloor clamps params.Priority to be no less urgent than quota.PriorityFloor.
Priority numbers are 1 (highest urgency) to 5 (lowest). The floor is the least urgent (highest number) allowed.
If params.Priority > floor (less urgent than allowed), it is clamped to the floor.

## registry.go

### `type DeadLetterHook`

DeadLetterHook is invoked (best-effort, asynchronously) whenever a job for
its registered handler key permanently exhausts its retries. Lets a domain
react to a permanent job failure — e.g. flip the status of the resource
that job was working on, so a user isn't left staring at an infinite
"processing" state — without every domain writing its own polling
reconciliation job to detect the same thing after the fact.

### `type Registry`

maxRunning caps concurrently running jobs per handler across all
workers (see SetMaxConcurrent).

resumable handlers are requeued without consuming a retry when a
shutdown interrupts them (see SetResumable).

### `func (Registry) SetMaxConcurrent`

SetMaxConcurrent caps how many jobs of handler key may be running at once
across every worker replica (counted in the jobs table at claim time). Use
it for handlers that hold a worker slot for minutes, so a burst of them
cannot occupy the whole pool and starve every other handler. n < 1 is
treated as 1. The cap is exact, enforced under a per-handler advisory lock
at claim time (see ClaimOneCapped).

### `func (Registry) concurrencyCaps`

concurrencyCaps returns the per-handler caps as parallel slices (SQL arrays).

### `func (Registry) SetResumable`

SetResumable marks handler key as safe to re-run from the start after a
shutdown interrupted it (idempotent: status-guarded, no external side
effect that a second run would duplicate). Such a job is put straight back
on the queue WITHOUT consuming a retry, so deploys and dev reloads do not
burn its retry budget. Handlers not marked keep the conservative path: the
orphan reaper fails the run, which consumes a retry and can send the job
dead — the right outcome for a non-idempotent handler (an email that may
already have been sent) where an unbounded re-run is the bigger risk.

### `func (Registry) Register`

Register panics if the key is already registered.

### `func (Registry) Get`

Get returns the handler and true, or nil and false.

### `func (Registry) OnDead`

OnDead registers a DeadLetterHook for the given handler key. Panics if a
hook is already registered for this key (mirrors Register's behavior).

### `func (Registry) OnAnyDead`

OnAnyDead registers a hook that fires for EVERY dead job, in addition to the
per-handler hook. Multiple hooks are allowed (cross-cutting concerns such as
ops alerting).

### `func (Registry) deadHooksFor`

deadHooksFor returns the per-handler hook (if any) followed by all any-dead hooks.

### `func (Registry) MustGet`

MustGet panics if the key is not registered. Use at startup validation.

### `func (Registry) All`

All returns a sorted list of all registered handler keys.

## retry_after_test.go

### `func failOnce`

failOnce inserts a queued job with maxRetries, claims it, fails it with
jobErr, and returns the resulting status, retry_count and seconds until run_at.

### `func TestFailRetryAfterDefersWithoutConsumingRetry`

max_retries=1 would kill a plain error; RetryAfter must requeue instead,
with the requested (much longer than 2s exponential) delay.

## scheduler.go

### `const cronKeyPrefix`

cronKeyPrefix starts the idempotency key of a dispatched cron firing.

### `type CronJobDef`

CronJobDef describes a recurring system job managed by the Scheduler.

### `type Scheduler`

Scheduler is a distributed singleton that manages cron dispatch, delayed job
activation, and orphan reaping. Only the elected leader instance performs
scheduling work; followers idle on the leader-election ticker.

### `func NewScheduler`

NewScheduler constructs a Scheduler with all dependencies injected.

### `func (Scheduler) Start`

Start runs missed-cron recovery synchronously, then blocks on four concurrent
loops until ctx is cancelled. All loops exit cleanly before Start returns.

### `func (Scheduler) runLeaderElection`

─── loop 1: leader election ──────────────────────────────────────────────────

### `func (Scheduler) electLeader`

We did not win the lock — check whether we already hold it.

We are the current leader — refresh the TTL.

### `func (Scheduler) runCronDispatcher`

─── loop 2: cron dispatcher ──────────────────────────────────────────────────

### `func (Scheduler) tickCronJob`

Find the canonical cron row for this handler (system-level: org_id IS NULL).

No cron row yet — create the canonical record.

The schedule changed in code: store it, and pull the next run forward when
the new schedule fires sooner. A run that is already due stays due.

Cron row exists but is not yet due.

Cron is due — guard against double-dispatch by checking for an already
active instance (queued or running) for this handler.

Enqueue a one_time execution for this cron handler.

Keyed on the due time: two leaders, or a crash before next_run_at is saved,
cannot queue the same firing twice.

Compute next fire time and persist it back to the canonical cron row.

### `func (Scheduler) runDelayedActivator`

─── loop 3: delayed job activator ───────────────────────────────────────────

### `func (Scheduler) runOrphanReaper`

─── loop 4: orphan reaper ────────────────────────────────────────────────────

### `func (Scheduler) reapOrphans`

COALESCE to started_at: a run that dies before its first heartbeat tick
(e.g. the whole server process restarts moments after claiming the job)
leaves heartbeat_at NULL forever. `NULL < NOW() - interval` is never
true in SQL, so without the fallback that run is invisible to this
reaper permanently — the job stays "running" and the cron dispatcher
refuses to ever schedule that handler again.

### `func (Scheduler) recoverMissedCrons`

─── startup: missed cron recovery ───────────────────────────────────────────

### `func nextCronTime`

─── cron schedule parser ─────────────────────────────────────────────────────

nextCronTime returns the next time after `after` that matches the given
standard 5-field cron expression (minute hour dom month dow).
Each field is "*" (any value), a step expression ("*/N"), or a single
integer literal.
The search is capped at 1 year (525,600 minutes) to prevent infinite loops
on unsatisfiable expressions.

Start one minute after `after` (current minute is already past).

1 year

## store.go

### `func scanJob`

─── scan helper ─────────────────────────────────────────────────────────────

### `func Enqueue`

─── Core queue operations ────────────────────────────────────────────────────

Enqueue inserts a new job. When params.OrgID is set, quota rules are enforced
first. Returns ErrDuplicateKey (and the existing job) on idempotency collision.

Conflict — idempotency key already exists; fetch existing row.

### `func ActivateDue`

ActivateDue transitions all due pending jobs to queued status.
Returns the number of rows updated.

### `func ClaimOne`

ClaimOne atomically claims the highest-priority available job for a worker.
Returns nil, nil when no job is available. It applies no per-handler caps;
the worker pool uses ClaimOneCapped.

### `func ClaimOneCapped`

ClaimOneCapped is ClaimOne honouring the registry's per-handler concurrency
caps (Registry.SetMaxConcurrent): a job whose handler already has its cap of
running jobs is skipped, so other handlers' jobs are claimed instead.
registry may be nil (no caps).

The cap is exact across replicas: the claim's count filter is only a fast
pre-check, so a claimed job of a capped handler is re-counted under that
handler's advisory lock before its transaction commits; a claim that would
exceed the cap is rolled back and the claim retried without that handler.

### `func claimTx`

claimTx claims one job (never of a handler in skip) in its own transaction.
For a capped handler it re-counts that handler's running jobs under the
handler's advisory lock — held to commit, so a concurrent claimer of the same
handler counts this claim — and rolls back with overCap when the cap is full.

deferred rollback puts the job back

Same transaction as the claim: a job is never 'running' without a run row,
which is what the orphan reaper looks at.

### `func InsertJobRun`

InsertJobRun records a new job_runs row for the current attempt.
Returns the generated run ID.

### `func Heartbeat`

Heartbeat refreshes the heartbeat timestamp for a running job_run.

### `func Complete`

Complete marks a job and its run row as successfully finished.

### `const deferralLookback`

deferralLookback is the run history a RetryAfterLimited limit is counted in.

### `func Fail`

Fail handles a job execution failure. If retries remain the job is re-queued
with exponential backoff; otherwise it is moved to dead status and, if a
DeadLetterHook is registered for this job's handler, the hook fires
asynchronously so the owning domain can react (see Registry.OnDead).
registry may be nil (e.g. in tests that don't exercise hooks) — dead-letter
notification is then simply skipped.

A RetryAfter deferral (throttle, open breaker, quota) never goes dead
and does not consume a retry; it only lengthens the backoff.

Exponential backoff: 2^retryCount * 2s, capped at 5 minutes.

### `func Requeue`

Requeue puts a running job that was interrupted by a worker shutdown back
on the queue immediately, WITHOUT incrementing retry_count, and closes its
run as failed. Only for handlers marked Registry.SetResumable (the worker
decides); the status guard makes it a no-op if the job already moved on.

### `func runDeadHook`

runDeadHook executes a DeadLetterHook on its own goroutine and timeout,
isolated from the job/worker lifecycle that triggered it — a hook that
panics or hangs must not affect the worker that called Fail.

### `func Cancel`

Cancel transitions a pending or queued job to cancelled status.
If orgID is non-nil it is used as an additional ownership filter.

### `type execQuerier`

execQuerier is satisfied by *pgxpool.Pool and pgx.Tx, so a platform-admin call
can run inside the transaction that also writes its audit row.

### `func ForceRetry`

ForceRetry re-queues a failed or dead job, resetting its retry counter.

### `func List`

List returns a cursor-paginated slice of jobs matching the given filter.
Results are ordered by created_at DESC, id DESC. Max page size is 50.

Treat a malformed cursor as no cursor rather than hard-failing.

### `func GetByID`

GetByID returns a single job by ID, optionally scoped to an org.

### `func GetRuns`

GetRuns returns the most recent job_runs rows for the given job.

### `func OrgStats`

OrgStats returns job counts by status for an org, plus its quota.

### `func PlatformStats`

PlatformStats returns per-org job counts for the admin dashboard.

### `func PlatformJobCounts`

PlatformJobCounts counts the jobs that belong to no organization (cron and
platform work such as analytics.task, ops.health, presence.rollup). They are
invisible to PlatformStats, so /platform/jobs showed "Dead 1" for the org
while the unfiltered list held 50+ dead platform jobs. The admin list takes
org_id=platform (PlatformJobsOrgFilter) to list exactly these rows, so each
stats row and its link agree.

### `func GetQuota`

─── Quota ────────────────────────────────────────────────────────────────────

GetQuota returns the job quota for an org, falling back to safe platform defaults.

### `func UpdateQuota`

UpdateQuota upserts the jobs namespace of org_settings for an org.

### `func SetNextCronRun`

─── Cron ─────────────────────────────────────────────────────────────────────

SetNextCronRun updates the next_run_at field for a recurring job.

### `func RegisterWorker`

─── Redis ────────────────────────────────────────────────────────────────────

RegisterWorker publishes a worker's slot usage into Redis with a 30-second TTL.
Called by each worker instance on every heartbeat cycle.

### `func ListWorkers`

ListWorkers returns all currently registered workers from Redis.
Workers whose TTL has expired are naturally absent.

Key expired between KEYS and GET — skip it.

Derive InstanceID from the key suffix in case the JSON field is missing.

### `func GetSchedulerLeader`

GetSchedulerLeader returns the instance ID of the current scheduler leader,
or "" when no leader lock is held (not an error).

## types.go

### `const HandlerLLM`

HandlerLLM is the single source of truth for the generic LLM-task job
handler name. handlers.HandlerLLM aliases this value; domain services
(mistakes, roadmap, revisionplan) reference this constant via the jobs
package instead of a string literal because importing jobs/handlers from
those packages would be an import cycle (handlers/llm.go depends on
roadmap and revisionplan).

### `var ErrJobNotFound, ErrQuotaExceeded, ErrUnknownHandler, ...`

Sentinel errors

### `type Job`

Attempt is populated from job_runs when worker claims the job

### `type EnqueueParams`

defaults to "one_time"

### `type ListFilter`

cursor

### `type ClaimedJob`

ClaimedJob is returned by ClaimOne so the worker has both the job details
and the job_runs row ID needed for heartbeat/complete/fail calls.

## unknown_handler_db_test.go

### `func TestUnknownHandlerAllowance`

A job type this process does not know is put back (rolling deploy), however
old the job is, and goes dead once the allowance and retries are spent.

## worker.go

### `const unknownHandlerDelay, unknownHandlerRuns`

About an hour of patience for a job type this process does not know.

### `type WorkerPool`

WorkerPool pulls jobs from the database and executes them concurrently.
Start blocks until all goroutines have exited (SIGTERM + drain).

### `func NewWorkerPool`

NewWorkerPool constructs a WorkerPool with all dependencies injected.

### `func (WorkerPool) Start`

Start launches cfg.WorkerPoolSize worker goroutines plus background maintenance
goroutines (Redis registration, health logging). It blocks until all worker
goroutines have exited after the context is cancelled, or until the drain
timeout elapses.

Background: publish slot usage to Redis every 10 seconds.

Background: log pool health every 60 seconds.

Wait for all workers to acknowledge context cancellation.

### `func (WorkerPool) runWorker`

─── internal goroutines ──────────────────────────────────────────────────────

runWorker is the main loop for a single worker slot.

Stop claiming new work as soon as the context is done.

Context cancelled during claim — exit cleanly.

Brief pause to avoid a hot error loop.

No queued job — back off and retry.

### `func (WorkerPool) executeJob`

executeJob runs a single claimed job end-to-end: handler lookup, heartbeat,
handler execution with panic recovery, and final state update.

Resolve handler before doing any further work.

Job-scoped timeout context.

Heartbeat goroutine: keeps job_runs.heartbeat_at fresh so the orphan
reaper does not reclaim a running job. Stops when done is closed.

Execute handler with panic recovery.

Stop heartbeat before updating final state.

Outcome writes must land even during shutdown, or a finished job runs again.

Determine outcome and update DB accordingly.

Shutdown (SIGTERM / dev reload) interrupted an idempotent handler:
requeue it now without consuming a retry. ctx is already cancelled,
so the update uses its own short-lived context.

Parent context cancelled (SIGTERM). Do NOT call Fail — the orphan
reaper will reclaim the job once the heartbeat stops being refreshed
(consuming a retry: see Registry.SetResumable for why that is the
safe default for handlers not known to be idempotent).

Handler returned an error (including DeadlineExceeded from the job-level
timeout context). Call Fail to handle retry or dead transition.

### `func (WorkerPool) runHeartbeat`

runHeartbeat ticks every cfg.WorkerHeartbeatInterval and refreshes the
job_run heartbeat timestamp. It exits when done is closed or jobCtx expires.

Non-fatal — log and continue. A missed beat does not immediately
kill the job; the orphan reaper threshold provides a grace window.

### `func (WorkerPool) runRegistration`

runRegistration publishes worker slot usage to Redis every 10 seconds.

### `func (WorkerPool) runHealthLog`

runHealthLog logs pool utilisation every 60 seconds.

### `func (WorkerPool) failUnknownHandler`

failUnknownHandler handles a job whose handler this process has not
registered. During a rolling deploy the old process can claim a job type only
the new one knows, so it is put back for a while before it can go dead.

### `func (WorkerPool) logJobDone`

logJobDone emits the structured completion log entry and records the
same outcome as a Prometheus counter/histogram (see internal/metrics).

### `func runHandler`

─── handler execution ────────────────────────────────────────────────────────

runHandler calls handler.Handle and converts any panic into an error so the
worker can call Fail rather than crashing the goroutine.

The stack goes to the log only: the job error is visible to org admins.

LLM calls the handler makes count against the job's org (usage + budget).

## redact.go

### `func redactPayload`

Org admins see their org's jobs (GET /api/orgs/{id}/jobs and /{jobID}), but a
payload can carry a member's email, name or the body of a personal recap. The
org list and detail responses replace every string value with "[redacted]"
except under keys named id, ids, *_id or *_ids, which stay so an admin can
still tell jobs apart; numbers and booleans are kept. Platform super-admin
routes (/api/admin/jobs) return the raw payload for debugging (QA #794).

### `func redactError`

A send failure wraps the recipient (`send notification (to=a@b.c): ...`), and
org admins see `last_error` on the job and `error` on each run. The org list and
detail responses replace email addresses in both with "[redacted]"; the rest of
the message stays so an admin can still see why the job failed (QA #794).
