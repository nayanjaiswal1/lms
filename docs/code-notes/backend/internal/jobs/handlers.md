# backend/internal/jobs/handlers

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## analytics.go

### `const pgErrUndefinedTable`

pgErrUndefinedTable is the PostgreSQL error code for "relation does not exist".

### `type AnalyticsHandler`

AnalyticsHandler implements jobs.Handler for HandlerAnalytics jobs.

### `func NewAnalyticsHandler`

NewAnalyticsHandler constructs an AnalyticsHandler.

### `func (AnalyticsHandler) Handle`

Handle runs the periodic cleanup pass.

### `func (AnalyticsHandler) runCleanup`

runCleanup deletes expired rows from the auth token tables.
Each table runs in its own independent transaction so that a 42P01 error
(table does not exist) on one table does not abort the others — PostgreSQL
marks the whole transaction as aborted on any error, so we cannot share a
transaction across tables when some may be missing.

### `func (AnalyticsHandler) cleanupTable`

cleanupTable runs a single DELETE in its own transaction and returns the row count.

## analytics_db_test.go

### `func TestAnalyticsCleanupRuns`

Every cleanup statement must be valid SQL: one bad step stops all the later ones.

## assessment.go

### `const assessmentExpireBatchLimit`

assessmentExpireBatchLimit caps how many attempts one run force-submits.
Each one can involve Judge0 grading calls, so this stays smaller than the
lab reaper's batch size to keep a single run bounded.

### `type AssessmentExpireHandler`

AssessmentExpireHandler force-submits abandoned timed-assessment attempts.
Mirrors LabExpireHandler: without this, a student who closes the tab
mid-attempt leaves it stuck "in_progress" forever — never graded, never
counted, invisible to instructor reporting.

### `func NewAssessmentExpireHandler`

NewAssessmentExpireHandler constructs an AssessmentExpireHandler from an
already-wired assessment.Handler (constructed separately from the router's
own instance — safe, since it holds no in-process state beyond shared
pointers, the same pattern used for coursesSvcForJobs in main.go).

## assignment_reminder.go

### `type AssignmentReminderHandler`

AssignmentReminderHandler sends the due-soon and overdue notices of course and path assignments.

### `func NewAssignmentReminderHandler`

NewAssignmentReminderHandler constructs an AssignmentReminderHandler.

### `func (AssignmentReminderHandler) Handle`

Handle sends the notices that are owed now; a re-run sends none twice.

## calendar_reminder.go

### `type CalendarReminderHandler`

CalendarReminderHandler implements jobs.Handler for HandlerCalendarReminder
jobs. On each tick it finds calendar_events (real and, for recurring
masters, expanded occurrences) starting within the next
CALENDAR_REMINDER_LEAD_MINUTES, and enqueues a reminder email.send job per
attendee — same pattern as MentorEscalationHandler: a periodic
sweep, deduplicated via idempotency_key, with no per-event scheduling call
required (see calendar.Service.CreateEvent's doc comment).

### `func NewCalendarReminderHandler`

NewCalendarReminderHandler constructs a CalendarReminderHandler.

### `func (CalendarReminderHandler) Handle`

Handle scans for events starting within the configured reminder lead time
and enqueues one deduplicated notification email per attendee.

### `func (CalendarReminderHandler) remindOccurrence`

remindOccurrence enqueues one deduplicated email.send job per attendee of
occ. The idempotency key includes the occurrence's own start time so a
recurring event's distinct occurrences each get their own reminder.

## captures_process.go

### `type CapturesProcessHandler`

CapturesProcessHandler implements jobs.Handler for HandlerCapturesProcess,
delegating to captures.Processor for the actual pipeline (extract, AI
structure, dedup-ready).

### `func NewCapturesProcessHandler`

NewCapturesProcessHandler constructs a CapturesProcessHandler.

## constants.go

### `const HandlerEvalSubjective, HandlerEmailSend, HandlerBulkInvite, ...`

Batch 6: deadlines, originality, handoff.

Batch 8: AI MR review (docs/project-marketplace.md Phase C).

Ops alerting (internal/opsalert): health checks and the daily digest.

Nightly AI revision digest (internal/digest).

Daily AI flashcards from recent study (internal/srs).

One-time replay of the mistake log into the knowledge ledger (internal/knowledge).

Weekly recap email (internal/weeklyrecap).

Knowledge Captures (internal/captures) — extract + AI-structure a
screenshot/PDF/link into a journal note or SRS flashcard candidate.

Project Workspace (internal/workspace), Phase 1 — see
docs/project-workspace-plan/contract-phase1.md's Jobs section.

Project Workspace Phase 4 (contract-phase4.md's Jobs sections).

Project Workspace Phase 5 (contract-phase5.md's Jobs section). The
cron-scheduled fan-out (weekly_summary) enqueues one
ai_weekly_summary_project job per active project, idempotency-keyed on
project+ISO week — same fan-out shape as digest.nightly/digest.user.

Fails roadmaps stuck in "generating" after a lost generation job.

## digest_nightly.go

### `const digestSendHourLocal`

digestSendHourLocal is the student's local hour the nightly digest sends
at — 21:00 (9pm), an end-of-day recap likely to land before the student is
fully done studying for the night.

### `const digestQuietLookbackDays`

digestQuietLookbackDays is how far back a student's activity counts as
"recently active" when deciding to send a recap on a quiet day.

### `type DigestNightlyHandler`

DigestNightlyHandler implements jobs.Handler for HandlerDigestNightly —
the fan-out half of the nightly AI revision digest (see internal/digest's
package doc). Registered on an hourly cron (cmd/server/main.go), so every
student's own local send hour is covered by one cron entry; most
invocations are a no-op for most students, since only those whose local
clock currently reads digestSendHourLocal are ever enqueued.

### `func NewDigestNightlyHandler`

NewDigestNightlyHandler constructs a DigestNightlyHandler.

### `func (DigestNightlyHandler) Handle`

Handle fans out one digest.user job per features.revision_digest entitled
user who is currently at their local send hour, hasn't opted out, hasn't
already received a digest today (revision_digests' UNIQUE(user_id,
digest_date) is the authoritative cap; this is the cheap pre-check), and
has something worth sending — today's activity, a due SRS flashcard, a
periodic cadence closing tonight, or several merged into one digest
(digest.MergeCadences). A due flashcard with no other activity still
counts, since this digest replaced the standalone "Cards due for review"
email (handlers/srs.go).
Uses a raw INSERT with an idempotency key rather than going through
jobs.Enqueue, since this handler (unlike digest.user) never needs the
registry for anything else.

A quiet day (no activity, nothing due) still earns the recap when
tomorrow has a plan and the student has been active this week;
otherwise it is noise.

### `func (DigestNightlyHandler) quietDayWorthSending`

quietDayWorthSending reports whether a day with no activity and no due
cards still warrants a digest: something is planned for tomorrow and the
student did something in the last digestQuietLookbackDays days.

### `func (DigestNightlyHandler) enqueue`

enqueue inserts one digest.user job, deduped on
"revision_digest:{localDate}:{userID}" so a redelivered/re-run nightly
fan-out never double-enqueues the same user's same night.

### `const notifKeyRevisionDigest, notifKeyWeeklyRecap`

Keys of user_profiles.notifications that opt a user out of an email.

### `func optedOut`

optedOut reports whether the user explicitly turned an email off via its
notifications.<key> preference (frontend Preferences
form). Absent/unset defaults to enabled — the same "no row = on"
convention features.Repo.OrgAIConnectorEnabled already uses elsewhere in
this codebase, since the feature grant itself is the opt-in; the
preference is only an opt-*out*.

## digest_user.go

### `const digestMaxTokens`

digestMaxTokens bounds the structured recap reply (headline, 3 bullets, one
fix), well under the cost of the prose recap it replaces.

### `type DigestUserPayload`

DigestUserPayload is the JSON payload for digest.user jobs. The cadence
list is decided once, by DigestNightlyHandler, and carried through here
rather than recomputed — recomputing independently could let the two
handlers reach different conclusions if time ticks past a boundary
between enqueue and run.

YYYY-MM-DD, the user's local date

IANA name; empty or unknown means UTC

### `type DigestUserHandler`

DigestUserHandler implements jobs.Handler for HandlerDigestUser: gathers
one student's activity/path-tracker sources for the merged cadence
window, spends at most one AI call (subject to the budget caps —
generateNarrative), and persists+emails the result via
digest.Repo.InsertDigest.

### `func NewDigestUserHandler`

NewDigestUserHandler constructs a DigestUserHandler.

### `func (DigestUserHandler) Handle`

Handle builds and sends one user's digest for one night. A d3/weekly/monthly
cadence is due regardless of activity, so a night with nothing done today,
nothing planned for tomorrow, no active path day, no fixed point and no
mistake pattern (digest.Sources.Empty) is
skipped before the AI call instead of mailing "0 done, 0 planned".

Belt-and-suspenders re-check of the daily cap: DigestNightlyHandler's
own pre-check and this job actually running are not atomic, so a
retry or a race between two fan-out runs could enqueue twice for the
same user+night. revision_digests' UNIQUE constraint (via InsertDigest)
is the real guarantee; this just avoids spending an AI call first.

### `func (DigestUserHandler) generateNarrative`

generateNarrative spends at most one AI call, subject to both budget caps
(checked user-first, then global, since a hit either way skips generation
the same way). Any skip/failure path still returns a nil error — this is
never fatal to the job, since Render always produces a sendable
deterministic body even with an empty narrative (see internal/digest's
package doc and Render's own comment on why "no AI" must never mean
"no email").

The digest prompt is built from the user's own notes; without consent send the deterministic body only.

The call was made and billed even if the reply turns out unusable.

### `func (DigestUserHandler) userContact`

userContact resolves email/name for the delivery email, mirroring
internal/notifications' own unexported Repo.userContact — small enough
(one query) that duplicating it here beats adding a cross-package
dependency on notifications for a single helper.

## email.go

### `const emailTypeAuthVerify, emailTypePasswordReset, emailTypeEvalComplete, ...`

Email types handled by EmailHandler.

### `const inviteEmailPending, inviteEmailSent, inviteEmailFailed`

Org invite email delivery states (org_invites.email_status).

### `const quotaMinuteWindow, quotaDayWindow, quotaKeyPrefix, ...`

Per-org send-quota windows and the ratelimit key namespace.

minDeferral keeps a RetryAfter from rounding down to 0 seconds.

maxEmailErrorLen bounds org_invites.email_error.

### `func classifyErr`

classifyErr wraps formatted (the error to actually return from Handle) as
jobs.Permanent when raw — the underlying send error before formatting —
was a 5xx SMTP rejection (see mailer.IsPermanent). A permanent send
failure (bad recipient, sender rejected) will produce the identical
outcome on every retry, so the job goes straight to dead instead of
spending its retry budget re-attempting it.

### `func truncateErr`

truncateErr shortens s to at most n bytes for storage in a status column.

### `func NewEmailDeadHook`

NewEmailDeadHook returns a DeadLetterHook for HandlerEmailSend. email.send
backs auth_verify/password_reset/eval_complete/notification/org_invite alike,
so beyond a structured, alertable log line (a dead password reset otherwise
leaves only last_error on the jobs row) the only resource it flips is the
invite behind a dead org_invite email, so the admin sees "Failed — resend".

### `type EmailPayload`

EmailPayload is the JSON payload stored in jobs.payload for email.send jobs.

one of the emailType* constants

MessageID/InReplyTo thread a "notification" email into an existing
conversation (e.g. a ticket) — set by the enqueuing package (see
internal/tickets), consumed only by the "notification" case below.
InReplyTo doubles as References since MindForge threads are flat
(every message replies to the same root, never to another reply).

### `type EmailHandler`

EmailHandler implements jobs.Handler for HandlerEmailSend jobs.

Around every send it applies, in order: recipient-shape validation, the
shared circuit breaker, and the per-org quota. A provider throttle reply and
the two guards return jobs.RetryAfter so the job waits without spending its
retry budget.

elog is the delivery log; nil (no pool) logs nothing.

### `func NewEmailHandler`

NewEmailHandler constructs an EmailHandler. sender is the delivery
transport (mailer.SMTPSender today — see internal/mailer's package doc for
why swapping it later is a one-line change here, not a new abstraction).
rdb backs the circuit breaker and the per-org quota counters; both degrade
to per-process state if Redis is unreachable.

### `func (EmailHandler) Handle`

Handle validates the job, applies the breaker and quota guards, then sends.

A malformed address would only earn a 5xx at RCPT TO after a full SMTP
round-trip; it can never succeed, so fail it dead before dialing.

Never sent, so scrub the single-use token like a delivered job.

### `func emailCategory`

emailCategory is the email_log category for a payload: a digest-style
notification carries List-Unsubscribe and is marketing, everything else is
transactional (an unsubscribe never blocks it). The weekly recap and the
daily recap both carry the header, so both are marketing.

### `func logSubject`

logSubject is the subject written to email_log. Notification payloads carry
their own; the other types build theirs at send time, so it is derived here
from the same constants and message builders. The verification email logs
the generic "Verify your MindForge account" subject, never the code-bearing
one, so the one-time code is not stored in the log.

### `func (EmailHandler) beginLog`

beginLog writes the queued log row and checks the suppression list, so a
suppressed address is logged as such and never reaches the transport.

### `func (EmailHandler) finishLog`

finishLog records the send outcome. A bookkeeping failure after the mail left
is only logged: failing the job would resend it.

### `func (EmailHandler) scrubToken`

scrubToken drops the raw single-use token from a delivered job's payload so
it does not sit in the jobs table for the retention period. Best effort: the
token is also expired and hashed at its source.

### `func (EmailHandler) checkOrgQuota`

checkOrgQuota consumes one send from the org's per-minute and per-day
windows. When either is exhausted it returns how long until a slot frees and
which window blocked. Limits are EMAIL_ORG_MAX_PER_MINUTE/DAY unless
org_settings.jobs overrides them.

Day first: a day-blocked send must not also burn a minute slot.

### `func (EmailHandler) deliver`

deliver sends one validated email; its error is the raw send outcome
(wrapped jobs.Permanent for 5xx rejections) and the provider's message id
when the transport returned one.

Optional: a job queued before codes existed carries only the token.

template_data.headers: extra headers from the enqueuer (digest's
List-Unsubscribe pair). Threading headers below win on conflict.

### `func (EmailHandler) sendAccountNotice`

sendAccountNotice sends a fixed-text account-security email built by msg.
Dev gating matches every other email path (config.Config.ShouldSendRealEmail).

### `func inviteEmailContent`

inviteEmailContent is the org-invite email shared by the queued org_invite
type and invite.bulk's batched sender.

### `func setInviteEmailStatus`

setInviteEmailStatus records an invite email's delivery result on its
org_invites row (email_status/email_error).

### `func (EmailHandler) markInviteFailed`

markInviteFailed flags the invite behind a permanently failed org_invite
email so the admin sees "Failed — resend". No-op for every other type.

### `func (EmailHandler) sendEvalComplete`

sendEvalComplete sends the assessment-evaluation-complete notification.
In local dev, logs to stdout instead of using SMTP unless `to` is in
config.Config.DevEmailAllowlist (see Config.ShouldSendRealEmail).

## email_resilience_test.go

### `func deadRedis`

deadRedis is unreachable, so breaker/quota run on their in-process fallback.

### `func throttlingSMTP`

throttlingSMTP accepts connections and answers RCPT TO with 451.

### `func TestThrottleDefersAndBreakerOpens`

Threshold (2) reached: breaker open, SMTP not contacted again.

### `func TestOrgQuotaBlocksThenReleases`

Per-org override raises the cap: the next send goes through.

### `func TestOrgInviteEmailStatusTransitions`

Permanent rejection => failed with the error recorded.

Dead hook flips a still-pending invite to failed.

### `func TestInviteBulkRecordsPerInviteResult`

Dev mode: only the allowlisted address attempts real SMTP (refused port => failed);
the other is suppressed (treated as delivered => sent).

### `func TestEmailSuppressionAndDeliveryLog`

A suppressed address is logged as suppressed and never reaches the transport;
a delivered send is logged sent with the provider's message id.

## eval.go

### `type EvalPayload`

EvalPayload is the JSON payload stored in jobs.payload for eval.subjective jobs.

### `type EvalHandler`

EvalHandler implements jobs.Handler for HandlerEvalSubjective jobs.
It ports the full processJob logic from assessment.EvalWorkerPool into the
Job Management System, preserving every DB call, AI call, and state transition.

### `func NewEvalHandler`

NewEvalHandler constructs an EvalHandler with all dependencies injected.
coursesSvc completes the course module wrapping a passed subjective assessment (if any).

### `func NewEvalDeadHook`

NewEvalDeadHook builds the jobs.DeadLetterHook for eval.subjective, registered
via Registry.OnDead. When an eval job permanently exhausts its retries (e.g.
the LLM provider is unavailable or misconfigured), this flips the owning
attempt straight to "eval_failed" instead of leaving it stuck at "evaluating"
(or "submitted", if the job died before ever reaching that transition) —
the result page already renders eval_failed with its own message, so the
student sees a clear error instead of polling an infinite spinner. Fires
once, exactly when the job dies, instead of a periodic reconciliation job
polling for the same condition after the fact.

### `func (EvalHandler) Handle`

Handle processes a single eval.subjective job. The worker pool handles retry
and final failure transitions — Handle only needs to return an error on failure.

A rerun after the work finished (lost worker, shutdown) must not redo it.

Mark attempt as evaluating in DB (source of truth).

Load subjective questions + transcripts (2 queries total, no N+1).

No subjective answers — mark evaluated immediately.

Load attempt to get user_id for candidate context + skill score writes.
Also used for tenant isolation: verify the attempt belongs to the job's org.

Per-question evaluation loop.

Layer 1: sanitize transcript.

Layer 4: anomaly detection (flag if score spikes + injection).

Overall evaluation.

Write skill scores for O(1) trend queries.

non-fatal: trend queries degrade gracefully if this row is missing

Mark attempt evaluated in DB.

Award XP based on the overall composite score (non-fatal).

Complete the embedding course module on pass — independent of XP wiring,
so module completion never silently no-ops if rewards is unavailable.

Notify the student (non-fatal — eval is complete regardless of email delivery).

### `const evalPassThreshold`

evalPassThreshold is the minimum composite score (0-100) that counts a
subjective/interview attempt as passed for both XP and module completion.

### `func (EvalHandler) awardEvalXP`

awardEvalXP awards XP for a subjective/interview attempt that passed the
composite-score threshold. All errors are logged and swallowed — reward
failures must not prevent eval completion.

Streak update — mirrors the sync MCQ path in awardAttemptXP.

### `func (EvalHandler) enqueueEmailNotification`

enqueueEmailNotification inserts an email.send job directly into the jobs table
via the pool, bypassing the store layer to avoid a circular import. The
idempotency key guarantees exactly-once delivery even if Handle is retried.

## gitlab_ai_review_mr.go

### `type GitlabAIReviewMRHandler`

GitlabAIReviewMRHandler implements jobs.Handler for
HandlerGitlabAIReviewMR jobs — posts one AI code-quality comment on a
merge request (see gitlab.Service.ReviewMergeRequest). Review only, never
a commit or a merge.

### `func NewGitlabAIReviewMRHandler`

NewGitlabAIReviewMRHandler constructs a GitlabAIReviewMRHandler.

### `func (GitlabAIReviewMRHandler) Handle`

Handle reviews the merge request named in the job payload.

## gitlab_commit_stats.go

### `const gitlabCommitStatsBatchSize`

gitlabCommitStatsBatchSize bounds one commit_stats job run to 50 commits
(kind-herding-cookie.md §3) — a push touching hundreds of commits still
only costs a few job runs rather than one unbounded API-call storm.

### `type GitlabCommitStatsHandler`

GitlabCommitStatsHandler implements jobs.Handler for
HandlerGitlabCommitStats jobs — fetches per-sha diff stats
(additions/deletions) for commits mirrored without them yet. Triggered
once per push ingest (see gitlab.Service.ingestPushEvent); safe to run
redundantly since it only ever pulls from the "additions IS NULL" queue.

### `func NewGitlabCommitStatsHandler`

NewGitlabCommitStatsHandler constructs a GitlabCommitStatsHandler.

### `func (GitlabCommitStatsHandler) Handle`

Handle fetches diff stats for up to gitlabCommitStatsBatchSize pending commits.

## gitlab_deadline_snapshot.go

### `type GitlabDeadlineSnapshotHandler`

GitlabDeadlineSnapshotHandler implements jobs.Handler for
HandlerGitlabDeadlineSnapshot jobs — cron */5min (cmd/server/main.go):
finds every checkpoint past due_at whose team hasn't been HEAD-snapshotted
yet and takes that snapshot (see gitlab.Service.SnapshotDueCheckpoints).

### `func NewGitlabDeadlineSnapshotHandler`

NewGitlabDeadlineSnapshotHandler constructs a GitlabDeadlineSnapshotHandler.

### `func (GitlabDeadlineSnapshotHandler) Handle`

Handle snapshots every checkpoint the cron sweep currently applies to.

## gitlab_handoff.go

### `type GitlabHandoffHandler`

GitlabHandoffHandler implements jobs.Handler for HandlerGitlabHandoff
jobs — instructor/student-triggered (no cron entry), one job per
(team, user): forks or transfers a team's project into the requested
target namespace per the handoff's mode (see gitlab.Service.RunHandoff).

### `func NewGitlabHandoffHandler`

NewGitlabHandoffHandler constructs a GitlabHandoffHandler.

### `func (GitlabHandoffHandler) Handle`

Handle runs the handoff named in the job payload.

## gitlab_ingest_event.go

### `type GitlabIngestEventHandler`

GitlabIngestEventHandler implements jobs.Handler for HandlerGitlabIngestEvent
jobs — one per webhook_events row. Triggered by handler_webhook.go's
receiver on a fresh (non-redelivered) event insert; dispatches by
event_type per kind-herding-cookie.md §4 and marks the row dispatched/
ignored/failed (see gitlab.Service.IngestEvent).

### `func NewGitlabIngestEventHandler`

NewGitlabIngestEventHandler constructs a GitlabIngestEventHandler.

### `func (GitlabIngestEventHandler) Handle`

Handle ingests the webhook event named in the job payload.

## gitlab_originality_scan.go

### `type GitlabOriginalityScanHandler`

GitlabOriginalityScanHandler implements jobs.Handler for
HandlerGitlabOriginalityScan jobs — instructor-triggered (no cron entry):
downloads every team's (+ the template's) repository archive and runs the
shingling/Jaccard originality comparison (see
gitlab.Service.RunOriginalityScan).

### `func NewGitlabOriginalityScanHandler`

NewGitlabOriginalityScanHandler constructs a GitlabOriginalityScanHandler.

### `func (GitlabOriginalityScanHandler) Handle`

Handle runs the originality scan named in the job payload's report.

## gitlab_poll_sync.go

### `type GitlabPollSyncHandler`

GitlabPollSyncHandler implements jobs.Handler for HandlerGitlabPollSync
jobs — cron */10min (cmd/server/main.go), a self-healing pull for
installations running webhook_mode='poll' or any provisioned team whose
hook has gone silent (see gitlab.Service.PollSync).

### `func NewGitlabPollSyncHandler`

NewGitlabPollSyncHandler constructs a GitlabPollSyncHandler.

### `func (GitlabPollSyncHandler) Handle`

Handle re-syncs every team the poll sweep currently applies to.

## gitlab_provision_team.go

### `type GitlabProvisionTeamHandler`

GitlabProvisionTeamHandler implements jobs.Handler for
HandlerGitlabProvisionTeam jobs — forks a team's GitLab project from its
assignment's template, protects the default branch, and syncs roster
membership. Triggered by assignment publish or team creation (see
gitlab.Service.PublishAssignment/CreateTeam), never by a cron sweep — each
team is provisioned once, not on a recurring schedule.

### `func NewGitlabProvisionTeamHandler`

NewGitlabProvisionTeamHandler constructs a GitlabProvisionTeamHandler.

### `func (GitlabProvisionTeamHandler) Handle`

Handle provisions the team named in the job payload.

## gitlab_sync_members.go

### `type GitlabSyncMembersHandler`

GitlabSyncMembersHandler implements jobs.Handler for HandlerGitlabSyncMembers
jobs — reconciles project_team_members against a team's actual GitLab
project membership. Triggered per-team on roster change (see
gitlab.Service.AddTeamMember/RemoveTeamMember/RequestSync) and by the
30-min cron sweep, which carries no team_id payload and reconciles every
team with a pending change instead of just one.

### `func NewGitlabSyncMembersHandler`

NewGitlabSyncMembersHandler constructs a GitlabSyncMembersHandler.

### `func (GitlabSyncMembersHandler) Handle`

Handle syncs one team (job.Payload carries team_id) or sweeps every team
with a pending roster change (cron trigger — empty payload).

## gitlab_template_sync.go

### `type GitlabTemplateSyncHandler`

GitlabTemplateSyncHandler implements jobs.Handler for
HandlerGitlabTemplateSync jobs — instructor-triggered (no cron entry):
opens a cross-fork merge request from an assignment's template project
into every ready team's fork (see gitlab.Service.RunTemplateSync).

### `func NewGitlabTemplateSyncHandler`

NewGitlabTemplateSyncHandler constructs a GitlabTemplateSyncHandler.

### `func (GitlabTemplateSyncHandler) Handle`

Handle syncs the template into every team named in the job payload's assignment.

## gitlab_token_refresh.go

### `const gitlabTokenRefreshWindow`

gitlabTokenRefreshWindow is how far ahead of expiry a token is refreshed —
matches the cron cadence (*/15 * * * *, cmd/server/main.go) with margin so
a token never actually goes stale between ticks.

### `type GitlabTokenRefreshHandler`

GitlabTokenRefreshHandler implements jobs.Handler for HandlerGitlabTokenRefresh
jobs. On each tick it refreshes any org installation (OAuth-kind only —
PATs have no refresh token) or member connection whose access token expires
within the window, flagging status='expired' on refresh failure. Batch 1
has no generic notifications package yet (that lands in Batch 5), so
expiry is only logged today, not also pushed to the user — see
gitlab.Service.RefreshExpiringTokens's own doc comment.

### `func NewGitlabTokenRefreshHandler`

NewGitlabTokenRefreshHandler constructs a GitlabTokenRefreshHandler.

### `func (GitlabTokenRefreshHandler) Handle`

Handle refreshes every GitLab OAuth token expiring within the window.

## group_import.go

### `type GroupImportPayload`

GroupImportPayload is the JSON payload stored in jobs.payload for
group_import.students jobs. The rows themselves live in
group_member_details (status='pending') so the job stays small and re-runs
safely if retried.

### `type GroupImportHandler`

GroupImportHandler implements jobs.Handler for HandlerGroupImport jobs.

### `func NewGroupImportHandler`

AddStudents checks no permissions, so the service needs no authz instance.

### `func (GroupImportHandler) processExistingMembers`

processExistingMembers adds already-active org members directly to the
group as students and enrolls them in the courses assigned to it or an
ancestor, in one transaction. Failures are recorded on the affected rows
rather than failing the whole job.

### `func (GroupImportHandler) processInvitees`

processInvitees creates/refreshes group invitations for emails with no
active org membership yet and emails the invite link. jobID tags the
created rows so the invite history UI can group everyone invited by this
job — a bulk Excel import or a single "invite new" — as one unit.

### `func (GroupImportHandler) queueImportInviteEmail`

queueImportInviteEmail queues the invite for a bulk-imported student on the
email.send job, which has the timeouts, retries and quota. Non-fatal: the
invitation row exists regardless and can be resent from the group page.

The token value is never logged: logs are routinely copied into
tickets and chat, and an invite token is a credential.

## invite.go

### `type BulkInvitePayload`

BulkInvitePayload is the JSON payload stored in jobs.payload for invite.bulk jobs.
Emails is a pre-chunked slice (max 50 per job) so the worker retries a bounded set.

this chunk's emails (max 50)

### `func NewInviteDeadHook`

NewInviteDeadHook returns a DeadLetterHook for HandlerBulkInvite. A dead
chunk means the transient error path in Handle (org lookup, DB write) kept
failing across every retry — the individual invite rows for this chunk may
or may not exist depending on how far it got. It logs the failure and marks
every invite of the chunk whose email never went out (email_status still
'pending') as 'failed', so the org admin sees "Failed — resend".

### `type InviteHandler`

InviteHandler implements jobs.Handler for HandlerBulkInvite jobs.

### `func NewInviteHandler`

NewInviteHandler constructs an InviteHandler with all dependencies injected.

### `func (InviteHandler) newSender`

newSender returns the per-chunk send function and its cleanup. SMTP sends
share one connection for the whole chunk (mailer.Session) instead of one
dial/handshake/auth per invite; the Brevo API path is connectionless.

### `func (InviteHandler) pace`

pace sleeps for the configured inter-send delay, returning early on ctx cancel.

### `func (InviteHandler) Handle`

Handle processes a single invite.bulk job, issuing one org invite per email in the chunk.
If any individual invite fails due to a transient error the whole job returns an error so
the worker pool can retry the chunk. Conflicts (already_member, invite_pending) are logged
and skipped so a single duplicate does not block the rest of the batch.

Resolve the inviter's org role — required by InviteService.Create for CanGrantRole checks.

Conflict errors are not retryable — skip and log.

The inviter cannot grant the requested role — this is a configuration
error in the enqueuing caller; fail fast rather than retry.

Transient / unknown error — record and continue so remaining emails are attempted,
then return the error to trigger a retry of the whole chunk.

Send the invite email. Non-fatal: the invite row exists and can be
resent manually; the outcome is recorded on the row so the admin can
see which invites need that.

### `func (InviteHandler) fetchMemberRole`

fetchMemberRole returns the role of userID in orgID from org_members.
Returns an error if the user is not an active member of the org.

### `func (InviteHandler) sendInviteEmail`

sendInviteEmail delivers the org invite email to the invitee, over sess when
non-nil (SMTP) or the Brevo API otherwise.
In development it logs to stdout instead of sending, unless inv.Email is
in DEV_EMAIL_ALLOWLIST — mirrors every other email path's
cfg.ShouldSendRealEmail gate (auth/email.go, EmailHandler.sendEvalComplete)
so org-invite emails can be tested against a real inbox in dev the same way.

The token value is never logged: logs are routinely copied into
tickets and chat, and an invite token is a credential.

The Brevo API path is used when configured — needed on hosts that block
outbound SMTP ports (e.g. Render's free tier; see mailer.BrevoAPISender).

### `func buildInviteMessage`

buildInviteMessage constructs a minimal RFC 5322 plain-text message for an invite email.

## knowledge_backfill.go

### `const KnowledgeBackfillIdemKey, knowledgeBackfillBatch`

KnowledgeBackfillIdemKey makes the one-time enqueue at startup a no-op once it has run.

### `type KnowledgeBackfillHandler`

KnowledgeBackfillHandler replays the existing mistake log into the knowledge
ledger as misses. Every attempt carries the same idempotency key the live
mistake path uses (knowledge.IdemMistake + annotation id), so a retry, a crash,
a second run or a mistake already noted live adds nothing, and the mistakes
list can link each backfilled row to its point.

### `func (KnowledgeBackfillHandler) nextBatch`

nextBatch reads the next page of mistake annotations after cursor (keyset on id).

### `func (KnowledgeBackfillHandler) record`

nothing to name the point after

## knowledge_backfill_db_test.go

### `func TestKnowledgeBackfillIsIdempotent`

Replaying the mistake log twice must record each annotation once, keep the
original event time, and fold repeats of one category into one point.

## knowledge_patterns.go

### `type KnowledgePatternsHandler`

KnowledgePatternsHandler rewrites each learner's weekly patterns snapshot
(recurring error signatures, concepts missed in several sessions, idle
subjects) with plain SQL. It overwrites a row per user, so a rerun is safe.

## lab_bundle_gc.go

### `const labBundleGCGrace`

labBundleGCGrace is how old an unreferenced bundle must be before it is
deleted. Bundles are uploaded BEFORE the DB row referencing them commits
(so a crash can never leave a row pointing at a missing object), which
means a fresh unreferenced key is normal for the duration of a build.

### `type LabBundleGCHandler`

LabBundleGCHandler deletes lab-bundles/* objects no lab_build_variants /
lab_block_versions row references anymore (superseded/failed builds).

### `func NewLabBundleGCHandler`

NewLabBundleGCHandler constructs a LabBundleGCHandler.

### `func (LabBundleGCHandler) Handle`

Handle lists the bundle prefix, loads every referenced key, and deletes the
unreferenced objects older than the grace period.

## lab_monitor.go

### `type LabMonitorHandler`

LabMonitorHandler kills hosted lab containers that sit at high CPU with no
student activity — the crypto-miner / runaway-process guard that keeps a
free tier from becoming free compute for strangers.

### `func (LabMonitorHandler) Handle`

Handle samples every running session's CPU once per tick. A sample at or
above the session image profile's AbuseCPUPercent on an idle session adds a strike; any other
sample resets it. labs.AbuseStrikeLimit consecutive strikes terminate the
session. Student activity (terminal, verify, edits bump last_active_at)
keeps a legitimate long build or test run alive.

The idle check below reads last_active_at; flush Redis heartbeats first
so a student typing right now is never struck as idle.

docker stats --no-stream takes ~1-2s per container, so sample in parallel
to stay inside the job timeout.

### `func (LabMonitorHandler) sample`

sample takes one CPU reading for s and applies the strike rules.

runtime-wide: this runtime never reports CPU

### `func (LabMonitorHandler) terminate`

terminate marks the session terminated_abuse and writes the flag row in one
transaction, then kills the container. Kill failure is safe: with no active
session row, lab.cleanup_containers reaps the orphan.

closed by another path since the SELECT

## lab_monitor_db_test.go

### `func seedMonitoredSession`

seedMonitoredSession inserts a running, container-backed lab session whose
last student activity was activeAgo (a Postgres interval literal) ago.

### `func TestLabMonitor_KillsSustainedIdleCPU`

Idempotent: the terminated session is no longer sampled.

### `func TestLabMonitor_MultiCoreProfileScalesThreshold`

A 2-core profile keeping one core busy (docker stats 99) is using half its
allotment, under the abuse share, so it is never struck.

both cores pegged

## labauthor.go

### `const HandlerLabRecipeBuild, HandlerLabRecipeVerify, HandlerLabBuildGC`

Lab-authoring build pipeline job names (bodies live in internal/labbuild,
which owns the render/verify/publish flow; see docs/debug-labs.md Phase 1c-ii).

HandlerLabRecipeBuild renders a queued build's variants in a sandbox.

HandlerLabRecipeVerify runs the verification matrix for a rendered build.

HandlerLabBuildGC deletes failed/superseded unpublished builds after 30 days.

## labs.go

### `type LabExpireHandler`

LabExpireHandler marks stale lab sessions as expired and removes their containers.

### `func NewLabExpireHandler`

NewLabExpireHandler constructs a LabExpireHandler. notifSvc backs the
repeated-provisioning-failure admin alert reapStuckProvisioning fires —
see that method's own doc comment.

### `func (LabExpireHandler) Handle`

Handle runs three passes every tick, in order:

 1. hardExpireOverdue — ANY running or paused session past its hard
    expires_at deadline is closed out immediately, regardless of pause
    state. This is the wall-clock cap docs/labs.md calls HARD; nothing
    below is allowed to extend it.
 2. pauseIdleRunning — a running session gone quiet for
    labs.IdleTimeoutMinutes (no last_active_at heartbeat — bumped by every
    session-touching request, not just the terminal WS) is PAUSED, not
    killed: this stops CPU billing while preserving the student's
    filesystem/process state exactly as docs/labs.md's "Idle-pause" design
    describes. A runtime that can't pause (Kubernetes — see
    ContainerRuntime.Pause) keeps the session running and ends it only after
    IdleTimeoutMinutes + IdleReapMinutes, so a break costs the learner the same
    on both runtimes.
 3. reapLongPaused — a paused session that has sat untouched for
    labs.IdleReapMinutes (much longer than the pause threshold) is finally
    closed out. A paused container still holds memory and disk, so it
    cannot be held forever, but this gives the student a wide window to
    come back to it — the old behavior destroyed their work at 15 minutes
    flat.

Heartbeats live in Redis between ticks; land them in last_active_at
before any pass reads it, or an active session would look idle.

Logged, not returned: a failure here must not stop the passes below.

### `type sessionRow`

sessionRow is the (id, container_id) shape every pass below queries and
acts on.

### `func (LabExpireHandler) closeSessions`

A session whose required tasks already passed (labkinds.CompleteOnFinish,
awaiting Finish) closes as completed, everything else as expired.
closeSessions kills each session's container (best-effort, per-session —
Kill is a runtime call and can't be batched), then in one round trip marks
every row closed with endReason and records its billed container_seconds.
Shared by hardExpireOverdue and reapLongPaused, which differ only in which
rows they select and which end_reason applies. The UPDATE carries
labs.NonTerminalStatusSQL: a row the user ended (or verify completed)
between the SELECT and the UPDATE keeps its status and end_reason.

Full row (variant, status) so the closer can snapshot the student's
diff before the kill; a load failure still kills the sandbox.

Capture-then-kill with bounded concurrency; never blocks or fails the close.

The job retries next tick — the same rows still match their
originating SELECT (status hasn't changed), so this is not lost.

### `func (LabExpireHandler) hardExpireOverdue`

hardExpireOverdue closes out every running/paused session whose
expires_at has passed, unconditionally — see Handle's doc comment.

### `func (LabExpireHandler) pauseIdleRunning`

pauseIdleRunning pauses every running session that has gone quiet for
labs.IdleTimeoutMinutes but is not yet past its hard deadline (that case
is hardExpireOverdue's, and runs first every tick). Sessions with no
container (code labs — nothing to pause, nothing costs CPU while idle) are
excluded and simply ride until expires_at. The pause UPDATE is guarded to
status 'running' so a session that ended meanwhile is never revived as paused.

Expected on Kubernetes — not an error worth logging every tick.

### `func (LabExpireHandler) reapLongPaused`

reapLongPaused closes out every session that has sat paused for
labs.IdleReapMinutes — see Handle's doc comment.

### `func scanIDContainerRows`

scanIDContainerRows drains a (id, container_id) result set into a slice.
Shared by every pass above — they differ only in the WHERE clause feeding
this same two-column shape.

### `func (LabExpireHandler) reapStuckProvisioning`

reapStuckProvisioning is the durable backstop for labs.Service.provisionContainer's
in-process timeout: that function runs as a fire-and-forget goroutine on
context.Background(), so if the backend process restarts (deploy, crash)
while a session is mid-provision, the goroutine — and its
labs.ProvisionTimeoutSeconds context timeout — dies with it, leaving the
row in 'provisioning' forever. lab_sessions_one_active only excludes
terminal statuses, so an orphaned row permanently blocks that user from
starting any other lab (see docs/labs.md "Session stuck in provisioning"
edge case — this is what actually implements it). Runs every tick
alongside the running/paused sweep since both are "find stale sessions and
close them out"; still marks the session 'failed', not 'expired', since
nothing ever ran here. The UPDATE is guarded to 'provisioning' and runs
before the Kill: a session that came up running (or was ended) after the
SELECT is skipped, so its live container is not killed.

labID -> orgID, deduped for the notify pass below

### `func (LabExpireHandler) notifyRepeatedProvisionFailures`

notifyRepeatedProvisionFailures mirrors labs.Service's own method of the
same name (duplicated rather than shared — this handler intentionally
holds only pool+runtime+notifications, not a full *labs.Service, matching
every other handler in this file; see labs.Service.StartSession's
circuit-breaker gate for the other caller of this same threshold). Both
must stay in sync with labs.ProvisionFailureCircuitBreakerThreshold/Window.

### `type LabCleanupHandler`

LabCleanupHandler removes orphaned lab sandboxes that have no active session row.

### `func NewLabCleanupHandler`

NewLabCleanupHandler constructs a LabCleanupHandler.

### `func (LabCleanupHandler) Handle`

Handle scans all mindforge-lab-* and mindforge-validate-* sandboxes and
removes those that are old enough and have no corresponding active session row.

--- lab sandboxes ---

Extract sessionID: mindforge-lab-{UUID36}-{resetCount}

Only remove if no active session row exists.

Active session found — leave the sandbox alone.

Real DB error — skip removal to avoid accidentally destroying a live sandbox.

--- validate sandboxes ---
Every validation sandbox's work is bounded well under 15 minutes of
RUNNING time (a render is capped by its 15-min job deadline, a grade by
its budget), so one running longer is orphaned. Age counts from when the
container started, not from creation: time a Pod spent Pending waiting
for capacity must not eat into a live build's budget.

--- warm-pool sandboxes ---
A "mindforge-warm-{UUID36}" container is legitimate exactly while its
lab_warm_containers row exists (any status — claimed ones belong to a
live session). No row means the reconciler gave up on it (e.g. a
StartWarm that timed out after the row was deleted) — remove it.

DB error — skip removal to avoid destroying a live sandbox.

### `const validateSandboxMaxAge`

validateSandboxMaxAge is how long a validation sandbox may run before the
cleanup job treats it as orphaned.

### `func validateSandboxLive`

validateSandboxLive reports whether a validation sandbox is still within its
running budget, measured from StartedAt (falling back to CreatedAt when the
runtime does not report a start, e.g. Docker, whose containers start at once).

### `const HandlerLabWarmPool`

─── Warm pool reconciler ────────────────────────────────────────────────────

HandlerLabWarmPool runs the demand-driven warm pool planner (labs/warmpool.go)
once per minute: gather signals → decide per-lab targets → record every
decision with its inputs → converge containers.

### `type LabWarmPoolHandler`

LabWarmPoolHandler adapts labs.WarmPoolPlanner to the jobs registry.

### `func NewLabWarmPoolHandler`

NewLabWarmPoolHandler constructs the handler. globalMax is
LABS_WARM_POOL_GLOBAL_MAX — the total warm container budget across images;
overrides is the parsed LABS_WARM_POOL_OVERRIDES map (nil = size every image
automatically).

### `func (LabWarmPoolHandler) Handle`

Handle runs one reconcile tick.

## labs_cleanup_test.go

### `func TestValidateSandboxLiveAgesFromStart`

Regression: the validate-sandbox sweep aged Pods from creation, so a build
Pod that waited Pending for capacity was killed minutes into its real run.
Age counts from when the container started running.

## leetcode_sync.go

### `type LeetcodeSyncHandler`

LeetcodeSyncHandler is the hourly fan-out half of the LeetCode auto-sync: one
leetcode.sync_user job per account not synced for 6h (leetcode.Service.StaleAccounts).
The idempotency key names the account's current sync state, so an account
whose job is still queued from an earlier hour is not enqueued twice.

### `type LeetcodeSyncUserPayload`

LeetcodeSyncUserPayload is the JSON payload of leetcode.sync_user jobs.

### `type LeetcodeSyncUserHandler`

LeetcodeSyncUserHandler syncs one account. It is capped at one running job
(see RegisterLeetcodeSync) and holds its slot for leetcode.AutoSyncPause
after the request, so LeetCode sees one paced client however many are queued.

### `func (LeetcodeSyncUserHandler) Handle`

unlinked after it was queued

### `func RegisterLeetcodeSync`

RegisterLeetcodeSync registers both halves of the auto-sync and caps the
per-account job at one running instance across every worker.

## leetcode_sync_db_test.go

### `func TestLeetcodeSyncFanOutQueuesEachStaleAccountOnce`

The fan-out queues one leetcode.sync_user job per stale account only: a
second hourly run while those jobs are still queued adds nothing, and a
freshly synced account is skipped.

## llm.go

### `const annotationCardAIKey`

annotationCardAIKey is the learning_annotations.meta flag set once the
annotation's card has been rewritten by the AI.

### `const roadmapPersistTimeout`

roadmapPersistTimeout bounds catalog matching plus the tree write after the AI call returns.

### `const failureWriteTimeout`

failureWriteTimeout bounds the write that records a failed generation.

### `const llmThrottleDelay, llmMaxThrottleDelay, llmThrottleRuns`

A throttled provider is retried every llmThrottleDelay (or its Retry-After,
capped at llmMaxThrottleDelay) without spending retries. llmThrottleRuns
delays cover at least a day, long enough to outlive a daily quota.

### `func deferThrottled`

deferThrottled is only for tasks that leave their row untouched on failure; a
task that has already marked its row failed must not run again later.

### `func markGenerationFailed`

markGenerationFailed records a failed generation on a context detached from the job's. After an AI
timeout the job context has usually hit its own deadline, and a MarkFailed on it would fail too and
leave the row stuck in "generating".

### `type LLMPayload`

LLMPayload is the JSON payload for llm.task jobs.

course_outline | interview_review

course_id or practice_session_id

### `type LLMHandler`

LLMHandler implements jobs.Handler for HandlerLLM jobs.

### `func NewLLMHandler`

NewLLMHandler constructs an LLMHandler with all dependencies injected.

### `func requireOrgScope`

requireOrgScope is the tenant-isolation guard every job in this file must run
against the row it just loaded. A job scoped to an org only ever processes
entities belonging to that org; nil/empty job.OrgID means the job is
platform-wide and is not scoped. A nil (or empty) entity org can never match
a scoped job, so a future handler that forgets its own nil-check still gets
the safe answer by calling this instead of hand-rolling the comparison.

### `func (LLMHandler) Handle`

Handle dispatches an LLM job to the appropriate task handler.

### `func (LLMHandler) handleCourseOutline`

handleCourseOutline generates and stores an AI course outline for a course that
has only its default "Introduction" section and no modules yet.

Fetch the course to verify it exists and retrieve org_id for tenant isolation.

Tenant isolation: if the job is scoped to an org, verify the course belongs to it.

Idempotency: skip if the course already has at least one module generated.
A freshly created course has exactly one section ("Introduction") and no modules.

Resolve generation parameters from job payload overrides or course
defaults. The clamps and fallbacks live in ai.OutlineParams.Normalize so
this job and the instructor's sync preview cannot disagree.

Persist the outline inside a transaction.

Remove the auto-created "Introduction" section so we can replace it with the
AI-generated structure.

Update the course updated_at so the frontend knows generation is complete.

### `func (LLMHandler) handleInterviewReview`

handleInterviewReview generates and stores AI feedback for a practice session item.
EntityID is the practice_session_id. The position of the item to review is taken
from p.Params["position"] (float64 from JSON). If not provided, the first
unanswered-but-answered item without feedback is processed.

Fetch the session (an assessment_attempts row, see practice.Repo.CreateSession)
to verify ownership and org_id for tenant isolation.

Tenant isolation.

Determine which item to review.
Params["position"] optionally pins a specific item; otherwise pick the first
pending item (answered but no feedback).

Idempotency: feedback already stored or no answered item pending review.

Validate JSON is parseable before storing.

Inject the model name into the stored JSON.

Store feedback — only if feedback_at is still NULL (guard against concurrent runs).

Another worker already stored feedback — idempotent success.

### `func (LLMHandler) handleRoadmapGenerate`

handleRoadmapGenerate generates and stores an AI personalized learning
roadmap (phases -> milestones -> modules, stored as grouped path items) for
the roadmap path at EntityID. The AI is called once: a roadmap that is no
longer 'generating' (finished by an earlier attempt, archived, deleted) is
skipped, and ReplaceTree only applies while the status is still 'generating',
so a job retry can never overwrite a finished roadmap.

fail records the failure on the roadmap and returns a non-retryable error: every attempt past this
point either paid for an AI call or can never succeed, and the user retries via Regenerate.

Tenant isolation: if the job is scoped to an org, verify the roadmap belongs to it.

Matching and the tree write get their own budget: the AI call may have used up most of the job's.

### `func (LLMHandler) handleRevisionPlanGenerate`

handleRevisionPlanGenerate generates and stores an AI revision plan (ranked
weak topics) for the revision_plans row at EntityID, reading the target
user's actual per-course performance signals (lesson reflections +
knowledge-check accuracy) as the only input the model is given to reason
from. Idempotent like handleRoadmapGenerate: ReplaceTopics
deletes-then-reinserts, so a job retry or a user-triggered regenerate is
safe to re-run.

Tenant isolation: if the job is scoped to an org, verify the plan belongs to it.

### `func (LLMHandler) handleAnnotationCardGenerate`

handleAnnotationCardGenerate rewrites the naive templated front/back on the
SRS card auto-created for a mistake or highlight annotation into an
AI-authored flashcard. EntityID is the annotation's learning_annotations id;
the card is looked up by annotation_id rather than passed in the payload, so
a stale/replayed job always targets whatever card currently exists. The
prompt is chosen by annotation_type. One AI call per annotation: the
annotation's meta.card_ai flag is checked first and set in the same
transaction as the card rewrite. The templated card already works on its
own, so an unavailable AI provider is a no-op skip, not a failure.

### `func buildRoadmapPrompt`

buildRoadmapPrompt turns a roadmap's stored inputs into the user prompt for
ai.RoadmapSystemPrompt. All free-text fields are sanitized the same way as
every other user-supplied AI input in this file (ai.SanitizeTopic).

### `func NewRoadmapDeadHook`

NewRoadmapDeadHook builds the dead-letter hook for HandlerLLM jobs. HandlerLLM is shared by several
tasks, so it acts only on roadmap_generate: a job that dies (timeout, crash, retries exhausted) before
reporting back must not leave the roadmap spinning in "generating". A dead job whose roadmap has since
been regenerated (a newer job is live) is ignored, so a late hook never fails the newer run.

## llm_roadmap_db_test.go

### `func seedGeneratingRoadmap`

seedGeneratingRoadmap inserts a roadmap in "generating" owned by a new user, scoped to a new org.

### `func TestRoadmapGenerateFailurePaths`

Every failure path marks the roadmap failed and returns a permanent error, so the paid AI call is
never retried and the row never stays in "generating".

make the tree write fail

### `func TestRoadmapDeadHook`

The dead-letter hook rescues a roadmap whose job died, and ignores other llm.task jobs.

### `func TestRoadmapDeadHookSkipsWhenNewerJobLive`

A late dead hook for an old run must not fail the roadmap while a newer generation job is still live.

## mentor_escalation.go

### `type mentorEscalationStep`

mentorEscalationStep maps an escalation level to the minimum age (in days)
an 'open' (still unclaimed) mentor ticket must reach before that level's
notifications fire.

### `var mentorEscalationSteps`

1 day open  -> org mentors notified

3 days open -> staff holding mentoring.assign_tickets notified

7 days open -> staff notified again, urgently

### `type staleMentorTicket`

staleMentorTicket is one 'open' ticket that has crossed an escalation
threshold. Deliberately carries no student contact info — escalation
emails are an internal staff/mentor signal only, never sent to the
student who filed the ticket.

### `type contact`

contact is an email recipient resolved for an org.

### `type MentorEscalationHandler`

MentorEscalationHandler implements jobs.Handler for HandlerMentorEscalate
jobs. On each tick it finds 'open' mentor_tickets that have just crossed a
1/3/7-day age threshold and enqueues escalation notification emails via
the existing email.send job, then bumps the ticket's escalation_level so
the same threshold is never processed twice.

### `func NewMentorEscalationHandler`

NewMentorEscalationHandler constructs a MentorEscalationHandler.

### `func (MentorEscalationHandler) Handle`

Handle processes every escalation step in ascending order so a ticket that
has been open long enough for multiple thresholds still receives each
level's notification on successive ticks (escalation_level only ever
advances by one step per tick, since a fresh row starts at 0 and this loop
only ever bumps it to the lowest still-unmet level it finds).

### `func (MentorEscalationHandler) escalateStep`

escalateStep finds tickets crossing this step's threshold, enqueues the
notification emails, and marks each ticket as having reached this level.
Recipient lists are cached per org so a run with many stale tickets in the
same org only resolves mentors/staff once.

### `const mentoringClaimTicketsPermission, mentoringAssignTicketsPermission`

Permission codes whose holders receive escalations. Mirrors
mentoring.PermissionClaimTickets / PermissionAssignTickets
(backend/internal/mentoring/handler.go) as literals rather than importing
the mentoring package for two constants.

### `func (MentorEscalationHandler) permissionContacts`

permissionContacts returns the emailable holders of code in orgID, resolved
through authz's effective_permissions view (roles, overrides, active
membership), caching the result in cache for the remainder of this run.

### `func (MentorEscalationHandler) orgMentors`

orgMentors returns every mentoring.claim_tickets holder in orgID.

### `func (MentorEscalationHandler) orgAssignStaff`

orgAssignStaff returns every mentoring.assign_tickets holder in orgID.

### `func (MentorEscalationHandler) enqueueEmail`

enqueueEmail inserts an email.send notification job, deduplicated by
idempKey so re-running an escalation step is always safe.

## mistake_labels_backfill.go

### `const MistakeLabelsBackfillIdemKey`

MistakeLabelsBackfillIdemKey makes the one-time enqueue at startup a no-op once it has run.

### `type MistakeLabelsBackfillHandler`

MistakeLabelsBackfillHandler merges each user's near-duplicate mistake
categories (Grammar / grammar / English grammar) into the most used one. A
rerun finds nothing left to merge, so it is idempotent.

### `func (MistakeLabelsBackfillHandler) mergeUser`

mergeUser relabels one user's mistakes in one transaction (labels are read in
the same snapshot) and returns the rows changed. The first merge keeps the
original label in meta.category_original, so the merge can be undone.

## ops_digest.go

### `type OpsDigestHandler`

OpsDigestHandler implements jobs.Handler for HandlerOpsDigest: a daily
summary of dead jobs, failed runs and queue depth. Super admins get the
platform-wide numbers, each org's owners/admins get their org's own. Scopes
with all-zero numbers are skipped.

### `func NewOpsDigestHandler`

NewOpsDigestHandler constructs an OpsDigestHandler.

### `func (OpsDigestHandler) Handle`

Handle sends the platform digest, then one digest per org with job activity.

### `func (OpsDigestHandler) stats`

stats gathers the 24h numbers; orgID nil means platform-wide.

## ops_health.go

### `const emailDeadRateWindow, healthAlertBucket, stuckRunningTimeoutFactor`

emailDeadRateWindow is the look-back for the SMTP-down signal.

healthAlertBucket makes each health condition alert at most once per hour.

stuckRunningTimeoutFactor: a running job is stuck past this multiple of its timeout.

### `type OpsHealthHandler`

OpsHealthHandler implements jobs.Handler for HandlerOpsHealth: it checks
the job system's own health and alerts platform super admins.

### `func NewOpsHealthHandler`

NewOpsHealthHandler constructs an OpsHealthHandler.

### `func (OpsHealthHandler) Handle`

Handle runs each check; one failing check does not skip the others.

### `func (OpsHealthHandler) checkQueueAge`

checkQueueAge alerts when the oldest runnable queued job waited too long.

### `func (OpsHealthHandler) checkEmailDeadRate`

checkEmailDeadRate alerts when most recently finished email.send jobs died.

### `func (OpsHealthHandler) checkBackupAge`

checkBackupAge alerts when no successful backup finished within
OpsBackupStaleHours, or when the latest restore drill failed. Disabled at 0.

### `func (OpsHealthHandler) checkStuckRunning`

checkStuckRunning alerts on jobs running past a multiple of their timeout.

## ops_test.go

### `func opsEnv`

opsEnv seeds one super admin with an org and returns the alert service.

## path_reminder.go

### `type PathReminderHandler`

PathReminderHandler runs hourly; paths.Reminders picks the users whose own local hour is their chosen one.

### `func NewPathReminderHandler`

NewPathReminderHandler constructs a PathReminderHandler.

### `func (PathReminderHandler) Handle`

Handle sends the due path reminders.

## payment_reconcile.go

### `type PaymentReconciler`

PaymentReconciler flags stuck payments; satisfied by *mentoring.Service.

### `type PaymentReconcileHandler`

PaymentReconcileHandler runs the stuck-payment sweep on a schedule.

### `func NewPaymentReconcileHandler`

NewPaymentReconcileHandler constructs the handler; staleAfter is how long a
purchase or event may sit unresolved before it is alerted on.

### `func (PaymentReconcileHandler) Handle`

Handle implements jobs.Handler.

## presence_rollup.go

### `type PresenceRollupHandler`

PresenceRollupHandler is the hourly job behind the public pages' community stats (internal/presence).

## retention_jobs_db_test.go

### `func TestRetentionPurgesOnlyOldFinishedJobs`

Old finished jobs go; recent ones and one-time idempotency keys stay.

### `func TestRetentionPurgesAIUsageOnItsWindows`

Raw AI usage rows and daily rollups are purged on their own windows.

## retention_purge.go

### `type retentionStep`

retentionStep is one purge statement. Statements with needsWindow take the
age in days as $1; days == 0 disables the step. allowAuthEventsDelete lets
the statement through the auth_events append-only trigger for its own
transaction only.

### `type RetentionPurgeHandler`

RetentionPurgeHandler enforces the retention schedule (DPDP s.8(7)): old
audit/event rows, public-test candidate PII and expired MCP tokens.

### `func NewRetentionPurgeHandler`

NewRetentionPurgeHandler constructs a RetentionPurgeHandler.

### `const idempotencyKeyRetentionDays`

idempotencyKeyRetentionDays bounds how long a stored Idempotency-Key
response can be replayed; clients retry within minutes, not days.

### `const finishedJobRetentionDays, deadJobRetentionDays`

Finished queue rows (and, by cascade, their runs). Dead jobs are kept longer
for the admin console.

### `func retentionSteps`

retentionSteps builds the enabled purge steps from cfg. Expired MCP tokens
have no window: they are useless once past expires_at. mcp_connections
(revoked, or refresh token expired) are kept for the audit window first.

ponytail: keyed rows other than cron firings stay, because their key is what
stops a one-time job from running again; add per-key windows if they pile up.

content_embeddings has no foreign key (source_id points at one of three tables), so rows whose source
is gone are swept here. ponytail: rows of a model no longer configured stay until their source is deleted;
add a model filter if EMBED_MODEL ever changes often.

### `func (RetentionPurgeHandler) Handle`

Handle runs every enabled purge step in its own transaction so one failing
table does not block the others; the first error is returned after all ran.

## retention_purge_test.go

### `func TestRetentionSteps`

auth_events purge must opt in to the append-only trigger bypass.

## roadmap_stale_sweep.go

### `const roadmapStaleAfter`

roadmapStaleAfter is how long a roadmap may sit in "generating" before the sweep gives up on it. It is
well past the generation job's own timeout, so only a lost job or crashed worker can reach it.

### `type RoadmapStaleSweepHandler`

RoadmapStaleSweepHandler is the backstop for roadmaps whose generation job vanished without firing the
dead-letter hook (e.g. the row was purged or the worker was killed mid-run).

### `func NewRoadmapStaleSweepHandler`

NewRoadmapStaleSweepHandler constructs a RoadmapStaleSweepHandler.

### `func (RoadmapStaleSweepHandler) Handle`

Handle fails every roadmap stuck in generating past roadmapStaleAfter.

## srs_daily.go

### `const srsDailyHourLocal, srsDailyLookbackDays, srsDailyActivityLimit, ...`

srsDailyHourLocal is the student's local hour new cards are created at,
so they are waiting when the day starts.

srsDailyLookbackDays is how far back "what they studied" reaches; more
than one day so a quiet day still has material.

srsDailyActivityLimit caps the study entries sent to the AI.

### `type SRSDailyUserPayload`

SRSDailyUserPayload is the JSON payload for srs.daily_cards_user jobs.

YYYY-MM-DD, the user's local date

local midnight of Date

### `type SRSDailyFanoutHandler`

SRSDailyFanoutHandler enqueues one srs.daily_cards_user job per
flashcards-entitled user whose local clock reads srsDailyHourLocal.
Registered on an hourly cron, like DigestNightlyHandler.

### `func (SRSDailyFanoutHandler) Handle`

Deduped on "srs_daily:{date}:{user}" so a re-run fan-out never
double-enqueues the same user's same day.

### `type SRSDailyUserHandler`

SRSDailyUserHandler creates one student's cards for one day: reads what they
studied, makes at most one AI call, and stores the batch.

### `func (SRSDailyUserHandler) Handle`

AI is called once per day: a retry after the cards were stored stops here.

nothing studied recently, nothing to make cards from

### `func (SRSDailyUserHandler) studied`

studied lists the user's recent non-review activity as "title: summary"
lines — the material the cards are written from.

## weekly_recap.go

### `type recapRecipient`

recapRecipient is one active user with an email and their earliest active
org (the activity feed is org-scoped; see activity.eventsCTE).

### `type WeeklyRecapHandler`

WeeklyRecapHandler is the fan-out half of the weekly recap email: one
weekly_recap.user job per active user who has not opted out. It runs on a
weekly UTC cron (cmd/server/main.go) - unlike digest.nightly it does not
honor per-user local hours, since a once-a-week send does not need them.

### `type WeeklyRecapUserPayload`

WeeklyRecapUserPayload is the JSON payload of weekly_recap.user jobs.

weeklyrecap.WeekKey

### `type WeeklyRecapUserHandler`

WeeklyRecapUserHandler builds and queues one user's recap email, or sends
nothing when the week had no activity and no habit streak is running. The
email.send job honors cfg.ShouldSendRealEmail like every other email.

## weekly_recap_test.go

### `func TestWeeklyRecapFanout_OptOutAndIdempotency`

The fan-out enqueues one job per active, non-opted-out member, skips users
who set notifications.weekly_recap=false, and is idempotent per ISO week.

## workspace_ai_weekly_summary.go

### `type WorkspaceAIWeeklySummaryHandler`

WorkspaceAIWeeklySummaryHandler implements jobs.Handler for
HandlerWorkspaceAIWeeklySummary — the Monday 06:00 fan-out
(docs/project-workspace-plan/contract-phase5.md 5c): one
workspace.ai_weekly_summary_project job per active project.

### `func NewWorkspaceAIWeeklySummaryHandler`

NewWorkspaceAIWeeklySummaryHandler constructs a WorkspaceAIWeeklySummaryHandler.

### `func (WorkspaceAIWeeklySummaryHandler) Handle`

Handle enqueues one per-project job for every active workspace.

### `type WorkspaceAIWeeklySummaryProjectPayload`

WorkspaceAIWeeklySummaryProjectPayload is the JSON payload for
workspace.ai_weekly_summary_project jobs.

### `type WorkspaceAIWeeklySummaryProjectHandler`

WorkspaceAIWeeklySummaryProjectHandler implements jobs.Handler for
HandlerWorkspaceAIWeeklySummaryProject — the one AI call per project per
week (skipped if a manager already regenerated this week's summary).

### `func NewWorkspaceAIWeeklySummaryProjectHandler`

NewWorkspaceAIWeeklySummaryProjectHandler constructs a
WorkspaceAIWeeklySummaryProjectHandler.

### `func (WorkspaceAIWeeklySummaryProjectHandler) Handle`

Handle computes and caches one project's weekly summary.

## workspace_brief_reminder.go

### `type WorkspaceBriefReminderHandler`

WorkspaceBriefReminderHandler implements jobs.Handler for
HandlerWorkspaceBriefReminder — the hourly sweep of unanswered clarifying
questions (docs/project-workspace-plan/contract-phase3.md's Jobs section).

### `func NewWorkspaceBriefReminderHandler`

NewWorkspaceBriefReminderHandler constructs a WorkspaceBriefReminderHandler.

### `func (WorkspaceBriefReminderHandler) Handle`

Handle runs one reminder pass.

## workspace_doc_review_reminder.go

### `type WorkspaceDocReviewReminderHandler`

WorkspaceDocReviewReminderHandler implements jobs.Handler for
HandlerWorkspaceDocReviewReminder — the hourly sweep of feature specs stuck
in_review (docs/project-workspace-plan/contract-phase3.md's Jobs section).

### `func NewWorkspaceDocReviewReminderHandler`

NewWorkspaceDocReviewReminderHandler constructs a WorkspaceDocReviewReminderHandler.

### `func (WorkspaceDocReviewReminderHandler) Handle`

Handle runs one reminder pass.

## workspace_gitlab_sync.go

### `type WorkspaceGitlabSyncHandler`

WorkspaceGitlabSyncHandler implements jobs.Handler for
HandlerWorkspaceGitlabSync — retries one pending MR-reviewer sync
(docs/project-workspace-plan/contract-phase4.md 4a step 5). One attempt per
invocation; the job system's own retry/backoff (MaxRetries) covers repeated
failures.

### `func NewWorkspaceGitlabSyncHandler`

NewWorkspaceGitlabSyncHandler constructs a WorkspaceGitlabSyncHandler.

### `func (WorkspaceGitlabSyncHandler) Handle`

Handle retries the reviewer sync described by job.Payload.

## workspace_inactivity_sweep.go

### `type WorkspaceInactivitySweepHandler`

WorkspaceInactivitySweepHandler implements jobs.Handler for
HandlerWorkspaceInactivitySweep — the daily 03:00 sweep of inactive active
members across every project (docs/project-workspace-plan/
contract-phase4.md 4c).

### `func NewWorkspaceInactivitySweepHandler`

NewWorkspaceInactivitySweepHandler constructs a WorkspaceInactivitySweepHandler.

### `func (WorkspaceInactivitySweepHandler) Handle`

Handle runs one inactivity sweep pass.

## workspace_invite_email.go

### `type WorkspaceInviteEmailPayload`

WorkspaceInviteEmailPayload is the workspace.project_invite_email job's
payload (docs/project-workspace-plan/contract-phase1.md's Jobs section) —
see workspace.Service's enqueueInviteEmail.

### `type WorkspaceInviteEmailHandler`

WorkspaceInviteEmailHandler implements jobs.Handler for
HandlerWorkspaceProjectInviteEmail jobs. It mints the invite's deliverable
token right before sending (IssueProjectInviteToken) rather than the
caller passing one in, so a plaintext credential never sits in a job
payload — same treatment InviteHandler gives every other invite email.

### `func NewWorkspaceInviteEmailHandler`

NewWorkspaceInviteEmailHandler constructs a WorkspaceInviteEmailHandler.

### `func (WorkspaceInviteEmailHandler) Handle`

Handle sends one accepted-interest invite email.

Already accepted or revoked between the accept and this job
running — nothing left to email, and not worth retrying.

The token value is never logged: an invite token is a credential.

Same Brevo-API-first, SMTP-fallback path every other transactional
email in this codebase uses (internal/auth, jobs/handlers/invite.go).

## workspace_manager_digest.go

### `type WorkspaceManagerDigestHandler`

WorkspaceManagerDigestHandler implements jobs.Handler for
HandlerWorkspaceManagerDigest — the daily 08:00 per-project manager digest
(docs/project-workspace-plan/contract-phase4.md 4d).

### `func NewWorkspaceManagerDigestHandler`

NewWorkspaceManagerDigestHandler constructs a WorkspaceManagerDigestHandler.

### `func (WorkspaceManagerDigestHandler) Handle`

Handle sends one day's worth of digests.

## workspace_purge.go

### `type WorkspacePurgeHandler`

WorkspacePurgeHandler implements jobs.Handler for HandlerWorkspacePurge
jobs — the daily 04:00 cron sweep (docs/project-workspace-plan/
contract-phase1.md's Jobs section, 02 §4.7): release seats an invite can
no longer claim, then purge/scrub stale interests.

### `func NewWorkspacePurgeHandler`

NewWorkspacePurgeHandler constructs a WorkspacePurgeHandler.

### `func (WorkspacePurgeHandler) Handle`

Handle runs one purge pass.
