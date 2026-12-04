# backend/cmd/server

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## erasure.go

### `func runErasureCmd`

runErasureCmd handles the backup/restore helpers (docs/backup-dr.md):

	server erased-ids  print ids of erased accounts, one per line
	server reerase     read ids from stdin and erase them again (post-restore replay)

It reports whether args named one of them.

## main.go

### `func main`

Load .env in development; silently skip if the file is absent (production).

─── Database ────────────────────────────────────────────────────────────

`server migrate`: the backend pod's migrate initContainer applies schema changes before the pod serves traffic.

─── Redis ───────────────────────────────────────────────────────────────
REDIS_URL is a full URL (redis://host:port/db, or rediss:// for TLS), so it
must be parsed into Options — passing it as Addr (host:port) fails with
"too many colons in address".

─── Storage (MinIO) ──────────────────────────────────────────────────────

Private bundle store (docs/debug-labs.md §B5): lab-kind workspace/
grader bundles never go through storageClient above — that bucket is
deliberately public-read for browser-served assets, and a grader
bundle contains hidden tests + reference fixes that must never be
reachable by URL. See storage.PrivateStore / PrivateMinioClient.

─── AI Provider ─────────────────────────────────────────────────────────

budget alerts are wired once opsalert exists, below

Usage wraps the quota so a call the quota rejects is still recorded as a quota hit.

─── Lab Sandbox Runtime ───────────────────────────────────────────────────
Built once and shared by the labs HTTP handler (api.NewRouter) and the
reaper job handlers below, so a Kubernetes deploy constructs exactly one
in-cluster client rather than one per consumer.

Production: the Docker socket lives on a separate lab host behind
the mTLS lab agent; this process never talks to a Docker daemon.

Fatal rather than "log and carry on": an operator who typo'd an override
they set to stop warming a misbehaving image must not be left believing
it took effect while the planner keeps warming it.

─── Instance ID ─────────────────────────────────────────────────────────

─── Rewards ──────────────────────────────────────────────────────────────

─── Job Management System ────────────────────────────────────────────────

A standalone courses.Service instance for the eval worker — it holds no
in-process state beyond shared pointers (pool, store, ai, rewards), so
constructing it separately from api.NewRouter's own instance is safe.

A standalone assessment.Handler for the expire-attempts reaper — like
coursesSvcForJobs above, constructed separately from api.NewRouter's own
instance since it holds no in-process state beyond shared pointers. It has
no groups.Service: the reaper never scopes by group.

A standalone secrets.Vault + gitlab.Service for the token-refresh job —
like assessmentHandlerForJobs above, built separately from
api.NewRouter's own instance since a Vault holds no state beyond its
derived AES key, so constructing a second one here is safe as long as
both derive from the same cfg.EncryptionKey.

A standalone notifications.Service for the same reason — it holds no
state beyond shared pointers (pool, jobsRegistry), so a second instance
alongside api.NewRouter's own is safe. gitlab.ingest_event (registered
below) is the job that needs it: Batch 5's checkpoint/peer-review
notifications fire from inside webhook ingest, which runs here.

A standalone workspace.Service for the daily purge job, the two Phase 3
reminder jobs, and Phase 4's inactivity_sweep/manager_digest/gitlab_sync
jobs below — Notif and (Phase 4) Gitlab/Jobs are wired in, but
Perms/Invites/AI/Limiter/Calendar stay nil since none of these jobs'
code paths touch them (those live on the request-path Service built in
internal/api/router.go instead). gitlabSvcForJobs is the same instance
HandlerGitlabIngestEvent runs webhook dispatch through, so wiring the
WorkItemLinker here — not only on the request-path gitlabRouter.Service()
in router.go — is what actually makes ticket-key linking fire in
production (webhook ingest always runs as a background job).
AI is wired here too (Phase 5's workspace.ai_weekly_summary_project job
is the one workspace job that spends an AI call) — Limiter/Perms/
Certificates stay unset since no job path uses them (the manager-
triggered rate limit and certificate issuance are both request-path
only, contract-phase5.md's own split between the HTTP and cron paths).

Fires once, exactly when an eval.subjective job permanently dies, instead
of a separate cron job polling for the same condition after the fact —
see Registry.OnDead / DeadLetterHook.

A dead email.send job otherwise leaves only last_error on the jobs row;
the hook turns it into a structured, alertable log line.

ReconcilePayments only reads through the repo, so the other deps stay nil.

Lab-authoring build pipeline (internal/labbuild): render + verify a recipe's
variants in validation sandboxes, GC old builds. The
labs.Service here is only used for clean-room grading; library is unused
(worker-side publishing never places a lab).

Knowledge Captures — extract + AI-structure a screenshot/PDF/link into
a journal note or SRS flashcard candidate (internal/captures).

Project Workspace (internal/workspace) Phase 1.

Project Workspace Phase 3 (contract-phase3.md's Jobs section).

Project Workspace Phase 4 (contract-phase4.md's Jobs sections).

Project Workspace Phase 5 (contract-phase5.md's Jobs section).

One-time: the fixed idempotency key makes this a no-op on every later boot.

Tenant bundle verification: a DB-backed queue, so the worker loop runs in
every replica and stops with the other workers on shutdown.

─── Router ──────────────────────────────────────────────────────────────

ReadHeaderTimeout, not ReadTimeout: net/http's ReadTimeout leaves a
read deadline on the connection, so its background disconnect-watcher
fails at that deadline and cancels r.Context() mid-handler. That
aborted every request running past 15s (a lab Check) with
"context canceled", even though the client was still waiting.

No WriteTimeout: it's a hard deadline on the whole response, which
kills long-lived SSE streams (labs.Service.WaitForReadiness) after
30s even when the client is still legitimately waiting — every
handler that can run long already bounds itself via request context
(see ProvisionTimeoutSeconds).

─── Graceful shutdown ────────────────────────────────────────────────────

Stop claiming verification jobs; running ones are failed and can be re-queued.

### `func cronJobs`

Due flashcards ride along in the digest.nightly email (internal/digest);
there is no separate review-reminder cron entry.

Job-system health checks and the daily dead-job digest (internal/opsalert).

Community stats of public pages: unique visitors per day/month, learner snapshot, guest-row retention.

LeetCode auto-sync: one leetcode.sync_user job per account not synced in 6h (handlers.LeetcodeSyncHandler).

Expires old org data exports and applies each org's history retention.

Fail stuck in-flight builds (no live render/verify job), then delete
failed/superseded unpublished builds after 30 days. Hourly so a stuck
build is reported within the hour. (Platform recipes are verified in CI
and imported on deploy: `coursegen blocks import`, no cron.)

TimeoutMS must clear labs.ProvisionTimeoutSeconds (180s): converge's
scale-up goroutines give each warm start that same budget a cold-
started session gets (a slow image pull or setup_script — e.g. a
web-app lab's dev-server cold start — can legitimately need most of
it), and Tick's wg.Wait() blocks the whole job until every
outstanding goroutine returns. A shorter job timeout than that
budget doesn't stop the goroutine (Go has no forced-cancel), but it
does make the scheduler log every slow-but-successful warm attempt
as a job timeout and can trigger an overlapping next-minute tick.
(Nested-Docker images are excluded from the warm pool entirely —
ImageProfile.SkipPreWarm — so they are not what this margin is for.)

provision_team is triggered by assignment-publish/team-create, not
cron — no entry here for it. sync_members' 30-min sweep is the
self-healing reconciliation pass for any roster change a per-team
enqueue somehow missed.

ingest_event is triggered per webhook delivery, not cron — no entry
here for it. poll_sync is the self-healing pull for webhook_mode='poll'
installs or any team whose hook has gone silent.

deadline_snapshot is the only Batch 6 job on a cron: past-due
checkpoints need to get their HEAD snapshot without a human
triggering it. template_sync/originality_scan/handoff are all
instructor/student-triggered actions — no cron entry for them.

Hourly, not a fixed daily time: digestSendHourLocal (handlers/
digest_nightly.go) is evaluated per-user against their own
timezone, so an hourly tick is what actually gives every
timezone its own local 21:00 from one cron entry.

Hourly for the same reason: srsDailyHourLocal is checked per user.

Weekly recap fan-out: Sunday 09:00 UTC for everyone (no per-user local
hour - see handlers/weekly_recap.go).

Project Workspace daily purge (contract-phase1.md Jobs section):
expire invited-but-unresolved interests, then delete/scrub stale
ones (02 §4.7). project_invite_email has no cron entry — it's
enqueued per accept, not scheduled.

Project Workspace Phase 3 reminders (contract-phase3.md's Jobs
section): both hourly, offset from the top of the hour so they don't
stack with the digest/analytics jobs also on "0 * * * *".

Project Workspace Phase 4 (contract-phase4.md's Jobs sections).
gitlab_sync has no cron entry — it's enqueued per pending reviewer
sync failure (service_gitlab.go), not scheduled.

Project Workspace Phase 5 (contract-phase5.md's Jobs section):
Monday 06:00 fan-out, one per-project job per active project.
ai_weekly_summary_project has no cron entry of its own — it's
enqueued per project by the fan-out above, not scheduled directly.

Monday 03:00 UTC: weekly learning patterns snapshot (recurring errors, repeat misses, idle subjects).

Backstop for roadmaps left in "generating" by a lost generation job.

Hourly: each user's remind_time hour is matched against their own timezone.

Hourly: due-soon and overdue notices for course/path assignments (deduped per learner, so a re-run sends none twice).
