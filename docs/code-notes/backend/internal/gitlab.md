# backend/internal/gitlab

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## access.go

### `const paramProject, paramTeam, paramCheckpoint, ...`

URL parameters that identify a project, directly or through a child row.

### `var projectGroupSQL`

projectGroupSQL resolves the owning project's group (NULL for a
workspace-origin project) from each URL parameter kind. $1 = id, $2 = org.

### `func (Repo) projectGroup`

projectGroup returns the group of the project that the URL parameter kind
and id belong to, or ErrNotFound when it is not in the org.

### `func (Repo) groupInOrg`

groupInOrg reports whether the group exists in the org.

### `func requireGroupStudents`

requireGroupStudents fails with ErrNotGroupStudent unless every user is a
student in the subtree rooted at groupID.

### `func (Service) authorizeProjectGroup`

authorizeProjectGroup applies the group rule to a project whose group is
groupID: a group-less project is manager-only, otherwise the caller needs
at least min on the group (managers pass everywhere).

### `func (Service) RequireProjectAccess`

RequireProjectAccess guards a route whose URL carries param (projectID,
teamID, checkpointID or proposalID): the caller needs at least min on the
owning project's group. Unknown ids, other orgs' ids and malformed ids are
404; group-less (workspace-origin) projects are manager-only.

### `func isInvalidID`

isInvalidID reports Postgres rejecting a malformed uuid (22P02), a client
error rather than a server fault.

## access_db_test.go

### `type accessFixture`

accessFixture is one org with a manager, a mentor of group A (with a student
in its child group), group B the mentor does not touch, and one project in
each of A, B and no group (workspace-origin).

### `func newAccessFixture`

Unreachable Redis: the permission cache misses and falls through to the DB.

Mentors sit in the group too, but are not roster students.

### `func TestCreateTeamWithMembers_OnlySubtreeStudents`

student sits in groupA's child, so counts for a project on groupA.

A group-less (workspace-origin) project skips the roster check.

## checkpoint_test.go

### `func seedCheckpointTest`

seedCheckpointTest seeds an org/instructor/group/assignment(requiredApprovals)/
team/checkpoint(requires_ci_pass=false, so the CI gate never interferes
with this test's sole focus: the approvals arithmetic)/project_team_checkpoints
row (mr_iid set, approvals_count as given) — everything
Service.TryMergeCheckpoint reads before ever calling GitLab, and
deliberately nothing beyond that (no gitlab_installations row). That
absence is what lets the "enough approvals" test below prove the gate was
passed without a real or mocked GitLab API: the next thing
TryMergeCheckpoint touches past the approvals/CI checks is s.clientFor,
which fails with ErrNotFound precisely because no installation exists — a
clearly different error from ErrInsufficientApprovals.

### `func TestTryMergeCheckpoint_RejectsInsufficientApprovals`

TestTryMergeCheckpoint_RejectsInsufficientApprovals proves the merge-gate
arithmetic (approvals_count >= required_approvals) rejects a merge attempt
when there aren't enough approvals yet — and, critically, that
client.MergeMergeRequest is never reached (there is no gitlab_installations
row seeded at all, so any code path that tried to call GitLab would fail
with a *different* error than ErrInsufficientApprovals) and no state
changes (status stays 'submitted', never flips to 'merged').

1 of 2 required

### `func TestTryMergeCheckpoint_EnoughApprovalsProceedsPastTheGate`

TestTryMergeCheckpoint_EnoughApprovalsProceedsPastTheGate proves the
opposite arithmetic direction: with approvals_count >= required_approvals,
TryMergeCheckpoint does NOT reject on ErrInsufficientApprovals — it
proceeds to the next step (resolving a GitLab client), which in this test
environment fails with ErrNotFound because no gitlab_installations row was
seeded (this package's own test convention never calls a real GitLab API —
see webhook_test.go's own seeded-team pattern). That specific failure mode
is exactly the proof the arithmetic passed: had the approvals check failed
first, the error would be ErrInsufficientApprovals instead.

2 of 2 required

### `func TestListCheckpoints_EmbedsSubmissions`

TestListCheckpoints_EmbedsSubmissions proves Repo.ListCheckpoints' LATERAL
json_agg query embeds each team's submission row directly onto its
checkpoint (CheckpointWithSubmissions) — the shape the assignment detail
page now reads instead of a separate GetCheckpointSubmissions call per
checkpoint — and that the embedded row round-trips through JSON with the
same values UpsertTeamCheckpointMR wrote (mr_iid, mr_state, approvals_count).

### `func TestGradeSubmission_LatePenaltyFromRaw`

TestGradeSubmission_LatePenaltyFromRaw proves the penalty is applied once
from raw_score and that a regrade recomputes from raw (never from the
already-penalised score), with an explicit 0% penalty staying 0.

regrade: not 51.2

### `func TestTryMergeCheckpoint_RejectsLateWhenNotAllowed`

TestTryMergeCheckpoint_RejectsLateWhenNotAllowed proves a past-due merge is
refused when allow_late=false, before any GitLab call.

## client.go

### `type Client`

Client is a GitLab REST API client. Batch 1 built the minimal surface
needed to verify a token and read instance metadata for tier detection;
Batch 2 adds client_groups.go/client_projects.go/client_members.go
alongside this file for group/fork/branch-protection/membership work
rather than growing this file into one large surface, mirroring how
internal/assessment splits its own repo/handler files by concern.

### `func NewClient`

NewClient builds a Client for baseURL authorized with the given bearer
token (a PAT or an OAuth access token — GitLab accepts both identically).

The transport's DialContext re-checks the IP actually being connected to
against netguard's denylist on every dial, not just once at config-save
time in validateBaseURL. That handler-time check can't fully close the
SSRF gap on its own: the admin-configured hostname's DNS can change
between validation and any later request this client makes (DNS
rebinding), so the real guard has to sit at the point of connection.

### `type APIError`

APIError is returned for any non-2xx GitLab API response. RetryAfter is
populated from the response's Retry-After header when present (GitLab sets
it on 429s); zero when absent or not a 429.

### `const maxRetries`

maxRetries bounds the 429 backoff-and-retry loop in do() — a small, fixed
cap rather than unbounded retry, since a caller (an HTTP request handler or
a job with its own timeout) needs do() to eventually give up and surface
the error rather than hang.

### `func (Client) do`

do issues a request, retrying 429s with backoff, and decodes a JSON
response into out (which may be nil for endpoints with no useful body,
e.g. member add/remove). reqBody is the raw request body (nil for GET/
DELETE and any POST/PUT that only needs query-string parameters) — pass
it via doJSON when the caller has a Go value to encode instead.

### `func retryAfterDelay`

retryAfterDelay honors the prior response's Retry-After seconds if GitLab
sent one, else falls back to a short fixed backoff scaled by attempt
number. GitLab's own rate-limit docs recommend obeying Retry-After when
present rather than a fixed exponential curve.

### `type GitlabUser`

GitlabUser is the subset of GET /user this package needs to verify a token
and record the identity it belongs to.

### `func (Client) VerifyUser`

VerifyUser calls GET /user — confirms the token is valid and returns the
GitLab identity it belongs to. Used for both installation PAT/OAuth setup
and per-user connect, and by the /verify and token-refresh flows to
re-confirm a stored token still works.

### `type InstanceMetadata`

InstanceMetadata is the subset of GET /metadata used for installation tier
detection.

### `type GitlabLicense`

GitlabLicense is the subset of GET /license (admin-only) this package uses
to split Premium from Ultimate. Plan is GitLab's own tier name for the
active license ("ultimate", "premium", or an older/unrecognized value).

### `func (Client) DetectTier`

DetectTier calls GET /metadata and maps the response to this app's coarse
tier field. When the instance reports "enterprise" — GitLab's /metadata
can't tell Premium from Ultimate, it only proves "not Free" — DetectTier
then attempts an admin-scoped GET /license call to read the actual plan.
Most installation tokens are not admin-scoped, so a 403/404 (or any other
error, or an unrecognized plan value) from /license is expected, not
fatal: that's a capability gap (finer detection unavailable for this
token), not a tier-detection failure, so it falls back to the coarser
"premium" collapse instead of erroring out.

### `func (Client) detectEnterpriseTier`

detectEnterpriseTier attempts the admin-scoped GET /license call that can
distinguish Premium from Ultimate. ok is false whenever the call didn't
yield a usable tier — missing admin scope (403), license endpoint absent
(404), or any other transport/API error — in which case the caller falls
back to the "premium" collapse.

### `func planToTier`

planToTier maps GET /license's "plan" field to this app's tier constants.
ok is false for a plan value this app doesn't recognize, in which case the
caller falls back to the "premium" collapse rather than trusting an
unrecognized string.

### `func (Client) doJSON`

doJSON is do() with payload marshaled to JSON — the common case for
POST/PUT calls whose parameters are more naturally expressed as a Go
struct than a query string (e.g. CreateGroup, UpdateProject).

## client_groups.go

### `type Group`

Group is the subset of a GitLab group/subgroup this package needs.

### `func (Client) CreateGroup`

CreateGroup creates a subgroup under parentID (the installation's own
root_group_id) to hold one project_assignment's per-team forked projects.
Called once per assignment, the first time any of its teams is
provisioned — path must be unique within the parent namespace, which
callers guarantee by deriving it from the assignment's own uuid rather
than its (batch-scoped, not globally unique) slug.

### `func (Client) GetGroup`

GetGroup fetches a group/subgroup by numeric ID.

### `type Milestone`

Milestone is the subset of a GitLab group milestone this package needs.

### `func (Client) CreateGroupMilestone`

CreateGroupMilestone calls POST /groups/:id/milestones — creates a
milestone in the assignment's GitLab subgroup so a checkpoint can be
tagged onto issues (their milestone_id) and mapped back to the checkpoint
via the Issue Hook (see service_checkpoint.go's checkpoint-create path and
service_webhook.go's ingestIssueEvent). dueDate, when non-nil, must be
"YYYY-MM-DD" (GitLab's own milestone date format).

## client_hooks.go

### `type ProjectHook`

ProjectHook is the subset of a GitLab project webhook this package needs.
token is write-only on GitLab's side (never returned by GET/POST/PUT), so
it is intentionally absent from this struct.

### `func (Client) AddProjectHook`

AddProjectHook calls POST /projects/:id/hooks, registering hookURL for
push/merge_requests/pipeline/issues/note events — job_events and
deployment_events are deliberately left false (kind-herding-cookie.md §4:
this feature never needs CI job-level or deployment-level granularity,
only pipeline-level status). token is GitLab's own per-hook shared secret,
echoed back on every delivery as X-Gitlab-Token — see handler_webhook.go.

### `func (Client) ListProjectHooks`

ListProjectHooks calls GET /projects/:id/hooks.

### `func (Client) DeleteProjectHook`

DeleteProjectHook calls DELETE /projects/:id/hooks/:hook_id. A 404 (already
gone) is treated as success, mirroring RemoveProjectMember's own reasoning:
the caller's goal ("this hook no longer exists") already holds.

## client_issues.go

### `type Issue`

Issue is the subset of a GitLab issue this package needs for the activity
mirror (gitlab_issues) and, in later batches, milestone/checkpoint mapping.

### `func (Client) ListIssues`

ListIssues calls GET /projects/:id/issues?state=... — state is one of
"opened"/"closed"/"all".

### `func (Client) CreateIssue`

CreateIssue calls POST /projects/:id/issues.

### `func (Client) GetIssue`

GetIssue calls GET /projects/:id/issues/:issue_iid.

## client_members.go

### `type ProjectMember`

ProjectMember is the subset of a GitLab project member this package needs
for roster sync — AccessLevel maps to project_team_members.gitlab_access_level.

### `func (Client) ListProjectMembers`

ListProjectMembers calls GET /projects/:id/members/all — "all" (not the
plain /members endpoint) so inherited group-level members show up too;
roster sync needs the full effective membership to compute an accurate
diff, not just direct project-level adds.

### `func (Client) AddProjectMember`

AddProjectMember adds gitlabUserID to projectID at accessLevel.

### `func (Client) EditProjectMember`

EditProjectMember changes an existing member's access level.

### `func (Client) RemoveProjectMember`

RemoveProjectMember removes gitlabUserID from projectID. A 404 (already
gone — e.g. removed manually on GitLab's side) is treated as success:
the caller's goal ("this person no longer has project access") already holds.

### `func (Client) GetUserByUsername`

GetUserByUsername resolves a GitLab username to its numeric user ID. Not
called anywhere in Batch 2 yet — roster sync resolves each member's GitLab
identity via their own gitlab_connections row, not by username lookup —
but is part of this package's committed client surface per kind-herding-
cookie.md §2's module-layout table for later batches (e.g. resolving a
capstone handoff target's own account).

## client_mr.go

### `type MergeRequest`

MergeRequest is the subset of a GitLab merge request this package needs
for the activity mirror (gitlab_merge_requests) and, in later batches,
checkpoint binding.

### `func (Client) ListMergeRequests`

ListMergeRequests calls GET /projects/:id/merge_requests?state=... — state
is one of "opened"/"closed"/"locked"/"merged"/"all".

### `func (Client) GetMergeRequest`

GetMergeRequest calls GET /projects/:id/merge_requests/:iid.

### `func (Client) CreateMergeRequest`

CreateMergeRequest calls POST /projects/:id/merge_requests — opens a new
MR from sourceBranch into targetBranch.

### `func (Client) CreateCrossForkMergeRequest`

CreateCrossForkMergeRequest calls POST /projects/:id/merge_requests
(:id = sourceProjectID) with target_project_id set — Batch 6's
gitlab.template_sync job body opens exactly this: an MR from the
assignment's template project (sourceProjectID, sourceBranch) into a
team's own forked project (targetProjectID, targetBranch), reusing the
fork network relationship every team already has from provisioning (§0
decision #3). GitLab requires source and target to be in the same fork
network for this to succeed; unrelated projects get rejected.

### `func (Client) MergeMergeRequest`

MergeMergeRequest calls PUT /projects/:id/merge_requests/:iid/merge — the
merge gate this package's checkpoint/approval logic (later batches) calls
once its own approvals_count requirement is satisfied.

### `type MRChange`

MRChange is one file's diff within a merge request's changes.

### `type MRChanges`

MRChanges is GET /projects/:id/merge_requests/:iid/changes' response body —
the MR's own fields plus its per-file diffs.

### `func (Client) GetMergeRequestChanges`

GetMergeRequestChanges calls GET
/projects/:id/merge_requests/:iid/changes — the file-level diffs
Service.ReviewMergeRequest (Phase C) feeds to the AI reviewer.

### `type Note`

Note is the subset of a GitLab MR note/comment this package needs for the
activity mirror (gitlab_mr_reviews).

### `func (Client) ListMRNotes`

ListMRNotes calls GET /projects/:id/merge_requests/:iid/notes — used by
the poll_sync self-healing sweep and, in later batches, review-thread
display.

### `func (Client) CreateMRNote`

CreateMRNote calls POST /projects/:id/merge_requests/:iid/notes — used by
later batches to post MindForge-generated feedback (e.g. grading comments)
back onto the MR.

### `func (Client) SetMergeRequestReviewers`

SetMergeRequestReviewers calls PUT /projects/:id/merge_requests/:iid with
reviewer_ids — replaces the MR's full reviewer set (GitLab has no
add-one-reviewer endpoint; this is the documented way to set it). Used by
workspace's Phase 4 GitLab linking (service_gitlab.go) to keep an item's
reviewer assignees mirrored onto the MR once it's opened. Via the same
guarded client every other write in this file uses, so callers get the
same auth/rate-limit/error handling as MergeMergeRequest/CreateMRNote.

### `type ApprovalRule`

ApprovalRule is the subset of a GitLab merge-request approval rule this
package needs — the EE-only server-side mirror of MindForge's own
approvals_count gate (kind-herding-cookie.md §0.4's layer 2).

### `func (Client) CreateApprovalRule`

CreateApprovalRule calls POST /projects/:id/approval_rules — GitLab
Premium/Ultimate (EE) only; a Free/CE instance returns 404/403 for this
endpoint. Callers (service_checkpoint.go's dual-layer approval
enforcement) must tier-guard the call themselves and treat any error here
as best-effort — MindForge's own approvals_count gate (TryMergeCheckpoint)
is what actually enforces the requirement; this is only a nice-to-have
server-side mirror for orgs whose GitLab tier supports it.

## client_pipelines.go

### `type Pipeline`

Pipeline is the subset of a GitLab CI pipeline this package needs for the
activity mirror (gitlab_pipelines).

### `func (Client) ListPipelines`

ListPipelines calls GET /projects/:id/pipelines — used by the poll_sync
self-healing sweep.

### `func (Client) GetPipeline`

GetPipeline calls GET /projects/:id/pipelines/:pipeline_id — the full
pipeline detail (list omits duration/started_at/finished_at on some
GitLab versions).

## client_projects.go

### `type Project`

Project is the subset of a GitLab project this package needs across fork
creation, import-status polling, and branch-protection setup.

### `type Namespace`

Namespace is the subset of GET /namespaces/:id the handoff check needs.

### `func (Client) GetNamespace`

GetNamespace calls GET /namespaces/:id. Used with a member's own token it
succeeds only for namespaces that member can see, which is how a handoff
target is proven to belong to them.

### `func (Client) GetProject`

GetProject fetches a project by numeric ID — used both to resolve a
template's visibility at assignment-creation time and to poll a fresh
fork's import_status until GitLab finishes copying it.

### `func (Client) GetProjectByPath`

GetProjectByPath fetches a project by its URL-encoded path_with_namespace
(e.g. "group/subgroup/project") — resolves a template project's numeric ID
from the human-friendly path an instructor enters when a request supplies
template_project_path instead of template_project_id.

### `func (Client) ForkProject`

ForkProject forks templateProjectID into namespaceID (a team's assignment
subgroup) as a new project at path/name. Per this feature's architecture
(kind-herding-cookie.md §0 decision #3), the fork relationship is always
kept — this package never calls the unfork endpoint — so mid-project
template updates can later land as a single cross-fork MR instead of a
manual patch pipeline.

### `func (Client) CreateProject`

CreateProject calls POST /projects — creates a brand-new, empty repository
in namespaceID, initialized with a README so the default branch exists
immediately (workspace's Phase 4 GitLab provisioning needs a real project
to protect/hook right away, unlike a course assignment's fork which always
has commits already). Distinct from ForkProject: a Project Workspace has no
template repo to fork from (00-decisions D8) — this is a plain new project.

### `func (Client) UpdateProject`

UpdateProject sets a project's visibility. Batch 2's only caller is the
post-fork step that forces a new fork back to the assignment's configured
visibility — GitLab forks otherwise inherit the source's visibility, and
this feature's own architecture requires the template (and therefore every
fork) stay private/internal, never public.

### `type Pages`

Pages is the subset of a GitLab Pages deployment this package needs — the
Batch 6 Pages-URL-refresh step's read side (service_webhook.go's
maybeRefreshPagesURL calls this after a pipeline succeeds).

### `func (Client) GetPages`

GetPages calls GET /projects/:id/pages. GitLab returns 404 until Pages has
been deployed at least once for the project — callers must treat that as
"no Pages site yet," not an error worth surfacing.

### `func (Client) ArchiveProject`

ArchiveProject calls POST /projects/:id/archive. Part of this package's
committed Batch 6 client surface (kind-herding-cookie.md §2's
client_projects.go table); no caller within this batch's own scope yet —
same "ships ahead of its first caller" shape Batch 1's userClientFor had.

### `func (Client) UnarchiveProject`

UnarchiveProject calls POST /projects/:id/unarchive — the inverse of
ArchiveProject, used before a handoff of a completed workspace's repo.

### `func (Client) TransferProject`

TransferProject calls PUT /projects/:id/transfer?namespace=... — moves an
existing project into a different namespace in place (same project ID,
new path_with_namespace/web_url). The transfer-mode half of Batch 6's
capstone handoff (service_handoff.go); fork-mode reuses ForkProject
instead of this, per §0.5's own reasoning (fork-and-keep-relationship is
this feature's one repo-creation mechanism).

### `func (Client) ProtectBranch`

ProtectBranch protects branch on projectID with the given push/merge
access levels (GitLab's 20/30/40/50 access-level scale). Idempotent: a
branch already protected returns 409 from GitLab, which is treated as
success so reprovisioning a team is always safe to call again. Batch 2
only sets who can push/merge — how many approvals additionally gate a
merge (project_team_checkpoints.approvals_count, EE approval_rules) is a
Batch 5 concern layered on top of this, not built here.

## client_repo.go

### `type Commit`

Commit is the subset of a GitLab commit this package needs for the
activity mirror (gitlab_commits) and the per-commit stats fetch.

### `type CommitStats`

CommitStats is populated only when a commit is fetched with ?stats=true
(see GetCommit) — GitLab's list endpoint never includes it.

### `func (Client) ListCommits`

ListCommits calls GET /projects/:id/repository/commits — used by the
poll_sync self-healing sweep to re-list a team's commits directly rather
than relying solely on webhook delivery. branch/since may be empty to omit
those filters (empty branch lists across all refs, matching GitLab's own
default).

### `func (Client) GetCommit`

GetCommit calls GET /projects/:id/repository/commits/:sha?stats=true — the
commit_stats job's per-sha additions/deletions fetch (push webhook payloads
carry the commit's identity and message but never its diff stats).

### `type Branch`

Branch is the subset of a GitLab branch this package needs.

### `func (Client) GetBranch`

GetBranch calls GET /projects/:id/repository/branches/:branch.

### `type CompareResult`

CompareResult is GET /projects/:id/repository/compare's response shape —
used by later-batch originality/contribution tooling to diff two refs.

### `func (Client) Compare`

Compare calls GET /projects/:id/repository/compare?from=...&to=....

### `func (Client) DownloadArchive`

DownloadArchive calls GET /projects/:id/repository/archive.tar.gz and
returns the raw archive bytes — used by the Batch 6 originality scan to
fetch a team's full source tree. Bypasses do()'s JSON decode (this
endpoint returns a binary body, not JSON) by calling the lower-level
doOnce directly.

## client_test.go

### `func TestPlanToTier`

TestPlanToTier covers the GET /license plan-string -> tier mapping
DetectTier uses to distinguish Premium from Ultimate once an installation
token proves admin-scoped enough to read /license. Only the HTTP call
itself (blocking/unblocking on admin scope) is untested here — that part
is exercised indirectly by every DetectTier caller falling back to
TierPremium whenever /license errors, which callers already rely on.

## dashboard_test.go

### `func seedDashboardTestTeam`

seedDashboardTestTeam creates an org/instructor/group/assignment/team via
the existing team_test.go helpers (seedTeamTestOrg/seedTeamTestUser/
seedTeamTestGroup, same package) and adds three student members to the
team, so a contribution/free-rider test has a real roster to aggregate
against.

### `func seedCommit`

seedCommit inserts one gitlab_commits row attributed to userID via
Repo.UpsertCommit, then backfills additions/deletions the same way the
commit_stats job would (UpsertCommit itself always leaves them NULL on
first insert, matching the real webhook->stats-fetch flow).

### `func TestGetTeamContributions_AggregatesPerUserAndFlagsFreeRider`

TestGetTeamContributions_AggregatesPerUserAndFlagsFreeRider seeds a known
number of commits for two of three team members and asserts the direct
GROUP BY-style aggregation (Repo.GetTeamContributions — no rollup table,
per kind-herding-cookie.md §0.6) returns the exact per-user commit counts,
and that the third member (zero seeded commits) is correctly flagged
IsFreeRider — the "zero commits" MVP signal §7's batch-4 scope calls for.

Student 0: 3 commits. Student 1: 1 commit. Student 2: 0 commits (free rider).

### `func TestGetAssignmentLeaderboard_RanksByCommitCount`

TestGetAssignmentLeaderboard_RanksByCommitCount proves the assignment-wide
leaderboard query (widened from GetTeamContributions to every team under
an assignment) ranks students by descending commit count and includes a
zero-commit member at the bottom rather than omitting them.

### `func TestGetTeamMembersByAssignment_GroupsByTeam`

TestGetTeamMembersByAssignment_GroupsByTeam proves the batched
(one-query-for-the-whole-assignment) member lookup returns the same
roster ListTeamMembers would for the team, keyed under the right team_id —
the query the assignment detail page's dashboard now uses instead of a
per-team ListTeamMembers/getProjectTeamMembers round trip.

### `func TestGetTeamActivityByAssignment_ReturnsCommitsAndLatestPipeline`

TestGetTeamActivityByAssignment_ReturnsCommitsAndLatestPipeline proves the
batched LATERAL json_agg activity query returns the same per-team shape
GetTeamActivity does — recent commits newest-first and the latest
pipeline — for the whole assignment in one query, and that a team with no
pipeline yet gets a nil Pipeline (not a zero-valued struct).

## deadline_test.go

### `func TestFlagLateCommits_MarksLateAfterSnapshot`

TestFlagLateCommits_MarksLateAfterSnapshot is the deadline-late-flagging DB
test kind-herding-cookie.md's own Verification section calls for: seed a
checkpoint whose team already has a deadline snapshot on file (simulating
what gitlab.deadline_snapshot's cron would have recorded once the
checkpoint went past due_at), then simulate a commit landing after that
snapshot via Repo.FlagLateCommits — the exact function
service_webhook.go's ingestPushEvent calls for every incoming commit
(confirmed wired since Batch 3, not something this batch needed to add) —
and assert is_late flips true with late_commit_count incremented.

This deliberately exercises the DB layer directly (Repo.SnapshotTeamCheckpoint
+ Repo.FlagLateCommits) rather than a real webhook payload, matching this
package's own testing convention (checkpoint_test.go: exercise the
decision/data logic, not GitLab's HTTP surface).

due_at in the past — this is what gitlab.deadline_snapshot's cron sweep
would have picked up via ListDueCheckpointsNeedingSnapshot.

Confirm this checkpoint+team pair is actually surfaced by the cron
job's own work-queue query before taking the snapshot.

Take the snapshot — the same call the deadline_snapshot job makes after
resolving the team's HEAD sha via client.GetBranch.

Once snapshotted, the pair must no longer appear in the due-work queue.

Simulate a commit arriving after the snapshot — the exact call
service_webhook.go's ingestPushEvent makes for every incoming commit.

A second late commit increments the counter again rather than staying
pinned at 1.

A commit BEFORE the snapshot must never be flagged late — guards
against FlagLateCommits' WHERE clause direction being backwards.

## design_db_test.go

### `func seedDesignProposalFixture`

TestMain wires internal/testdb's shared Postgres testcontainer for this
package's *_db_test.go files (design_db_test.go, ownership_db_test.go).
The pre-existing team_test.go/checkpoint_test.go/dashboard_test.go/
webhook_test.go files use their own env-var-gated testPool(t) instead —
unaffected by this, since they never call testdb.New(t).
seedDesignProposalFixture creates an org/instructor/group/assignment/team
(via team_test.go's own seed helpers) plus one checkpoint and two student
users — the minimum needed to exercise proposal submission and voting.

### `func TestDesignProposalVotingAndAccept`

TestDesignProposalVotingAndAccept exercises the full Batch 7 flow against
a real database: two proposals, votes from both students, ranking by vote
count, and — the riskiest query in this batch — AcceptDesignProposal's
clear-then-set transaction, which must never let two proposals for the
same (checkpoint, team) end up accepted at once (migration 022's partial
unique index would reject that at the SQL level if the transaction were
wrong).

Proposal A gets 2 votes, proposal B gets 1 — A should rank first.

Voting twice from the same user must not double-count (ON CONFLICT DO NOTHING).

Accept B first, then A — B must flip back to not-accepted, and at no
point should the underlying UPDATEs be able to leave both accepted
(the partial unique index would surface that as an error here).

RemoveVote must be idempotent and actually remove the vote.

## handler.go

### `type Handler`

Handler exposes the gitlab domain over HTTP. It owns the service.

### `func NewHandler`

NewHandler builds the gitlab HTTP handler.

### `var domainErrors`

─── shared helpers ──────────────────────────────────────────────────────────

ctxClaims pulls the authenticated claims or writes 401 and returns false.

writeDomainError maps domain/service errors to HTTP responses.

## handler_assignment.go

### `type createAssignmentRequest`

InstallationID pins this assignment to one of the org's GitLab pool
entries instead of following the org default — rejected by the service
(ErrOverrideNotAllowed, surfaced as 403) unless the org's
gitlab_org_config.allow_project_override is true.

### `func (Handler) CreateAssignment`

CreateAssignment handles POST /api/groups/{groupID}/projects. The route's
RequireAccess(LevelMentor) guard has already proven the group is in the
caller's org and that they mentor it (or manage groups).

### `func (Handler) ListAssignments`

ListAssignments handles GET /api/group-projects?group_id=... — the org-wide
list narrowed to what the caller may see (see Service.ListAssignments).

### `func (Handler) ListGroupAssignments`

ListGroupAssignments handles GET /api/groups/{groupID}/projects — the
projects of the group and its subtree. The route's RequireAccess guard has
already checked the caller's access to the group.

### `func (Handler) GetAssignment`

GetAssignment handles GET /api/group-projects/{projectID}.

### `func (Handler) UpdateAssignment`

UpdateAssignment handles PATCH /api/group-projects/{projectID}.

### `func (Handler) SetAssignmentInstallation`

SetAssignmentInstallation handles PUT /api/group-projects/{projectID}/installation —
pins (installation_id set) or clears (installation_id omitted/null,
reverting to the org default) which GitLab pool entry this assignment's
teams provision against. A dedicated action rather than a field on the
generic PATCH above — see ProjectAssignment.InstallationID's own doc
comment for why.

### `func (Handler) DeleteAssignment`

DeleteAssignment handles DELETE /api/group-projects/{projectID}.
Only draft assignments can be deleted this way — see Repo.DeleteAssignment's
own doc comment for why a published one returns 409 instead.

### `func (Handler) PublishAssignment`

PublishAssignment handles POST /api/group-projects/{projectID}/publish
— transitions draft -> active and kicks off real GitLab provisioning for
every team already created under it.

### `func (Handler) TemplateSync`

TemplateSync handles POST /api/group-projects/{projectID}/template-sync
— instructor-triggered (Batch 6), opens a cross-fork merge request from
the template's default branch into every ready team's fork.

## handler_checkpoint.go

### `type createCheckpointRequest`

Kind defaults to CheckpointKindMilestone (matches migration 022's own
column default) when omitted or empty.

AllowLate defaults to true and LatePenaltyPercent to 0 (no policy) when
omitted; an explicit 0 stays 0.

### `func (Handler) CreateCheckpoint`

CreateCheckpoint handles POST /api/group-projects/{projectID}/checkpoints.

### `func (Handler) ListCheckpoints`

ListCheckpoints handles GET /api/group-projects/{projectID}/checkpoints.

### `func (Handler) UpdateCheckpoint`

UpdateCheckpoint handles PATCH /api/group-projects/checkpoints/{checkpointID}.

### `func (Handler) DeleteCheckpoint`

DeleteCheckpoint handles DELETE /api/group-projects/checkpoints/{checkpointID}.

### `func (Handler) ListSubmissions`

ListSubmissions handles GET /api/group-projects/checkpoints/{checkpointID}/submissions.

### `func (Handler) GradeSubmission`

GradeSubmission handles PATCH /api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/grade.

### `func (Handler) MergeSubmission`

MergeSubmission handles POST /api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/merge
— calls Service.TryMergeCheckpoint, the merge gate that never merges below
the assignment's required_approvals.

### `func (Handler) CommentOnSubmission`

CommentOnSubmission handles POST /api/group-projects/checkpoints/{checkpointID}/submissions/{teamID}/comment
— posts a staff comment directly onto the team's bound merge request.

## handler_connection.go

### `type installationRequest`

installationRequest is POST/PATCH /api/gitlab/installations(/{id})'s body.
auth_kind selects which fields are required: "pat" needs
personal_access_token; "oauth" needs oauth_client_id and starts a redirect
round trip instead of completing synchronously. oauth_client_id/
oauth_client_secret are accepted under either auth_kind — even a
PAT-installed entry can register an OAuth Application so members can
personally connect. name is required on create, ignored on update/PATCH
(renaming isn't part of this surface — delete and re-add instead).

### `const dnsLookupTimeout`

dnsLookupTimeout bounds validateBaseURL's resolution check — this runs
inline in an admin request handler, so a slow/unresponsive resolver must
not hang the request indefinitely.

### `func validateBaseURL`

validateBaseURL rejects malformed input and, for well-formed http(s) URLs,
resolves the hostname and rejects it if any answer lands in
netguard's denylist (private/loopback/link-local/metadata ranges).

This is authenticated admin input (admin.manage_security), not an
unauthenticated/student-facing fetch target — but the denylist check is
applied anyway: a hostname that resolves safely right now can be
re-pointed at an internal address by the time this app actually connects
(DNS rebinding), and admin-trust doesn't change that TOCTOU gap. This
check narrows the window; client.go's DialContext closes it by
re-checking the IP actually being dialed at connection time.

### `func (Handler) InstallationsList`

InstallationsList handles GET /api/gitlab/installations — admin-only list
backing the settings page's connection pool section.

### `func (Handler) InstallationsCreate`

InstallationsCreate handles POST /api/gitlab/installations — adds a new
named GitLab connection to the org's pool. A "pat" request completes
synchronously; an "oauth" request returns an authorize_url for the
frontend to redirect the admin's browser to next.

### `func (Handler) InstallationUpdate`

InstallationUpdate handles PATCH /api/gitlab/installations/{id} —
replaces an existing pool entry's credentials (re-verified against
GitLab). Name and default status are untouched — see InstallationsSetDefault.

### `func (Handler) InstallationDelete`

InstallationDelete handles DELETE /api/gitlab/installations/{id} —
removes one connection from the org's pool. See
Repo.DeleteInstallationByID's own doc comment for the default/in-use guards.

### `func (Handler) InstallationVerify`

InstallationVerify handles POST /api/gitlab/installations/{id}/verify —
re-checks that connection's stored token against GitLab and records the result.

### `func (Handler) InstallationSetDefault`

InstallationSetDefault handles POST /api/gitlab/installations/{id}/set-default —
moves the org's default flag onto this connection.

### `func (Handler) OrgConfigGet`

OrgConfigGet handles GET /api/gitlab/org-config — the
allow_project_override policy the assignment form reads to decide whether
to show its GitLab-connection override field at all.

### `func (Handler) OrgConfigPut`

OrgConfigPut handles PUT /api/gitlab/org-config.

### `func (Handler) Connect`

Connect handles GET /api/gitlab/connect — any authenticated org member
starts their own OAuth+PKCE connection flow. A plain top-level redirect
(like auth.HandleOAuthRedirect for Google/GitHub) rather than a JSON
response, since the frontend link is a real page navigation, not a fetch.

### `func (Handler) Status`

Status handles GET /api/gitlab/status — any authenticated org member gets
the combined installation + personal-connection picture for the settings page.

### `func (Handler) Disconnect`

Disconnect handles POST /api/gitlab/disconnect — any authenticated org
member disconnects their own personal GitLab connection.

### `func (Handler) Callback`

Callback handles GET /api/gitlab/callback — the GitLab instance's redirect
back after consent. Authenticated via the gitlab_oauth_states row matched
by the state param AND the session user, which must be the user who
started the flow (otherwise an attacker could land a victim's callback on
the attacker's connection). Registered with optional auth — see routes.go.

## handler_dashboard.go

### `func (Handler) GetAssignmentDashboard`

─── staff+mentor dashboards ────────────────────────────────────────────────

GetAssignmentDashboard handles GET /api/group-projects/{projectID}/dashboard.

### `func (Handler) GetAssignmentOwnership`

GetAssignmentOwnership handles GET /api/group-projects/{projectID}/ownership.

### `func (Handler) GetAssignmentBurndown`

GetAssignmentBurndown handles GET /api/group-projects/{projectID}/burndown.

### `func (Handler) GetAssignmentLeaderboard`

GetAssignmentLeaderboard handles GET /api/group-projects/{projectID}/leaderboard.

### `top of file`

─── student-facing "my projects" (any org member, row-scoped) ────────────

## handler_design.go

### `func (Handler) ListAllDesignProposals`

ListAllDesignProposals handles GET
/api/group-projects/checkpoints/{checkpointID}/proposals — staff-only, every
team's proposals against the checkpoint (the view AcceptDesignProposal
decides from).

### `func (Handler) AcceptDesignProposal`

AcceptDesignProposal handles POST
/api/group-projects/proposals/{proposalID}/accept — staff-only.

## handler_report.go

### `func (Handler) RequestOriginalityScan`

RequestOriginalityScan handles POST /api/group-projects/{projectID}/originality
— creates a pending scan report and enqueues gitlab.originality_scan to
run it.

### `func (Handler) ListOriginalityReports`

ListOriginalityReports handles GET /api/group-projects/{projectID}/originality.

### `func (Handler) RequestHandoff`

RequestHandoff handles POST /api/group-projects/teams/{teamID}/handoff —
staff-initiated capstone handoff for a team member (fork or transfer).

## handler_team.go

### `func (Handler) ListTeams`

ListTeams handles GET /api/group-projects/{projectID}/teams.

### `func (Handler) ReprovisionTeam`

ReprovisionTeam handles POST /api/group-projects/teams/{teamID}/reprovision —
force-enqueues a fresh gitlab.provision_team job, e.g. after a failure.

## handler_webhook.go

### `type webhookEnvelope`

webhookEnvelope is the minimal subset every GitLab project-hook payload
shares — enough to resolve which installation/team this delivery belongs
to before doing anything else. Full dispatch happens later, in
Service.IngestEvent, against the raw payload stored as-is.

### `const maxWebhookBodyBytes`

maxWebhookBodyBytes caps the request body read — a real GitLab payload
(even a push with a few hundred commits) is nowhere near this; it exists
only to bound a malformed/malicious request, not real traffic.

### `func (Handler) Webhook`

5MB

Webhook handles POST /api/gitlab/webhook — GitLab's per-project activity
hook (push/merge_request/note/pipeline/issue events), registered by
service_provision.go's registerTeamWebhook during team provisioning.
Public route (see RegisterPublicRoutes): authenticated via X-Gitlab-Token,
not a session, since GitLab itself is the caller, never a logged-in
browser. Per kind-herding-cookie.md §4, this does only the minimal
synchronous work — verify token, dedupe-insert, enqueue — and always
returns fast, since GitLab disables a hook that times out or errors
repeatedly.

A payload we can't parse or attribute to a project is simply
nothing to act on — still 2xx so GitLab never disables the hook
over it (see doc comment above).

Any other failure (DB hiccup, etc.) is logged inside HandleWebhook's
callers via the job/repo layers; still answered 200 so GitLab
doesn't disable the hook over a transient backend issue — the next
delivery (or the poll_sync sweep) recovers it.

## models.go

### `package`

Package gitlab implements the GitLab integration domain. Batch 1 covers
only the connection layer: an org-level installation (PAT or OAuth service
account) and per-user personal connections (OAuth+PKCE), following the
same handler.go/repo.go/service.go/routes.go split as internal/assessment.
Later batches add teams/checkpoints/webhooks/dashboards/originality/handoff
as their own repo_<concern>.go / service_<concern>.go / handler_<concern>.go
files alongside these, not by growing these base files.

### `const AuthKindOAuth, AuthKindPAT`

Auth kinds for GitlabInstallation.AuthKind.

### `const TierFree, TierPremium, TierUltimate`

Tiers for GitlabInstallation.Tier.

### `const InstallationStatusPending, InstallationStatusActive, InstallationStatusError, ...`

Installation statuses.

### `const ConnectionStatusActive, ConnectionStatusExpired, ConnectionStatusRevoked`

Connection statuses.

### `const OAuthPurposeInstallation, OAuthPurposeConnection`

OAuth state purposes — disambiguates the two flows that share one callback
route (GET /api/gitlab/callback): an admin completing installation OAuth
consent, or a member connecting their own account.

### `type GitlabInstallation`

GitlabInstallation is one named GitLab credential in an org's pool —
either a Personal Access Token or an OAuth service account, both
supported — used for all admin-level group/project/member work. An org
can hold several (e.g. "GitLab.com" + a self-hosted instance); exactly one
per org has IsDefault=true (migration 024's partial unique index enforces
this), which is what every project_assignment with a nil InstallationID
resolves to. It also carries the one registered GitLab OAuth Application
(OAuthClientID/Secret) that powers every member's own personal connection
below, independent of which AuthKind the installation itself uses.

### `type GitlabConnection`

GitlabConnection is a per-user, opt-in OAuth+PKCE link to the member's own
GitLab account — attributes future commits/MRs to the real person rather
than the installation's bot identity.

### `type GitlabOAuthState`

GitlabOAuthState is the server-side PKCE verifier + pending-flow state
row — the verifier must survive a cross-site top-level redirect back from
the GitLab instance, which a cookie alone cannot carry.

Name and InstallationID are purpose='installation' only. InstallationID
set means this flow completes an update to that existing pool row;
nil means it creates a new one, named Name.

### `type InstallationStatusView`

InstallationStatusView is the admin-facing installation detail — never
includes token material.

### `type StatusView`

StatusView is what GET /api/gitlab/status returns to any org member — the
coarse combined picture the settings page needs: every installation in the
org's pool, and whether the current user has their own personal connection
(which always resolves against the org's default installation — see
Service.userClientFor's own doc comment for why personal connections don't
carry their own installation selection).

### `type GitlabOrgConfig`

GitlabOrgConfig is the org-wide GitLab policy row: whether individual
project assignments may pin themselves to a specific pool installation, or
must all follow the org's current default. Mirrors the existing
per-domain org-config pattern (lab_org_config, org_auth_config) — one row
per org, absent means "default" (AllowProjectOverride: true), same
absence convention GetInstallation already uses for "not connected yet".

### `type ConnectionStatusView`

ConnectionStatusView is the member-facing personal-connection detail —
never includes token material.

### `const AssignmentStatusDraft, AssignmentStatusActive, AssignmentStatusArchived`

─── Batch 2: project/team layer ───────────────────────────────────────────

Assignment statuses.

### `const VisibilityPrivate, VisibilityInternal`

Assignment/project visibility (never "public" — kind-herding-cookie.md §0
decision #3 requires the template, and therefore every fork, stay
private/internal).

### `const ProvisionPending, ProvisionProvisioning, ProvisionReady, ...`

Team provision statuses.

### `const MemberRoleLead, MemberRoleMember`

Team member roles.

### `const SyncStatusPending, SyncStatusSynced, SyncStatusFailed, ...`

Team member sync statuses. "removing" is the state a member sits in
between DELETE /members/{userID} and the sync_members job actually
revoking their GitLab access — the local row is never deleted first,
so a crash mid-removal never leaves someone with orphaned repo access
MindForge has already forgotten about.

### `const AccessLevelReporter, AccessLevelDeveloper, AccessLevelMaintainer`

GitLab project access levels — project_team_members.gitlab_access_level's
CHECK constraint mirrors GitLab's own numeric scale, not this app's invention.

### `type ProjectAssignment`

ProjectAssignment is an instructor-defined project spec for a group: which
template repo teams fork from, how big a subgroup/visibility/branch-
protection policy every team under it shares, and its publish lifecycle
(draft -> active triggers real GitLab provisioning; see service_provision.go).

GroupID is the group whose subtree this project covers; nil for a
workspace-origin project, which has no group. GroupName is the group's
name, resolved on read.

InstallationID pins this assignment (and every team provisioned under
it) to one specific pool installation. Nil means "follow the org's
current default installation" — see Service.resolveInstallation.
Settable at create time and via PUT .../installation (a dedicated
endpoint, not the generic AssignmentPatch below: COALESCE-based PATCH
can't distinguish "omitted" from "explicitly clear back to default").

### `type AssignmentPatch`

AssignmentPatch is PATCH /api/group-projects/{projectID}'s editable field
set — a nil field leaves the current value untouched.

### `type ProjectTeam`

ProjectTeam is one student team's fork of an assignment's template project.

### `type ProjectTeamMember`

ProjectTeamMember is one student's membership on a team. AssignmentID is
denormalized on purpose — it's what lets the composite FK
(team_id, assignment_id) -> project_teams(id, assignment_id) enforce "one
team per student per assignment" as a real DB constraint (see the
UNIQUE(assignment_id, user_id) constraint alongside it).

Name/Email are populated only by Repo.ListTeamMembers' joined query —
zero-valued on rows returned by AddTeamMember/scanMember alone.

### `const MRStateOpened, MRStateMerged, MRStateClosed, ...`

─── Batch 3: activity mirror (webhook-fed) ────────────────────────────────

Merge request states mirrored verbatim from GitLab.

### `const IssueStateOpened, IssueStateClosed`

Issue states mirrored verbatim from GitLab.

### `const ReviewKindComment, ReviewKindApproval, ReviewKindChangeRequest`

MR review kinds. ReviewKindApproval is set by isApprovalNote's phrase match
(service_webhook.go) — kind-herding-cookie.md §0 decision #4's MindForge-
side approval tracking, which works identically on Free/CE and
Premium/Ultimate since it never depends on GitLab's own approval_rules API.

### `const WebhookEventReceived, WebhookEventDispatched, WebhookEventIgnored, ...`

gitlab_webhook_events.status values.

### `type GitlabCommit`

GitlabCommit mirrors one gitlab_commits row — a single commit pushed to a
team's repo, keyed UNIQUE(team_id, sha) so redelivered push events upsert
rather than duplicate.

### `type GitlabMergeRequest`

GitlabMergeRequest mirrors one gitlab_merge_requests row, keyed
UNIQUE(team_id, mr_iid).

AIReviewedAt is set once by Service.ReviewMergeRequest (Phase C of
docs/project-marketplace.md) — the "AI called once" cache guard, never
reset by a later webhook redelivery (see Repo.UpsertMergeRequest's own
COALESCE treatment of every other sticky field).

### `type GitlabMRReview`

GitlabMRReview mirrors one gitlab_mr_reviews row — a single note on an MR,
keyed UNIQUE(merge_request_id, note_id) so a redelivered Note Hook upserts
rather than duplicates.

### `type GitlabPipeline`

GitlabPipeline mirrors one gitlab_pipelines row, keyed
UNIQUE(team_id, pipeline_id).

### `type GitlabIssue`

GitlabIssue mirrors one gitlab_issues row, keyed UNIQUE(team_id, issue_iid).
CheckpointID is resolved from the issue's milestone_id via
Repo.FindCheckpointByMilestone (service_webhook.go's ingestIssueEvent) — it
stays nil for any issue whose milestone doesn't match a checkpoint's own
gitlab_milestone_id, which is the normal, expected state for a checkpoint
that has no GitLab milestone yet (e.g. it was never provisioned because
the assignment wasn't provisioned at checkpoint-creation time).

### `type GitlabWebhookEvent`

GitlabWebhookEvent mirrors one gitlab_webhook_events row — the raw,
redelivery-safe record of an inbound webhook delivery, keyed
UNIQUE(org_id, event_uuid).

### `type TeamActivityCommit`

─── Batch 3 add-on: read-only team activity feed ──────────────────────────

GET /api/workspaces/{workspaceID}/gitlab/activity exposes the activity mirror
above as a small team-detail read view — recent commits, recent merge
requests, and the latest pipeline, each a plain ORDER BY ... LIMIT read.
No aggregation, scoring, or cross-team leaderboard logic lives here; that's
Batch 4's contribution-tracking/dashboards scope (kind-herding-cookie.md
§7). These view types are deliberately narrower than GitlabCommit/
GitlabMergeRequest/GitlabPipeline above — only the fields the feed
actually renders, with json tags those internal mirror structs don't carry.

TeamActivityCommit is one row of the activity feed's recent-commits list.

### `type TeamActivityMergeRequest`

TeamActivityMergeRequest is one row of the activity feed's merge-requests list.

### `type TeamActivityPipeline`

TeamActivityPipeline is the activity feed's latest-pipeline summary.

### `type TeamActivityView`

TeamActivityView is GET /api/workspaces/{workspaceID}/gitlab/activity's response body.

### `type ContributionRow`

─── Batch 4: contribution tracking & dashboards ───────────────────────────

No new tables here — kind-herding-cookie.md §0.6 explicitly defers a
per-user contribution rollup table ("gitlab_commits + GROUP BY answers
every dashboard query today; add a rollup when that query measurably slows
down"). Every view below is a direct aggregation read over the Batch 3
activity-mirror tables (repo_dashboard.go).

ContributionRow is one student's aggregated commit activity on a single
team. IsFreeRider is the deliberately simple MVP signal §7 calls for:
zero commits on the team, not a weighted score against the team average —
that's a ponytail deferral of its own, not something to over-build here.

### `type TeamContributionsView`

TeamContributionsView is GET /api/workspaces/{workspaceID}/gitlab/contributions
(served via the workspace gitlab routes)
response body.

### `type LeaderboardRow`

LeaderboardRow is one student's ranked commit totals across every team
under an assignment — GET .../leaderboard.

### `type AssignmentLeaderboardView`

AssignmentLeaderboardView is GET /api/group-projects/{projectID}/leaderboard's response body.

### `type BurndownCheckpoint`

BurndownCheckpoint is one checkpoint's issue open/close tally for the
assignment-wide burndown chart. This is correctly empty until Batch 5
wires up checkpoint CRUD and milestone->checkpoint issue mapping — the
join against gitlab_issues.checkpoint_id is right today, there is simply
nothing in project_checkpoints yet for it to match (see migration 023
§1.4's idx_gitlab_issues_burndown, built for exactly this query).

### `type AssignmentBurndownView`

AssignmentBurndownView is GET /api/group-projects/{projectID}/burndown's response body.

### `type TeamDashboardSummary`

TeamDashboardSummary is one team's rolled-up commit/MR/pipeline/free-rider
summary for the assignment-wide instructor dashboard — the
assignment-wide, aggregated counterpart to Batch 3's per-team
TeamActivityView (which stays unaggregated recent-activity, on purpose).

Members and Activity are populated by Service.GetAssignmentDashboard from
Repo.GetTeamMembersByAssignment/GetTeamActivityByAssignment — one extra
query each for the whole assignment (never per-team) — so the assignment
detail page can render every team's roster and activity feed from this one
response instead of a getProjectTeamMembers/getTeamActivity round trip per
team (the N+1 kind-herding-cookie.md never called out because Batch 4
shipped before the frontend detail page did).

### `type AssignmentDashboardView`

AssignmentDashboardView is GET /api/group-projects/{projectID}/dashboard's response body.

### `const CheckpointStatusOpen, CheckpointStatusSubmitted, CheckpointStatusApproved, ...`

─── Batch 5: checkpoints & peer review ────────────────────────────────────

project_team_checkpoints.status values — the submission lifecycle for one
team against one checkpoint.

### `const CIStatusNone, CIStatusPending, CIStatusRunning, ...`

project_team_checkpoints.ci_status values — mirrored verbatim from
gitlab_pipelines.status (see service_checkpoint.go's mirrorPipelineToCheckpoint),
which is itself GitLab's own pipeline status vocabulary, so no translation
table is needed between the two.

### `const CheckpointKindRequirementDoc, CheckpointKindDesignReview, CheckpointKindArchitectureReview, ...`

Checkpoint kinds (migration 022, Phase B of docs/project-marketplace.md) —
the SDLC gate a checkpoint represents. "milestone" is the original,
default kind (every checkpoint created before this migration reads as
"milestone"); the other four give the requirement-doc/design/architecture/
MR-review stages their own label without needing separate submission
machinery — they still submit via a merge request like any other
checkpoint (or, for design_review/architecture_review, via a
ProjectDesignProposal instead — see CheckpointKindNeedsProposal).

### `var ValidCheckpointKinds`

ValidCheckpointKinds is every value migration 022's CHECK constraint
accepts — handlers validate against this before it ever reaches the DB, so
a bad kind fails as a field error, not a constraint-violation 500.

### `type ProjectCheckpoint`

ProjectCheckpoint is one instructor-defined milestone within an assignment
(e.g. "Checkpoint 1: API skeleton"), ordered by Position — each team
submits against it via a merge request (see ProjectTeamCheckpoint).
RequiredApprovals for the merge gate lives on the parent ProjectAssignment,
not here — migration 023 gives project_checkpoints no such column of its
own (confirmed directly against the migration rather than assumed).

### `type CheckpointPatch`

CheckpointPatch is PATCH .../checkpoints/{checkpointID}'s editable field set.

### `type ProjectDesignProposal`

─── Batch 7: SDLC workflow — design proposals/voting, task board ─────────
Phase B of docs/project-marketplace.md.

ProjectDesignProposal is one team member's proposal against a
design_review/architecture_review checkpoint — team members vote
(ProjectDesignVote) and a lead/staff marks the winner IsAccepted (at most
one accepted proposal per team per checkpoint — migration 022's partial
unique index enforces this as a real DB constraint, not app-level logic).

### `type DesignProposalView`

DesignProposalView is one proposal plus its vote count and whether the
requesting caller has already voted — GET .../proposals' response row.

### `type FileOwnershipRow`

─── Batch 8: AI MR review + feature ownership ─────────────────────────────
Phase C of docs/project-marketplace.md. AI review posts a comment
(Service.ReviewMergeRequest, triggered off the MR-opened webhook) — never
an auto-commit/auto-merge. Ownership is a pure aggregation over
gitlab_commit_files (migration 023), no AI call at all.

FileOwnershipRow is one file's top contributor — the author with the most
added/modified changes to that path on this team, ties broken arbitrarily.
AuthorUserID is nil for changes attributed to a GitLab identity MindForge
never matched to a real account (same "commit before the student
connected GitLab" gap ContributionRow already has).

### `type TeamOwnershipView`

TeamOwnershipView is GET .../ownership's response body.

### `type AssignmentOwnershipView`

AssignmentOwnershipView is GET /api/group-projects/{projectID}/ownership's
response body: one TeamOwnershipView per team under the assignment.

### `type ProjectTeamCheckpoint`

ProjectTeamCheckpoint is one team's submission state against one
checkpoint — MR-as-submission, CI result, approval count, lateness, and
grade all live on this one row (migration 023's own consolidation).

### `const MaxCheckpointScore`

MaxCheckpointScore is the maximum raw score a checkpoint can be graded at.

### `type GradePatch`

GradePatch is PATCH .../submissions/{teamID}/grade's request body.

### `type CheckpointWithSubmissions`

CheckpointWithSubmissions is one row of GET .../checkpoints — a checkpoint
plus every team's submission row against it, embedded the same way
OriginalityReportView embeds its matches below, so the assignment detail
page doesn't need a GetCheckpointSubmissions round trip per checkpoint.

### `type MyCheckpointRow`

─── Batch 5 (gap fix): student-facing "my checkpoints" ────────────────────

Every checkpoint/submission route above is staff-only (projects.manage).
This closes the resulting product gap: a student has no way to see their
own team's checkpoint list plus submission status/grade/feedback. Mirrors
TeamContributionsView's row-scoping shape (GetMyProject's membership check
gates the read, same as GetMyProjectContributions) rather than inventing a
new pattern.

MyCheckpointRow is one checkpoint under the caller's team's assignment,
LEFT JOINed against that team's own project_team_checkpoints row — the
submission fields are nil when the team hasn't submitted against this
checkpoint yet (no row exists for that team+checkpoint pair), never a
zero-value that could be mistaken for a real 0 approvals/score.

RequiredApprovals is the parent assignment's merge-gate threshold.

### `type MyProjectCheckpointsView`

MyProjectCheckpointsView is the workspace team checkpoints view's
response body.

### `const OriginalityStatusPending, OriginalityStatusRunning, OriginalityStatusComplete, ...`

─── Batch 6: originality + handoff ────────────────────────────────────────

Originality report statuses.

### `const HandoffModeFork, HandoffModeTransfer`

Handoff modes — selectable per action (kind-herding-cookie.md §0.5), no
hardcoded default beyond what the caller/UI picks.

### `const HandoffStatusPending, HandoffStatusRunning, HandoffStatusComplete, ...`

Handoff statuses.

### `type ProjectOriginalityReport`

ProjectOriginalityReport is one instructor-requested scan run over an
assignment's teams (+ its template project) — see service_originality.go's
RunOriginalityScan for the shingling/Jaccard comparison it drives.

### `type ProjectOriginalityMatch`

ProjectOriginalityMatch is one file-pair whose Jaccard similarity crossed
originalityMatchThreshold. TeamBID nil means the match is against the
assignment's template project, not another team (migration 023's own
nullable-means-template convention).

### `type OriginalityReportView`

OriginalityReportView is one row of GET .../originality's response — a
report plus its own matches, so the instructor UI doesn't need a second
round-trip per report (reports are few and matches are threshold-bounded,
so this stays small).

### `type ProjectHandoff`

ProjectHandoff is one capstone repo handoff — fork (a new project in the
target namespace, forked from the team's current project, keeping
history) or transfer (the team's existing project itself relocates into
the target namespace) — selectable per action per kind-herding-cookie.md
§0.5.

### `type HandoffRequest`

HandoffRequest is the handoff request: staff POST /api/group-projects/teams/{teamID}/handoff body, or built from the owner route.

## oauth.go

### `var InstallationOAuthScopes, ConnectionOAuthScopes`

Scopes requested for each OAuth flow. The installation's own service
account needs broad admin API access; a member's personal connection is
least-privilege at connect time (kind-herding-cookie.md §0's confirmed
default) — incremental re-consent for anything wider (e.g. capstone
handoff) is a later-batch concern, not built here.

### `func GeneratePKCE`

GeneratePKCE returns a random S256 PKCE verifier/challenge pair (RFC 7636).
The verifier is persisted server-side (gitlab_oauth_states) rather than a
cookie because it must survive a cross-site top-level redirect back from
the GitLab instance.

### `func AuthorizeURL`

AuthorizeURL builds the {baseURL}/oauth/authorize redirect target for a
GitLab OAuth authorization-code+PKCE consent request.

### `type TokenResponse`

TokenResponse is GitLab's OAuth token endpoint response shape.

### `func (TokenResponse) ExpiresAt`

ExpiresAt computes the absolute expiry from GitLab's relative expires_in +
created_at (unix seconds); falls back to time.Now() when created_at is
absent (some self-hosted versions omit it).

### `func ExchangeCode`

ExchangeCode exchanges an authorization code + PKCE verifier for an
access/refresh token pair against {baseURL}/oauth/token. Hand-rolled rather
than golang.org/x/oauth2.Config (as auth/social.go uses for Google/GitHub)
because baseURL is per-org runtime data, not a compile-time oauth2.Endpoint.

### `func RefreshToken`

RefreshToken exchanges a refresh token for a new access/refresh token pair.

### `func RevokeToken`

RevokeToken revokes an access or refresh token against {baseURL}/oauth/revoke.

## oauth_state_db_test.go

### `func TestOAuthStateHashedAndBoundToUser`

TestOAuthStateHashedAndBoundToUser covers two properties: the state is
stored only as a hash, and a callback from a session other than the one
that started the flow is rejected before any token exchange.

## originality.go

### `const shingleK`

shingleK is the number of consecutive normalized source lines grouped into
one shingle for the originality scan's Jaccard comparison. 5 is a
deliberate middle ground: large enough that a shingle captures real
structure (a single renamed variable inside a 5-line block still leaves
the surrounding lines matching), small enough that it survives a student
inserting or deleting a line or two without destroying every shingle in
the file (a whole-file or whole-function shingle would break on any single
edit). Per kind-herding-cookie.md §0.6, this is the whole engine — no
MOSS, no winnowing; if shingling proves gameable in practice the
documented upgrade path is winnowing fingerprints (subsampling shingles by
hash instead of keeping all of them), which is orthogonal to this constant.

### `const originalityMatchThreshold`

originalityMatchThreshold is the minimum Jaccard similarity between two
files' shingle sets for a match to be persisted. 0.6 is deliberately
conservative: normalized-line shingling already tolerates reformatting and
variable renames, so two independently-written solutions to the same
assignment (sharing only template boilerplate) rarely cross 0.5; above
0.6, either a substantial contiguous block or the whole file has been
copied.

### `func NormalizeSourceLines`

NormalizeSourceLines reduces src to the sequence of lines this package's
shingling actually compares: trimmed, internal whitespace collapsed to a
single space (so pure reformatting/re-indentation doesn't change a line's
identity), blank lines dropped, and single-line-comment-only lines dropped
(//, #, --, and common block-comment delimiter lines) so an added or
reworded comment doesn't masquerade as changed content. Deliberately not
language-aware — no per-language parser, no block-comment state machine —
per kind-herding-cookie.md §0.6's "don't over-engineer language-aware
parsing." A determined student could dodge this by reflowing a block
comment differently; that's exactly the gap the winnowing-fingerprints
upgrade path exists for, not something this function needs to close.

### `func Shingles`

Shingles groups normalized lines into overlapping k-line windows and
returns the set of distinct windows (joined by "\n" as the set key) — the
standard k-shingling representation used for near-duplicate text
detection. A file with fewer than k lines produces one shingle of
everything it has (rather than an empty set), so short files stay
comparable instead of silently contributing nothing.

### `func IntersectionSize`

IntersectionSize counts shingles present in both sets — iterates the
smaller set for a cheap constant-factor speedup, which matters here since
RunOriginalityScan calls this O(files_a * files_b) times per team pair.

### `func JaccardSimilarity`

JaccardSimilarity is |A∩B| / |A∪B| for two shingle sets. Zero when either
side is empty — two empty (or entirely comment/whitespace) files are not
"100% similar," they're both trivially empty, and treating that as 1.0
would false-positive on every pair of near-blank files.

### `func CompareSource`

CompareSource is the pure, zero-dependency entrypoint: normalize both
blobs, shingle both, and return their Jaccard similarity plus the number
of shingles they share (the originality_test.go unit test calls this
directly — no DB, no GitLab client, no archive involved).

### `const maxOriginalityFileBytes, maxOriginalityFilesPerProject`

─── archive extraction (stdlib archive/tar + compress/gzip) ───────────────

maxOriginalityFileBytes skips any single file over this size — binary
assets and vendored bundles are the overwhelmingly common case above
this size, not source a student wrote by hand. Raised from 512KB to
2MB (2026-08-10); originalityScanTimeoutMS in service_originality.go
was raised alongside it to cover the resulting worst-case comparison
cost.

maxOriginalityFilesPerProject bounds the pairwise file-compare cost per
project pair (comparisons are O(files_a * files_b)). Raised from 300 to
600 (2026-08-10) alongside originalityScanTimeoutMS; a further raise —
or a move to MinHash bucketing to cut the O(n*m) cost itself — is the
next step if a real assignment's repo still legitimately exceeds this.

### `var binaryExtensions`

binaryExtensions is a small denylist of common non-source file types —
deliberately not exhaustive (see isLikelyText for the fallback sniff).

### `var skipPathSegments`

skipPathSegments excludes common dependency/build-output directories that
would otherwise dominate every comparison with template-identical noise
neither team actually wrote.

### `func ExtractSourceFiles`

ExtractSourceFiles reads a GitLab repository archive (tar.gz, as returned
by Client.DownloadArchive) and returns a path -> content map of the files
worth originality-scanning. Filters are deliberately simple, not
language-aware source detection: skip directory entries, skip common
binary/asset extensions and dependency/build directories, skip anything
over maxOriginalityFileBytes, and cap the total file count at
maxOriginalityFilesPerProject. GitLab's archive wraps every entry in a
single top-level "<project>-<sha>/" directory, stripped here so paths
compare cleanly across two different projects' archives of "the same"
file (e.g. both projects' "src/main.go").

### `func stripArchiveRoot`

stripArchiveRoot drops GitLab archive's single top-level
"<project>-<sha>/" directory component. Returns "" for anything that is
only that root itself (no path left).

### `func isLikelyText`

isLikelyText is a cheap binary sniff (a NUL byte anywhere in the first
chunk) rather than a full content-type detector — good enough to catch
binary files the extension denylist misses (e.g. an extension-less
binary).

## originality_test.go

### `func TestCompareSource_NearIdenticalScoresAboveThreshold`

TestCompareSource_NearIdenticalScoresAboveThreshold verifies the core claim
kind-herding-cookie.md's own Verification section requires: two
near-identical text blobs (a copy-paste with cosmetic renames/reformats)
score at or above originalityMatchThreshold. Pure unit test — zero DB,
zero network, zero GitLab client.

Copy-pasted with only the entry function's name changed at its
definition and call site — everything else (the loop body, the
summarize/average/maxOf functions, main's other lines) left
byte-for-byte identical, exactly the "minor rename" case the batch's
own verification section calls out: a student renaming just enough to
not look like a literal `cp` of the file.

### `func TestCompareSource_UnrelatedScoresBelowThreshold`

TestCompareSource_UnrelatedScoresBelowThreshold verifies the other half of
the same claim: two unrelated files score below the match threshold.

### `func TestJaccardSimilarity_EmptySetsScoreZero`

TestJaccardSimilarity_EmptySetsScoreZero guards the deliberate "empty is
not similar" rule documented on JaccardSimilarity — two blank files must
never register as a 100% match.

### `func TestShingles_ShortFileProducesOneWindow`

TestShingles_ShortFileProducesOneWindow verifies a file shorter than k
lines still yields a comparable (non-empty) shingle set instead of
silently contributing nothing.

## ownership_db_test.go

### `func TestUpsertCommitFilesAndListFileOwnership`

TestUpsertCommitFilesAndListFileOwnership exercises the pgx.Batch insert
(UpsertCommitFiles) and the DISTINCT ON aggregation (ListFileOwnership)
against a real database — neither can be checked with pure-Go tests: the
batch insert's per-statement error handling and the DISTINCT ON query's
tie-break-by-count behavior both depend on Postgres actually running the
SQL.

authorMain touches main.go 3 times (across 3 commits) and shared.go once;
authorMinor touches main.go once and shared.go twice. Expected top
owner: authorMain for main.go (3 > 1), authorMinor for shared.go (2 > 1).

Redelivery of an already-seen (sha, file_path) pair must be a silent
no-op (ON CONFLICT DO NOTHING), not a duplicate row that would skew
the aggregation.

A "removed" file must never count toward ownership.

## repo.go

### `type Repo`

Repo is the data-access layer for the gitlab domain. Every method takes an
orgID and filters on it, so a caller can never reach another org's rows.

### `func NewRepo`

NewRepo constructs a Repo over the shared connection pool.

### `var ErrNotFound, ErrConflict, ErrNoOAuthApp, ...`

Domain errors surfaced by the repo and service; handlers map these to HTTP codes.

ErrNotFound — row does not exist or is not visible to the org.

ErrConflict — a uniqueness or state-transition rule was violated.

ErrNoOAuthApp — the org's installation has no OAuth Application
registered (oauth_client_id), so a personal connect cannot start.

ErrStateExpired — an oauth state row was found but past its TTL.

ErrAlreadyOnTeam — the student already belongs to a different team for
this same assignment (project_team_members_assignment_user_key), the
composite-FK-backed "one team per student per assignment" rule.

ErrLateNotAllowed — the checkpoint's due_at has passed and its
allow_late policy is false, so the late submission is rejected.

ErrScoreOutOfRange — a grade outside 0..MaxCheckpointScore.

ErrInvalidWebhookToken — the inbound webhook's X-Gitlab-Token did not
constant-time-match the installation's decrypted webhook secret.

ErrInsufficientApprovals — TryMergeCheckpoint's merge gate rejected the
attempt because approvals_count is below the assignment's
required_approvals. Never bypassed silently — see TryMergeCheckpoint's
own doc comment.

ErrCannotDeleteDefault — the installation being deleted is the org's
current default and other installations still exist; the admin must
set a different one as default first (DeleteInstallationByID's own
doc comment). Deleting an org's *only* installation is allowed — it
just returns the org to "GitLab not configured", today's ErrNotFound
behavior everywhere that already handles it.

ErrOverrideNotAllowed — the org's gitlab_org_config.allow_project_override
is false, so an assignment create/update tried to set a non-nil
InstallationID and was rejected.

ErrAssigneeNotOnTeam — a task assignee must be a member of the task's team.

ErrGroupNotFound — the group does not exist in the caller's organization.

ErrNotGroupStudent — a new team member is not a student in the project
group's subtree.

ErrForbidden — the caller has no access to the project's group.

### `func (Repo) tx`

tx runs fn inside a transaction, committing on nil error and rolling back
otherwise. Used for multi-table writes.

## repo_activity.go

### `func (Repo) UpsertCommit`

─── gitlab_commits ─────────────────────────────────────────────────────────

UpsertCommit inserts (or refreshes) a mirrored commit, keyed
UNIQUE(team_id, sha) — a redelivered push event for the same sha upserts
rather than duplicates. additions/deletions/files_changed are left NULL on
first insert (the push payload never carries them); the commit_stats job
fills them in via a follow-up per-sha GetCommit call, and this upsert
deliberately does not clobber already-fetched stats on a later redelivery
(COALESCE keeps the existing non-null value).

### `func (Repo) ListCommitsPendingStats`

ListCommitsPendingStats returns up to limit commits whose diff stats
haven't been fetched yet (additions IS NULL — see migration 023's own
partial index for this exact predicate), oldest first, for the
commit_stats job's batched 50/job sweep.

### `func (Repo) UpdateCommitStats`

UpdateCommitStats records a fetched commit's diff stats. files_changed is
left NULL — ponytail: GitLab's stats=true commit response only returns
additions/deletions/total, not a changed-file count; getting that needs a
second per-commit diff call. Add it if a later batch's dashboards need it.

### `func (Repo) FlagLateCommits`

FlagLateCommits marks every checkpoint of teamID whose deadline snapshot
has already been taken (snapshot_at IS NOT NULL) as late when committedAt
falls after that snapshot, incrementing late_commit_count once per call.
In Batch 3 this runs against a table with no real rows yet — checkpoint
CRUD lands in Batch 5 — so it is a correctly-wired no-op until then, not a
stub: the query is right, there's simply nothing to match against yet.

### `const mergeRequestColumns`

─── gitlab_merge_requests ──────────────────────────────────────────────────

### `func (Repo) UpsertMergeRequest`

UpsertMergeRequest inserts (or refreshes) a mirrored MR, keyed
UNIQUE(team_id, mr_iid). approvals_count is deliberately never written
here — it's owned by RecomputeMRApprovals, driven off gitlab_mr_reviews,
so a plain MR-hook redelivery can't stomp on it.

### `func (Repo) GetMergeRequestByID`

GetMergeRequestByID resolves a mirrored MR row by its own id — used by
the ai_review_mr job, whose payload carries this id rather than a
(team_id, mr_iid) pair (see Service.enqueueAIReview).

### `func (Repo) GetMergeRequestByTeamAndIID`

GetMergeRequestByTeamAndIID resolves the mirrored MR row a Note Hook's
merge_request.iid refers to.

### `func (Repo) UpdateMRPipelineStats`

UpdateMRPipelineStats writes migration 039's head_pipeline_status/
additions/deletions columns from an MR or pipeline webhook payload —
Phase 4's MR-size flag (workspace's MRSizeFlagLines) and pipeline badge
read these directly off this table rather than through a Go-side mirror,
so this is a standalone UPDATE (not folded into UpsertMergeRequest's own
COALESCE chain) that a caller invokes only when the payload actually
carried one of these fields. Any nil argument leaves its column untouched.

### `func (Repo) MarkMergeRequestAIReviewed`

MarkMergeRequestAIReviewed records that Service.ReviewMergeRequest has run
for this MR — the "AI called once" cache guard other callers check before
enqueueing gitlab.ai_review_mr again.

### `func (Repo) UpsertCommitFiles`

─── gitlab_commit_files ────────────────────────────────────────────────────
Batch 8 — see models.go's own "Batch 8" section.

UpsertCommitFiles records one commit's changed file paths — redelivery-safe
(ON CONFLICT DO NOTHING on the (team_id, sha, file_path) primary key), so a
re-delivered push webhook never double-counts a file's change history.

### `func (Repo) ListFileOwnership`

ListFileOwnership returns, per file path this team has ever touched, the
author with the most added/modified changes to it — a plain aggregation,
no AI call (see models.go's FileOwnershipRow doc comment for the tie-break
and unmatched-identity caveats).

### `func (Repo) UpsertMRReview`

─── gitlab_mr_reviews ──────────────────────────────────────────────────────

UpsertMRReview inserts (or refreshes) a mirrored MR note by updating the
gitlab_merge_requests.reviews jsonb array.
Reviewswith the same note_id replace the existing one in the array.

Update the reviews array: remove any existing review with the same note_id,
then append the new one.

### `func (Repo) RecomputeMRApprovals`

RecomputeMRApprovals recounts gitlab_merge_requests.approvals_count from
distinct approving reviewers in the reviews jsonb array.

### `func (Repo) UpsertPipeline`

─── gitlab_pipelines ───────────────────────────────────────────────────────

UpsertPipeline inserts (or refreshes) a mirrored pipeline in gitlab_objects table,
keyed UNIQUE(org_id, object_type='pipeline', gitlab_id). The payload jsonb stores
all the pipeline details (sha, ref, status, web_url, duration_seconds, started_at, finished_at).

### `func (Repo) UpsertIssue`

─── gitlab_issues ──────────────────────────────────────────────────────────

UpsertIssue inserts (or refreshes) a mirrored issue in gitlab_objects table.
The payload jsonb stores all issue details. checkpoint_id is resolved by the caller
and stored in the payload — a later re-ingest never clobbers an already-resolved
checkpoint_id back to NULL due to the COALESCE logic in the payload construction.

### `const webhookEventColumns`

─── gitlab_webhook_events ──────────────────────────────────────────────────

### `func (Repo) InsertWebhookEvent`

InsertWebhookEvent dedupe-inserts a raw webhook delivery keyed on
(org_id, event_uuid) — GitLab redelivers on timeout/5xx, so a repeated
event_uuid must never double-process. ON CONFLICT DO NOTHING (unlike every
other activity-mirror upsert above) since the first delivery's row is
authoritative; a conflict means "already recorded," not "refresh this
row." id is generated by the caller (not gen_random_uuid() server-side) so
it's known whether or not the insert actually happened — RowsAffected()
tells the caller whether this was a fresh insert (and therefore whether to
enqueue gitlab.ingest_event) rather than just "the INSERT didn't error."

### `func (Repo) GetWebhookEvent`

GetWebhookEvent loads one webhook event row for the ingest_event job.

### `func (Repo) MarkWebhookEventStatus`

MarkWebhookEventStatus records the ingest_event job's outcome for one
webhook event row.

### `func (Repo) ListRecentCommits`

─── cross-domain: gitlab_connections lookup by GitLab identity ───────────

─── team activity feed (read-only projection, see models.go) ─────────────

ListRecentCommits returns a team's most recently committed commits, newest
first, for GET .../activity. A plain indexed read (idx_gitlab_commits_team_
committed) — no aggregation.

### `func (Repo) ListRecentMergeRequests`

ListRecentMergeRequests returns a team's most recently updated merge
requests (any state), newest first, for GET .../activity.

### `func (Repo) GetLatestPipeline`

GetLatestPipeline returns a team's most recently updated pipeline from gitlab_objects,
or nil (not an error) if the team has none yet — an empty activity feed is a valid state
for a freshly provisioned team.

### `func (Repo) FindUserIDByGitlabUserID`

FindUserIDByGitlabUserID resolves a GitLab numeric user ID (as seen in a
webhook payload's author/user/assignee field) to the MindForge user_id who
owns that connection, or ErrNotFound if no member has connected that
identity. Used to attribute mirrored commits/MRs/issues to a real
MindForge user rather than leaving them anonymous.

## repo_checkpoint.go

### `const checkpointColumns`

─── project_checkpoints ────────────────────────────────────────────────────

### `func (Repo) NextCheckpointPosition`

NextCheckpointPosition returns one past the highest existing position for
an assignment (1 if it has none yet) — used when a caller creates a
checkpoint without specifying an explicit position.

### `func (Repo) CreateCheckpoint`

CreateCheckpoint inserts a new checkpoint under an assignment.

### `func (Repo) GetCheckpoint`

GetCheckpoint returns a single org-scoped checkpoint.

### `func (Repo) GetCheckpointByID`

GetCheckpointByID returns a checkpoint by id alone, with no org scoping —
used internally by webhook ingest, which only carries a team/assignment
context, not a request's claims (see Repo.GetAssignmentByID's own doc
comment for the same reasoning).

### `func (Repo) ListCheckpoints`

ListCheckpoints lists every checkpoint under an assignment, in Position
order, with every team's submission row against it embedded via a
LATERAL json_agg subquery — one query for the whole assignment rather than
this method's former plain checkpoint list plus a
ListTeamCheckpointsByCheckpoint round trip per checkpoint the frontend
detail page used to make (GetCheckpointSubmissions called once per
checkpoint in a Promise.all). row_to_json's column aliases are written to
match ProjectTeamCheckpoint's own json tags exactly, so the aggregated
JSON unmarshals straight into it below with no field-by-field mapping.

### `func (Repo) UpdateCheckpoint`

UpdateCheckpoint applies a partial patch (nil fields left untouched).

### `func (Repo) DeleteCheckpoint`

DeleteCheckpoint hard-deletes a checkpoint (cascades its team-checkpoint
submission rows) — unlike DeleteAssignment/DeleteTeam, checkpoints have no
GitLab-side resource of their own to orphan (only the MRs bound to them
do, and those live on GitLab regardless), so no draft-only restriction.

### `func (Repo) SetCheckpointMilestoneID`

SetCheckpointMilestoneID persists the GitLab group milestone created for a
checkpoint (see Service.CreateCheckpoint's best-effort milestone-creation
step) — the write side of the milestone<->checkpoint mapping that
FindCheckpointByMilestone reads back on the Issue Hook.

### `func (Repo) FindCheckpointByMilestone`

FindCheckpointByMilestone resolves the checkpoint under assignmentID whose
gitlab_milestone_id matches milestoneID — the read side of the mapping,
used by the Issue Hook (ingestIssueEvent) to set gitlab_issues.checkpoint_id.
Returns ErrNotFound (not an error the caller needs to surface) when no
checkpoint has that milestone yet — the expected state for every
checkpoint until CreateCheckpoint's milestone creation has run for it.

### `func (Repo) FindOpenCheckpointForTeam`

FindOpenCheckpointForTeam resolves the checkpoint an incoming MR or
pipeline event should bind/mirror to: the lowest-position checkpoint under
the team's assignment that isn't already graded for this team. This is
deliberately the simple rule kind-herding-cookie.md allows ("bind to open
checkpoint") rather than branch-name parsing or any other inference from
the payload — a team only ever has one checkpoint "in flight" at a time in
the common case, and an already-graded checkpoint is never rebound.
Returns ErrNotFound if the assignment has no checkpoints configured yet.

### `func (Repo) ListCheckpointsForTeam`

ListCheckpointsForTeam returns every checkpoint under assignmentID, LEFT
JOINed against teamID's own project_team_checkpoints row (never another
team's) — the query the student-scoped "my checkpoints" surface reads,
called only after Service.GetMyProjectCheckpoints has already verified via
GetMyProject that the caller belongs to teamID. LEFT JOIN (not INNER) is
required here: a checkpoint with no submission yet from this team must
still appear, just with nil submission fields, rather than being silently
dropped from the list.

### `const teamCheckpointColumns`

─── project_team_checkpoints ───────────────────────────────────────────────

### `func (Repo) GetTeamCheckpoint`

GetTeamCheckpoint returns one team's submission row for one checkpoint.

### `func (Repo) ListTeamCheckpointsByCheckpoint`

ListTeamCheckpointsByCheckpoint lists every team's submission row for one
checkpoint — GET .../checkpoints/{checkpointID}/submissions.

### `func (Repo) UpsertTeamCheckpointMR`

UpsertTeamCheckpointMR inserts (or refreshes) a team's MR-as-submission
binding, keyed UNIQUE(team_id, checkpoint_id). newStatus is applied only
when non-nil (the caller maps MR state -> status transition — see
Service.bindMRToCheckpoint; states other than opened/merged leave the
existing status untouched, both on insert — where it defaults to 'open' —
and on a later update of the same row).

### `func (Repo) RecomputeCheckpointApprovals`

RecomputeCheckpointApprovals recounts project_team_checkpoints.approvals_count
for whichever checkpoint mrID is currently bound to (matched via
team_id+mr_iid — see UpsertTeamCheckpointMR), from distinct non-author
approving reviewers on gitlab_merge_requests.reviews jsonb array
(kind-herding-cookie.md §0.4's layer-1 enforcement — active on Free/CE and
Premium/Ultimate alike, since it depends only on the 'approval' kind,
not GitLab's own approvals API). A no-op when the MR isn't bound to any
checkpoint yet, or has no approval notes yet — the caller doesn't need to
check first.

### `func (Repo) UpdateTeamCheckpointCIStatus`

UpdateTeamCheckpointCIStatus mirrors a pipeline's status/id onto the team's
currently-bound submission row for checkpointID. Returns ErrNotFound (not
an error the caller need surface) when no submission row exists yet for
this checkpoint — nothing to mirror onto until an MR has bound it.

### `func (Repo) SetTeamCheckpointStatus`

SetTeamCheckpointStatus transitions a submission row's status inside the
caller's own transaction tx — Service.TryMergeCheckpoint uses this so the
status flip and its accompanying team notification commit atomically (see
its own doc comment for the full ordering reasoning). The WHERE clause
excludes rows already 'merged'/'graded' so a duplicate call (e.g. a raced
double-click) is a harmless no-op rather than a redundant overwrite.

Either already merged/graded (guard above) or the row doesn't
exist — either way, fetch the current row so the caller still
gets a sensible response instead of an error.

### `type DueCheckpointSnapshot`

─── Batch 6: deadline snapshot ─────────────────────────────────────────────

DueCheckpointSnapshot is one (team, checkpoint) pair past due_at that
hasn't been HEAD-snapshotted yet — gitlab.deadline_snapshot's own work
queue (see Repo.ListDueCheckpointsNeedingSnapshot).

### `func (Repo) ListDueCheckpointsNeedingSnapshot`

ListDueCheckpointsNeedingSnapshot returns every (team, checkpoint) pair
where the checkpoint's due_at has passed and this team has no snapshot on
file yet — either no project_team_checkpoints row at all (a team that
never submitted an MR against this checkpoint) or a row whose snapshot_at
is still null (LEFT JOIN, not INNER, is required for exactly that reason).
Only provisioned teams (gitlab_project_id set) are candidates — an
unprovisioned team has no repo to snapshot.

### `func (Repo) SnapshotTeamCheckpoint`

SnapshotTeamCheckpoint records team's HEAD sha as of "now" for
checkpointID — inserting a fresh project_team_checkpoints row if the team
never submitted an MR yet (status defaults to 'open'), or setting
snapshot_sha/snapshot_at on an existing row. COALESCE on both makes this
idempotent: a second call for the same team+checkpoint (this job's own
retry, or two cron ticks racing before the first's write is visible) never
overwrites an already-taken snapshot with a later HEAD — the snapshot must
be taken once, at (or as close as this cron's 5-minute cadence allows to)
the actual deadline, not refreshed on every later tick.

### `func (Repo) GradeTeamCheckpoint`

GradeTeamCheckpoint records an instructor's raw score/feedback and
transitions the submission to 'graded'. The late penalty is computed here,
once, from the raw score and the checkpoint's late_penalty_percent, so a
regrade always starts from raw and never compounds the penalty.

## repo_connection.go

### `const installationColumns`

─── gitlab_installations ─────────────────────────────────────────────────

### `func (Repo) GetInstallationByID`

GetInstallationByID returns one installation, scoped by both id and org_id
so a request can never resolve another org's row even with a guessed ID.

### `func (Repo) GetDefaultInstallation`

GetDefaultInstallation returns the org's current default installation, or
ErrNotFound if the org has never connected one — callers treat that as
"GitLab not configured for this org" rather than a logged error.

### `func (Repo) ListInstallations`

ListInstallations returns every installation in the org's pool, default
first — the settings page's list view.

### `func (Repo) CreateInstallationPAT`

CreateInstallationPAT adds a new named installation to the org's pool
using a verified Personal Access Token — completes synchronously, no
pending state. Becomes the org's default automatically when it's the
org's first installation (the partial unique index requires exactly one
default per org that has any installations at all).

### `func (Repo) UpdateInstallationPAT`

UpdateInstallationPAT replaces an existing installation's credentials
in-place with a freshly verified Personal Access Token — name and
is_default are untouched (renaming/re-defaulting are their own actions).

### `func (Repo) FinalizeInstallationOAuthCreate`

FinalizeInstallationOAuthCreate completes an installation-purpose OAuth
callback that's creating a brand-new pool entry: deletes the consumed
oauth_state row and inserts the installation with its new service-account
tokens, in one transaction so a mid-failure never leaves a consumable
state row behind.

### `func (Repo) FinalizeInstallationOAuthUpdate`

FinalizeInstallationOAuthUpdate completes an installation-purpose OAuth
callback that's reconnecting an existing pool entry (name/is_default
untouched), in the same consume-state-then-write transaction shape as the
create path above.

### `func consumeOAuthState`

consumeOAuthState deletes the state row a callback is completing —
returns ErrNotFound if it's already been consumed (double-submit/replay).

### `func (Repo) SetDefaultInstallation`

SetDefaultInstallation atomically moves the org's default flag onto id —
clears the current default, then sets the new one, in one transaction so
no window ever has zero or two defaults for the org.

### `func (Repo) UpdateInstallationVerification`

UpdateInstallationVerification records the result of a re-verify call
(POST /api/gitlab/installations/{id}/verify or the token-refresh job).

### `func (Repo) UpdateInstallationTokens`

UpdateInstallationTokens persists a refreshed OAuth access/refresh token
pair for the installation (called by the token-refresh job).

### `func (Repo) MarkInstallationExpired`

MarkInstallationExpired flags an installation whose OAuth refresh failed
(e.g. invalid_grant — the admin revoked access on the GitLab side).

### `func (Repo) ListExpiringOAuthInstallations`

ListExpiringOAuthInstallations returns OAuth-kind, active installations
whose access token expires before `before` — used by the token-refresh job.
PAT-kind installations are never returned: PATs have no refresh_token to
exchange, and access_token_expires_at stays NULL for them.

### `func (Repo) SetInstallationWebhookSecret`

SetInstallationWebhookSecret persists a newly generated webhook secret the
first time a team's provisioning flow needs one to register a project
hook (see Service.ensureWebhookSecret) — installations created before
Batch 3 have no secret on file yet, so this is generated lazily rather
than only at connect time.

### `func (Repo) SetInstallationWebhookMode`

SetInstallationWebhookMode flips webhook_mode to 'webhook' once a project
hook has actually been registered successfully — installations otherwise
default to 'poll' (migration 023's column default) until this fires, so
gitlab.poll_sync's self-healing sweep only ever treats an installation as
poll-only before its first successful hook registration, not forever after.

### `func (Repo) DeleteInstallationByID`

DeleteInstallationByID hard-deletes one pool installation. Returns
ErrCannotDeleteDefault if it's the org's current default and other
installations still exist — the admin must set a different one as default
first (SetDefaultInstallation) rather than leaving the org's "default"
concept dangling. Deleting an org's *only* installation is fine: it
returns the org to "GitLab not configured", the same ErrNotFound state
every installation-dependent code path already treats as expected.
project_assignments.installation_id's ON DELETE RESTRICT (migration 024)
separately blocks deleting one still pinned to a live assignment.

### `const connectionColumns`

─── gitlab_connections ────────────────────────────────────────────────────

### `func (Repo) GetConnection`

GetConnection returns a user's own GitLab connection, or ErrNotFound if
they haven't connected one.

### `func (Repo) FinalizeConnectionOAuth`

FinalizeConnectionOAuth completes a connection-purpose OAuth callback:
deletes the consumed oauth_state row and upserts the member's connection,
in one transaction.

### `func (Repo) UpdateConnectionTokens`

UpdateConnectionTokens persists a refreshed OAuth access/refresh token pair
for a member's connection (called by the token-refresh job).

### `func (Repo) MarkConnectionExpired`

MarkConnectionExpired flags a connection whose OAuth refresh failed (e.g.
the member revoked access on the GitLab side).

### `func (Repo) ListExpiringConnections`

ListExpiringConnections returns active connections whose access token
expires before `before` — used by the token-refresh job.

### `func (Repo) DeleteConnection`

DeleteConnection hard-deletes a member's own connection row (disconnect).

### `func (Repo) InsertOAuthState`

─── gitlab_oauth_states ───────────────────────────────────────────────────

InsertOAuthState persists a new PKCE flow's server-side state ahead of
redirecting the browser to GitLab's /oauth/authorize.

### `func (Repo) GetOAuthState`

GetOAuthState looks up a pending flow's state without consuming it — used
by the callback handler to decide how to complete the flow before the
finalize step deletes the row as part of its own transaction.

Unmarshal payload

Best-effort cleanup; the row's own TTL sweep (if any is added later)
is not required for correctness — expired states never validate.

### `func (Repo) GetOrgConfig`

─── gitlab_org_config ─────────────────────────────────────────────────────

GetOrgConfig returns the org's GitLab policy by reading org_settings.gitlab jsonb.
Returns ErrNotFound if no org_settings row exists; otherwise defaults to
AllowProjectOverride: true when the gitlab jsonb is empty or the key is missing.

Default when key is missing

Skip empty {}

### `func (Repo) UpsertOrgConfig`

UpsertOrgConfig sets the org's allow_project_override policy in org_settings.gitlab jsonb.

## repo_dashboard.go

### `func (Repo) GetTeamContributions`

Batch 4: contribution tracking & dashboards. Every query here reads
directly off the Batch 3 activity-mirror tables (gitlab_commits,
gitlab_merge_requests, gitlab_pipelines, gitlab_issues) — no rollup table,
per kind-herding-cookie.md §0.6's explicit ponytail deferral.

GetTeamContributions returns every member of teamID with their aggregated
commit count/additions/deletions, LEFT JOINed against gitlab_commits so a
member with zero commits still appears as a zero-row rather than being
absent — that absence-vs-zero distinction is what lets IsFreeRider be
computed as a plain CommitCount == 0 check below, with no separate query.

### `func (Repo) GetAssignmentLeaderboard`

GetAssignmentLeaderboard ranks every student across every team under
assignmentID by total commit count — the same LEFT JOIN shape as
GetTeamContributions, widened from one team to every team on the
assignment via gitlab_commits joined through project_teams.

### `func (Repo) GetAssignmentBurndown`

GetAssignmentBurndown returns every checkpoint under assignmentID with its
issue open/closed tally, via gitlab_issues.checkpoint_id — the exact join
migration 023's idx_gitlab_issues_burndown was built for. Correctly
returns an empty slice today: project_checkpoints has no rows until
Batch 5 ships checkpoint CRUD, and gitlab_issues.checkpoint_id is only
ever set by that same later batch's milestone->checkpoint mapping. Not a
stub — the query is right, there's nothing to match yet.

### `func (Repo) GetAssignmentDashboard`

GetAssignmentDashboard returns every team under assignmentID with its
rolled-up commit/MR/latest-pipeline/free-rider summary — the
assignment-wide counterpart to Batch 3's per-team, unaggregated
TeamActivityView. free_rider_count reuses the same "zero commits on this
team" signal as ContributionRow.IsFreeRider, counted via NOT EXISTS
rather than re-running GetTeamContributions per team.

### `func (Repo) GetTeamMembersByAssignment`

GetTeamMembersByAssignment returns every team member under assignmentID,
grouped by team_id — one query for the whole assignment (via the
denormalized project_team_members.assignment_id column, the same one the
UNIQUE(assignment_id, user_id) constraint relies on) instead of the
per-team ListTeamMembers round trip the assignment detail page used to
make once per team (Promise.all(teams.map(getProjectTeamMembers))).

### `func (Repo) GetTeamActivityByAssignment`

GetTeamActivityByAssignment returns every team's recent-activity feed
(same shape GetTeamActivity/TeamActivityView returns per-team) under
assignmentID in one query — a LATERAL json_agg per team for its most
recent commits/merge requests (capped at teamActivityLimit, the same cap
service_roster.go's GetTeamActivity uses) plus its latest pipeline,
instead of the per-team activity round trip the assignment detail page
used to make once per team (Promise.all(teams.map(getTeamActivity))).
row_to_json's column aliases match TeamActivityCommit/TeamActivityMergeRequest's
own json tags exactly, so each aggregated array unmarshals straight into
them below with no field-by-field mapping.

### `func (Repo) GetMyProject`

─── student-facing "my projects" (row-scoped) ─────────────────────────────

GetMyProject returns teamID only if userID actually belongs to it — the
join against project_team_members (not just project_teams.org_id) is the
row-scoping itself, so a student can never fetch a teammate-only or
another team's row by guessing its ID. Returns ErrNotFound (via scanTeam)
otherwise, identical to a team that doesn't exist at all from the
caller's point of view.

## repo_design.go

### `const designProposalColumns`

─── project_design_proposals / project_design_votes ──────────────────────
Batch 7 — see models.go's own "Batch 7" section.

### `func (Repo) CreateDesignProposal`

CreateDesignProposal inserts a new proposal from a team member.

### `func (Repo) GetDesignProposal`

GetDesignProposal returns a single org-scoped proposal.

### `func (Repo) ListDesignProposals`

ListDesignProposals returns every proposal a team has submitted against a
checkpoint, each with its vote count and whether callerUserID has voted,
highest-voted first — the ranked view voting exists to produce.

### `func (Repo) ListAllDesignProposalsForCheckpoint`

ListAllDesignProposalsForCheckpoint returns every team's proposals against
a checkpoint (not scoped to one team) — the staff view that decides which
proposal to accept, since AcceptDesignProposal is staff-only but staff are
never project_team_members themselves, so ListDesignProposals' membership
guard would always 404 for them.

### `func (Repo) VoteForProposal`

VoteForProposal casts callerUserID's vote — idempotent, a second vote from
the same user is a no-op rather than an error (ON CONFLICT DO NOTHING on
the (proposal_id, user_id) primary key).

### `func (Repo) RemoveVote`

RemoveVote retracts callerUserID's vote — also idempotent.

### `func (Repo) AcceptDesignProposal`

AcceptDesignProposal marks proposalID the accepted proposal for its
(checkpoint, team) pair, clearing any previously-accepted proposal for
that same pair first — in one transaction, so the migration 022 partial
unique index (at most one accepted proposal per team per checkpoint) is
never transiently violated between the clear and the set.

### `func (Repo) DeleteDesignProposal`

DeleteDesignProposal removes a proposal, scoped to its own submitter so a
team member can only withdraw their own.

## repo_report.go

### `const originalityReportColumns`

─── project_originality_reports ───────────────────────────────────────────

### `func (Repo) CreateOriginalityReport`

CreateOriginalityReport inserts a new pending scan run for an assignment —
the synchronous half of RequestOriginalityScan; the actual scan runs in
the gitlab.originality_scan job (see RunOriginalityScan).

### `func (Repo) GetOriginalityReportByID`

GetOriginalityReportByID loads a report by id alone — used internally by
the job handler, which only carries a report_id payload (see
GetAssignmentByID's own doc comment for the same org-scoping reasoning).

### `func (Repo) ListOriginalityReports`

ListOriginalityReports lists every scan run for an assignment, newest first.

### `func (Repo) SetOriginalityReportStatus`

SetOriginalityReportStatus transitions a report's status without touching
its progress counters — used for the pending->running and any->failed
transitions (see CompleteOriginalityReport for the success path, which
also records the final counts).

### `func (Repo) CompleteOriginalityReport`

CompleteOriginalityReport marks a scan run complete with its final counts.

### `func (Repo) DeleteOriginalityMatches`

─── project_originality_matches ───────────────────────────────────────────

DeleteOriginalityMatches clears a report's prior matches — called at the
start of RunOriginalityScan so a retried job (e.g. after a transient
archive-download failure mid-run) never leaves duplicate rows from its
first, incomplete attempt.

### `func (Repo) InsertOriginalityMatch`

InsertOriginalityMatch persists one file-pair whose similarity crossed
originalityMatchThreshold.

### `func (Repo) ListOriginalityMatches`

ListOriginalityMatches lists a report's matches, most similar first.

### `const handoffColumns`

─── project_handoffs ───────────────────────────────────────────────────────

### `func (Repo) UpsertHandoff`

UpsertHandoff creates a new handoff request, or resets an existing one
back to pending — UNIQUE(team_id, user_id) means a student can only ever
have one handoff record on file per team; retriggering (e.g. after a
failure, or picking a different mode/target) intentionally resets
mode/target/status/result rather than erroring, since "try again" is the
expected use of a second call here.

### `func (Repo) GetHandoffByID`

GetHandoffByID loads a handoff by id alone — used internally by the job
handler (see GetAssignmentByID's own doc comment for why).

### `func (Repo) SetHandoffStatus`

SetHandoffStatus transitions a handoff's status (pending->running,
any->failed) without touching its result fields.

### `func (Repo) CompleteHandoff`

CompleteHandoff records the resulting GitLab project's identity and marks
the handoff complete.

## repo_team.go

### `const assignmentColumns`

─── project_assignments ───────────────────────────────────────────────────

### `func (Repo) CreateAssignment`

CreateAssignment inserts a new draft assignment.

### `func (Repo) GetAssignment`

GetAssignment returns a single org-scoped assignment.

### `func (Repo) GetAssignmentByID`

GetAssignmentByID returns an assignment by id alone, with no org scoping —
used internally by job handlers, which only carry a team_id/assignment_id
payload and resolve org_id from the row itself, not from a request's claims.

### `type AssignmentScope`

AssignmentScope narrows ListAssignments. RootGroupID (when set) keeps only
projects on that group or any descendant; Scoped keeps only projects whose
group is in GroupIDs (group-less projects are then excluded).

### `func (Repo) ListAssignments`

ListAssignments lists an org's assignments narrowed by scope.

### `func (Repo) UpdateAssignment`

UpdateAssignment applies a partial patch (nil fields left untouched).

### `func (Repo) DeleteAssignment`

DeleteAssignment hard-deletes a draft assignment (cascades to its teams).
Blocked (ErrConflict) while any workspace still points at it.
Restricted to status='draft' — once published, real GitLab groups/forks
exist that a silent DB-only delete would orphan with no record left
behind; archiving (not deleting) is the right action for a live assignment,
and isn't part of Batch 2's scope.

### `func (Repo) SetAssignmentStatus`

SetAssignmentStatus transitions an assignment from `from` to `to`, failing
with ErrConflict if its current status doesn't match `from` (e.g. publish
called twice) and ErrNotFound if the assignment doesn't exist at all.

### `func (Repo) SetAssignmentTemplateID`

SetAssignmentTemplateID persists a template project's numeric ID the
first time it's resolved from a path-only assignment (see
Service.resolveTemplateProject), so later provisioning runs and reprovision
calls don't need to re-resolve the path against GitLab every time.

### `func (Repo) SetAssignmentInstallation`

SetAssignmentGroup persists the GitLab subgroup created for this
assignment the first time any of its teams is provisioned.
SetAssignmentInstallation pins (or, when installationID is nil, clears —
reverting to the org's default installation) which pool installation this
assignment's teams provision against. Org-scoped: callable directly from a
request handler (unlike SetAssignmentGroup below, only ever called from
the already-org-validated provisioning job path), so it must not let one
org repoint another org's assignment.

### `const teamColumns`

─── project_teams ──────────────────────────────────────────────────────────

### `type rowQuerier`

rowQuerier is satisfied by both *pgxpool.Pool and pgx.Tx, so single-row
inserts can run standalone or inside a caller's transaction.

### `func (Repo) CreateTeam`

CreateTeam inserts a new team under an assignment, provision_status='pending'.

### `func (Repo) GetTeam`

GetTeam returns a single org-scoped team.

### `func (Repo) GetTeamByID`

GetTeamByID returns a team by id alone — used internally by job handlers
(see GetAssignmentByID's own doc comment for why).

### `func (Repo) ListTeams`

ListTeams lists every team under an assignment.

### `func (Repo) ListTeamsNeedingSync`

ListTeamsNeedingSync returns every provisioned team (gitlab_project_id set)
that has at least one member row not yet reconciled with GitLab — the
gitlab.sync_members cron sweep's own work queue.

### `func (Repo) ListTeamsByGitlabProjectID`

ListTeamsByGitlabProjectID returns every team whose forked GitLab project
has this numeric ID. IDs are only unique per GitLab instance, so different
orgs can share one; the webhook receiver disambiguates by token.

### `func (Repo) GetTeamByOrgGitlabProjectID`

GetTeamByOrgGitlabProjectID resolves a team by (org, GitLab project ID).

### `func (Repo) SetTeamHookID`

SetTeamHookID persists the numeric ID of the project webhook registered
during provisioning (see Service.provisionTeamSteps) — checked on every
reprovision so a team's hook is only ever registered once.

### `func (Repo) ListTeamsNeedingPoll`

ListTeamsNeedingPoll returns every provisioned team whose installation
runs webhook_mode='poll' (no reachable webhook at all), or that has
received no webhook event in the last staleThreshold — i.e. a hook that
may be silently broken. The gitlab.poll_sync cron job's own work queue.

### `func (Repo) DeleteTeam`

DeleteTeam hard-deletes MindForge's own team row (cascades its members).
It does not archive or delete the underlying GitLab project — that would
silently destroy a team's real repo history from a simple DB action;
GitLab-side cleanup is a deliberate, explicit follow-up action this batch
doesn't build (no client.ArchiveProject call here).

### `func (Repo) SetTeamProvisionStatus`

SetTeamProvisionStatus records the provisioning job's current state.

### `func (Repo) SetTeamForkResult`

SetTeamForkResult persists the newly-forked GitLab project's identity.

### `func (Repo) UpdateTeamPagesURL`

UpdateTeamPagesURL records a freshly (re)detected GitLab Pages URL — see
service_webhook.go's maybeRefreshPagesURL, called after a pipeline
succeeds (Batch 6).

### `func (Repo) MarkTeamReady`

MarkTeamReady marks a team's provisioning fully complete.

### `const memberColumns`

─── project_team_members ───────────────────────────────────────────────────

### `func (Repo) AddTeamMember`

AddTeamMember inserts a new roster row, sync_status='pending'. Returns
ErrAlreadyOnTeam when the composite-FK-backed UNIQUE(assignment_id,
user_id) constraint rejects the insert (student already on a different
team for this assignment), or ErrConflict for any other uniqueness
violation (e.g. re-adding the same user to the same team).

### `func (Repo) GetTeamMember`

GetTeamMember returns one member row.

### `func (Repo) ListTeamMembers`

ListTeamMembers lists a team's roster, joined with users for display name/email.

### `func (Repo) ListMembersNeedingSync`

ListMembersNeedingSync returns a team's members not yet successfully added/
edited on GitLab (pending or previously failed — both worth retrying).

### `func (Repo) ListMembersRemoving`

ListMembersRemoving returns a team's members flagged for GitLab-side removal.

### `func (Repo) MarkMemberRemoving`

MarkMemberRemoving flags a member for GitLab-side removal by the next
sync_members run rather than deleting the row immediately (see
SyncStatusRemoving's own doc comment for why).

### `func (Repo) UpdateMemberSyncResult`

UpdateMemberSyncResult records the outcome of one add/edit/remove attempt.

### `func (Repo) DeleteTeamMember`

DeleteTeamMember hard-deletes a roster row — used both when removing a
member from a not-yet-provisioned team (nothing on GitLab to reconcile
first) and by SyncTeamMembers once a 'removing' member's GitLab access has
actually been revoked.

### `func (Repo) CreateTeamWithMembers`

CreateTeamWithMembers inserts a team and its initial roster in one
transaction — either every row lands or none does.

### `func CreateTeamWithMembersTx`

CreateTeamWithMembersTx is CreateTeamWithMembers inside a caller-owned
transaction, so a team can commit atomically with rows of another domain.

## routes.go

### `func New`

New builds the fully-wired gitlab Handler from the shared pool, config,
secrets vault, jobs registry, notifications service, and AI provider.
vault must be the same instance shared with the rest of the app (see
internal/api/router.go) so tokens encrypted here decrypt correctly
wherever else they're read (e.g. the token-refresh job in
cmd/server/main.go, built as its own standalone gitlab.Service the same
way assessment.New's job-only instance is built there). jobsRegistry is
used by Batch 2's provisioning/roster-sync flows to enqueue
gitlab.provision_team/gitlab.sync_members jobs. notifSvc is Batch 5's
generic notifications domain (internal/notifications), used by
service_checkpoint.go/service_webhook.go's peer-review and CI-alert flows.
aiProvider is Batch 8's AI MR reviewer dependency.

### `func (Handler) Service`

Service exposes the built *gitlab.Service so a sibling domain can consume
it as an optional dependency without gitlab importing that domain back —
e.g. internal/api/router.go passes this into labs.New's RepoPreparer slot
for the Batch 3 lab-container auto-clone hook. Mirrors authz.Handler's own
Service() accessor (internal/authz/handler.go), already used the same way
for calendarRouter/mentoringRouter's *.Service field.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the authenticated gitlab API onto the given router.
The caller is responsible for applying RequireAuth + RequireCSRF before
this. Installation management holds instance tokens, so it is owner-only
(admin.manage_security); connect/status/disconnect is
any authenticated org member managing their own personal connection;
the projects/teams provisioning surface (Batch 2) is staff (admin or
instructor) — these are day-to-day teaching operations, not admin-only
org configuration, per kind-herding-cookie.md §2's routes table.

Planning & task board moved to the workspace package — it now serves
real assigned work items instead of embedded fixtures (see
workspace/handler_planning.go, workspace/routes.go).

Project routes. Every route that names a project, team, checkpoint or
proposal also checks the caller's access to the owning project's group
(RequireProjectAccess): managers pass everywhere, mentors only on the
groups they mentor, and group-less workspace-origin projects are
manager-only.

Mid-project template updates + cross-team originality scan —
instructor-triggered.

Checkpoints + peer-review submissions — staff.

Settling a design/architecture review checkpoint — staff makes the
final call, same split as grade/merge above. The cross-team proposal
listing lives here too (not with the team-scoped one) since staff are
never project_team_members themselves.

Reads for staff and mentors (mentoring.view_students): the project lists,
one project, and its dashboards. Day-to-day teaching visibility, so
mentors get it too, but only for the projects of groups they mentor.

### `func (Handler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the OAuth callback — authenticated via the
gitlab_oauth_states row matched by the state param plus the session cookie
(SameSite=Lax rides the top-level redirect back; optionalAuth only loads
the claims, Callback rejects a missing or mismatched user) — and the
Batch 3 webhook receiver, authenticated via X-Gitlab-Token instead
(see handler_webhook.go).

## service.go

### `type Service`

Service is the gitlab domain's business logic layer. Batch 1 covered
installation (org-level PAT/OAuth credential) and per-user connection
(OAuth+PKCE) lifecycle; Batch 2 adds assignment/team/roster provisioning
(service_provision.go, service_roster.go) — later batches add
webhooks/checkpoints/dashboards/originality/handoff as their own
service_<concern>.go files alongside these.

aiProvider backs Batch 8's one-comment-per-MR reviewer
(service_ai_review.go) — the same ai.LLMProvider interface every other
AI-calling domain shares.

workItemLinker is Phase 4's ticket-key linking hook (service_webhook.go's
push/MR ingest calls it after each commit/MR upsert). Late-bound via
SetWorkItemLinker rather than a NewService parameter, the same reason
wiki.SetPageUpdateHook is late-bound (see that function's own doc
comment): workspace imports gitlab (for GitlabRefInfo/ClientForOrg), so
gitlab importing workspace back to type this field concretely would
cycle. Unlike wiki's pageUpdateHook (a package-level var, since wiki has
no natural single instance to hang it off), gitlab.Service already is
one instance the router holds — a struct field + setter avoids adding
global mutable state for the same late-bound purpose. Nil-safe: every
call site checks for nil before invoking it (no-op until Phase 4 wires
it in internal/api/router.go).

groups answers "who may touch this project's group". Set by New (the
HTTP path); the job-only Service built by NewService never authorizes
requests, so it stays nil there.

### `const GitlabRefKindBranch, GitlabRefKindMR, GitlabRefKindCommit`

GitlabRefInfo.Kind values — string-identical to workspace's own
GitlabRefBranch/GitlabRefMR/GitlabRefCommit constants (models_phase4.go),
duplicated as plain string literals for the same import-cycle reason as
ticketKeyPattern (service_webhook.go).

### `type GitlabRefInfo`

GitlabRefInfo is one commit/branch/MR reference discovered in a webhook
event, carrying just what WorkItemLinker.LinkGitlabRef needs to resolve and
link it — never the full mirrored row, so this package's own models don't
leak into workspace's public surface.

GitlabRefBranch | GitlabRefMR | GitlabRefCommit (workspace's own constants; passed as plain strings to avoid an import back)

branch name | MR iid (string) | commit sha

### `type WorkItemLinker`

WorkItemLinker is implemented by workspace.Service — see that package's
service_gitlab.go LinkGitlabRef for the resolve/ignore/status-automation
rules. Defined here (not in workspace) so this package can call it without
importing workspace, which would cycle (workspace imports gitlab).

### `func (Service) SetWorkItemLinker`

SetWorkItemLinker registers the Phase 4 ticket-linking hook — wired once in
internal/api/router.go to workspaceRouter.Service() (the first late-bound
dependency between the two packages; see workItemLinker's own doc comment
for why it's a field setter rather than wiki's package-level var pattern).

### `func (Service) ClientForOrg`

ClientForOrg resolves an org's default installation into a ready-to-use API
client — the same resolution clientFor(ctx, orgID, nil) already does,
exposed publicly for workspace's own GitLab provisioning/MR-reviewer-sync
call sites, which have no ProjectTeam/ProjectAssignment row to resolve an
override through.

### `func NewService`

NewService builds the gitlab Service. vault must be the same *secrets.Vault
instance the rest of the app shares (derived once from cfg.EncryptionKey),
so tokens encrypted by one request handler decrypt correctly in another.
jobsRegistry is used by service_provision.go/service_roster.go to enqueue
gitlab.provision_team/gitlab.sync_members jobs via the Job Management System.
notifSvc is the generic notifications domain (internal/notifications) —
Batch 5's peer-review/CI-alert flows (service_checkpoint.go,
service_webhook.go) call it directly rather than gitlab owning its own
notification table; nil-safety is not needed here since a notifications.Service
holds no optional state itself (always constructed alongside gitlab.Service —
see internal/api/router.go/cmd/server/main.go's wiring). aiProvider is
Batch 8's AI MR reviewer dependency — see Service's own field doc comment.

### `func (Service) resolveInstallation`

resolveInstallation looks up the installation a caller should use:
installationID's row when non-nil (an assignment's explicit override, org-
and id-scoped so a foreign-org ID can never resolve), else the org's
current default. Returns ErrNotFound if the org has never connected any
installation — callers treat that as "GitLab integration not configured
for this org," not a logged error.

### `func (Service) clientFor`

clientFor resolves an installation credential into a ready-to-use API
client — the org's default when installationID is nil, or that specific
pool entry when an assignment has pinned itself to one. Used by
VerifyInstallation and every team/project provisioning call site.

### `func (Service) clientForTeam`

clientForTeam resolves a team's assignment override (if any) and returns a
ready-to-use client — the common shape across checkpoint/webhook/roster/
handoff/poll code that only has a team in hand, not its assignment.

### `func (Service) GetStatus`

GetStatus returns the combined installation-pool + personal-connection
picture the settings page needs — never includes token material.

no personal connection yet

### `func (Service) InstallationExists`

InstallationExists returns ErrNotFound unless id is an installation of orgID
(org-scoped lookup, so a foreign-org id never resolves).

### `func (Service) ListInstallations`

ListInstallations returns every installation in the org's pool for the
admin settings page.

### `func (Service) SetDefaultInstallation`

SetDefaultInstallation moves the org's default flag onto id.

### `func (Service) GetOrgConfig`

GetOrgConfig returns the org's GitLab policy, defaulting
AllowProjectOverride to true when the org has never set one explicitly —
same absence-means-default convention as GetDefaultInstallation.

### `func (Service) SetOrgConfig`

SetOrgConfig sets the org's allow_project_override policy.

### `func (Service) VerifyInstallation`

VerifyInstallation re-checks a stored installation token against GET /user
and records the result.

### `func (Service) DeleteInstallation`

DeleteInstallation removes one installation from the org's pool. See
Repo.DeleteInstallationByID's own doc comment for the default/in-use guards.

### `func (Service) Disconnect`

Disconnect removes a member's own GitLab connection. Best-effort revokes
the token on GitLab's side first — a revoke failure (e.g. the instance is
briefly unreachable) does not block the local disconnect, since the point
of disconnecting is that MindForge stops being able to use the token
either way; on failure it simply lingers until its own natural expiry.

## service_ai_review.go

### `const jobAIReviewMR`

Job handler key — plain string literal, same reasoning as every other job
constant in this package (internal/jobs/handlers imports gitlab, so gitlab
cannot import handlers back). MUST stay in sync with
handlers.HandlerGitlabAIReviewMR in internal/jobs/handlers/constants.go.

### `const aiReviewMaxPromptTokens`

aiReviewMaxPromptTokens bounds the review prompt (system + MR + diffs) in
the model's own tokens, counted by the provider — large MRs get a truncated
review rather than an unbounded prompt/cost.

### `const aiReviewCharsPerToken, aiReviewMinCharsPerToken, aiReviewFitAttempts`

aiReviewCharsPerToken seeds the diff budget before the first count.

aiReviewMinCharsPerToken is the conservative ratio used when the
provider can't count (ai.ErrTokenCountUnsupported): code rarely packs denser.

aiReviewFitAttempts bounds the count-and-shrink rounds; proportional
shrinking lands under budget in one or two.

### `const aiReviewMaxFiles`

aiReviewMaxFiles bounds how many changed files are considered at all —
same reasoning as aiReviewMaxPromptTokens.

### `func (Service) enqueueAIReview`

enqueueAIReview enqueues gitlab.ai_review_mr for one MR row — called once,
off the MR's first "opened" webhook (service_webhook.go's
ingestMergeRequestEvent), never re-enqueued once AIReviewedAt is set.

### `func (Service) ReviewMergeRequest`

ReviewMergeRequest is the ai_review_mr job's body: fetches the MR's diff,
asks the AI for feedback, and posts it as a plain GitLab MR note — review
only, never a commit or a merge. No-ops (not an error) if the MR was
already reviewed (redelivery-safe) or the AI provider isn't configured for
this deployment.

team's fork isn't provisioned — nothing to fetch/comment on

### `func fitReviewPrompt`

fitReviewPrompt builds the largest review prompt that fits
aiReviewMaxPromptTokens: it counts a candidate with the provider and
shrinks the diff budget in proportion until the count fits. A provider
that can't count gets the conservative aiReviewMinCharsPerToken budget.

5% headroom so the next candidate lands under, not on, the budget.

### `func buildReviewPrompt`

buildReviewPrompt renders the MR title/description plus up to
aiReviewMaxFiles changed files' diffs, truncated to maxDiffChars total
(at a rune boundary) — deleted files are skipped (nothing to review),
everything else is included in changed order until either cap is hit.

## service_ai_review_test.go

### `type countingProvider`

countingProvider reports a token count proportional to the prompt length.

### `func TestFitReviewPromptShrinksToTokenBudget`

TestFitReviewPromptShrinksToTokenBudget: a dense diff (2 chars a token, so
the first 4-chars-a-token guess is twice too big) is cut until the counted
prompt fits without wasting most of the budget, and a provider that can't
count gets the conservative budget.

## service_checkpoint.go

### `func (Service) CreateCheckpoint`

─── Checkpoint CRUD (staff) ────────────────────────────────────────────────

CreateCheckpoint inserts a new checkpoint under an assignment. A
non-positive Position auto-assigns the next free position (append to the
end) so callers building a simple "add checkpoint" UI don't need to
compute it themselves. Best-effort creates a matching GitLab group
milestone (see maybeCreateGitlabMilestone) so issues tagged with it map
back to this checkpoint via the Issue Hook (ingestIssueEvent) — this is
what actually closes the checkpoint -> milestone -> issue -> burndown
chain; a failure here (assignment not provisioned yet, no installation,
API error) never blocks checkpoint creation itself.

The HTTP handler already defaults an omitted kind to
CheckpointKindMilestone, but that default belongs here too: the
column has no bare NOT NULL default fallback once a value is supplied
at all (migration 022's CHECK constraint rejects "" outright), so any
non-HTTP caller — a test, a future internal call — that leaves Kind
unset would otherwise fail the CHECK instead of getting the sane
default the handler gives every real request.

### `func (Service) maybeCreateGitlabMilestone`

maybeCreateGitlabMilestone creates a GitLab group milestone for a
newly-created checkpoint and stores its ID on gitlab_milestone_id — the
write side of the milestone<->checkpoint mapping FindCheckpointByMilestone
reads back on the Issue Hook. Best-effort only, same treatment as
maybeCreateEEApprovalRule: no installation, no client, the assignment's
GitLab subgroup not provisioned yet (GitlabGroupID nil — happens whenever
a checkpoint is created before the assignment's first team is
provisioned), or any API error all just log and leave gitlab_milestone_id
NULL, which is the correct, expected state until this succeeds.

### `func (Service) ListCheckpoints`

ListCheckpoints lists an assignment's checkpoints in position order, each
with every team's submission row against it embedded (see
Repo.ListCheckpoints's own doc comment).

### `func (Service) GetCheckpoint`

GetCheckpoint returns a single org-scoped checkpoint.

### `func (Service) UpdateCheckpoint`

UpdateCheckpoint applies a partial patch to a checkpoint.

### `func (Service) DeleteCheckpoint`

DeleteCheckpoint removes a checkpoint (cascades its submission rows).

### `func (Service) ListSubmissions`

─── Submissions (staff) ─────────────────────────────────────────────────────

ListSubmissions lists every team's submission row for a checkpoint.

### `func (Service) GradeSubmission`

GradeSubmission records an instructor's score/feedback for one team's
checkpoint submission, transitioning it to 'graded'. Grading intentionally
fires no notification in this batch (kind-herding-cookie.md §0.6's own
spirit — add one when a user actually asks for "notify me when graded",
not speculatively; getting a re-grade's dedupe_key right — a fresh
notification per grade change, not just per checkpoint — is a real design
question this batch doesn't need to answer yet).

### `func (Service) PostCheckpointComment`

PostCheckpointComment posts a staff comment directly onto the team's bound
merge request via GitLab's own notes API.

### `func (Service) TryMergeCheckpoint`

─── Merge gate (§0.4 — money/security-adjacent) ───────────────────────────

TryMergeCheckpoint is the merge gate: the one piece of logic in this whole
batch that actually approves a real code merge, so it is written
defensively. required_approvals lives on the checkpoint's parent
ProjectAssignment, not on ProjectCheckpoint itself — migration 023 gives
project_checkpoints no such column (confirmed by reading the migration
directly; a prior assumption that it lived there was wrong).

The approvals_count check happens entirely from a fresh DB read, before
any GitLab API call — never a stale in-memory value, and structured this
way (gate first, network call only after the gate passes) so the
rejection path is unit-testable with zero network/mock dependency: if
approvals_count is insufficient, this returns before ever touching
s.clientFor or client.MergeMergeRequest.

Ordering, reasoned through explicitly: the DB write that marks a
checkpoint 'merged' happens strictly AFTER a successful GitLab merge call,
never before and never concurrently with it.
  - If GitLab's merge call fails after a premature DB write, MindForge
    would show "merged" for a team whose code never actually merged — a
    false-positive state with no natural correction path.
  - Doing it the other way (GitLab merges, then the process crashes before
    the DB write lands) is self-healing instead: GitLab always fires a
    Merge Request webhook event on a real merge, and that event's normal
    ingest path (bindMRToCheckpoint -> UpsertTeamCheckpointMR) re-syncs
    mr_state='merged' the next time it's processed, independent of this
    function ever completing.

A false-positive "merged" with no recovery path is strictly worse than a
missed DB write with an automatic recovery path, so GitLab-call-first,
DB-write-second is the deliberate choice here.

Fresh read, immediately before the decision — never a value the caller
might have loaded earlier in the request.

Already merged (or graded past it) — nothing to do, and definitely
not a second merge call.

Merging is the submission gate: past due_at (or flagged late by the
commit-snapshot job) it is refused when the checkpoint disallows late work.

Only now, after GitLab confirms the merge: record the status
transition AND notify the team, together in one transaction — either
both land or neither does (see this function's own doc comment for the
full ordering reasoning; this is the "multi-table write in a
transaction" this batch's own rules call for).

### `func mrStateToCheckpointStatus`

─── MR-as-submission binding + approval enforcement (§0.4) ────────────────

mrStateToCheckpointStatus maps a GitLab MR state to the checkpoint status
transition it should cause (nil = leave the existing status untouched) —
per this batch's own scope decision, only opened->submitted and
merged->merged are modeled; closed/locked MRs don't move a checkpoint's
status (an instructor can still see the MR itself closed via mr_state).

### `func (Service) bindMRToCheckpoint`

bindMRToCheckpoint is Batch 5's MR-as-submission binding, called from
service_webhook.go's ingestMergeRequestEvent after the MR mirror upsert.
Binding rule (deliberately simple, per kind-herding-cookie.md's "bind to
open checkpoint" — no branch-name parsing or other cleverness): bind to
the lowest-position checkpoint under the team's assignment whose team-row
isn't already graded (Repo.FindOpenCheckpointForTeam). An assignment with
no checkpoints configured yet is correctly a no-op.

Recompute in case approval notes already exist against this MR (e.g.
it's reopening after prior review activity) — self-contained, cheap,
and idempotent, so it's safe to call unconditionally here too.

### `func (Service) maybeCreateEEApprovalRule`

maybeCreateEEApprovalRule implements kind-herding-cookie.md §0.4's layer-2
dual approval enforcement: when the org's GitLab tier is premium/ultimate,
also create a real GitLab approval rule on the team's project so GitLab
itself enforces the same requirement server-side. Fired once, at the
simpler of the two trigger points the plan allows ("checkpoint creation"
vs. "a checkpoint's MR-binding first activates") — first activation was
chosen because it already has the team's real GitlabProjectID in hand with
no extra lookups, whereas firing at checkpoint-creation time would need to
loop over every currently-provisioned team under the assignment (and still
miss any team provisioned later). Best-effort only: a Free/CE
installation, or any API error (rate limit, transient failure), must never
block anything — this is a nice-to-have server-side mirror, not the real
gate (TryMergeCheckpoint is).

### `func (Service) mirrorPipelineToCheckpoint`

─── Pipeline -> ci_status mirror ───────────────────────────────────────────

mirrorPipelineToCheckpoint updates the relevant project_team_checkpoints
row's ci_status/ci_pipeline_id for an incoming pipeline event, called from
service_webhook.go's ingestPipelineEvent. Simplest correct join, per this
batch's own scope decision: a pipeline webhook payload carries only a
sha/ref, not an MR reference, so rather than matching sha against every
checkpoint's snapshot_sha (not populated until Batch 6's deadline-snapshot
job exists), this mirrors onto the team's currently-open checkpoint — the
same FindOpenCheckpointForTeam rule MR-binding uses — since that's the one
row actually "in flight" for this team right now. A team with no open
checkpoint, or no submission row yet for it, simply has nothing to mirror
onto; neither case is an error.

### `func (Service) notifyTeam`

─── notification helpers ───────────────────────────────────────────────────

notifyTeam fires one notification to every member of team, best-effort —
failures are logged, never propagated, since a notification miss must
never fail webhook ingest (same "log and continue" treatment Batch 3 gives
FlagLateCommits/enqueueCommitStats errors).

### `func (Service) notifyUser`

notifyUser fires one notification to a single user, best-effort (see
notifyTeam's own doc comment for why failures are only logged).

### `func strPtr`

strPtr is a tiny local helper for taking the address of a string literal
inline (Go has no way to do this without a named variable) — used
throughout this file's notification construction.

## service_dashboard.go

### `func (Service) GetAssignmentDashboard`

Batch 4: contribution tracking & dashboards. Every method here is a thin,
org-scoped (or membership-scoped, for the student-facing ones) wrapper
over repo_dashboard.go's direct aggregation queries — mirrors
GetTeamActivity's own org-scope-then-read shape from service_roster.go.

GetAssignmentDashboard returns the assignment-wide, per-team
commit/MR/pipeline/free-rider summary for the staff+mentor dashboard,
with each team's member roster and recent-activity feed embedded (see
Repo.GetTeamMembersByAssignment/GetTeamActivityByAssignment's own doc
comments) — two extra queries for the whole assignment, never one per
team, so the frontend detail page no longer needs to fan out
getProjectTeamMembers/getTeamActivity across every team itself.

### `func (Service) GetTeamContributions`

GetTeamContributions returns one team's per-student contribution
aggregation (including free-rider flags) for the staff+mentor view.

### `func (Service) GetTeamOwnership`

GetTeamOwnership returns the staff view of a team's per-file ownership —
same existence guard as GetTeamContributions.

### `func (Service) GetAssignmentBurndown`

GetAssignmentBurndown returns an assignment's checkpoint-linked issue
burndown — empty until Batch 5 seeds project_checkpoints and maps issues
to them (see Repo.GetAssignmentBurndown's own doc comment).

### `func (Service) GetAssignmentLeaderboard`

GetAssignmentLeaderboard returns every student's ranked commit totals
across every team under an assignment.

### `func (Service) GetAssignmentOwnership`

─── student-facing "my projects" (row-scoped to the caller's own user_id) ─

GetAssignmentOwnership returns every team's per-file ownership under an
assignment (staff view).

### `func (Service) GetTeamCheckpoints`

GetTeamCheckpoints is GetMyProjectCheckpoints without the per-user
membership check — for callers (workspace) that already authorised the
caller against the owning project.

## service_deadline.go

### `const jobDeadlineSnapshot`

Job handler key for this file's job — see service_provision.go's own
jobProvisionTeam doc comment for why these are plain string literals
rather than a shared constants import. MUST stay in sync with
handlers.HandlerGitlabDeadlineSnapshot in
internal/jobs/handlers/constants.go.

### `func (Service) SnapshotDueCheckpoints`

SnapshotDueCheckpoints is the gitlab.deadline_snapshot job body (cron
*/5min, cmd/server/main.go): finds every checkpoint past its due_at whose
team hasn't been snapshotted yet, and records that team's current HEAD sha
on the assignment's default branch as the deadline snapshot.

From that point on, no separate late-flagging step is needed here:
service_webhook.go's ingestPushEvent already calls Repo.FlagLateCommits on
every incoming commit (wired since Batch 3 — confirmed directly against
repo_activity.go rather than assumed), which flags is_late/increments
late_commit_count purely off snapshot_at being non-null. This job's entire
job is taking that one snapshot; it does no late-flagging of its own.

## service_design.go

### `func (Service) SubmitDesignProposal`

─── Batch 7: design proposals & voting ────────────────────────────────────
Submitting/listing/voting is any team member (membership verified via
Repo.GetMyProject, same guard GetMyProjectContributions/
GetMyProjectCheckpoints already use). Accepting a proposal is staff-only —
same split as GradeSubmission/MergeSubmission (routes.go's Batch 5
section): staff makes the final call, students propose and vote.

SubmitDesignProposal lets a team member propose a design/architecture for
a checkpoint. Verifies the caller belongs to teamID and that checkpointID
actually belongs to that team's assignment, so a proposal can never be
filed against a checkpoint from an unrelated assignment.

### `func (Service) ListDesignProposals`

ListDesignProposals returns a team's proposals against a checkpoint,
ranked by vote count — same membership guard as SubmitDesignProposal.

### `func (Service) ListDesignProposalsForCheckpoint`

ListDesignProposalsForCheckpoint is the staff view of every team's
proposals against a checkpoint — no membership guard needed, this is
called from a staff-only route (routes.go's Batch 7 section).

### `func (Service) VoteForProposal`

VoteForProposal casts the caller's vote — verifies they belong to the
proposal's own team before recording it.

### `func (Service) RemoveVote`

RemoveVote retracts the caller's vote — same membership guard.

### `func (Service) AcceptDesignProposal`

AcceptDesignProposal is the staff-only call that settles a design/
architecture review checkpoint on one team's winning proposal — notifies
the whole team, best-effort, same treatment notifyTeam's other call sites
give a notification failure (never blocks the accept itself).

### `func (Service) DeleteDesignProposal`

DeleteDesignProposal lets a team member withdraw their own proposal.

### `func (Service) ProposalTeamID`

ProposalTeamID returns the team a proposal belongs to, so callers that
scope by another aggregate (workspace) can verify ownership.

## service_errors_db_test.go

### `func TestDeleteAssignment_DBFailureIsWrappedNotSentinel`

A DB failure inside DeleteAssignment must surface as a wrapped error, never
be misreported as ErrNotFound/ErrConflict.

### `func TestMarkTeamProvisionFailed_PersistsStatus`

markTeamProvisionFailed must persist the failed status and cause.

### `func TestDeleteAssignment_ScanFailureIsWrappedNotSentinel`

The "check exists" Scan inside DeleteAssignment runs only when the DELETE
affects zero rows. Cancelling the context as the second connection is
acquired lets the DELETE succeed and fails exactly the Scan step.

### `func TestRecordMemberSyncResult_PersistsFailure`

recordMemberSyncResult must persist a failed roster sync status and cause.

## service_handoff.go

### `const jobHandoff`

Job handler key for this file's job — see service_provision.go's own
jobProvisionTeam doc comment for why these are plain string literals
rather than a shared constants import. MUST stay in sync with
handlers.HandlerGitlabHandoff in internal/jobs/handlers/constants.go.

### `func ValidateHandoffRequest`

ValidateHandoffRequest checks the request shape (no I/O) and returns
per-field messages; empty means valid. Shared by the staff route and the
workspace owner route so both validate before any GitLab side effect.

### `func (Service) userClientFor`

userClientFor resolves a member's own GitLab connection into an API client
against the org's default installation (personal connections are scoped to
one host per org). ErrNotFound when the member has not connected GitLab.

### `func (Service) ClientForTeam`

ClientForTeam resolves the GitLab client of the team's assignment
installation â€” never the org default, which may be a different host.

### `func (Service) verifyHandoffNamespace`

verifyHandoffNamespace proves the target namespace is visible to the
recipient by looking it up with their own GitLab token.

### `func (Service) RequestHandoff`

RequestHandoff validates the request and creates/resets a project_handoffs
row, then enqueues gitlab.handoff — one job per (team, user), per
kind-herding-cookie.md §3's job table. No idempotency key: unlike the
automatic provisioning triggers, a handoff is always an explicit
staff/student action — ReprovisionTeam's same reasoning applies (an
explicit retry should always get a fresh attempt, never silently no-op
against a stale key).

### `func (Service) RunHandoff`

RunHandoff is the gitlab.handoff job body: forks or transfers the team's
project into the requested target namespace per handoff.Mode (§0.5 —
selectable per action, no hardcoded default beyond whatever the caller
already chose when requesting it).

### `func (Service) runHandoffSteps`

runHandoffSteps performs the actual GitLab-side move/fork and returns the
resulting project's identity for CompleteHandoff to persist.

A completed workspace's repo is archived (read-only); lift that only now,
after request validation, right before the move/fork.

Transfer moves the team's existing project itself into the target
namespace — same GitLab project ID, new path_with_namespace/web_url.

Refresh the team's own path/URL so MindForge's own links keep
working post-transfer — same project ID, so SetTeamForkResult's
"persist a project's identity" shape fits without a new method.

Fork creates a new, independent project in the target namespace,
keeping history via the fork relationship — kind-herding-cookie.md
§0.5/§0 decision #3's "the fork path for handoff reuses the
existing ForkProject." The team's own project/row is deliberately
untouched: the team keeps its MindForge-managed repo exactly as-is.

The source stays the team's read-only record: restore what completion did.

## service_labs.go

### `const labWorkdir`

labWorkdir must match internal/labs/service_files.go's own labWorkdir
constant ("/home/labuser/work") — every lab container's fixed, writable
working directory. Duplicated as a literal rather than shared: labs is
unexported there, and adding a shared constants package for one string
isn't worth the extra package for what it saves.

### `func (Service) PrepareLabRepo`

PrepareLabRepo satisfies labs.RepoPreparer (defined in internal/labs, the
consumer package — internal/api/router.go wires *Service into labs.New's
RepoPreparer slot via gitlabRouter.Service()). Returns an empty script
with a nil error whenever there's nothing to clone: no project_team_id on
this session, the team's project hasn't been forked yet, or the student
hasn't connected their own GitLab account — labs.Service.runRepoClone
records that as repo_clone_status='skipped', never a failure. Only an
actual unexpected error (DB unreachable, token won't decrypt) returns a
non-nil error, which runRepoClone records as repo_clone_status='failed' —
either way the student's session is never blocked.

session isn't bound to any GitLab-backed project team

team's repo hasn't finished provisioning yet

student hasn't connected their own GitLab account

A short-lived git identity (this container is destroyed at session end,
taking the embedded token with it — see RepoPreparer's own doc comment)
plus a fresh clone into the lab's fixed workdir. rm -rf first so a
re-provision (reset/warm-pool reuse) never fails on a stale non-empty
directory from a prior clone attempt.

### `func (Service) sessionProjectTeamID`

sessionProjectTeamID reads lab_sessions.project_team_id directly — a
cross-domain read via the pool this package shares with the rest of the
app, since RepoPreparer's interface (defined in labs) only passes plain
IDs, not a labs.LabSession value, and gitlab must not import labs (that
import would run the wrong direction: labs is the consumer of this
package's interface, not a dependency of it).

### `func credentialedCloneURL`

credentialedCloneURL embeds token as an HTTPS Basic credential in webURL
(GitLab accepts any username paired with a valid OAuth/PAT token over
HTTPS — "oauth2" is the conventional placeholder GitLab's own docs use),
scoped to just this one clone: the credential lives only in the
container's argv/git-config for the container's lifetime, never written
to a persisted credential store.

### `func labRepoDirName`

labRepoDirName derives a clone directory name from the project's web URL
(its final path segment, e.g. "team-slug") so each team's clone lands in
its own subdirectory of labWorkdir rather than colliding with a lab's own
pre-seeded scaffold files.

### `func shellQuote`

shellQuote wraps s in single quotes for safe use inside a `bash -c`
script, escaping any single quotes in s itself. Mirrors the escaping
internal/labs.DockerContainerService.Exec/Start and
internal/assessment's own shellQuote already do for the same reason.

## service_oauth.go

### `func (Service) CreateInstallationPAT`

CreateInstallationPAT validates a Personal Access Token and adds it to the
org's installation pool as a new named entry — completes synchronously, no
redirect round trip. oauthClientID/oauthClientSecret are optional even
under a PAT install: setting them lets members personally connect via
OAuth even though this installation itself authenticated with a plain
token.

### `func (Service) UpdateInstallationPAT`

UpdateInstallationPAT re-verifies a Personal Access Token and replaces an
existing pool entry's credentials in-place.

### `func (Service) verifyAndEncryptPAT`

Tier detection failing is not fatal to installing — default to free
and let a later re-verify refine it.

### `func (Service) StartInstallOAuth`

StartInstallOAuth begins the installation-purpose OAuth+PKCE flow: an org
admin registers a GitLab OAuth Application themselves (client_id, and a
secret if it's a confidential app) and this call stores that plus a fresh
PKCE pair in gitlab_oauth_states, returning the URL to redirect the
admin's browser to. GET /api/gitlab/callback (purpose=installation)
completes it. installationID nil creates a new pool entry named name;
non-nil reconnects that existing entry (name is ignored — reconnecting
never renames).

### `func (Service) StartConnect`

StartConnect begins a member's personal OAuth+PKCE connection flow,
reusing the OAuth Application already registered on the org's default
installation — see Service.userClientFor's own doc comment for why
personal connections don't carry their own installation selection.
Returns ErrNoOAuthApp if that installation has none configured, or
ErrNotFound if there's no default installation at all yet — either way
the caller surfaces "ask your admin to connect GitLab first."

### `func (Service) CompleteCallback`

CompleteCallback finishes whichever flow `state` belongs to: exchanges the
authorization code for tokens against the flow's own stored base_url and
OAuth Application credentials, verifies the resulting identity, and
persists the installation or connection row accordingly. Returns the
purpose so the HTTP handler knows which frontend page to redirect back to.

### `func (Service) RefreshExpiringTokens`

RefreshExpiringTokens refreshes OAuth-kind installation and connection
tokens expiring within `window` — called by the gitlab.token_refresh cron
job. A refresh failure (e.g. invalid_grant because the token was revoked
on GitLab's side) flags the row status='expired' rather than retrying
forever; the org admin / member sees "reconnect" the next time they load
the settings page's status view.

## service_originality.go

### `const jobOriginalityScan`

Job handler key for this file's job — see service_provision.go's own
jobProvisionTeam doc comment for why these are plain string literals
rather than a shared constants import. MUST stay in sync with
handlers.HandlerGitlabOriginalityScan in
internal/jobs/handlers/constants.go.

### `const originalityScanTimeoutMS`

originalityScanTimeoutMS is generous — downloading every team's (+ the
template's) repository archive and running the pairwise shingle/Jaccard
comparison can run long for an assignment with many teams. Raised from
300000 (300s) to 900000 (900s) alongside originality.go's
maxOriginalityFileBytes (512KB -> 2MB) and maxOriginalityFilesPerProject
(300 -> 600): both the pairwise file-compare count (files^2) and the
per-file shingle-set size scale with those caps, so the worst-case
comparison cost can grow well beyond the 4x a naive "doubled both caps"
estimate suggests — 900s covers that with headroom. There is no
job-queue-level ceiling on TimeoutMS (internal/jobs/worker.go applies it
directly as the job's context deadline), so raising this is safe.

### `func (Service) RequestOriginalityScan`

RequestOriginalityScan creates a pending report row for assignmentID and
enqueues the gitlab.originality_scan job to actually run it — the same
synchronous-request/async-run shape every other long-running GitLab
operation in this package uses (ProvisionTeam, handoff).

### `func (Service) ListOriginalityReports`

ListOriginalityReports lists every scan run for an assignment (newest
first), each with its own matches inlined — GET .../originality.

### `type originalitySource`

originalitySource is one project's extracted source, pre-shingled once per
file — either a real team (TeamID set) or the assignment's template
project (TeamID nil, matching project_originality_matches.team_b_id's own
nullable-means-template convention).

file path -> shingle set

### `func (Service) RunOriginalityScan`

RunOriginalityScan is the gitlab.originality_scan job body: downloads
every ready team's repository archive (plus the template's, if the
assignment has one resolved) via Client.DownloadArchive, extracts source
files via ExtractSourceFiles, and pairwise-compares every distinct pair
(team vs team, and team vs template) via Shingles/JaccardSimilarity,
persisting matches at or above originalityMatchThreshold. Idempotent to
re-run: it deletes this report's own prior matches first, so a retried job
(e.g. after a transient download failure mid-run) never doubles up rows.

### `func (Service) runOriginalityScanSteps`

unprovisioned team — nothing to download yet

team_a_id must be non-null (migration 023's NOT NULL) —
whichever side of the pair is a real team goes there; when
both are real teams the assignment is arbitrary, since the
comparison itself is symmetric.

### `func (Service) compareOriginalitySourcePair`

compareOriginalitySourcePair runs every fileA x fileB comparison between
two projects' pre-shingled source and persists any match at or above
originalityMatchThreshold. O(|filesA| * |filesB|) — bounded on each side by
ExtractSourceFiles' own maxOriginalityFilesPerProject cap.

### `func sampleSnippet`

sampleSnippet keeps a short preview of a matched file for the instructor
report UI — not the whole file (some run hundreds of lines), just enough
to recognize it at a glance.

## service_poll.go

### `const pollStaleThreshold`

pollStaleThreshold is how long a provisioned team can go without a
received webhook event before poll_sync treats its hook as possibly
broken and re-lists activity directly from the API. Set above the cron's
own 10-minute cadence (kind-herding-cookie.md §3) so a healthy team with a
working hook isn't re-polled on every tick.

### `func (Service) PollSync`

PollSync is the gitlab.poll_sync cron job body — a self-healing pull for
installations running webhook_mode='poll' (no webhook reachable at all,
e.g. the GitLab instance can't reach this app) or any provisioned team
that hasn't received a webhook event recently despite being ready (a
silently broken hook). It re-lists commits/merge requests/pipelines/issues
straight from the GitLab API and upserts them through the exact same repo
methods the webhook path uses, so a team never sees different data
depending on which path happens to be working.

## service_provision.go

### `const jobProvisionTeam, jobSyncMembers`

Job handler keys — string literals (not a shared constants package
reference) because internal/jobs/handlers imports this package to build
its GitlabProvisionTeamHandler/GitlabSyncMembersHandler, so this package
cannot import handlers back without a cycle. Matches the same pattern
internal/assessment/handler_attempt.go uses for "eval.subjective". These
two literals MUST stay in sync with handlers.HandlerGitlabProvisionTeam
and handlers.HandlerGitlabSyncMembers in internal/jobs/handlers/constants.go.

### `const provisionTeamTimeoutMS`

provisionTeamTimeoutMS bounds one provision_team job run — forking +
polling import status can take longer than the job system's 30s default.

### `func (Service) markTeamProvisionFailed`

─── assignment CRUD ────────────────────────────────────────────────────────

CreateAssignment inserts a new draft assignment. Publishing (see
PublishAssignment) is a separate, explicit instructor action — nothing
here touches GitLab.
markTeamProvisionFailed records why provisioning failed. A failed write is
logged, not returned, so the caller still sees the original provisioning error.

### `func (Service) validateInstallationOverride`

validateInstallationOverride enforces gitlab_org_config.allow_project_override
before letting a non-nil installation override onto an assignment;
clearing one back to nil (follow the org default) is always allowed
regardless of policy — the policy gates picking a non-default host, not
un-picking one. Also doubles as tenant isolation for the field:
GetInstallationByID is org+id scoped, so a foreign-org id resolves
ErrNotFound rather than silently attaching to the wrong org's credential.

### `func (Service) SetAssignmentInstallation`

SetAssignmentInstallation pins (installationID non-nil) or clears (nil,
reverting to the org's default installation) which pool entry this
assignment's teams provision against. A dedicated action rather than a
field on UpdateAssignment's AssignmentPatch: that patch is COALESCE-based
(nil means "leave untouched"), which can't express "explicitly clear back
to default."

### `func (Service) GetAssignment`

GetAssignment returns a single org-scoped assignment.

### `func (Service) ListAssignments`

ListAssignments lists the projects the caller may see: managers see every
project in the org (including group-less workspace-origin ones); mentors see
only projects whose group is in their mentored subtree. groupID, when set,
narrows to that group and its subtree and requires mentor access to it.

### `func (Service) ListGroupAssignments`

ListGroupAssignments lists the projects of a group and its subtree. The
caller has already been authorized on the group.

### `func (Service) UpdateAssignment`

UpdateAssignment applies a partial patch to an assignment's editable fields.

### `func (Service) DeleteAssignment`

DeleteAssignment removes a draft assignment (see Repo.DeleteAssignment's
own doc comment for why published ones can't be deleted this way).

### `func (Service) PublishAssignment`

PublishAssignment transitions a draft assignment to active and enqueues
gitlab.provision_team for every team already created under it. Teams
created after publish are enqueued individually by CreateTeam instead, so
this only needs to catch teams that pre-date the publish action.

### `func (Service) CreateTeamWithMembers`

─── team CRUD ──────────────────────────────────────────────────────────────

CreateTeamWithMembers creates a team plus its initial roster atomically
(each user as a developer-level member added by userID), then enqueues
provisioning when the assignment is already active. A new team has no
GitLab project yet, so no member sync is needed.

### `func (Service) CreateTeamWithMembersTx`

CreateTeamWithMembersTx does everything CreateTeamWithMembers does except
enqueue provisioning, inside the caller's transaction. It locks the
assignment row, rejects archived assignments with ErrConflict, and reports
whether the assignment is active — the caller then calls
EnqueueNewTeamProvision after commit.

### `func (Service) EnqueueNewTeamProvision`

EnqueueNewTeamProvision enqueues provisioning for a just-committed team;
failure is logged (staff can reprovision) rather than failing the create.

### `func (Service) ListTeams`

ListTeams lists every team under an assignment.

### `func (Service) DeleteTeam`

DeleteTeam removes MindForge's own team row (see Repo.DeleteTeam's own doc
comment for why the underlying GitLab project is left untouched).

### `func (Service) ReprovisionTeam`

ReprovisionTeam force-enqueues a fresh gitlab.provision_team job with no
idempotency key — unlike the automatic publish/create triggers (which key
on "gl-prov-"+teamID to avoid a double-fork race), a staff member
explicitly retrying a team always gets a new attempt even though the
original job's idempotency key is still on file.

### `func (Service) ProvisionTeam`

─── provisioning (gitlab.provision_team job body) ─────────────────────────

ProvisionTeam runs the full per-team provisioning flow: ensure the
assignment's subgroup exists, fork the template project into it, poll the
fork's import until finished, protect the default branch, and sync roster
membership. Called by the gitlab.provision_team job handler. Safe to run
more than once for the same team — each step only acts when its
precondition (no subgroup yet / no fork yet) still holds, so a retry after
a partial failure or an explicit reprovision resumes rather than redoing
completed work.

### `func (Service) provisionTeamSteps`

── resolve + validate the template (once; persists template_project_id
back onto the assignment the first time it's only given as a path) ──

── ensure the assignment's subgroup exists (once per assignment) ──

── ensure this team's fork exists ──

Forks inherit the source's visibility by default; force it back to
the assignment's configured visibility (never public — §0 decision #3).

── register the activity webhook (once per team) ──

### `func (Service) registerTeamWebhook`

registerTeamWebhook registers the org's Batch 3 activity hook
(push/merge_requests/pipeline/issues/note events — see
client_hooks.go's AddProjectHook) against a freshly forked team project
and persists the resulting hook ID. Idempotent to call again: guarded by
team.GitlabHookID == nil in provisionTeamSteps above, so a retry after a
partial failure never registers a second hook.

A hook now genuinely exists for this installation — stop treating it as
poll-only (see SetInstallationWebhookMode's own doc comment). Best-effort:
a failure here doesn't undo the hook registration above.

### `func (Service) ensureWebhookSecret`

ensureWebhookSecret returns the resolved installation's webhook secret in
plaintext (and its ID, so the caller doesn't need a second lookup),
generating and persisting one (encrypted via s.vault) the first time it's
needed — installations created before Batch 3 have no secret on file yet,
so this is lazy rather than only ever set at connect time.

reuses oauth.go's random-hex generator; same entropy needs, no reason for a second implementation

### `func (Service) webhookURL`

webhookURL is the public endpoint GitLab delivers project hook events to —
see handler_webhook.go / routes.go's RegisterPublicRoutes.

### `func (Service) resolveTemplateProject`

resolveTemplateProject looks up the assignment's template project — by
numeric ID if one is already on file, or by path (persisting the resolved
ID back onto the assignment) when the assignment was only ever given a
path. Also enforces kind-herding-cookie.md §0 decision #3: the template
must be private or internal, never public, since a public template would
leak into the visibility of every team's fork.

### `func (Service) pollImportFinished`

pollImportFinished waits for a fresh fork's import_status to leave the
"in progress" states. GitLab omits import_status entirely (empty string)
or reports "none" for forks that complete synchronously — both are
treated the same as "finished".

## service_roster.go

### `const syncMembersTimeoutMS`

syncMembersTimeoutMS bounds one sync_members job run.

### `func (Service) recordMemberSyncResult`

ListTeamMembers lists a team's roster.
recordMemberSyncResult persists one member's roster sync outcome. A failed
write is logged rather than returned so the sweep keeps processing the
remaining members.

### `const teamActivityLimit`

teamActivityLimit bounds each of GetTeamActivity's three reads — matches
the "simple ORDER BY ... LIMIT 20" scope in kind-herding-cookie.md §7;
no pagination, since this is a detail-view feed, not a list page.

### `func (Service) GetTeamActivity`

GetTeamActivity returns a team's recent commit/MR/pipeline mirror for the
read-only activity feed on the team detail view — org-scoped through the
same GetTeam check ListTeamMembers uses above. Three independent reads,
no aggregation: contribution scoring/leaderboards are Batch 4's dashboard
scope, not this one.

### `func (Service) AddTeamMember`

AddTeamMember adds userID to team as role/accessLevel, sync_status='pending'.
If the team already has a forked GitLab project, a sync_members job is
enqueued right away; otherwise the member just accumulates pending until
ProvisionTeam's own final SyncTeamMembers call picks up everyone at once.

Leads are the project's staff, not roster students.

### `func (Service) RemoveTeamMember`

RemoveTeamMember removes userID from team. If the team's project hasn't
been forked yet there's nothing on GitLab to reconcile, so the row is
deleted outright; otherwise it's flagged sync_status='removing' and a
sync_members job actually revokes GitLab access before the row is deleted
(see SyncTeamMembers) — the local record is never removed before GitLab
access is confirmed gone.

### `func (Service) RequestSync`

RequestSync enqueues an on-demand roster sync for a provisioned team —
the same job the 30-min cron sweep and every add/remove-member call
already trigger automatically.

### `func (Service) enqueueSyncMembers`

enqueueSyncMembers deliberately carries no idempotency key: unlike
provisioning (a one-time-per-team operation, safe to key permanently on
"gl-prov-"+teamID), roster sync is meant to run repeatedly over a team's
whole lifetime — a fixed key would let only the very first sync job ever
run. SyncTeamMembers is idempotent to call repeatedly, so stacking a few
redundant jobs for the same team is harmless.

### `func (Service) SyncTeamMembers`

SyncTeamMembers reconciles project_team_members against a team's actual
GitLab project membership: adds/edits members not yet synced, and removes
(both on GitLab and locally) members flagged sync_status='removing'.
Members whose MindForge user has no gitlab_connections row are marked
sync_status='failed' — there's no GitLab identity to add them with, so the
failure just sits visible on the roster.

nothing to reconcile until the team's fork exists

Removals first, so a member removed then immediately re-added within
the same sweep ends up correctly present rather than removed after.

No connection on file means there was never a GitLab identity to
remove in the first place — the local row can go regardless.

### `func (Service) SyncAllPendingTeams`

SyncAllPendingTeams is the gitlab.sync_members cron sweep's entry point:
every provisioned team with at least one member row not yet reconciled.
Per-team failures are logged and skipped rather than aborting the whole
sweep, so one org's installation hiccup doesn't block every other org's
roster reconciliation.

## service_template.go

### `const jobTemplateSync`

Job handler key for this file's job — see service_provision.go's own
jobProvisionTeam doc comment for why these are plain string literals
rather than a shared constants import. MUST stay in sync with
handlers.HandlerGitlabTemplateSync in internal/jobs/handlers/constants.go.

### `func (Service) RequestTemplateSync`

RequestTemplateSync enqueues the gitlab.template_sync job for an
assignment — instructor-triggered, no cron entry: pushing template updates
into every team's fork mid-project is a deliberate call an instructor
makes, not something that should fire on a schedule.

### `func (Service) RunTemplateSync`

RunTemplateSync is the gitlab.template_sync job body: opens one cross-fork
merge request per ready team, from the template's default branch into the
team's own fork, reusing the fork relationship every team already has from
provisioning (kind-herding-cookie.md §0 decision #3) rather than any manual
patch/cherry-pick pipeline.

Fan-out shape: one job, looping internally over every team and isolating
each team's failure — matching this codebase's own "one trigger, many
targets" convention (internal/jobs/handlers/batch_import.go: one job, loop
over every pending row, log-and-continue per row) rather than enqueuing
one job per team. A template sync is bounded by an assignment's team count
(tens, not thousands), so there's no queue-fairness reason to split it the
way per-commit/per-webhook work is split.

unprovisioned team — nothing to sync into yet

Nothing to merge — this team's fork is already up to date
with the template's default branch. Not a failure.

## service_webhook.go

### `const jobIngestEvent, jobCommitStats`

Job handler keys for this file's jobs — see service_provision.go's own
jobProvisionTeam/jobSyncMembers doc comment for why these are plain string
literals rather than a shared constants import (internal/jobs/handlers
imports this package, so this package cannot import it back). MUST stay in
sync with handlers.HandlerGitlabIngestEvent/HandlerGitlabCommitStats/
HandlerGitlabPollSync in internal/jobs/handlers/constants.go.

### `const glEventPush, glEventMergeRequest, glEventNote, ...`

GitLab's webhook event-type header values (X-Gitlab-Event) — the exact
strings GitLab sends, not this app's own naming.

### `func (Service) HandleWebhook`

HandleWebhook is the synchronous half of the GitLab webhook flow (see
handler_webhook.go's Webhook for the "return 200 fast" rationale): resolve
which org's installation owns gitlabProjectID, verify X-Gitlab-Token in
constant time against that installation's decrypted webhook secret,
dedupe-insert the raw event keyed on eventUUID, and — only on an actual
fresh insert, never on a redelivery conflict — enqueue gitlab.ingest_event
to do the real dispatching off the request path. Returns
ErrInvalidWebhookToken (mapped to 401 by the handler) when the token
doesn't match; any other returned error is logged and still answered 200,
per kind-herding-cookie.md §4 ("never trust payload as authoritative...
GitLab disables hooks that time out").

Not a project this installation provisioned (or the team row
was since deleted) — nothing to verify against, nothing to record.

Project ids are only unique per GitLab instance, so several orgs may
share one: the team whose installation secret matches the token owns
the event. Resolved through the team's own assignment — an org with
multiple pool entries may have provisioned this project against a
non-default installation.

Redelivery of an event already recorded — GitLab retries on
timeout/5xx, so this is the expected common case, not an error.

### `func (Service) webhookTokenMatches`

webhookTokenMatches reports whether token equals the webhook secret of the
installation the team's project was provisioned against (constant time).

### `func (Service) IngestEvent`

IngestEvent is the gitlab.ingest_event job body: loads webhook event
eventID and dispatches by event_type per kind-herding-cookie.md §4's
table, marking the row dispatched/ignored/failed. MR/Pipeline/Issue
checkpoint-binding steps that table also lists are Batch 5/6's concern
(project_team_checkpoints has no CRUD to create real rows until then) —
each ingest* helper below upserts its own activity-mirror row correctly
and simply omits the checkpoint cross-reference, noted inline.

### `type pushEventPayload`

─── Push ───────────────────────────────────────────────────────────────────

Added/Modified/Removed are GitLab's own per-commit changed-file
lists — Batch 8's feature-ownership aggregation reads these
straight off the push payload (see UpsertCommitFiles), no extra
GitLab API call needed.

### `func (Service) ingestPushEvent`

ingestPushEvent upserts one gitlab_commits row per commit in the push,
flags any already-snapshotted checkpoint as late per commit landing after
its snapshot (FlagLateCommits — a no-op until Batch 5 creates checkpoint
rows), and enqueues gitlab.commit_stats once if the push carried any
commits at all. ponytail: a push webhook's per-commit author has no GitLab
numeric user ID (only name/email) — the whole push's top-level user_id
(the pusher) is used for every commit in it, which is exactly right for
the common single-author push and only approximate for a multi-author
push (e.g. after a rebase); refine via a follow-up GetCommit-derived
author lookup if Batch 4's contribution tracking needs per-commit
precision.

Phase 4 (D7/D9): ticket keys found in the commit message or the
branch name link this commit AND the branch itself to the item —
contract-phase4.md "keys from message + branch → linker (kind
commit / branch)". Author is the whole push's pusher (userID,
resolved once above) — see this function's own doc comment for why
a per-commit author isn't available off this payload.

### `func (Service) FetchPendingCommitStats`

FetchPendingCommitStats is the gitlab.commit_stats job body: fetches
per-sha diff stats (additions/deletions) for up to limit commits still
missing them, batched so one job run never has to walk an unbounded
backlog.

### `type mrEventPayload`

─── Merge Request ──────────────────────────────────────────────────────────

HeadPipeline is present on some GitLab versions' MR webhook payload
once a pipeline has run against the MR — Phase 4's pipeline badge
(contract-phase4.md "store head_pipeline_status ... from MR/pipeline
events where the payload has them"). Absent payloads leave this nil
and the column untouched (UpdateMRPipelineStats' own COALESCE).

### `func (Service) ingestMergeRequestEvent`

ingestMergeRequestEvent upserts the MR's activity-mirror row, then (Batch
5) binds it to the team's currently-open checkpoint via
Service.bindMRToCheckpoint — see that function's own doc comment for the
binding rule and why it also drives the approval-count recompute and
review_requested/mr_merged notifications. ponytail: GitLab's MR webhook
payload has no merged_at/closed_at timestamp field in object_attributes,
only the current state — merged_at/closed_at are approximated with
time.Now() (when MindForge learned about it) rather than GitLab's own
event time; refine via a follow-up GetMergeRequest call if exact
timestamps are needed later.

Phase 4 (D7/D9): ticket keys in the title/description/source branch
link this MR to the item and (LinkGitlabRef) may drive forward-only
status automation and reviewer sync.

Phase C: one AI code-quality comment per MR, triggered off the first
"opened" webhook — AIReviewedAt is the cache guard (see
service_ai_review.go), checked again inside the job itself since a
redelivered webhook can enqueue before the first run has finished.

### `type noteEventPayload`

─── Note (MR review/approval) ──────────────────────────────────────────────

### `func (Service) ingestNoteEvent`

ingestNoteEvent inserts a gitlab_mr_reviews row, recomputes the MR's
approvals_count, then (Batch 5) also recomputes whichever checkpoint this
MR is bound to (Repo.RecomputeCheckpointApprovals — a no-op if it isn't
bound to one yet) and notifies the MR's author of a non-self comment
("inline-review-as-notification", kind-herding-cookie.md §4). Only notes
attached to a merge request feed the review/approval mirror — issue/
commit/snippet notes aren't part of this batch's peer-review tracking.

The note arrived before we'd mirrored the MR itself (e.g. the
hook was registered mid-review) — nothing to attach it to yet.

### `func isApprovalNote`

isApprovalNote implements kind-herding-cookie.md §0 decision #4's
MindForge-side approval detection: a note matching the approval phrase
counts as an approval on Free/CE alike. GitLab EE's own "approved this
merge request" system note (generated when a reviewer clicks Approve)
matches the same phrase, so this one check covers both tiers without
depending on GitLab's approvals API.

### `type pipelineEventPayload`

─── Pipeline ────────────────────────────────────────────────────────────────

Builds is the Pipeline Hook's per-job array — used only by Batch 6's
maybeRefreshPagesURL to find a "pages" job precisely, without
depending on object_attributes (which carries no per-job detail).

MergeRequest is present on a Pipeline Hook payload when the pipeline
ran for a merge request — Phase 4's pipeline-badge mirror
(UpdateMRPipelineStats) keys off its iid to find the MR row.

### `func (Service) ingestPipelineEvent`

ingestPipelineEvent upserts the pipeline's activity-mirror row, then
(Batch 5) mirrors its status onto project_team_checkpoints via
Service.mirrorPipelineToCheckpoint — see that function's own doc comment
for the join rule and the CI-failure notification it fires — and (Batch 6)
refreshes pages_url on a Pages deployment success via maybeRefreshPagesURL.

Phase 4: a pipeline run for a merge request updates that MR's mirrored
pipeline badge (contract-phase4.md "... or pipeline events where the
payload has them"). Best-effort — the MR row may not be mirrored yet.

### `func (Service) maybeRefreshPagesURL`

maybeRefreshPagesURL implements kind-herding-cookie.md §4/§5's Pages-URL
refresh: after a pipeline succeeds, check GitLab's own Pages deployment
endpoint and update project_teams.pages_url if it changed. Best-effort
only — never fails webhook ingest.

Signal used: the Pipeline Hook payload's builds[] array (present on
GitLab's pipeline webhook alongside object_attributes) is checked for a
job named "pages" — GitLab's own convention for the job that deploys
Pages. When such a job exists and didn't itself succeed, this is not a
Pages deployment worth refreshing for, even if the pipeline overall
succeeded (some other job could have failed after Pages deployed, or
Pages could still be building). When no "pages"-named job appears in the
payload at all (some GitLab configs/versions omit builds[], or the
project simply has no Pages job), this falls back to "any pipeline
success" and asks GitLab directly via GetPages — better to make one extra,
cheap API call on every green pipeline than to silently never pick up a
Pages deployment MindForge has no more precise signal for.

Pages not deployed for this project (yet) — expected, not an error

### `type issueEventPayload`

─── Issue ───────────────────────────────────────────────────────────────────

### `func (Service) ingestIssueEvent`

ingestIssueEvent upserts the issue's activity-mirror row, resolving
milestone_id to a project_checkpoints row first (kind-herding-cookie.md
§4) via Repo.FindCheckpointByMilestone, scoped to the team's own
assignment. Nil MilestoneID, or no checkpoint whose gitlab_milestone_id
matches yet, both correctly leave checkpoint_id unset — see
GitlabIssue.CheckpointID's own doc comment for why that's the expected
state, not a bug, for most checkpoints today.

### `var ticketKeyPattern`

─── Phase 4: ticket-key linking ────────────────────────────────────────────

ticketKeyPattern duplicates workspace.TicketKeyPattern's exact semantics
({PREFIX}-{n}, prefix 2-6 uppercase letters). Duplicated rather than
imported for the same reason jobIngestEvent's job-handler-key constants
are plain literals (this file's own doc comment): workspace imports gitlab
(for GitlabRefInfo/ClientForOrg), so gitlab importing workspace back for
one regex would cycle. MUST stay in sync with workspace.TicketKeyPattern.

### `func extractTicketKeys`

extractTicketKeys finds every ticket key across texts, deduped and in
first-seen order — the shared scan behind push (message+branch) and MR
(title+description+source branch) ingest.

### `func (Service) linkTicketKeys`

linkTicketKeys calls the registered WorkItemLinker once per key found —
nil linker (Phase 4 not wired, or a standalone job-only Service) is a
silent no-op; a linker error is logged, never fails webhook ingest (this
file's own package doc comment: "GitLab disables hooks that time out").

### `func parseGitlabTime`

─── shared helpers ──────────────────────────────────────────────────────────

parseGitlabTime tries every timestamp layout GitLab's webhook payloads and
REST API have used (ISO8601 in the API, "2006-01-02 15:04:05 MST" in older
webhook payloads), returning nil rather than an error for an empty or
unrecognized string — a missing timestamp on a mirrored row is far less
harmful than failing the whole ingest over a formatting quirk.

## service_workspace_provision.go

### `const workspaceGitlabGroupName`

service_workspace_provision.go — Phase 4 (contract-phase4.md D8): giving a
Project Workspace its own GitLab repo. Reuses the course-assignment
provisioning machinery's underlying pieces (project_assignments,
project_teams, AddTeamMember/SyncTeamMembers roster sync, the Batch 3
activity webhook) rather than inventing a parallel table set — but a
workspace project has no template repo to fork (00-decisions D8), so this
file creates a brand-new blank project (Client.CreateProject) instead of
running provisionTeamSteps' fork-then-poll-import flow. ProvisionTeam /
provisionTeamSteps (course assignments) are untouched.

workspaceGitlabGroupName names the per-project GitLab subgroup a workspace
project is created in.

### `type WorkspaceTeamMember`

WorkspaceTeamMember is one active project member to seed the freshly
provisioned GitLab project's roster with.

Lead marks the project's owner/manager(s) — provisioned as Maintainer
and team-role "lead"; everyone else is Developer / team-role "member".

### `func (Service) ProvisionWorkspaceProject`

ProvisionWorkspaceProject creates a project_assignments + project_teams
pair for a Project Workspace, a brand-new (non-forked) private GitLab
repository under the org's installation, registers the activity
webhook, and adds every given member to the roster. Returns the team id —
the caller (workspace.Service) persists it onto workspace_projects.team_id.
installationID optionally pins a non-default GitLab installation (nil = org default).
Idempotent per call site's own guard (workspace only calls this once, when
team_id is still nil); a second call would create a second team, which the
caller must not do.

A workspace-origin project has no group (GroupID nil).

CreateTeam auto-enqueues gitlab.provision_team only when the parent
assignment is already 'active' — assignment is left 'draft' here
deliberately, since that job's ProvisionTeam/provisionTeamSteps assumes
a template to fork and would just fail forever for a workspace project.

Best-effort per member — one missing/duplicate roster row must
not abort provisioning the repo itself.

### `func (Service) provisionWorkspaceTeamSteps`

provisionWorkspaceTeamSteps is provisionTeamSteps' workspace counterpart —
create the subgroup (once per org, mirroring "once per assignment" since
every workspace project gets its own group-less assignment) and a blank
project, register the webhook. No fork, no import poll, no branch
protection (a workspace project isn't a graded submission with a merge
gate) — reprovisioning/reprovision-team's staff-facing retry flow doesn't
apply here either, since ProvisionWorkspaceProject is a one-shot call from
the workspace settings page, not a job.

### `func (Service) GetTeam`

GetTeam returns an org-scoped team by id — exposed so workspace's Phase 4
MR-reviewer sync (service_gitlab.go) can resolve a linked project's numeric
GitLab project id without reaching into gitlab's repo layer directly.

### `func (Service) ResolveGitlabUserID`

ResolveGitlabUserID returns userID's own connected GitLab numeric id, if
any — workspace's Phase 4 MR-reviewer sync (service_gitlab.go) uses this to
translate an item's reviewer assignees into GitLab reviewer_ids before
calling Client.SetMergeRequestReviewers.

### `func (Service) GrantWorkspaceAccess`

GrantWorkspaceAccess adds userID to a workspace project's GitLab roster —
best-effort, called after a member is added/reactivated (contract-phase4.md
4c: "Member add/remove ... grants/revokes GitLab access best-effort after
commit"). No-op if the team has no GitLab project yet.

### `func (Service) RevokeWorkspaceAccess`

RevokeWorkspaceAccess removes userID from a workspace project's GitLab
roster — best-effort, mirrors GrantWorkspaceAccess.

## team_test.go

### `func testPool`

testPool returns a pool on a fresh clone of the migrated test template.

### `var teamTestSeq`

teamTestSeq makes seeded emails unique even when the clock does not tick
between two calls (coarse timers on Windows).

### `func TestProjectTeamMembers_OneTeamPerStudentPerAssignment`

TestProjectTeamMembers_OneTeamPerStudentPerAssignment proves the composite
FK trick from migration 023 — project_team_members_team_assignment_fk
(team_id, assignment_id) -> project_teams(id, assignment_id), paired with
UNIQUE(assignment_id, user_id) — actually rejects a second team membership
for the same student under the same assignment as a real Postgres
constraint, not just app-code enforcement, and that Repo.AddTeamMember
surfaces it as the clean ErrAlreadyOnTeam domain error rather than a raw
pg constraint-violation string.

Both teams cascade-delete when the assignment is cleaned up above
(project_teams_assignment_fk ON DELETE CASCADE) — no separate cleanup.

## webhook_test.go

### `type noopJobHandler`

noopJobHandler satisfies jobs.Handler without doing anything — registered
under jobIngestEvent so jobs.Enqueue's registry.Get lookup succeeds; these
tests exercise HandleWebhook's token-verification and dedupe-insert logic,
not the ingest_event job body itself (that's covered by IngestEvent's own
dispatch, exercised indirectly via team_test.go's provisioning coverage).

### `var testProjectIDSeq`

testProjectIDSeq hands out a GitLab project ID unique per call, so tests can
never collide on the UNIQUE project-id column.

### `func testVault`

testVault builds a *secrets.Vault directly from a fixed, test-only 32+
byte key. config.Load isn't called here — this test has no need for the
rest of config.Config, and constructing it directly avoids requiring
every other env var config.Load's startup validation demands.

### `type seededWebhookTeam`

seededWebhookTeam is a fully-forked project_teams row (fake GitLab project
ID — no real GitLab instance involved) plus its org's installation, set up
for HandleWebhook to resolve against.

### `func seedWebhookTestTeam`

seedWebhookTestTeam seeds an org + a PAT installation whose webhook secret
is then overwritten to a known plaintext (so the test can present a
"correct" token) + a group/assignment/team chain with a fake forked
gitlab_project_id. Reuses seedTeamTestOrg/seedTeamTestUser/
seedTeamTestGroup from team_test.go (same package) rather than
duplicating them.

### `func TestHandleWebhook_RejectsWrongToken`

TestHandleWebhook_RejectsWrongToken proves the X-Gitlab-Token
constant-time-compare in HandleWebhook rejects a token that doesn't match
the installation's decrypted webhook secret — and, just as importantly,
that the mismatched delivery never gets as far as inserting a
gitlab_webhook_events row.

The correct secret, for contrast, is accepted (proves the rejection
above is really about the token value, not some other seeding mistake).

### `func TestInsertWebhookEvent_RedeliveryIsIdempotent`

TestInsertWebhookEvent_RedeliveryIsIdempotent proves
ON CONFLICT(org_id,event_uuid) DO NOTHING makes a redelivered webhook
event (the same event_uuid inserted twice) result in exactly one row,
with the second call correctly reporting "not inserted."

### `func TestHandleWebhook_SameGitlabProjectIDAcrossOrgsResolvesPerOrg`

TestHandleWebhook_SameGitlabProjectIDAcrossOrgsResolvesPerOrg is the TEN-20
regression (migration 061): gitlab_project_id is only unique per GitLab
instance, so two orgs can own the same numeric id. Each webhook must be
attributed to the org whose installation secret matches the token, and a
delivery for org A must never write anything under org B.

Collide the ids: migration 061 makes (org_id, gitlab_project_id) the unique key.

Both rows still resolve to their own org, and org B's row was not rewritten.
