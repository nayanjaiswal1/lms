# backend/internal/workspace

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## github.go

### `const githubHTTPTimeout`

githubHTTPTimeout bounds one unauthenticated GitHub API call — this runs
inline in the manager's rank request (service_ai.go), so it must not hang
that request on a slow/unresponsive GitHub.

### `const githubMaxBodyBytes`

githubMaxBodyBytes caps how much of a GitHub response is read.

### `func githubUsernameFrom`

githubUsernameFrom extracts a plain username from whatever the student
typed into profile.social_links.github — a bare handle, a full profile
URL with or without scheme, and trailing slashes are all accepted.

### `type githubAppAuth`

githubAppAuth is the platform GitHub OAuth app's client credentials
(GITHUB_CLIENT_ID/SECRET, also used for sign-in). Sent as Basic auth they
lift public-data reads from GitHub's 60/hr per-IP anonymous limit to the
app's 5,000/hr; no user token is involved since only public data is read.

### `func fetchGitHubSignal`

fetchGitHubSignal reads a compact, human-readable summary of a public
GitHub profile straight from GitHub's own public API. Returns "" when
the profile link is empty, unparsable, or GitHub returns anything other
than 200 — a missing/broken GitHub link degrades the AI score's evidence,
it does not fail the whole scoring run (see service_ai.go's caller).

Aggregates only: login, bio and repo names are identity, and the rank
model must never see who the applicant is.

## handler.go

### `type Handler`

Handler exposes the workspace domain over HTTP. It owns the Service; every
handler_*.go file adds methods to it. limiter/cfg are the same instances
the Service holds — the public interest endpoint's per-IP/email/project
rate limits are applied at the handler layer (contract-phase1.md), before
the request ever reaches the service.

### `func New`

New builds the fully-wired workspace Handler from deps (built once in
internal/api/router.go).

### `func (Handler) Service`

Service exposes the underlying Service — job handlers and router wiring
(gitlabSvc.SetWorkItemLinker in a later phase) need it directly.

### `var domainErrors`

domainErrors maps sentinel errors to HTTP responses (contract-phase1.md's
error mapping table). *FieldError and *RateLimitError carry per-call data
(field messages, a wait duration) that a static map can't express, so
writeDomainError checks those two first.

Phase 2 — work items (contract-phase2.md's error mapping table).

Phase 3 — clarification, brief, doc gate, triage, meetings
(contract-phase3.md's error mapping table).

Phase 4 — time logs (contract-phase4.md 4b).

Phase 5 — releases, sprints, completion, feedback (contract-phase5.md's
error mapping table).

### `var writeDomainError`

A stale-version PATCH/move/transition carries the current row so the
client can render "yours vs current" (D17) instead of just erroring.

### `func maskShareToken`

maskShareToken clears p.ShareToken unless the caller is the owner or
acting as one (overseer) — everyone else with viewer/member/manager access
to GET the project must not see the credential-equivalent share link
(models.go's own doc comment on Project.ShareToken).

## handler_ai.go

### `func (Handler) SuggestEpics`

SuggestEpics is POST …/ai/epics.

### `func (Handler) SuggestTaskBreakdown`

SuggestTaskBreakdown is POST …/items/{itemID}/ai/breakdown.

### `func (Handler) SuggestAssignees`

SuggestAssignees is POST …/items/{itemID}/ai/assignees.

### `func (Handler) ExplainLate`

ExplainLate is POST …/items/{itemID}/ai/why-late.

### `func (Handler) ChangeImpact`

ChangeImpact is POST …/items/{itemID}/ai/change-impact.

### `func (Handler) GetWeeklySummary`

GetWeeklySummary is POST …/ai/weekly-summary?regenerate=.

## handler_assignment.go

### `func (Handler) CreateAssignmentWorkspace`

CreateAssignmentWorkspace handles POST /api/group-projects/{projectID}/workspaces.

## handler_brief.go

### `func (Handler) GetBrief`

GetBrief is GET …/brief.

### `func (Handler) CreateBriefPage`

CreateBriefPage is POST …/brief.

### `func (Handler) ApproveBrief`

ApproveBrief is POST …/brief/approve.

## handler_dashboard.go

### `func parseDashboardDate`

parseDashboardDate parses a "YYYY-MM-DD" query param, zero time on empty
or malformed input — GetDashboard's own defaulting takes over from there.

### `func (Handler) GetDashboard`

GetDashboard is GET …/dashboard?from=&to=&track=&user=&release= (viewer).

## handler_doc.go

### `func (Handler) GetDoc`

GetDoc is GET …/items/{itemID}/doc.

### `func (Handler) SubmitDoc`

SubmitDoc is POST …/items/{itemID}/doc/submit.

### `func (Handler) ReviewDoc`

ReviewDoc is POST …/items/{itemID}/doc/reviews.

### `func (Handler) ScheduleDesignReview`

ScheduleDesignReview is POST …/items/{itemID}/doc/design-review.

### `func (Handler) TriageBug`

TriageBug is POST …/items/{itemID}/triage.

## handler_export.go

### `func (Handler) ExportCSV`

ExportCSV is GET …/export/{kind}.csv (manager+, contract-phase5.md 5d).
The per-user rate limit is applied here, before any response byte is
written, the same "check at the handler layer" convention the public
interest endpoint uses (handler.go's own doc comment) — a mid-stream CSV
write can't be un-sent once it starts.

A failure after this point can only be logged, not turned into a clean
HTTP error: the 200 status and any CSV bytes already written to w are
unrecoverable once streaming starts (no buffering the whole export in
memory first — that's the point of writing straight to w).

## handler_feedback.go

### `func (Handler) GetFeedback`

GetFeedback is GET …/feedback.

### `func (Handler) SubmitPeerFeedback`

SubmitPeerFeedback is POST …/feedback.

### `func (Handler) GetMemberReport`

GetMemberReport is GET …/members/{userID}/report.

### `func (Handler) IssueCertificate`

IssueCertificate is POST …/certificates.

### `func (Handler) SetShowcaseOptIn`

SetShowcaseOptIn is PUT …/membership/showcase.

## handler_gitlab.go

### `func (Handler) ProvisionGitlab`

ProvisionGitlab is POST …/gitlab/provision (owner, StatusesPlanning,
gitlab_enabled — contract-phase4.md D8).

### `func (Handler) GetItemGitlabLinks`

GetItemGitlabLinks is GET …/items/{itemID}/gitlab (viewer).

## handler_items.go

### `func (Handler) ListWorkItems`

ListWorkItems is GET .../items.

### `func (Handler) CreateWorkItem`

CreateWorkItem is POST .../items.

### `func (Handler) ListSimilarItems`

ListSimilarItems is GET .../items/similar.

### `func (Handler) GetWorkItem`

GetWorkItem is GET .../items/{itemID} — itemID may be a uuid or "KEY-123".

### `func (Handler) UpdateWorkItem`

UpdateWorkItem is PATCH .../items/{itemID}.

### `func (Handler) MoveWorkItem`

MoveWorkItem is POST .../items/{itemID}/move.

### `func (Handler) ArchiveWorkItem`

ArchiveWorkItem is POST .../items/{itemID}/archive.

### `func (Handler) DeleteWorkItem`

DeleteWorkItem is DELETE .../items/{itemID}.

### `func (Handler) TransitionWorkItem`

TransitionWorkItem is POST .../items/{itemID}/transition.

### `func (Handler) SetAssignees`

SetAssignees is PUT .../items/{itemID}/assignees.

### `func (Handler) CreateItemLink`

CreateItemLink is POST .../items/{itemID}/links.

### `func (Handler) DeleteItemLink`

DeleteItemLink is DELETE .../items/{itemID}/links/{toItemID}/{kind}.

### `func (Handler) ListItemEvents`

ListItemEvents is GET .../items/{itemID}/events.

## handler_meetings.go

### `func (Handler) ListMeetings`

ListMeetings is GET …/meetings.

### `func (Handler) ScheduleMeeting`

ScheduleMeeting is POST …/meetings.

### `func (Handler) RecordAttendance`

RecordAttendance is PUT …/meetings/{eventID}/attendance.

### `func (Handler) ConvertActionItem`

ConvertActionItem is POST …/meetings/{eventID}/action-items.

### `func (Handler) ListStandups`

ListStandups is GET …/standups.

### `func (Handler) PostStandup`

PostStandup is PUT …/standups.

## handler_members.go

### `func (Handler) ListMyInvitations`

─── invitations (no RequireProjectRole — the invitee isn't a member yet) ──────

### `func (Handler) ListMembers`

─── members ────────────────────────────────────────────────────────────────

### `func (Handler) ListTracks`

─── tracks ─────────────────────────────────────────────────────────────────

### `func (Handler) ListOnboarding`

─── onboarding ─────────────────────────────────────────────────────────────

## handler_planning.go

### `func (Handler) PlanningBoard`

PlanningBoard is GET /api/gitlab/planning/board — any authenticated caller,
no project-role gate (it aggregates across every workspace they belong to
rather than acting on one). Replaces internal/gitlab's embedded
board.json fixture (contract-phase2.md "Planning fixtures").

### `func (Handler) PlanningIssues`

PlanningIssues is GET /api/gitlab/planning/issues — same caller scope as
PlanningBoard. Replaces internal/gitlab's embedded issues.json fixture.

## handler_project.go

### `func projectCtxOr500`

projectCtxOr500 fetches the ProjectCtx RequireProjectRole should have set,
or writes a 500 if it's missing (a route wired without the middleware).

## handler_recruiting.go

### `func hashEmail`

hashEmail is the rate-limit key for InterestPerEmailDay — never the raw
address (02 §4.3).

### `func (Handler) rateLimited`

rateLimited checks key and, if exhausted, writes the 429 + Retry-After
response and returns true so the caller can `if h.rateLimited(...) { return }`.

### `func publicHeaders`

publicHeaders sets the no-index/no-cache headers every public workspace
route must carry (02 §4.2).

### `func (Handler) GetPublicProject`

GetPublicProject is GET /api/public/workspaces/{shareToken} — no auth. An
unknown/draft/closed/rotated token gets the exact same 404 body as any
other not-shown case, at the same rate limit, so a scanner can't
distinguish "token never existed" from "token exists but isn't public".

### `func (Handler) SubmitInterest`

SubmitInterest is POST /api/public/workspaces/{shareToken}/interest — no
auth. Every accepted-shape body gets the same 202 (D14); only a malformed
body (empty name, bad email, oversize fields) gets a 422, so the form
itself can still show real validation errors.

*FieldError -> 422

### `func (Handler) ListInterests`

ListInterests is GET /api/workspaces/{workspaceID}/interests (manager+).

### `func (Handler) ReviewInterest`

ReviewInterest is PATCH .../interests/{interestID} (manager+).

### `func (Handler) RankInterest`

RankInterest is POST .../interests/{interestID}/rank (manager+).

### `func (Handler) Discover`

Discover is GET /api/workspaces/discover — open recruiting workspaces in
the caller's org they are not yet a member of.

### `func (Handler) ApplyInterest`

ApplyInterest is POST /api/workspaces/{id}/interest — logged-in apply.
Body is optional (skills, portfolio_url, message); name/email come from the
user row.

### `func (Handler) WithdrawInterest`

WithdrawInterest is DELETE /api/workspaces/{id}/interest.

### `func (Handler) ListMyInterests`

ListMyInterests is GET /api/my/workspace-interests.

## handler_release.go

### `func (Handler) ListReleases`

ListReleases is GET …/releases.

### `func (Handler) CreateRelease`

CreateRelease is POST …/releases.

### `func (Handler) UpdateRelease`

UpdateRelease is PATCH …/releases/{releaseID}.

### `func (Handler) GetReleaseNotes`

GetReleaseNotes is GET …/releases/{releaseID}/notes?polish=.

### `func (Handler) SetItemRelease`

SetItemRelease is PUT …/items/{itemID}/release.

## handler_requirement.go

### `func (Handler) ListQuestions`

ListQuestions is GET …/questions.

### `func (Handler) SimilarQuestions`

SimilarQuestions is GET …/questions/similar.

### `func (Handler) AskQuestion`

AskQuestion is POST …/questions.

### `func (Handler) AnswerQuestion`

AnswerQuestion is POST …/questions/{questionID}/answer.

### `func (Handler) RequirementGaps`

RequirementGaps is POST …/requirement/gaps.

### `func (Handler) ListQuestionComments`

ListQuestionComments is GET …/questions/{questionID}/comments.

### `func (Handler) CreateQuestionComment`

CreateQuestionComment is POST …/questions/{questionID}/comments.

### `func (Handler) ListItemComments`

ListItemComments is GET …/items/{itemID}/comments.

### `func (Handler) CreateItemComment`

CreateItemComment is POST …/items/{itemID}/comments.

## handler_sprint.go

### `func (Handler) ListSprints`

ListSprints is GET …/sprints.

### `func (Handler) CreateSprint`

CreateSprint is POST …/sprints.

### `func (Handler) StartSprint`

StartSprint is POST …/sprints/{sprintID}/start.

### `func (Handler) CloseSprint`

CloseSprint is POST …/sprints/{sprintID}/close.

### `func (Handler) SetItemSprint`

SetItemSprint is PUT …/items/{itemID}/sprint.

## handler_teamgit.go

### `func respond`

respond writes v as 200 JSON or the mapped domain error.

### `func (Handler) proposalAction`

proposalAction builds a handler for a proposal-scoped gitlab call
returning 204 on success.

### `func (Handler) GitHandoff`

GitHandoff is POST …/gitlab/handoff (owner, completed).

## handler_timelog.go

### `func (Handler) ListTimeLogs`

ListTimeLogs is GET …/time-logs?item=&user=&cursor= (viewer).

### `func (Handler) LogTime`

LogTime is POST …/items/{itemID}/time-logs (member, StatusesWork).

### `func (Handler) UpdateTimeLog`

UpdateTimeLog is PATCH …/time-logs/{logID} (member, StatusesWork).

### `func (Handler) DeleteTimeLog`

DeleteTimeLog is DELETE …/time-logs/{logID} (member, StatusesWork).

## handoff_interest_test.go

### `func TestValidateOwnerHandoff`

The owner route validates before any GitLab side effect: bad shape and the
staff-only transfer mode are rejected as field errors.

### `func TestUpsertInterest_AnonymousCannotOverwriteAccountRow`

An anonymous submit for an email already tied to an account must neither
overwrite that row nor reveal it; the account's own apply may adopt an
unclaimed anonymous row.

## interest_apply_test.go

### `func TestApplyDuplicateWithdraw`

Unreachable Redis makes the limiter use its in-process fallback.

## metrics_db_test.go

### `func TestDeliveryMetricsFromEventLog`

TestDeliveryMetricsFromEventLog pins the event-log metrics against a seeded
history with fixed timestamps: cycle time (first in_progress -> done), stage
time per status, doc turnaround and review rounds, bug density, code review
rounds and cross-track blockers.

Task: in_progress 2h -> in_review 1h -> in_progress 2h -> done: cycle 5h.

Feature spec: submitted, sent back, resubmitted, approved 4h after creation.

An open track-A item blocked by an open track-B item.

### `func TestScheduleOverrunPct`

scheduleOverrunPct is slip as a share of the planned duration, not of the
runway left, so a slip near the target is not inflated.

## middleware.go

### `type PermissionChecker`

PermissionChecker is the slice of *authz.Service the project-role lookup
needs (the projects.oversee check). An interface so the middleware matrix
tests can run against testdb without Redis.

### `type ProjectCtx`

ProjectCtx is what RequireProjectRole resolved for this request. Handlers
and services read the project id / org id / role from here, never from the
request body.

Role is the effective role: the member row's role, or owner for an
overseer who is not a member (or is a member below the route minimum).

MemberRole/MemberStatus are the raw project_members row ("" if none).

Overseer is true when Role came from projects.oversee rather than the
member row. Overseers never bypass separation of duties (sod.go).

### `func GetProjectCtx`

GetProjectCtx returns the ProjectCtx set by RequireProjectRole.

### `func WithProjectCtx`

WithProjectCtx stores pc on ctx (used by the middleware and by tests).

### `func ResolveProjectRole`

ResolveProjectRole reads the caller's role on projectID live from the
database — one indexed query, never cached, so a removed member loses
access on their very next request (02 §2).

Returns ErrNotFound for: bad id, other org, no row, caller not an active
org member, caller not an active project member and not an overseer.
Returns ErrForbidden when the caller is an active member below min and not
an overseer.

### `func RequireProjectRole`

RequireProjectRole resolves {workspaceID} for the authenticated caller and
enforces a minimum project role: non-member → 404 (no existence leak),
member below min → 403. Must run after RequireAuth.

### `func ProjectStatusGate`

ProjectStatusGate allows the request only while the project is in one of
allowed statuses and its org is active (409 otherwise). Chain after
RequireProjectRole.

## models.go

### `package`

Package workspace implements Project Workspaces (docs/project-workspace.md,
plan in docs/project-workspace-plan/): a vague requirement → public share
link → interests → team → tracks → Epic/Feature/Task work items with a
doc-first gate, GitLab linking and a manager dashboard.

It owns its own tables (workspace_projects and children, migrations
036–040) and never writes the legacy project_requirements or
project_applications tables, which are unused orphans.

### `const ProjectDraft, ProjectRecruiting, ProjectActive, ...`

─── Project lifecycle ────────────────────────────────────────────────────────

### `var StatusesPlanning, StatusesWork, StatusesDiscuss, ...`

Status gate sets (02 §2). A route's gate names which project statuses may
mutate through it; GETs are never gated.

### `const RoleOwner, RoleManager, RoleMember, ...`

─── Project roles ────────────────────────────────────────────────────────────

### `var roleRank`

roleRank orders project roles; a route's minimum role is compared by rank.

### `func RoleAtLeast`

RoleAtLeast reports whether role meets min.

### `const PermProjectsCreate, PermProjectsOversee`

Permission codes seeded by 036.

### `const ItemTypeEpic, ItemTypeFeature, ItemTypeTask, ...`

─── Work items (Phase 2+) ────────────────────────────────────────────────────

### `const TitleMinLen, TitleMaxLen, RequirementMinLen, ...`

─── Validation limits (00-decisions + 02 §4.3) ───────────────────────────────

### `const InterestAckMessage`

InterestAckMessage is the one response every public submission gets (D14):
new, duplicate, already a member, inside the reject cooldown, honeypot.

### `var ErrNotFound, ErrForbidden, ErrConflict, ...`

─── Sentinel errors (mapped to HTTP in handler.go) ───────────────────────────

### `type Project`

─── Rows ─────────────────────────────────────────────────────────────────────

Project is one workspace_projects row. ShareToken is only serialised for
owners/overseers (the handler clears it otherwise).

### `type HealthThreshold`

HealthThreshold mirrors workspace_projects.health_thresholds (design §16.7).

### `type ProjectSummary`

ProjectSummary is one row of GET /api/workspaces.

TeamID / ProvisionStatus come from the linked project_teams row; nil
when the workspace has no GitLab team.

### `type ProjectDetail`

ProjectDetail is GET /api/workspaces/{workspaceID}: the row plus the
caller's live role so the frontend never needs a second round trip (04 §2).

### `type PublicProject`

PublicProject is the anonymous share page payload (02 §4.2): no names,
emails or internal ids.

### `type Member`

Member is one project_members row joined to the user. Email is only set
for manager+ callers.

OnboardingPct is required-steps-done ÷ required steps (0–100).

### `type Track`

Track is one project_tracks row with its members.

### `type TrackMember`

TrackMember is one project_track_members row.

### `type Interest`

Interest is one project_interests row (manager+ only — carries PII).

### `type OnboardingStep`

OnboardingStep is one onboarding_steps row plus the caller's completion.

### `type Page`

Page is the cursor-paginated list envelope used by every list endpoint.

### `type CreateProjectRequest`

─── Requests ─────────────────────────────────────────────────────────────────

CreateProjectRequest is POST /api/workspaces.

### `type UpdateProjectRequest`

UpdateProjectRequest is PATCH /api/workspaces/{workspaceID} (owner):
settings only — requirement text changes go through PUT …/requirement.

### `type SetStatusRequest`

SetStatusRequest is PATCH …/status.

### `type TransferOwnerRequest`

TransferOwnerRequest is POST …/transfer-owner.

### `type SubmitInterestRequest`

SubmitInterestRequest is the public form body. Website is the honeypot.

### `type ReviewInterestRequest`

ReviewInterestRequest is PATCH …/interests/{interestID}.

"accept" | "reject"

### `type ReviewInterestResult`

ReviewInterestResult tells the owner what happened without revealing
whether the email had an account (02 §4.4): always "Invitation sent" or
"Added to project" for existing org members.

"invited" | "member_invited" | "rejected"

### `type AddMemberRequest`

AddMemberRequest is POST …/members: an existing org member, added as
status=invited and confirmed in-app (02 §4.6).

Exactly one of UserID / Email; Email resolves to an active member of
the project's org.

### `type UpdateMemberRequest`

UpdateMemberRequest is PATCH …/members/{userID}.

### `type RespondInviteRequest`

RespondInviteRequest is POST …/membership/respond (the invitee).

### `type CreateTrackRequest`

CreateTrackRequest / UpdateTrackRequest are the track CRUD bodies.

### `type TrackMembershipRequest`

TrackMembershipRequest is POST …/tracks/{trackID}/members: a member picks
a track (pending) or a manager/lead adds someone (approved).

### `type CreateOnboardingStepRequest`

CreateOnboardingStepRequest / UpdateOnboardingStepRequest are step CRUD.

## models_discover.go

### `type DiscoverProject`

DiscoverProject is one row of GET /api/workspaces/discover: a recruiting
workspace in the caller's org they can apply to. Summary is a short excerpt
of the requirement, never the full text.

### `type MyInterest`

MyInterest is one row of GET /api/my/workspace-interests.

### `const DiscoverSummaryLen`

DiscoverSummaryLen caps the requirement excerpt shown in discover.

### `const MyInterestsMax`

MyInterestsMax caps GET /api/my/workspace-interests.

## models_items.go

### `const EventCreate, EventStatus, EventField, ...`

Phase 2 — work items (Epic → Feature → Task/Bug → Subtask). Lead-owned.

Event kinds and sources for work_item_events (037 CHECKs).

### `var ItemPriorities, BugSeverities, SeverityNone`

SeverityNone is the ?severity= value for items with no severity yet (the triage queue).

### `const ItemTitleMaxLen, ItemDescriptionMaxLen, ReasonMaxLen, ...`

SimilarityThreshold is applied with SET LOCAL pg_trgm.similarity_threshold
so `title % $q` can use idx_work_items_title_trgm (01 §4 Dedup).

### `var ErrStaleVersion, ErrIllegalHierarchy, ErrIllegalTransition, ...`

Phase 2 sentinel errors.

### `type WorkItem`

WorkItem is one work_items row. Key is "{key_prefix}-{key_num}".

ReleaseID/SprintID are set via the dedicated PUT …/release and
…/sprint endpoints (service_release.go/service_sprint.go), never via
Create/UpdateWorkItemRequest — see contract-phase5.md's route table.

Assignees is filled on list and detail reads.

### `type Assignee`

Assignee is one work_item_assignees row with the user's name.

### `type ItemRef`

ItemRef is a compact item pointer used in links, parents and children.

### `type ItemLink`

ItemLink is one work_item_links row seen from the item being viewed:
Direction "outgoing" = this item → Other, "incoming" = Other → this item.

### `type ItemEvent`

ItemEvent is one work_item_events row with the actor's name ("Former
member" when the user row is gone).

### `type ItemDetail`

ItemDetail is GET …/items/{itemID}: the item, its neighbourhood and the
status changes the caller may make right now (04 §4 — the client renders
only these, the server re-checks on submit).

LockedTransitions are machine-legal moves the caller can't make yet,
with the reason (e.g. doc gate) so the UI shows a lock, not nothing.

### `type SimilarItem`

SimilarItem is one duplicate-check hit.

### `type ItemFilter`

ItemFilter is the GET …/items query (all optional).

Severity narrows to one bug severity, or SeverityNone for untriaged bugs.

### `type CreateWorkItemRequest`

─── Requests ─────────────────────────────────────────────────────────────────

CreateWorkItemRequest is POST …/items.

### `type CreateWorkItemResult`

CreateWorkItemResult returns the created item plus near-duplicates found
at create time (non-blocking; the UI offers "link as duplicate").

### `type UpdateWorkItemRequest`

UpdateWorkItemRequest is PATCH …/items/{itemID}; Version is required
(optimistic lock — a stale version gets 409 with the current row).

### `type MoveWorkItemRequest`

MoveWorkItemRequest is POST …/items/{itemID}/move (ParentID nil = root).

### `type TransitionRequest`

TransitionRequest is POST …/items/{itemID}/transition. Blocked needs a
reason and a blocker (D11: the blocked transition references a blocks
link); wont_do needs a reason; testing→reopened needs a reason (tester's note).

### `type AssigneeInput`

AssigneeInput is one desired assignee in PUT …/assignees.

### `type SetAssigneesRequest`

SetAssigneesRequest is PUT …/items/{itemID}/assignees: the full desired
set; the service diffs it against the current rows.

### `type CreateLinkRequest`

CreateLinkRequest is POST …/items/{itemID}/links (this item = from).

### `type ConflictError`

ConflictError carries the current row for a 409 so the UI can show "yours
vs current" (D17). Unwraps to ErrStaleVersion.

## models_phase1.go

### `type RequirementView`

models_phase1.go holds the DTOs the contract assigns to the backend agent
(docs/project-workspace-plan/contract-phase1.md) — a neighbour of the
lead's models.go, not a replacement for it.

RequirementView is GET/PUT .../requirement's payload.

### `type FieldError`

FieldError carries per-field validation messages; the handler writes it as
a 422 via httputil.WriteFieldErrors. It unwraps to ErrInvalidInput so a
generic `errors.Is(err, ErrInvalidInput)` check still matches it.

### `type RateLimitError`

RateLimitError carries the wait the caller should advertise via a
Retry-After header. It unwraps to ErrRateLimited so a plain
errors.Is(err, ErrRateLimited) check still matches it.

## models_phase3.go

### `const QuestionMinLen, QuestionMaxLen, AnswerMaxLen, ...`

Phase 3 — requirement clarification, brief sign-off, feature-spec gate,
bug triage, meetings and standups. Lead-owned.

QuestionReminderAfter / QuestionAssumptionAfter drive the brief
reminder job and when a manager may mark an unanswered question an
assumption (design §6b).

DocReviewReminderAfter / DocReviewEscalateAfter drive the doc-review job.

FeatureSpecTemplateTitle / ProjectBriefTemplateTitle name the wiki
templates seeded into each project space.

### `var MeetingKinds`

Meeting kinds (038 CHECK).

### `const ReviewTargetDoc, ReviewTargetCode, VerdictApproved, ...`

Review targets/verdicts (038 CHECK).

### `const TriageDuplicate, TriageNotABug, TriageConfirmed`

Bug triage decisions.

### `type AskQuestionResult`

AskQuestionResult: Duplicate=true means an existing near-identical thread
was returned instead of inserting (the asker is pointed at it).

### `type AnswerQuestionRequest`

AnswerQuestionRequest: owner answers (IsAssumption=true for "you decide"
→ the team writes the assumption as the answer); a manager may record an
assumption after QuestionAssumptionAfter.

### `type RequirementGaps`

RequirementGaps is the cached AI gap list for one requirement version.

### `type BriefView`

BriefView is GET …/brief.

### `type ItemReview`

ItemReview is one work_item_reviews row.

### `type DocView`

DocView is GET …/items/{itemID}/doc for a feature.

### `type Meeting`

Meeting is one project_meetings row joined to its calendar event.

### `type AttendanceEntry`

attended | missed

### `type ActionItemRequest`

ActionItemRequest turns a meeting action item into a ticket (dup-checked).

Force creates even when similar open items exist.

### `type Standup`

YYYY-MM-DD

BlockerKeys are ticket keys (e.g. PAY-12) found in Blockers, resolved
against this project; shown on the dashboard, no status change (D12).

### `type Comment`

Comment is one comments row against a requirement_question or work_item
subject (contract-phase3.md's comments section reusing the shared table).

### `const CommentMinLen, CommentMaxLen`

CommentMinLen/CommentMaxLen are the shared bounds for both comment threads
(contract-phase3.md: "content 1-5000 chars").

## models_phase4.go

### `var TicketKeyPattern`

Phase 4 — GitLab ticket linking, time logs, member leave, dashboard,
health, digest. Lead-owned.

TicketKeyPattern finds ticket keys ({PREFIX}-{n}) in commit messages,
branch names and MR text (D7). The prefix must also belong to the
workspace that owns the pushing team before anything is linked.

### `type GitlabLink`

GitlabLink is one work_item_gitlab row joined to its MR mirror.

### `type TimeLog`

YYYY-MM-DD

### `type DashboardFilter`

─── Dashboard (05 Part A.4) ──────────────────────────────────────────────────

DashboardFilter is the GET …/dashboard query; zero values = defaults
(current sprint, else last 14 days; whole project).

### `type PersonMetrics`

PersonMetrics is one People-table row (§16.4). Coaching, not ranking —
never sorted by a score.

### `type Dashboard`

Dashboard is GET …/dashboard. Sections the caller may not see (02 §7.2)
are nil/empty: viewers get totals only, members their own person row.

### `type ReleaseMetrics`

ReleaseMetrics is filled in Phase 5 (releases); nil before.

### `type WeeklySummary`

WeeklySummary is the cached AI weekly summary (Phase 5; manager+ only).

## models_phase5.go

### `const ReleasePlanned, ReleaseFrozen, ReleaseReleased, ...`

Phase 5 — releases, sprints, completion, peer feedback, member report,
AI suggestions, CSV export. Lead-owned.

FeedbackWindow duplicated service_project.go's own CompletionFeedbackWindow
(Phase 1) at the same 14-day value — removed in favor of that single
constant (CLAUDE.md's DRY rule) rather than keeping two names for one
duration; see service_project.go's SetProjectStatus for where it's used.

### `var ReleaseStatusMachine`

ReleaseStatusMachine: planned → frozen → released (design §13).

### `var SprintStatusMachine`

SprintStatusMachine: planned → active → completed.

### `type Release`

Rollup

### `type UpdateReleaseRequest`

frozen | planned | released

### `type SetItemReleaseRequest`

SetItemReleaseRequest / SetItemSprintRequest target an item (nil clears).

### `type ReleaseNotes`

cached AI text, suggest-only

### `type CloseSprintRequest`

CloseSprintRequest: unfinished items go to NextSprintID (carry-over) or
back to the backlog — never silently (design §11).

carry_over | backlog

### `type PeerFeedbackRow`

PeerFeedbackRow is an individual rating — owner/overseer only.

### `type MyFeedback`

MyFeedback is what the rated member sees: average + comments only after
the window closes AND ≥3 distinct raters; no rater ids or timestamps,
comments sorted by text (02 §7.1).

### `type FeedbackView`

FeedbackView is GET …/feedback.

owner/overseer only

### `type MemberReport`

MemberReport is the auto-built outcome report (design §15).

owner view, or own after the ≥3 rule

### `type SuggestedItem`

─── AI suggestions (suggest-only; a human confirms every write) ─────────────

## project_db_test.go

### `func newProjectFixture`

newProjectFixture seeds an org with owner/m1/m2 as active members, one
outsider user who is not in the org, and a project on a group with the given description. The group has a
child group; m1 (in the child) and m2 are its students, mentor is its mentor.

### `func TestCreateAssignmentWorkspace_LinksTeamAndProjectAndRostersMembers`

CreateAssignmentWorkspace must link the workspace to both the project and its
new gitlab team, and roster the members on both sides.

### `func TestCreateAssignmentWorkspace_RejectsNonStudentMembers`

New team members must be students in the project group's subtree: a mentor
of the group is rejected and nothing is created.

## repo.go

### `type Repo`

Repo is the workspace data layer. Methods that must join a caller's
transaction take a pgx.Tx (or DBTX) explicitly; the rest use the pool.
Every query is scoped by project_id (and org_id where the project is
looked up), so a row id from another project can never match.

### `type DBTX`

DBTX is satisfied by both *pgxpool.Pool and pgx.Tx, so read helpers can
run inside or outside a transaction.

### `func (Repo) InTx`

InTx runs fn inside one transaction, committing on nil and rolling back
otherwise. Locks taken inside fn (FOR UPDATE, pg_advisory_xact_lock) span
both the check and the write, as 02 §8 requires.

### `func (Repo) Pool`

Pool exposes the pool for the few callers (jobs, middleware wiring) that
need it directly.

## repo_ai_cache.go

### `func (Repo) GetAICache`

repo_ai_cache.go — workspace_ai_cache data layer (D11 "AI called once"):
one row per (project, kind, cache_key), shared by every phase's cached AI
feature (RequirementGaps today; epic/task-breakdown/change-impact/summary
suggestions in later phases). Assignee suggestion is deliberately not
cached (D20) and never uses this table.

GetAICache loads a cached AI output into out, reporting false (not an
error) when no row exists yet — the normal "compute it" path.

### `func (Repo) SetAICache`

SetAICache stores output under (projectID, kind, cacheKey). A concurrent
computer racing this insert is harmless — ON CONFLICT DO NOTHING keeps
whichever wrote first, and callers always re-read rather than trust their
own just-computed value as authoritative.

### `func (Repo) SetAICacheForce`

SetAICacheForce overwrites an existing cache row — the one deliberate
exception to SetAICache's first-write-wins rule, used only by
WeeklySummary's own "regenerate" (contract-phase5.md 5c): a manager
explicitly asking for a fresh weekly summary, capped by
SummaryRegenPerDay, must actually replace the cached text rather than
silently keep the old one.

## repo_assignees.go

### `func (Repo) ListAssigneesByItem`

ListAssigneesByItem returns one item's assignee rows with the user's name.

### `func (Repo) ListAssigneesForItems`

ListAssigneesForItems batch-loads assignees for a page of items (list/board
reads), keyed by item id, avoiding one round trip per row.

### `func (Repo) InsertAssignee`

InsertAssignee adds one assignee row. Unique-violation on the one-owner
partial index surfaces as db.IsUniqueViolation to the caller (service_assign.go
maps it to ErrConflict — 02 §4 "unique-owner violation (23505) → ErrConflict").

### `type LeavingItemAssignment`

LeavingItemAssignment is one open item a leaving/removed member was
assigned to (service_onboarding.go's RemoveMember cascade, contract-
phase4.md 4c).

### `func (Repo) ListOpenAssignmentsForUser`

ListOpenAssignmentsForUser returns every non-archived, non-terminal
(not done/wont_do) item's assignee rows for userID in projectID — every
role, not just owner, since RemoveMember drops all of them on an open item
(reviewer/tester/developer included) while leaving history on closed items
untouched.

### `func (Repo) IsApprovedTrackMember`

IsApprovedTrackMember reports whether userID is an approved member of
trackID — the assignee eligibility rule for a tracked item.

## repo_brief.go

### `func (Repo) UpsertBriefApproval`

repo_brief.go — brief_approvals data layer (D13's two-person brief sign-off).

UpsertBriefApproval records/updates the caller's approval of the brief page
at its current wiki version, for the current requirement version.
approverRole is one of 'owner','manager','track_lead' — the role the
approver held at the moment they approved, so a later demotion can't be
backdated into "never approved."

### `func (Repo) ListBriefApprovals`

ListBriefApprovals lists every approval on the current requirement version,
newest first, with the approver's current name.

### `func IsBriefAgreed`

IsBriefAgreed reports whether, among approvals on requirementVersion at
exactly wikiVersion, there is one by the project owner and one by a
different user holding manager or track_lead (D13's "agreed" rule).

### `func (Repo) SetBriefWikiPageID`

SetBriefWikiPageID stores the brief page pointer (CreateBriefPage, once).

### `func (Repo) SetBriefStatus`

SetBriefStatus moves brief_status directly (ApproveBrief's own write, under
the project row lock already held by the caller) and stamps
brief_agreed_at the first time it becomes agreed.

## repo_comments.go

### `const commentColumns`

repo_comments.go — the generic `comments` table (already used by wiki,
messaging, etc.) applied to two new subject types (contract-phase3.md):
"requirement_question" (question threads) and "work_item" (item threads).
Raw SQL against the shared table, matching wiki/repo.go's own comments
section, rather than a shared comments package — see that file's doc
comment on why every domain owns its own scoped queries here.

### `func (Repo) ListComments`

ListComments cursor-paginates one subject's comment thread, oldest first
(a thread reads top-to-bottom, unlike every other list in this package).

### `func (Repo) InsertComment`

InsertComment appends one comment row on subjectType/subjectID.

## repo_dashboard.go

### `func (Repo) ProjectItemTotals`

repo_dashboard.go — Phase 4 (contract-phase4.md 4d) read-only aggregation
queries over work_items/work_item_events/assignees/time logs/
work_item_gitlab/gitlab_* mirrors/reviews/standups. No aggregation tables
(per the contract) — every read here is a plain query run at request time.
Several metrics are deliberately shallow for this phase (documented inline
with `ponytail:`) — the Dashboard struct has more columns than a first
pass can responsibly fill with real signal; the ones that drive
"needs attention" and health are real, the deep percentile/AI ones are
zero-valued until there's a concrete need to spend the query budget on them.

─── totals / progress ──────────────────────────────────────────────────────

ProjectItemTotals returns the non-archived item count and how many are done.

### `func scanAttentionItems`

─── needs attention ────────────────────────────────────────────────────────

### `func (Repo) ListBlockedItems`

ListBlockedItems returns every currently-blocked item, with how long
(since the latest transition into blocked).

### `func (Repo) ListOverdueItems`

ListOverdueItems returns open items past their due date.

### `func (Repo) ListStaleReviewItems`

ListStaleReviewItems returns feature specs stuck in_review longer than
DocReviewReminderAfter — the same staleness rule service_reminders.go's
job already uses, surfaced here for the dashboard's own attention list.

### `func (Repo) ListOpenS1S2Bugs`

ListOpenS1S2Bugs returns open critical/high bugs.

### `func (Repo) ListStuckOnboardingPeople`

ListStuckOnboardingPeople returns active members who joined more than
staleAfter ago and still haven't finished every required onboarding step.

### `func (Repo) ListInactiveMembers`

ListInactiveMembers returns active members of projectID whose computed
last-activity is before cutoff — the dashboard's own use of the same
signal RunInactivitySweep sweeps across every project with.

### `func (Repo) ListLeaderlessTracks`

ListLeaderlessTracks returns tracks with no lead.

### `func (Repo) Burndown`

─── delivery ───────────────────────────────────────────────────────────────

Burndown returns one DayPoint per day in [from,to]. ponytail: Open is
derived from cumulative created-vs-closed event counts rather than a daily
WIP snapshot table, so a reopened-then-reclosed item can skew a single
historical day slightly; add a nightly snapshot if exact historical WIP is
ever needed — today's (rightmost) point is always exact.

### `func (Repo) WeeklyDoneThroughput`

WeeklyDoneThroughput returns one WeekPoint per ISO week in [from,to] —
items transitioned to done that week.

### `func (Repo) LeadTimeHours`

LeadTimeHours returns created->done hours for every item done in
[from,to] — the raw sample PercentileStat is computed from in Go
(service_dashboard.go's percentile helper).

### `func (Repo) BlockedHoursTotal`

BlockedHoursTotal sums how long every currently-blocked item has been
blocked, in hours.

### `func (Repo) ListDoneItemTitles`

ListDoneItemTitles returns "[type] title" for every non-archived item
transitioned to done since since — WeeklySummary's own "shipped" input
(contract-phase5.md 5c), read from work_item_events rather than work_items
so a since-reopened item still counts for the week it was actually done.

### `func (Repo) BugsBySeverity`

─── quality ────────────────────────────────────────────────────────────────

BugsBySeverity returns open-bug counts and the oldest open bug's age, per
severity.

### `func (Repo) BugInflowVsFix`

BugInflowVsFix returns weekly bug creation counts, with that same week's
fixed (done) count folded in.

### `func (Repo) ReopenStats`

ReopenStats returns total reopen_count summed across items, and how many
items ever reached done (the denominator for a reopen rate).

### `func (Repo) EscapedBugsCount`

EscapedBugsCount counts bugs flagged as a regression (a bug in something
already shipped) — the "escaped to production" proxy this phase uses.

### `func (Repo) GitlabQualitySignals`

GitlabQualitySignals reads CI pass rate and MR size stats for a
GitLab-linked project directly off gitlab's own mirror tables — nil/zero
when teamID is nil (no GitLab project yet).

### `func (Repo) PersonMetricsRows`

─── people / tracks / plan tree ────────────────────────────────────────────

PersonMetricsRows returns one row per active member (or just onlyUserID,
when set) — WIP/completed/reviews/minutes-logged/onboarding are real;
AttendancePct/StandupsPosted/EstimateAccuracy/ReopensCaused/
ReviewResponseHrs stay zero-valued this phase (ponytail: coaching-only
fields with no queries written yet — add them alongside the meeting-
attendance and estimate-vs-actual UI that would actually surface them).

### `type planTreeRow`

PlanTreeRows returns every non-archived epic/feature/task/bug/subtask with
just what buildPlanTree (service_dashboard.go) needs to assemble the
nested tree in Go.

### `func (Repo) TrackMetricsRows`

TrackMetricsRows returns one row per track with the counts TrackMetrics
needs; CrossTrackBlockers counts the track's open items blocked (a 'blocks'
link) by an open item of another track. CycleTime is filled in by the
dashboard from the project's cycle samples.

### `func percentile`

percentile computes the p-th percentile (0..1) of a sorted-in-place copy
of samples via nearest-rank — small samples (a project's own item counts,
never a huge dataset) don't need interpolation precision.

## repo_digest.go

### `func (Repo) ListActiveProjectIDs`

repo_digest.go — workspace_digests (contract-phase4.md 4d, D11): one row
per project per day, the idempotency guard SendDigests' own "insert first,
0 rows -> skip" check relies on, plus the previous day's health colour for
the "health change vs previous row" notification line.

ListActiveProjectIDs returns every project currently in status='active' —
SendDigests' own per-project loop (contract-phase4.md: "one [digest] per
project per day").

### `func (Repo) InsertDigestIfAbsent`

InsertDigestIfAbsent inserts today's digest row if one doesn't already
exist for this project+day — returns false (no error) when one already
does, which SendDigests treats as "already sent today, skip" (idempotency).

### `func (Repo) PreviousDigestHealth`

PreviousDigestHealth returns the health colour of the most recent digest
strictly before day, "" if this is the project's first ever digest.

## repo_events.go

### `type eventInsert`

eventInsert is one work_item_events row — append-only, exactly one per
logical change, written in the same tx as the change itself.

### `func (Repo) InsertItemEvent`

InsertItemEvent appends one event row.

### `func (Repo) ListItemEvents`

ListItemEvents cursor-paginates one item's timeline, oldest id first is not
useful for a log — newest first, keyset on the IDENTITY id itself (already
strictly increasing, so no composite cursor is needed).

### `func (Repo) CountItemEvents`

CountItemEvents is used by the planning board's "Logs" tab count — a real
number instead of the old fixture's hardcoded 5.

### `func (Repo) CountCommentsByItem`

CountComments counts non-deleted comments on a work item (comments.subject_type
was widened for 'work_item' in 037) — the issues feed's real "comments" count.

### `func (Repo) ListRecentEventsForItems`

ListRecentEventsForItems returns the most recent events across a set of
items (planning board's change log), newest first.

### `func (Repo) GetUserName`

GetUserName is the planning board's own tiny lookup for the caller's
display name (claims carries no name — see internal/auth.Claims).

### `func beforeIDFromCursor`

beforeIDFromCursor / cursorFromID: ListItemEvents' cursor is just the
event id itself, base10 — no need for pagination.EncodeCursor's
(time,id) pair since work_item_events.id is already a strictly
increasing IDENTITY column.

## repo_feedback.go

### `func (Repo) HasSharedWork`

repo_feedback.go — Phase 5 (contract-phase5.md 5b) data layer for
peer_feedback and the member outcome report (migration 040 + existing
Phase 1-4 tables).

HasSharedWork reports whether userA and userB were both assignees (any
role) on at least one non-archived item in projectID — SubmitPeerFeedback's
own "worked together" gate (ErrNoSharedWork).

### `func (Repo) ListRateableMembers`

ListRateableMembers returns every active member of projectID (other than
callerID) who shares at least one item with callerID — GetFeedback's own
"who can I rate" list.

### `func (Repo) UpsertPeerFeedback`

UpsertPeerFeedback inserts or (while the window is still open) replaces
one caller's rating of one teammate.

### `func scanPeerFeedbackRows`

peer_feedback.from_user/to_user are ON DELETE SET NULL, so a rater or
ratee whose account was later deleted must be scanned as a nullable id —
PersonRef.UserID falls back to "" the same way ActorName falls back to
"Former member" elsewhere in this package.

### `func (Repo) ListGivenFeedback`

ListGivenFeedback returns every rating fromUser has given in projectID.

### `func (Repo) ListAllFeedback`

ListAllFeedback returns every rating in projectID — owner/overseer only
(D15).

### `func (Repo) FeedbackReceivedStats`

FeedbackReceivedStats returns toUser's average rating, sorted comments, and
distinct rater count — MyFeedback's own "average + comments only after ≥3
raters" input (02 §7.1), and the same average an owner sees unconditionally
(BuildMemberReport).

### `func (Repo) SetShowcaseOptIn`

SetShowcaseOptIn updates the caller's own showcase opt-in flag.

### `type memberReportBase`

memberReportBase holds the person/role/showcase fields MemberReport starts
from — the one row every report needs regardless of which stats a caller
may see.

### `func (Repo) GetMemberReportBase`

GetMemberReportBase resolves the reported-on member's identity/role/
showcase flag, or ErrNotFound if they were never a member of this project.

### `type MemberReportCounters`

MemberReportCounters is every count-shaped field BuildMemberReport needs
from a handful of small, indexed queries — grouped into one struct so the
service layer stays a single readable assembly step.

### `func (Repo) MemberReportCounts`

MemberReportCounts runs every MemberReportCounters sub-query.

### `func (Repo) MemberReportGitlabCounts`

MemberReportGitlabCounts returns MR-opened/merged counts for userID on a
GitLab-linked project's own team — zero/zero when teamID is nil (no GitLab
project yet), the same shape GitlabQualitySignals uses.

## repo_gitlab.go

### `func (Repo) GetProjectByTeamID`

repo_gitlab.go — Phase 4 (contract-phase4.md 4a) data layer: resolving a
gitlab team_id back to its workspace project, the work_item_gitlab link
table, and the read-only joins against gitlab's own gitlab_merge_requests
mirror this package needs for the pipeline/size badges and the
merged-and-green automation check. Raw SQL against gitlab's tables rather
than an import of that package's Repo — workspace already imports the
gitlab package itself (for GitlabRefInfo/Service), but its Repo/DBTX layer
is private, and this is the only gitlab-owned state workspace's own
dashboard/automation reads (same "plain scoped SELECT" convention
wiki/orgs already use for cross-package reads of workspace's own tables).

GetProjectByTeamID resolves the workspace project a gitlab team_id
belongs to — LinkGitlabRef's first resolve step. ErrNotFound means no
workspace project (in this org) has ever been provisioned with this team.

### `func (Repo) SetProjectTeamID`

SetProjectTeamID is the one-time write GitLab provisioning (D8) makes once
the team is created — a dedicated method (not UpdateProject's general
patch) since team_id is otherwise immutable after provisioning.

### `func (Repo) UpsertWorkItemGitlab`

UpsertWorkItemGitlab links one gitlab ref to an item, keyed
UNIQUE(item_id, kind, gitlab_ref) — redelivery-safe (a re-sent webhook just
refreshes updated_at/merge_request_id/state).

### `func (Repo) SetGitlabLinkSyncStatus`

SetGitlabLinkSyncStatus records the outcome of a reviewer-sync attempt
against one MR link (contract-phase4.md 4a step 5).

### `func (Repo) GitlabAutomationReadiness`

GitlabAutomationReadiness reports whether every MR linked to itemID is
merged, and the most-recently-updated one's mirrored pipeline finished
green — the merged-and-green precondition for the in_review->testing
automation step (contract-phase4.md 4a step 4).

### `func (Repo) ListItemGitlabLinks`

ListItemGitlabLinks is GET .../items/{itemID}/gitlab — every ref linked to
an item, joined to its MR mirror for state/pipeline/size when it's an MR.

### `func (Repo) ListReviewerUserIDs`

ListReviewerGitlabTargets returns (userID) for every current reviewer
assignee of itemID — LinkGitlabRef's own reviewer-sync step resolves each
one's GitLab identity separately via gitlab.Service.ResolveGitlabUserID.

## repo_inactivity.go

### `type inactiveMember`

repo_inactivity.go — the workspace.inactivity_sweep daily job's read
(contract-phase4.md 4c). last_active is the most recent of: a work item
event actored by them, a time log, a standup update, or (best-effort,
cross-package raw read — see repo_gitlab.go's own doc comment for why this
package reads gitlab's tables directly) a GitLab commit on the project's
team, floored at their own joined_at so a just-added member is never
flagged before they've had a chance to do anything.

### `func (Repo) ListActiveMembersLastActivity`

ListActiveMembersLastActivity returns every active member of every active
project, with their computed last-activity time — the sweep's own code
buckets these into the 7d/14d stages (service_reminders.go's
RunInactivitySweep) rather than filtering in SQL, so one query serves both
thresholds.

## repo_interest.go

### `func (Repo) UpsertInterest`

UpsertInterest inserts a new interest, or refreshes an existing one that is
still 'new' or a 'rejected' row past the 30-day reapply cooldown (01 §4).
An anonymous upsert (nil userID) never touches a row already tied to an
account, and an account only takes over an unclaimed row or its own. Returns
false (no error) when the row exists but is outside those cases —
the caller (SubmitInterest) treats that identically to success
(D14's single generic acknowledgement).

### `func (Repo) ListInterests`

ListInterests is the manager+ review list, cursor-paginated, optionally
filtered by status.

### `func (Repo) GetInterest`

GetInterest fetches one interest scoped to its project.

### `func (Repo) AcceptInterest`

AcceptInterest flips status new->accepted, stamping the reviewer and the
invite it now points at. 0 rows (already reviewed by a concurrent request)
surfaces as ErrAlreadyReviewed. Must run after the project's seat count has
already been checked, in the same transaction (the project row lock
serializes concurrent accepts, so nothing itself re-checks the seat count
here).

### `func (Repo) MarkInterestJoined`

MarkInterestJoined flips an accepted interest to joined and records the
account it resolved to — the direct "email is already an org member" path
(the invite path's own join happens later, inside orgs.Join).

### `func (Repo) RejectInterest`

RejectInterest flips status new->rejected.

### `func (Repo) SetInterestAIScore`

SetInterestAIScore persists a rank result once, clamped by the caller.

### `func (Repo) CountAcceptedPendingInterests`

CountAcceptedPendingInterests counts accepted interests whose linked
invite hasn't been accepted, revoked, or has expired yet — the reserved-
seat half of the seat definition (contract-phase1.md).

### `func (Repo) ExpireInvitedInterests`

ExpireInvitedInterests flips accepted interests whose linked invite has
expired or was revoked back to invite_expired, releasing the seat they
reserved. Returns the number of rows changed.

### `const purgeBatchLimit`

purgeBatchLimit bounds one purge pass so the daily job never holds a huge
transaction/lock set on project_interests (02 §4.7).

### `func (Repo) PurgeInterests`

PurgeInterests deletes stale interests (new/rejected/invite_expired older
than the retention window, or any non-joined row on a project that's been
cancelled/archived for that long) and scrubs PII off old joined rows.
Returns the number of rows deleted (scrubbed rows are not counted).

### `func (Repo) ListDiscoverable`

ListDiscoverable returns recruiting workspaces in the org that are open
(accepting, deadline not passed) and the user is not already an active or
invited member of, oldest first.

zero cursor sorts before every row

### `func (Repo) ListMyInterests`

ListMyInterests returns the user's interests with the workspace they target.

### `func (Repo) GetUserNameEmail`

GetUserNameEmail reads the identity a logged-in applicant is submitted under.

### `func (Repo) InterestExistsForEmail`

InterestExistsForEmail reports whether (project, email) already has a row
in any status other than a rejected one (rejected rows may reapply). An
unclaimed anonymous 'new' row does not count: the logged-in applicant adopts it.

### `func (Repo) IsActiveOrInvitedMember`

IsActiveOrInvitedMember reports a seat-holding or pending membership.

### `func (Repo) WithdrawInterest`

WithdrawInterest deletes the user's own interest while it is still 'new'.

## repo_items.go

### `const workItemColumns`

Phase 2 — work items data layer. Every query joins workspace_projects so
the item's display key (key_prefix + "-" + key_num) is computed once, in
SQL, everywhere an item is read.

### `type itemInsert`

itemInsert is the fully-resolved set of columns CreateWorkItem writes.

### `func (Repo) BumpItemSeq`

BumpItemSeq atomically reserves the next key number for a project, only
while it's still writable (01 §4 "Item key counter") — 0 rows means the
project moved to a terminal status concurrently.

### `func (Repo) InsertWorkItem`

InsertWorkItem inserts the row at keyNum (already reserved by BumpItemSeq
in the same tx) and returns the scanned item.

### `func (Repo) GetWorkItemByID`

GetWorkItemByID scopes strictly by (id, project_id) — the composite
uniqueness the 037 FKs rely on.

### `func (Repo) GetWorkItemByKeyNum`

GetWorkItemByKeyNum resolves the numeric half of a "PREFIX-123" ref.

### `func (Repo) LockWorkItem`

LockWorkItem is GetWorkItemByID under FOR UPDATE — the item-row lock every
write path (update, move, transition, assignees) takes before checking or
writing anything else (01 §4's canonical lock order).

### `func (Repo) UpdateItemFields`

UpdateItemFields applies a fully-resolved PATCH under the optimistic lock:
0 rows means either the version is stale (row still exists) or the item is
gone/archived — the caller (service_items.go) tells those apart with a
follow-up read.

### `func (Repo) UpdateItemParent`

UpdateItemParent re-parents an item (and, by the caller recomputing every
descendant's epic_id/feature_id under the same graph lock, its whole
subtree) — Move's own version check.

### `func (Repo) UpdateDescendantAncestors`

UpdateDescendantAncestors rewrites epic_id/feature_id on every existing
descendant of itemID after a move — called under the project graph lock,
in the same tx as UpdateItemParent (Move re-checks the whole subtree).

### `func (Repo) UpdateItemStatus`

UpdateItemStatus writes a status change (leaf transition or a system
roll-up) plus its version bump. reason only applies to the row's own
blocked_reason column; the event row is written separately
(repo_events.go) in the same tx.

### `func (Repo) ArchiveItem`

ArchiveItem sets archived_at — refused (0 rows) when it already has
non-archived children (service_items.go checks that first, but the FK on
parent_id gives no defence here since archiving isn't a delete).

### `func (Repo) DeleteItem`

DeleteItem hard-deletes — only ever called after the service confirms
"todo, single create event".

### `func (Repo) CountNonArchivedChildren`

CountNonArchivedChildren reports whether itemID still has live children —
Archive's "not while it has non-archived children" rule.

### `func (Repo) ListChildStatuses`

ListChildStatuses returns the statuses of itemID's direct non-archived
children — the roll-up's own input (service_execution.go computes the
aggregate; this is deliberately dumb).

### `func scanItemRef`

ItemRef projection, shared by parent/children/link lookups.

### `func (Repo) GetItemRef`

GetItemRef loads the compact pointer form of one item.

### `func (Repo) ListChildRefs`

ListChildRefs returns every non-archived direct child of itemID.

### `func (Repo) ListWorkItems`

─── list ───────────────────────────────────────────────────────────────────

ListWorkItems applies ItemFilter with keyset pagination on (created_at, id).

### `func (Repo) ListSimilarItems`

ListSimilarItems runs the trgm dedup query (01 §4 "Dedup"): SET LOCAL keeps
the threshold change scoped to this transaction only, which is required
behind the Neon pooler (set_limit() is session-scoped and unsafe there).

### `func (Repo) IsFeatureDocApproved`

IsFeatureDocApproved reports a feature's own doc_status — the task
in_progress doc gate (contract-phase2.md "Doc gate").

### `func (Repo) HasOpenIncomingBlock`

HasOpenIncomingBlock reports whether itemID is the target of an
unresolved `blocks` link from another still-open item.

### `func (Repo) LockMemberRow`

LockMemberRow takes the project_members row lock the WIP check must hold
across its count and the transition write (01 §4 "WIP limit"). Called with
a pool connection during a read-only preview (ItemDetail's legal-transition
scan), the FOR UPDATE lock still runs but releases immediately with that
single implicit transaction — harmless, and the same code path either way.

### `type planningItem`

planningItem is one row of the caller's assigned-open-items feed — the
planning board/issues endpoints' own read model (service_planning.go),
deliberately separate from WorkItem since it carries cross-project display
fields (project title, owner/creator names) no single-project view needs.

### `func (Repo) ListAssignedOpenItems`

ListAssignedOpenItems returns userID's open (not done/wont_do), non-archived
work items across every workspace they're an active member of, most
recently updated first — the planning board/issues feed's one query.

### `func (Repo) CountOpenExecutionItems`

CountOpenExecutionItems counts non-archived items actively in flight
(in_progress/in_review/testing) — SetProjectStatus's own active→completed
gate (contract-phase5.md 5b, ErrCompleteBlocked).

### `func (Repo) CountOwnedInProgress`

CountOwnedInProgress counts userID's owned, non-archived in_progress items
in a project — the WIP limit's own count.

## repo_links.go

### `func (Repo) LockItemGraph`

LockItemGraph takes the per-project advisory transaction lock that
serialises every `blocks`-cycle check and Move's ancestor rewrite (01 §4).
pg_advisory_xact_lock auto-releases at commit/rollback, which is required
behind the Neon pooler — a session-scoped lock would leak across pooled
connections.

### `func (Repo) LoadBlocksEdges`

LoadBlocksEdges loads every `blocks` edge in a project into an in-memory
adjacency map for statemachine.HasPath — the "shared DFS ... once the
graph is loaded under the project graph lock" statemachine.go documents.
Must be called after LockItemGraph in the same tx.

### `func (Repo) InsertLink`

InsertLink inserts one work_item_links row. Duplicate-kind/relates/duplicates
violations surface as db.IsUniqueViolation for the caller to map to ErrConflict.

### `func (Repo) LinkExists`

LinkExists reports whether the exact (from,to,kind) row is already there —
used by the blocked-transition path to avoid inserting a duplicate blocker
link (contract: "creates the blocker → item blocks link if absent").

### `func (Repo) ListItemLinks`

ListItemLinks returns every link touching itemID, from both directions.

## repo_meetings.go

### `func (Repo) InsertMeeting`

repo_meetings.go — project_meetings / meeting_attendance / standup_updates
data layer (contract-phase3.md's Meetings/Standups section).

InsertMeeting appends the project_meetings row for a calendar event already
created (calendar.Service.CreateEvent runs its own transaction — see
service_meetings.go's own doc comment on why this isn't one shared tx).

### `func (Repo) ListMeetings`

ListMeetings cursor-paginates a project's meetings, newest-scheduled first.

### `func (Repo) GetMeeting`

GetMeeting scopes a single meeting to its project — the IDOR guard for
RecordAttendance/ConvertActionItem.

### `func (Repo) UpsertAttendance`

UpsertAttendance records one attendee's status for one occurrence —
PRIMARY KEY (calendar_event_id, occurrence_at, user_id) makes a re-submit
for the same occurrence an update, not a duplicate.

### `func (Repo) UpsertStandup`

─── Standups ─────────────────────────────────────────────────────────────────

UpsertStandup writes today's (or a given day's, but PostStandup always
passes the caller's current UTC date) update for one user, replacing any
existing row for that (project, user, day).

### `func (Repo) ListStandups`

ListStandups returns every standup posted for one project+day.

## repo_members.go

### `const memberColumns`

─── members ────────────────────────────────────────────────────────────────

### `func (Repo) ListMembers`

ListMembers returns every non-removed member of a project.

### `func (Repo) GetMember`

GetMember returns one project's member row for userID, including left/removed.

### `func (Repo) ListManagerUserIDs`

ListManagerUserIDs returns the active owner+manager user ids on a project —
the standard recipient set for a manager-escalation notification (brief/doc
review reminders, S1 bug triage, last-reviewer-removed).

### `func (Repo) IsActiveOrgMember`

IsActiveOrgMember reports whether userID is an active member of orgID —
AddMember and interest-accept both require this before adding someone.

### `func (Repo) FindActiveOrgMemberByEmail`

FindActiveOrgMemberByEmail resolves email to an active org member's user
id — ReviewInterest's accept path uses this to decide direct-add vs.
invite-issue without ever telling the caller which branch it took (02 §4.4).

### `func (Repo) UpsertMember`

UpsertMember inserts a member row, or re-activates a left/removed row as
status (never touching an already active/invited row — ON CONFLICT DO
NOTHING lets the caller detect "already on this project" itself).

### `func (Repo) UpdateMemberRole`

UpdateMemberRole changes an active member's role.

### `func (Repo) SetMemberStatus`

SetMemberStatus moves a member to left/removed, stamping left_at, in the
caller's transaction — leave/remove also deletes track memberships (a
separate call, see DeleteTrackMembersOfUser) in the same tx.

### `func (Repo) RespondToInvite`

RespondToInvite accepts (status active) or declines (status left, since the
invite never became real membership) a pending invited row.

### `func (Repo) SwapOwner`

SwapOwner transfers ownership in one statement pair: whoever currently
holds role='owner' (there is exactly one, by the partial unique index)
becomes a manager, and the target (an active manager) becomes owner. Both
rows are touched inside the caller's transaction, which must already hold
the project's lock. Looking the current owner up by role, rather than
trusting a caller-supplied id, keeps this correct even when the caller is
an overseer acting as owner without actually holding the row.

### `func (Repo) CountSeatMembers`

CountSeatMembers counts active/invited manager+member rows — the
membership half of the seat definition (SeatsUsed adds pending-accepted
interests on top).

### `func (Repo) CountActiveManagersAndMembers`

CountActiveManagersAndMembers counts active-only (not invited) manager+
member rows — SetProjectStatus's recruiting->active precondition
("active manager/member count >= team_size_min").

### `func scanTrack`

─── tracks ─────────────────────────────────────────────────────────────────

### `func (Repo) ListTracks`

ListTracks returns every track in a project with its members attached.

### `func (Repo) GetTrack`

GetTrack returns one track (with members) scoped to its project.

### `func (Repo) TrackNameTaken`

TrackNameTaken reports whether name (case-insensitive) is already used by
another track in the project.

### `func (Repo) UpdateTrack`

UpdateTrack applies a partial patch.

### `func (Repo) DeleteTrack`

DeleteTrack removes a track (project_track_members cascades; work_items in
Phase 2+ hold the track via a non-cascading FK, so a track in use there
will fail with a foreign-key error surfaced as a 500 until Phase 2 adds its
own "track in use" check).

### `func (Repo) UpsertTrackMember`

UpsertTrackMember adds userID to a track at status (pending for self-join,
approved for a manager/lead add), re-approving a previously-left pick.

### `func (Repo) ApproveTrackMember`

ApproveTrackMember flips a pending pick to approved.

### `func (Repo) DeleteTrackMembersOfUser`

DeleteTrackMembersOfUser removes every track membership a leaving/removed
user holds in a project, in the caller's transaction.

### `func (Repo) ClearTrackLeadIfUser`

ClearTrackLeadIfUser nulls lead_user_id on every track userID currently
leads (RemoveMember's cascade, contract-phase4.md 4c: "track becomes
leaderless — new assignments blocked until a lead is set") and returns
which track ids were cleared, in the caller's transaction.

### `type AssigneeCandidate`

ListApprovedTrackMemberIDs returns the approved members of one track — the
dashboard's own track-lead visibility scope (D15: "track lead: project
totals + own track rows/people").
AssigneeCandidate is one SuggestAssignees candidate — an active member's
name, self-reported skills (from user_profiles.skills), and current
owned-in-progress WIP.

### `func (Repo) ListAssigneeCandidates`

ListAssigneeCandidates returns every active member of projectID with their
profile skills and live WIP — SuggestAssignees' own candidate pool
(contract-phase5.md 5c; D20 — the caller never caches this).

### `func (Repo) IsTrackLead`

IsTrackLead reports whether userID leads trackID.

### `func (Repo) ListLedTrackIDs`

IsAnyTrackLead reports whether userID leads any track in the project —
GetProject's LedTrackIDs, and IsTrackLeadOfProject-style checks.

### `func (Repo) ListMyTrackIDs`

ListMyTrackIDs returns the tracks userID is an approved member of.

## repo_metrics.go

### `type cycleSample`

Delivery and quality metrics read from the item event log (§16.2–16.3,
docs/project-workspace-plan/05-metrics-and-tests.md). Every sample is an
interval that ended inside [from, to].

cycleSample is one item's cycle time: its first move to in_progress to the
first done after it, in hours. TrackID is the item's track (nil = none).

### `func (Repo) CycleTimeSamples`

CycleTimeSamples returns the cycle time of every item that first reached
done (after starting work) inside [from, to].

### `var stageTimeStatuses`

stageTimeStatuses are the working stages Stage time breaks cycle time into.

### `func (Repo) StageHours`

StageHours returns, per working stage, the hours of every stay in it that
ended (the item moved on) inside [from, to] — where items wait is the
bottleneck.

### `func (Repo) DocTurnaround`

DocTurnaround returns, for every feature whose spec was first approved
inside [from, to], the hours from the feature's creation (its draft) to that
approval, and how many times it was submitted for review before it.

### `func (Repo) RequirementQuestionStats`

RequirementQuestionStats counts the project's requirement questions (asked,
answered, assumptions) and the median hours an answered one waited.

### `const bugDensityLimit`

bugDensityLimit caps the bug density list to the features worst hit.

### `func (Repo) BugDensity`

BugDensity returns the features with bugs linked to them (feature_id), most
bugs first, with their task counts — bugs ÷ tasks is the density.

### `func (Repo) MRReviewRounds`

MRReviewRounds returns, per item whose code was reviewed inside [from, to],
how many code review verdicts it took.

## repo_onboarding.go

### `const onboardingStepColumnsPlain`

onboardingStepColumnsPlain is onboardingStepColumns without the "os."
alias — INSERT/UPDATE RETURNING clauses have no FROM alias to qualify.

### `func (Repo) ListOnboardingSteps`

ListOnboardingSteps returns every step for a project with userID's own
completion attached (DoneAt is that caller's, per the contract).

### `func (Repo) GetOnboardingStep`

GetOnboardingStep fetches one step scoped to its project.

### `func (Repo) NextStepPosition`

NextStepPosition returns one past the current highest position, for a
create request that doesn't specify one explicitly.

### `func (Repo) UpdateOnboardingStep`

UpdateOnboardingStep applies a fully-resolved patch.

### `func (Repo) DeleteOnboardingStep`

DeleteOnboardingStep removes a step (onboarding_progress cascades).

### `func (Repo) SetOnboardingStepDone`

SetOnboardingStepDone marks a step done/undone for userID.

### `func (Repo) IsOnboardingComplete`

IsOnboardingComplete reports whether userID has completed every required
step of a project (vacuously true when there are none).

## repo_project.go

### `func (Repo) InsertProject`

InsertProject inserts the workspace_projects row. p's zero-value fields
(ProjectStatus, BriefStatus, RequirementVersion, WipLimit, HealthThresholds)
take their column defaults.

### `func (Repo) GetProject`

GetProject returns a project scoped to its org — defense in depth on top
of the ProjectCtx the caller already resolved.

### `func (Repo) GetProjectOrgID`

GetProjectOrgID resolves a project id straight to its org id, with no org
already in hand to scope by — RequestDocChange's own case, called from
inside wiki's UpdatePage hook with only a page id (see GetFeatureByDocPage).

### `const projectColumnsQualified`

projectColumnsQualified is projectColumns qualified with "p." — needed only
by GetProjectByShareToken, which joins organizations and would otherwise
have an ambiguous "id" between the two tables.

### `func (Repo) GetProjectByShareToken`

GetProjectByShareToken resolves the public share page's project, plus its
org's display name. Rotating the token overwrites this row's own
share_token, so an old link simply stops matching (02 §4.2).

### `func (Repo) LockProject`

LockProject SELECTs ... FOR UPDATE inside tx — the lock a status change or
seat-affecting write must hold across both its check and its write (02 §8).

### `func (Repo) KeyPrefixTaken`

KeyPrefixTaken reports whether org+prefix is already used by another
project. excludeProjectID, if non-empty, ignores that project's own row
(UpdateProject keeping its existing prefix).

### `type projectPatch`

projectPatch is UpdateProject's fully-resolved set of column values —
service_project.go fills every field from the existing row COALESCEd with
the request's overrides, so this stays a plain UPDATE with no per-field
COALESCE branching (skills/interest_deadline can't distinguish "clear" from
"unset" through COALESCE alone; the service already resolved that).

### `func (Repo) UpdateProject`

UpdateProject applies a fully-resolved patch.

### `func (Repo) UpdateProjectStatus`

UpdateProjectStatus performs `UPDATE ... WHERE project_status = from`
(0 rows means another request already moved it — ErrConflict) and stamps
the lifecycle timestamps a transition triggers. tx must already hold the
project row's lock (LockProject).

### `func (Repo) RotateShareToken`

RotateShareToken overwrites the share token unconditionally — the old link
404s on its very next use (02 §4.2).

### `func (Repo) GetProjectWikiSpace`

SetProjectWikiSpace stores the wiki_space_id/brief_wiki_page_id pointer.
Phase 1 only wires the space; brief_wiki_page_id stays NULL until Phase 3.

### `func (Repo) InsertRequirementVersion`

─── requirement versions ──────────────────────────────────────────────────

InsertRequirementVersion appends a requirement_versions row.

### `func (Repo) ListRequirementVersions`

ListRequirementVersions returns every version, newest first.

### `func (Repo) UpdateRequirementText`

UpdateRequirementText sets the current requirement text/version and,
unless the brief was already agreed on a later version, reopens brief
review by dropping brief_status back to clarifying.

### `const projectSummaryColumns`

─── list ───────────────────────────────────────────────────────────────────

### `func (Repo) ListProjects`

ListProjects returns every project the caller is an active member of; when
overseer is true (projects.oversee), every project in the org instead.

### `func (Repo) ListInvitations`

ListInvitations returns every project the user has a pending (status
invited) project_members row on — GET /api/workspaces/invitations.

### `type GitlabInfo`

GitlabInfo is the provisioned gitlab project behind a workspace's team.

### `func (Repo) GetProjectGitlab`

GetProjectGitlab returns the project_teams gitlab fields for a workspace;
all nil when it has no team.

## repo_release.go

### `const releaseColumns`

repo_release.go — Phase 5 (contract-phase5.md 5a) data layer for releases
and release_snapshots (migration 040).

### `const releaseRollupSelect`

releaseRollupColumns appends the feature/bug rollup counts ListReleases and
GetRelease both need — a per-release features_total/features_done/
open_bugs used by the release panel's readiness checklist.

### `func (Repo) ListReleases`

ListReleases returns every release for a project, newest first, with
rollup counts.

### `func (Repo) GetRelease`

GetRelease returns one release with rollup counts.

### `func (Repo) LockRelease`

LockRelease is GetRelease's own-row-only variant under FOR UPDATE — the
lock UpdateRelease holds across its status check and its write (contract:
"all under release row FOR UPDATE").

### `func (Repo) InsertRelease`

InsertRelease creates a new planned release.

### `func (Repo) UpdateReleaseFields`

UpdateReleaseFields renames the version and/or updates target_at (no
status change — UpdateReleaseStatus below handles that).

### `func (Repo) UpdateReleaseStatus`

UpdateReleaseStatus applies a machine-checked status transition, stamping
frozen_at/released_at as appropriate. tx must already hold the release
row's lock (LockRelease).

### `func (Repo) CountFeaturesNotDoneInRelease`

CountFeaturesNotDoneInRelease reports how many non-archived features still
target releaseID without being done/wont_do — UpdateRelease's own
"released requires every targeted feature done|wont_do" gate.

### `func (Repo) ListItemsByRelease`

ListItemsByRelease returns every non-archived item currently targeting
releaseID — GetReleaseNotes' own "live" (not-yet-released) source, and the
release panel's item list.

### `func (Repo) InsertReleaseSnapshot`

InsertReleaseSnapshot upserts one item's shipped state into
release_snapshots — UpdateRelease's own "writes release_snapshots (item
status + approved_doc_version for every item targeting it)" step, run once
per targeted item inside the same tx as the released transition.

### `func (Repo) ListReleaseSnapshotItems`

ListReleaseSnapshotItems returns a released release's frozen "what shipped"
list — GetReleaseNotes' own source once a release has actually released.

### `func (Repo) SetItemRelease`

SetItemRelease sets (or clears) an item's release_id under the optimistic
version lock — mirrors UpdateItemFields' own "0 rows means stale version or
gone" shape (service_release.go tells those apart with a follow-up read).

### `func (Repo) ReleaseVersionTaken`

ReleaseVersionTaken reports whether project+version is already used by
another release — CreateRelease/UpdateRelease's own version-uniqueness
pre-check (mirrors KeyPrefixTaken's shape).

### `func (Repo) NearestRelease`

NearestRelease returns the project's nearest planned/frozen release
(soonest target_at, released ones last) — the dashboard's own "no release=
filter" default (contract-phase5.md: "or the nearest planned/frozen
release").

### `func (Repo) ScopeAddedAfterFreeze`

ScopeAddedAfterFreeze counts `release` events after a release's freeze
time targeting it — the release metrics' own scope-churn signal.

### `func (Repo) CountDocsNotApprovedInRelease`

CountDocsNotApprovedInRelease counts features targeting releaseID whose
spec doc isn't approved — one of ReleaseMetrics' readiness signals.

### `func (Repo) OpenBugsBySeverityInRelease`

OpenBugsBySeverityInRelease breaks down a release's open bug count by
severity — ReleaseMetrics.OpenBugsBySeverity.

## repo_reminders.go

### `type reminderQuestion`

repo_reminders.go — the two read-only sweeps SendBriefReminders and
SendDocReviewReminders (service_reminders.go) run every tick. Each query
selects only the columns its reminder actually needs, not a full row, since
neither ever writes these rows back.

reminderQuestion is one unanswered requirement_questions row old enough to
remind about.

### `func (Repo) ListUnansweredQuestionsOlderThan`

ListUnansweredQuestionsOlderThan returns every unanswered question created
before cutoff, for the brief reminder job.

### `type reminderDoc`

reminderDoc is one in_review feature doc idle since idleSince, for the doc
review reminder job.

### `func (Repo) ListStaleInReviewDocs`

ListStaleInReviewDocs returns every feature whose doc has been in_review
since before cutoff, measured from its last 'doc'/'review' event (falling
back to updated_at for a doc that has had no event logged since — should
not happen once SubmitDoc always logs one, but keeps the query correct
regardless).

### `func (Repo) GetProjectOwnerUserID`

GetProjectOwnerUserID returns the active owner's user id, if any — the
brief reminder job's 3-day recipient.

no active owner (e.g. transferred mid-flight) — caller treats "" as "skip"

## repo_requirement.go

### `const questionColumns`

repo_requirement.go — requirement_questions data layer (Phase 3: vague
requirement → agreed brief, contract-phase3.md).

### `func (Repo) InsertQuestion`

InsertQuestion appends a requirement_questions row and returns it joined to
the asker's current name.

### `func (Repo) FindDuplicateQuestion`

FindDuplicateQuestion returns the closest near-duplicate question in this
project (any requirement version — an old answer is still context), or nil
if none clears SimilarityThreshold. The threshold is set SET LOCAL so it
never leaks past this transaction on a pooled connection (mirrors
repo_items.go's ListSimilarItems).

### `func (Repo) ListSimilarQuestions`

ListSimilarQuestions is the composer's debounced "already asked?" check —
same trgm convention, up to SimilarLimit hits.

### `func (Repo) ListQuestions`

ListQuestions cursor-paginates a project's question log, newest first.

### `func (Repo) GetQuestion`

GetQuestion scopes a single question to its project — the IDOR guard for
the comments endpoints (no lock; those never write the question row).

### `func (Repo) LockQuestion`

LockQuestion is GetQuestion under FOR UPDATE — AnswerQuestion's own
check-and-write lock.

### `func (Repo) SetAnswer`

SetAnswer records the answer (or assumption) on an unanswered question.
0 rows means it was already answered concurrently — ErrQuestionAnswered.

### `func (Repo) ListAnsweredQuestions`

ListAnsweredQuestions returns every answered question for a requirement
version, oldest first — CreateBriefPage's "Q&A log" section source.

## repo_reviews.go

### `const itemReviewColumns`

repo_reviews.go — work_item_reviews data layer (feature-spec / code review
gate, contract-phase3.md) plus the work_items doc-gate columns it drives,
and the tiny raw reads workspace needs from wiki_pages/wiki_spaces for the
doc/brief views (workspace can import wiki for its exported helpers, but a
plain scoped SELECT here avoids needing a wiki.Service instance just to
read a title/slug/version this package already owns the FK for).

### `func (Repo) InsertDocReview`

InsertDocReview appends one 'doc' verdict row (ReviewDoc).

### `func (Repo) ListItemReviews`

ListItemReviews returns every review of one target ("doc" or "code") on an
item, newest first.

### `func (Repo) AllCurrentReviewersApproved`

AllCurrentReviewersApproved reports whether the item has at least one
current reviewer assignee, and every current reviewer's latest 'doc'
review at exactly wikiVersion is 'approved' (contract-phase3.md
"ReviewDoc"). A reviewer removed from the item stops counting even if
their old review said approved; a current reviewer with no review yet at
this version fails the check.

### `func (Repo) SetItemDocPage`

SetItemDocPage points a freshly created feature item at its spec page
(CreateWorkItem, in the same tx as the insert) — doc_status starts 'draft'.

### `func (Repo) SetDocStatus`

SetDocStatus writes a feature's doc-gate status transition. approvedVersion
non-nil sets approved_doc_version (an approval); clearSpecChanged nulls
spec_changed_at (a fresh approval or re-approval resolves any prior churn
flag). Returns the updated item so the caller can log an event/audit off
its fields.

### `func (Repo) MarkChildTasksSpecChanged`

MarkChildTasksSpecChanged flags every task/subtask under a feature as
affected by a spec change after approval (Flow F) — informational only,
never blocks their own transitions.

### `func (Repo) ClearChildTasksSpecChanged`

ClearChildTasksSpecChanged nulls spec_changed_at on every task/subtask
under a feature — a fresh full approval of the spec resolves any prior
churn flag those children were carrying (contract-phase3.md "ReviewDoc").

### `func (Repo) GetFeatureByDocPage`

GetFeatureByDocPage resolves a wiki page id back to the feature item that
owns it (RequestDocChange's own lookup, called from inside wiki's UpdatePage
tx with only a page id in hand) — 0 rows (ErrNotFound) is a normal, silent
no-op for every wiki page that isn't a feature spec.

### `func (Repo) ListFeaturesWithApprovedDoc`

ListFeaturesWithApprovedDoc returns every non-archived feature in the
project whose doc_status is currently 'approved' — UpdateRequirement's own
fan-out (contract-phase3.md: a new requirement version reopens every
already-approved feature spec for review).

### `func (Repo) GetWikiPageInfo`

GetWikiPageInfo reads a page's slug/version and its space's slug — the
small, already-FK'd read the doc/brief views need without a wiki.Service
instance (see file doc comment).

### `func (Repo) GetWikiPageText`

GetWikiPageText reads a page's title, plain-text body (wiki_pages'
search_text — already maintained by wiki.CreatePageTx/UpdatePage as a
TipTap-JSON-to-plain-text mirror for full-text search, and just as usable
as an AI prompt's source text), and version — Phase 5's own AI methods
(SuggestTaskBreakdown, ChangeImpact) read a feature's spec doc this way
rather than parsing wiki_pages.content's TipTap JSON a second time.

## repo_sprint.go

### `const sprintRollupSelect`

repo_sprint.go — Phase 5 (contract-phase5.md 5a) data layer for sprints and
sprint_commitments (migration 040).

### `func (Repo) ListSprints`

ListSprints returns every sprint for a project, newest first, with
commitment/done rollups.

### `func (Repo) GetSprint`

GetSprint returns one sprint with rollups.

### `func (Repo) LockSprint`

LockSprint takes the sprint row lock StartSprint/CloseSprint hold across
their status check and write.

### `func (Repo) ActiveSprint`

ActiveSprint returns the project's one active sprint, or ErrNotFound.

### `func (Repo) InsertSprint`

InsertSprint creates a new planned sprint. startsOn/endsOn are "YYYY-MM-DD".

### `func (Repo) UpdateSprintStatus`

UpdateSprintStatus applies a machine-checked planned→active→completed
transition. tx must already hold the sprint row's lock (LockSprint).

### `func (Repo) SnapshotSprintCommitments`

SnapshotSprintCommitments copies every item currently targeting sprintID
into sprint_commitments — StartSprint's own "snapshot sprint_commitments
for items with sprint_id" step.

### `func (Repo) ListUnfinishedSprintItems`

ListUnfinishedSprintItems returns every non-archived, non-done/wont_do item
still targeting sprintID — CloseSprint's own carry-over/backlog input.

### `func (Repo) SetItemSprintSystem`

SetItemSprintSystem re-targets an item's sprint without an optimistic
version check — CloseSprint's own bulk carry-over/backlog move, driven by
the manager closing the sprint rather than the item's own editor.

### `func (Repo) SetItemSprint`

SetItemSprint sets (or clears) an item's sprint_id under the optimistic
version lock — the user-facing PUT …/items/{itemID}/sprint path.

### `func (Repo) SprintBurndown`

SprintBurndown mirrors Burndown (repo_dashboard.go) scoped to one sprint's
committed item set and date range — the dashboard's "burndown over the
active sprint" (contract-phase5.md).

### `func (Repo) ScopeChurnAfterSprintStart`

ScopeChurnAfterSprintStart counts `sprint` events targeting sprintID after
startedAt — the dashboard's own scope-churn signal for an active sprint.

### `func (Repo) SprintStartedAt`

SprintStartedAt resolves an active sprint's own start moment (its most
recent planned→active status... sprints have no dedicated events table, so
this reads the sprint row's own updated_at, set exactly on StartSprint's
UpdateSprintStatus write).

## repo_timelog.go

### `const timeLogColumns`

repo_timelog.go — Phase 4 (contract-phase4.md 4b) data layer for
work_item_time_logs.

### `func (Repo) ListTimeLogs`

ListTimeLogs cursor-paginates time logs, newest first, optionally scoped to
one item and/or one user. Visibility is resolved by the caller
(service_timelog.go) into userFilter/itemFilter before this is called.
Mirrors ListWorkItems' own dynamic-WHERE builder (repo_items.go).

### `func (Repo) LockDailyMinutes`

LockDailyMinutes takes the per-user-per-day advisory lock (contract-
phase4.md: pg_advisory_xact_lock(hashtextextended('time_log:'||user||':'
||day,0))) and returns the sum of minutes already logged that day, minus
excludeLogID's own minutes when updating an existing row. Held for the rest
of tx — the daily-cap check and the write it gates happen in one
transaction (agent-hard-rules.md: "locks cover both the check and the
write").

### `func (Repo) InsertTimeLog`

InsertTimeLog inserts one log row; caller already holds the daily-minutes
advisory lock in the same tx.

### `func (Repo) GetTimeLog`

GetTimeLog returns one time log row (callerID drives the returned
Editable flag — see scanTimeLog).

### `func (Repo) LockTimeLogRow`

LockTimeLogRow locks and returns the row backing UpdateTimeLog/DeleteTimeLog
so its user_id/created_at (the ownership and edit-window checks) can't
change between the check and the write.

### `func (Repo) UpdateTimeLog`

UpdateTimeLog applies a validated edit inside the caller's tx.

## routes.go

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the authenticated workspace API. The caller (see
internal/api/router.go) applies RequireAuth + RequireCSRF to r before this
— every route below assumes an authenticated, CSRF-checked request.
Per-route project-role/status gates come from this package's own
middleware.go (RequireProjectRole, ProjectStatusGate), per 00-decisions D4
and contract-phase1.md's route table.

AI suggestion routes run once per Idempotency-Key, so a double click or
retry never pays for a second LLM call.

Logged-in discover + apply: org members only (claims carry the org), not
behind the per-project role gate since the caller isn't a member yet.

Planning & task board — any
authenticated caller, built from their own assigned open work items
across every workspace they're an active member of. No project-role
gate: this aggregates across projects rather than acting on one.

viewer, no status gate

Phase 2 — work items: reads are viewer, no status gate.

Phase 3 — reads are viewer, no status gate (contract-phase3.md).

Phase 4 — reads are viewer, no status gate (contract-phase4.md).

Phase 5 — releases/sprints reads are viewer, no status gate
(contract-phase5.md's route table). GetReleaseNotes' own polish=true
manager check happens inside the service, since the gate can't
express "GET is viewer but this one query param needs manager+".

viewer, not cancelled/archived (service enforces self-or-manager)

member, planning statuses (service enforces self/lead/manager+ per action)

Phase 2 — work items: writes are member+, gated to planning statuses;
per-action role (epic/feature creator, editor, transition actor, ...)
is enforced inside the service (contract-phase2.md's own table).

Phase 5 — release targeting and the epic/breakdown AI suggestions
are member+, gated to planning statuses; the service enforces
manager+/track-lead for the AI ones and the editor rule for release
targeting (contract-phase5.md's own route table).

member, any non-terminal status — always the caller's own progress

Phase 5 — member, no status gate (contract-phase5.md's route table):
feedback reads, a member's own outcome report or a track lead's team
report, and the showcase opt-in.

Phase 5 — member, StatusesFeedback (completed only): submitting a
rating only makes sense once the project's feedback window is open.

Phase 3 — member, StatusesDiscuss (contract-phase3.md).

Phase 3 — member, StatusesWork (own standup).
Phase 4 — member, StatusesWork (own time logs, contract-phase4.md 4b).

Phase 5 — member, StatusesWork (own item's sprint assignment).

Phase 5 — manager, StatusesWork (sprint lifecycle; contract-phase5.md).

manager, no status gate

Phase 5 — manager, no status gate (contract-phase5.md's route table).

manager, recruiting/active

manager, planning statuses

Phase 5 — manager, planning statuses (contract-phase5.md's route table).

Phase 3 — manager, StatusesDiscuss (contract-phase3.md).

Phase 5 — manager, StatusesDiscuss (contract-phase5.md's route table).

owner, no status gate

Phase 5 — owner, StatusesFeedback (completed only): certificates are
only ever issued once a project has actually finished.

owner, not cancelled/archived

owner, any live (non-archived) status

owner, planning statuses

Phase 4 (D8) — GitLab provisioning; the service itself also checks
gitlab_enabled (contract-phase4.md: "owner, StatusesPlanning, gitlab_enabled").

Team GitLab surfaces (handler_teamgit.go): viewer reads.

member: checkpoints + design proposals (gitlab re-checks team membership).

owner, completed: hand the repo off (fork/transfer).

### `func (Handler) RegisterPublicRoutes`

RegisterPublicRoutes mounts the anonymous share-link surface: no auth, no
CSRF (see internal/api/router.go for where this is mounted outside the
authenticated group).

## routes_project.go

### `func (Handler) RegisterGroupProjectRoutes`

RegisterGroupProjectRoutes mounts the group-project workspace routes. They
belong to the GitLab integration, so the caller (internal/api/router.go)
mounts them inside the gitlab_integration feature-flag group. Gated on
projects.manage plus mentor access to the project's group, like the gitlab
group-project routes.

## service.go

### `type Deps`

Deps are the shared instances the workspace service needs; built once in
internal/api/router.go. Later phases add fields here rather than growing a
positional constructor.

Profile supplies an applicant's skills/GitHub link to RankInterest; nil
(jobs-only Deps) skips the profile signal.

Calendar backs Phase 3 meetings (contract-phase3.md) — nil in the
jobs-only Deps (cmd/server/main.go's workspaceSvcForJobs), which never
schedules a meeting.

Gitlab backs Phase 4 GitLab provisioning/reviewer-sync (service_gitlab.go)
— nil in the jobs-only Deps, since none of the cron jobs
(inactivity_sweep, manager_digest, purge, reminders) touch GitLab. The
reverse direction (gitlab calling into workspace to link a ticket key)
goes through the late-bound gitlab.WorkItemLinker interface instead
(see gitlab.Service.SetWorkItemLinker's own doc comment) — this field
is the forward direction only, and creates no import cycle since gitlab
never imports workspace.

Certificates backs Phase 5's project-completion certificate issuance
(service_feedback.go's IssueCertificate) — reuses certificates.Service's
additive project-completion path rather than duplicating cert issuance
here. nil in the jobs-only Deps (cmd/server/main.go's workspaceSvcForJobs):
no cron job issues certificates, only the owner-triggered HTTP route.

Now is the clock; nil means time.Now. Tests inject a fixed clock for
reminder / cooldown / retention windows.

### `type Service`

Service holds every workspace flow. Each flow lives in its own
service_*.go file; lifecycle rules come from statemachine.go only.

### `func (Service) Repo`

Repo exposes the data layer (jobs and tests).

## service_ai.go

### `const interestRankDelimiter`

interestRankDelimiter wraps every untrusted applicant-supplied field before
it reaches the prompt (02 §6): the delimiter itself is stripped out of the
raw field first, so nothing the applicant typed can forge a closing tag and
smuggle instructions past it.

### `func buildInterestRankPrompt`

buildInterestRankPrompt never includes the applicant's name or email — only
skills, free-text message, and the *host* of their portfolio link (never
the full URL, and it is never fetched).

### `func (Service) RankInterest`

RankInterest scores one interest against the project's skills/requirement
on the owner/manager's click — never automatically on submit (00-decisions
D20). The result is cached on the row (ai_scored_at) and never recomputed;
re-upserting the interest (a fresh submission) clears the cache.

### `func (Service) applicantProfileSignal`

applicantProfileSignal renders a signed-in applicant's profile skills and
public GitHub summary for the rank prompt. Best-effort: a missing profile
or GitHub link only reduces evidence, it never fails the ranking.

## service_ai_suggest.go

### `const jobWorkspaceAIWeeklySummaryProject`

service_ai_suggest.go — Phase 5 (contract-phase5.md 5c): the six new AI
suggestion methods plus the weekly-summary job. Every method (SuggestAssignees
excepted, D20) follows service_requirement.go's RequirementGaps convention
exactly: cache-before-call in workspace_ai_cache, delimited untrusted
inputs, JSON mode, and a per-project AIPerProjectDay cap. Results are
suggest-only prose/data — nothing here writes a work item, assignee, or
spec change on its own.

jobWorkspaceAIWeeklySummaryProject must stay in sync with
handlers.HandlerWorkspaceAIWeeklySummaryProject (internal/jobs/handlers/
constants.go) — a plain string literal for the same reason
jobWorkspaceGitlabSync is (service_gitlab.go): internal/jobs/handlers
imports this package, so this package can't import handlers back.

### `func isoWeek`

isoWeek formats t as the AI cache/idempotency key convention this file
uses for weekly data: "2026-W39".

### `func (Service) suggestItems`

suggestItems runs the shared cache/rate-limit/complete/parse pipeline every
"type": "epic"|"feature"|"task" suggestion endpoint uses (SuggestEpics,
SuggestTaskBreakdown) — RequirementGaps' own convention, factored out since
only the prompt/cache-key differ between the two callers.

### `func (Service) SuggestEpics`

SuggestEpics is POST …/ai/epics (manager+, StatusesPlanning): once the
brief is agreed, a first pass at epic/feature breakdown from the
requirement text and its answered questions.

### `func (Service) SuggestTaskBreakdown`

SuggestTaskBreakdown is POST …/items/{itemID}/ai/breakdown (route min
member; service: manager+ or the feature's own track lead), only once the
feature's spec doc is approved.

### `func (Service) SuggestAssignees`

SuggestAssignees is POST …/items/{itemID}/ai/assignees (route min member;
service: manager+ or the item's track lead). Deliberately not cached
(D20): live WIP changes constantly, and this is per-user rate limited
instead (AssigneeSuggestPerMinute), never per-project.

### `func (Service) ExplainLate`

ExplainLate is POST …/items/{itemID}/ai/why-late (manager+, no status
gate): a plain-language explanation of why a feature is running late, from
its own event history — cached per calendar day.

### `func (Service) ChangeImpact`

ChangeImpact is POST …/items/{itemID}/ai/change-impact (manager+,
StatusesDiscuss): which linked/related items are likely affected by a
change to this feature's spec.

### `func (Service) WeeklySummary`

WeeklySummary is POST …/ai/weekly-summary?regenerate= (manager+, no status
gate): cached per ISO week, regeneration capped at SummaryRegenPerDay/day.

### `func (Service) computeWeeklySummary`

computeWeeklySummary is the one real AI call WeeklySummary and the
per-project cron job (ComputeWeeklySummaryForJob) both make.
forceOverwrite is only ever true for an explicit manager regenerate — the
scheduled job always leaves an already-cached week alone.

### `func (Service) ComputeWeeklySummaryForJob`

ComputeWeeklySummaryForJob is the workspace.ai_weekly_summary_project job
body: skip silently if this project's week is already cached (a manager
may have already regenerated it), otherwise spend the one AI call.

### `func (Service) RunWeeklySummaries`

RunWeeklySummaries is the workspace.ai_weekly_summary Monday-06:00 cron
job's own body: fan out one workspace.ai_weekly_summary_project job per
active project, idempotency-keyed on project+ISO week so a redelivered or
re-run cron tick never double-enqueues the same project's same week (the
same fan-out shape digest.nightly/digest.user use).

## service_assign.go

### `func (Service) SetAssignees`

SetAssignees replaces an item's full assignee set (contract-phase2.md
"Assignees"): manager+/the item's track lead may set anything; a plain
member may only add themselves as owner (when unassigned, in-track,
onboarding complete) or remove themselves.

contract-phase3.md "Reviewer removed": the last reviewer disappearing
while the spec is in_review needs a human to notice and re-assign one.

## service_assignment.go

### `const assignmentKeyPrefixAttempts`

assignmentKeyPrefixAttempts bounds retries when concurrent creates race for the
same key prefix (the unique constraint is the arbiter).

### `const assignmentRequirementFiller`

assignmentRequirementFiller pads a short project description up to
RequirementMinLen so the workspace's requirement is always valid.

### `type CreateAssignmentWorkspaceRequest`

CreateAssignmentWorkspaceRequest is POST /api/group-projects/{projectID}/workspaces.

### `func (Service) nextFreeKeyPrefix`

nextFreeKeyPrefix returns the title-derived prefix, or the first
base+letter variant not yet used in the org.

### `func mapAssignmentGitlabErr`

mapAssignmentGitlabErr maps gitlab sentinels (incl. ErrAlreadyOnTeam, which
mapGitlabErr doesn't know) to workspace ones so they render 404/409.

### `func truncateRunes`

truncateRunes cuts s to at most max bytes without splitting a rune.

### `func (Service) CreateAssignmentWorkspace`

CreateAssignmentWorkspace creates a workspace for one team of a group project (a gitlab
project_assignments row). The gitlab team + roster, the workspace row,
owner/member rows, requirement and wiki space all land in ONE transaction;
provisioning is enqueued only after commit. The fork itself is async via
provision_team once the project is published.

## service_brief.go

### `func (Service) approverRoleFor`

service_brief.go — the project brief page and its two-person sign-off
(contract-phase3.md, D13).

approverRoleFor resolves the role tag ApproveBrief/CreateBriefPage records
for the caller: 'owner'/'manager' from their project role, or 'track_lead'
if they lead at least one track. Empty string means neither — the caller
isn't eligible for either action.

### `func briefTemplateContent`

briefTemplateContent seeds the "Project Brief" wiki page: the requirement
as written, then a Q&A log built from every answered question at the
current requirement version (contract-phase3.md "CreateBriefPage").

### `func (Service) GetBrief`

GetBrief is GET …/brief.

### `func (Service) CreateBriefPage`

CreateBriefPage provisions the project's brief wiki page from the seeded
"Project Brief" template — manager+ or any track lead, once (subsequent
calls are a conflict; edit the page directly instead).

### `func (Service) ApproveBrief`

ApproveBrief records the caller's approval at the brief page's current
version and, once the D13 two-person rule is met, marks the brief agreed.

## service_bug_triage.go

### `func (Service) TriageBug`

TriageBug is manager+/the bug's track lead deciding a newly-reported bug:
duplicate, not a bug, or confirmed (contract-phase3.md "TriageBug").

TriageConfirmed

### `func (Service) confirmBug`

confirmBug applies TriageConfirmed's severity (required), parent move
(optional) and is_regression together, then the optional owner assignment
(delegated to SetAssignees's own rules, contract-phase3.md), then an
immediate S1 escalation — each its own commit, matching how CreateLink's
duplicate path composes with its own best-effort notify.

### `func (Service) notifyS1Bug`

notifyS1Bug is TriageConfirmed's immediate escalation — best-effort, never
fails the triage that triggered it (matches notifyDuplicateClosed's shape).

## service_comments.go

### `func (Service) listComments`

service_comments.go — question-thread and item-thread comments
(contract-phase3.md: "Question comment threads reuse the existing comments
table"). Both subjects are viewer-read / member-write with no extra role
check beyond the route gate (StatusesDiscuss), so one shared implementation
serves both subject types.

### `func (Service) ListQuestionComments`

ListQuestionComments/CreateQuestionComment are GET/POST
…/questions/{questionID}/comments.

### `func (Service) ListItemComments`

ListItemComments/CreateItemComment are GET/POST …/items/{itemID}/comments.

## service_dashboard.go

### `func (Service) GetDashboard`

service_dashboard.go — Phase 4 (contract-phase4.md 4d): the manager
dashboard, its pure health evaluator, and the daily digest job. The
event-log metrics (cycle/stage time, doc turnaround, bug density, review
rounds) are read in repo_metrics.go.

GetDashboard is GET …/dashboard?from=&to=&track=&user=&release= (viewer;
visibility narrowed per 02 §7.2 / D15 below release= is ignored — Release
stays nil until Phase 5).

viewer

### `func (Service) applyReleaseSprintDashboard`

applyReleaseSprintDashboard is Phase 5's own dashboard extension
(contract-phase5.md 5a): burndown over the active sprint when
sprints_enabled, ReleaseMetrics for the f.ReleaseID filter or the nearest
planned/frozen release, the forecast's target date, and scope-churn counts
since the sprint started / the release froze.

Only surface release-level churn on the top scope-churn card when
no active sprint already claimed it above — a project can't be
mid-sprint AND have this be the churn signal worth leading with.

### `func (Service) buildDashboard`

buildDashboard fills every role-independent section (totals, needs
attention, delivery, quality, plan tree, tracks) — People/Header.Health are
layered on by GetDashboard (role-scoped) and SendDigests (health only)
respectively, since neither needs the other's redaction rules.

Phase 5

Phase 5

### `func (Service) todaysStandupBlockers`

todaysStandupBlockers resolves every ticket key mentioned in today's
standup blockers, deduped — best-effort (a resolve failure just means an
empty list, never fails the whole dashboard read).

### `func percentileStat`

percentileStat builds a PercentileStat from a raw hours sample.

### `func scheduleOverrunPct`

scheduleOverrunPct is the projected slip past target as a share of the
release's planned duration (created -> target): schedule variance, so a
6-day slip on a 30-day release is 20% however close the target is. A
release created at or after its own target counts any slip as 100%.

### `func computeForecast`

computeForecast projects a finish date from the trailing weeks' throughput.
Target/OverTargetPct are set by the release metrics when a release has a
target date (see scheduleOverrunPct).

### `func buildPlanTree`

buildPlanTree assembles the epic->feature->task/bug/subtask hierarchy from
a flat row list — every non-archived item, so a track's cross-links (a bug
filed directly under an epic, no feature) render as their own top-level
entries too.

### `func fillRollupProgress`

fillRollupProgress recomputes a parent's ProgressPct from its (already
rolled-up) children's — leaves keep the 0/100 set above.

### `func (Service) EvaluateHealth`

EvaluateHealth is a pure function over an already-built Dashboard —
contract-phase4.md 4d's thresholds table, read from the project's own
health_thresholds (owner-configurable, models.go's HealthThreshold).

### `func (Service) SendDigests`

SendDigests is the workspace.manager_digest daily 08:00 job: one digest per
active project per day, idempotent (INSERT ... ON CONFLICT DO NOTHING
first — 0 rows means it already ran today for this project). Notifies the
owner+managers with what changed since yesterday.

GetProject is org-scoped; resolve org first when scanning across
every project regardless of org (same shape as GetProjectOrgID's
own cross-org lookup).

already sent today

### `func (Service) notifyDigest`

notifyDigest composes and sends one project's daily digest to its
owner+managers.

### `func (Service) ExportCSV`

ExportCSV is GET …/export/{kind}.csv (manager+): items | time_logs |
members, streamed as text/csv straight to w.

## service_doc.go

### `func isFeatureActor`

service_doc.go — the feature-spec review gate (contract-phase3.md "SubmitDoc"
/ "ReviewDoc" / "Change request" / design review scheduling).

isFeatureActor reports whether pc may act as the feature's own
owner/developer/creator/manager+ (SubmitDoc's actor rule).

### `func (Service) GetDoc`

GetDoc is GET …/items/{itemID}/doc.

### `func (Service) SubmitDoc`

SubmitDoc moves a feature's spec into review (contract-phase3.md "SubmitDoc").

### `func (Service) ReviewDoc`

ReviewDoc records one verdict on a feature's spec at its current wiki
version (contract-phase3.md "ReviewDoc").

### `func (Service) RequestDocChange`

RequestDocChange is wired to wiki.SetPageUpdateHook at startup
(internal/api/router.go): a feature spec page edited after its doc was
approved reopens the doc gate (contract-phase3.md "Change request", Flow
F). It runs inside the wiki page's own UpdatePage transaction, so a
notification insert here commits/rolls back atomically with the edit
itself rather than a separate best-effort pass.

### `func (Service) ScheduleDesignReview`

ScheduleDesignReview schedules a design_review meeting for a feature, with
its current reviewers as attendees (contract-phase3.md "Meetings").

## service_execution.go

### `type transitionInput`

transitionInput is transitionTx's own input struct (contract-phase2.md
leaves its exact shape to this agent). PC carries the already-resolved
project role/status the public TransitionItem path got from
RequireProjectRole; internal callers (duplicate-close today, GitLab
automation in Phase 4) build or reuse a ProjectCtx of their own and set
SkipRoleCheck so the actor/ownership checks don't apply — SoD checks below
are never skipped regardless (agent-hard-rules.md).

### `func (Service) TransitionItem`

TransitionItem is the public entry point for a status change — it always
checks the caller's optimistic version and never skips role checks.

### `func (Service) transitionTx`

transitionTx is the single status-change path (contract-phase2.md):
TransitionItem, the duplicates-close path (service_links.go), and Phase 4's
GitLab automation all funnel through here so the machine/role/SoD/WIP/doc
rules are enforced exactly once.

### `func (Service) checkTransitionGate`

checkTransitionGate runs every role/precondition/SoD check for moving item
to `to`, without writing anything — shared verbatim by transitionTx (the
real write) and GetWorkItem's legal/locked transition preview
(contract-phase2.md: "computed by the same rule code the transition
uses"). skipRoleCheck bypasses only the actor/ownership checks; SoD checks
(testing, done, reopened-from-testing) always run.

### `func (Service) rollupAncestors`

rollupAncestors recomputes the feature then epic status after a leaf
changes (01 §4: "lock feature then epic after the child").

### `func (Service) rollupOne`

rollupOne recomputes one epic/feature's status from its direct non-archived
children. A parent already explicitly set to wont_do is left alone
(contract-phase2.md).

### `func computeRollupStatus`

computeRollupStatus applies contract-phase2.md's roll-up rule to a set of
direct child statuses.

## service_feedback.go

### `func (Service) GetFeedback`

service_feedback.go — Phase 5 (contract-phase5.md 5b): peer feedback, the
auto-built member outcome report, project-completion certificates, and the
showcase opt-in.

GetFeedback is GET …/feedback (member, no status gate).

### `func (Service) SubmitPeerFeedback`

SubmitPeerFeedback is POST …/feedback (member, StatusesFeedback): only
while completed and before feedback_closes_at (ErrFeedbackClosed), only
between two people who shared at least one item (ErrNoSharedWork), upsert
(editable until the window closes).

### `func (Service) BuildMemberReport`

BuildMemberReport is GET …/members/{userID}/report (member, no status
gate): self, manager+ (any member), or a track lead (own track's members
only). Individual peer ratings stay hidden from everyone but the owner/
overseer or the reported-on member themself (D15).

PeerRating (D15): the owner/overseer sees it unconditionally; the
member sees their own once ≥3 raters have rated them after the window
closes; nobody else (a manager or track lead viewing someone else's
report) sees it at all.

### `func (Service) IssueCertificate`

IssueCertificate is POST …/certificates (owner, StatusesFeedback): a
deliberate human award for a member's work on this completed project,
reusing certificates.Service's additive project-completion path.

### `func (Service) SetShowcaseOptIn`

SetShowcaseOptIn is PUT …/membership/showcase (member, self only).

## service_gitlab.go

### `const jobWorkspaceGitlabSync`

jobWorkspaceGitlabSync must stay in sync with
handlers.HandlerWorkspaceGitlabSync (internal/jobs/handlers/constants.go) —
a plain string literal for the same reason jobWorkspaceProjectInviteEmail
is (service_recruiting.go): internal/jobs/handlers imports this package to
build its handler, so this package can't import handlers back.

### `func (Service) LinkGitlabRef`

service_gitlab.go — Phase 4 (contract-phase4.md 4a): implements
gitlab.WorkItemLinker (LinkGitlabRef), the GitLab provisioning trigger
(ProvisionGitlab, D8), and the best-effort member-add/remove access
grant/revoke gitlab's own roster sync backs.

LinkGitlabRef implements gitlab.WorkItemLinker — called by the gitlab
package's webhook ingest (never by an HTTP request), so there is no
ProjectCtx: it builds its own minimal one for transitionTx, with
SkipRoleCheck true (the actor/ownership checks don't apply to a
system-observed event) — SoD checks below still always run
(agent-hard-rules.md; see the automation section's own note on ErrSoD).

### `func (Service) runGitlabAutomation`

runGitlabAutomation applies contract-phase4.md 4a step 4's forward-only
status automation. Every "gate" error the normal transition path can
return (brief not agreed, doc not approved, WIP limit, blocked-by-open,
missing-owner precondition, and — see this function's own note — SoD) is
swallowed: automation "skips silently when blocked by a gate" rather than
failing the webhook ingest that triggered it.

Never touches done/wont_do/blocked (not reachable from the switch
above) and respects every other gate by skipping silently — see
this function's own doc comment. ErrSoD included deliberately:
sod.Check is never bypassed (agent-hard-rules.md), so when the
commit/MR author doesn't also hold the item's reviewer role, the
in_review->testing rollup simply doesn't fire from automation alone
— the same gate a human's own attempt would hit.

### `func (Service) syncMRReviewers`

syncMRReviewers mirrors an item's reviewer assignees onto the MR once it's
opened (contract-phase4.md 4a step 5). Best-effort: any failure (no gitlab
dep wired, no client, the GitLab API call itself) marks the link
sync_status='pending' and enqueues workspace.gitlab_sync to retry — never
fails the webhook ingest that triggered it.

### `func (Service) enqueueGitlabSync`

enqueueGitlabSync queues one retry attempt for a pending MR reviewer sync.
No idempotency key: unlike provisioning, this is meant to be re-enqueued
each time a fresh sync attempt is warranted (a later MR update could retry
the same ref again); duplicate queued attempts are harmless since
SyncGitlabReviewers is itself idempotent (SetMergeRequestReviewers replaces
the full reviewer set every call).

### `func (Service) attemptMRReviewerSync`

attemptMRReviewerSync is the one real attempt syncMRReviewers and the
workspace.gitlab_sync job handler both make.

### `func (Service) ProvisionGitlab`

─── GitLab provisioning (D8) ───────────────────────────────────────────────

ProvisionGitlab is POST …/gitlab/provision (owner, StatusesPlanning,
gitlab_enabled): gives the project its own GitLab repo the first time,
reusing gitlab.Service's existing team-provisioning machinery.

### `func generateGitlabSlug`

generateGitlabSlug builds a URL-safe, reasonably unique GitLab project
path from the workspace's key prefix — lowercased, plus the first 8 chars
of the project's own id so two same-prefix orgs (key prefixes aren't
globally unique, only per-org — see D7) never collide inside GitLab's own
(also-global, per-namespace) path requirement.

### `func (Service) grantGitlabAccess`

─── best-effort GitLab access grant/revoke (4c) ───────────────────────────

grantGitlabAccess adds userID to the project's GitLab roster after they're
added/reactivated — best-effort, never fails the member-add/re-add call
that triggered it. No-op if the project has no GitLab team yet.

### `func (Service) revokeGitlabAccess`

revokeGitlabAccess removes userID from the project's GitLab roster after
they leave/are removed — best-effort, same shape as grantGitlabAccess.

### `func (Service) SyncGitlabReviewers`

SyncGitlabReviewers is the workspace.gitlab_sync job body — retries one
pending reviewer-sync (contract-phase4.md 4a step 5's "retry with backoff
via jobs MaxRetries"); the job system's own retry/backoff handles repeated
failures, so this makes exactly one attempt per invocation.

### `func (Service) ListItemGitlabLinks`

ListItemGitlabLinks is GET …/items/{itemID}/gitlab (viewer).

## service_items.go

### `func featureSpecTemplateContent`

featureSpecTemplateContent seeds a new feature's spec page (contract-
phase3.md "Feature spec creation"): problem, scope, out of scope, API, UI,
test plan, risks.

### `func (Service) resolveItemRef`

resolveItemRef parses "PREFIX-123" or a bare uuid and loads the item.
GetWorkItem, UpdateWorkItem, MoveWorkItem etc. all accept either form
(contract-phase2.md: "itemRef = uuid or key").

### `func validateItemFields`

validateItemFields checks the field-level rules shared by create and
update: title length, description length, priority/severity enums,
estimate range.

### `func deriveAncestors`

deriveAncestors computes epic_id/feature_id for a new/moved item from its
parent, matching 037's own CHECK constraints: an epic never carries
epic_id/feature_id; a feature carries epic_id (pointing at its own parent
epic) but never feature_id; everything else inherits both from the parent.

### `func (Service) CreateWorkItem`

CreateWorkItem validates req, checks the caller's role against the item
type being created, derives the hierarchy pointers and key, and inserts
the item plus its `create` event in one transaction (contract-phase2.md
"Create").

contract-phase3.md "Feature spec creation": every feature gets a
doc-gated spec page in the project space, same tx as the item itself.

### `func (Service) GetWorkItem`

GetWorkItem assembles the full detail view: the row, its parent/children,
links, and the transitions the caller may make right now versus the ones
that are machine-legal but currently locked (contract: "computed by the
same rule code the transition uses").

### `func (Service) isOnlyCreateEvent`

isOnlyCreateEvent is CanDelete's cheap preview — the authoritative check
happens again inside DeleteWorkItem's transaction.

### `func (Service) canEditItem`

canEditItem mirrors Update's own editor rule: creator, any assignee,
manager+, or lead of the item's track.

### `func (Service) ListWorkItems`

ListWorkItems applies ItemFilter with cursor pagination and batch-loads
assignees for the page.

### `func (Service) UpdateWorkItem`

UpdateWorkItem applies a partial PATCH under the optimistic version lock.
A paused project only allows a description change (route gate is
StatusesDiscuss which includes paused; the description-only restriction is
enforced here since the gate can't express it).

### `func (Service) MoveWorkItem`

MoveWorkItem re-parents an item, recomputing epic_id/feature_id for it and
every descendant under the project graph lock (01 §4's canonical lock
order: project graph lock before the item rows).

### `func (Service) ArchiveWorkItem`

ArchiveWorkItem sets archived_at (creator or manager+, and never while it
still has non-archived children).

### `func (Service) DeleteWorkItem`

DeleteWorkItem hard-deletes a `todo` item that has never left that state —
exactly one `create` event, by its creator or manager+ (contract: "only
todo items with no history"). Everything else must be archived instead.

### `func (Service) ListSimilarItems`

ListSimilarItems is the standalone duplicate-check endpoint (create-item
dialog's debounced search).

### `func (Service) ListItemEvents`

ListItemEvents cursor-paginates one item's timeline.

## service_links.go

### `func (Service) ensureBlocksLink`

ensureBlocksLink creates the blocker→item `blocks` link if it isn't there
already, cycle-checked under the project graph lock (01 §4) — shared by
CreateLink's own blocks path and the `blocked` transition (which must
create this link per contract-phase2.md).

Would fromID -> toID close a loop? Equivalent to: can toID already
reach fromID over existing blocks edges (01 §4's recursive-CTE rule,
restated as the shared DFS statemachine.HasPath documents).

race: another request just inserted the same edge

### `func (Service) CreateLink`

CreateLink adds a blocks/relates/duplicates edge from itemID to
req.ToItemID (contract-phase2.md "Links").

### `func (Service) notifyDuplicateClosed`

notifyDuplicateClosed notifies the closed item's assignees and reporter
after commit (contract-phase2.md "duplicates" — best-effort, never fails
the request that triggered it).

### `func (Service) DeleteLink`

DeleteLink removes one link edge (contract-phase2.md "Links").

## service_meetings.go

### `var meetingNotesTitles`

service_meetings.go — meetings, attendance, action items and async
standups (contract-phase3.md "Meetings" / "Standups"). Scheduling a
meeting is two commits, not one: calendar.Service.CreateEvent runs its own
transaction (see that method's doc comment — every other domain that
creates a calendar event lives with the same split), so a workspace tx
failure after the event exists leaves an orphaned but harmless calendar
event rather than corrupting either side.

### `func meetingNotesTemplate`

meetingNotesTemplate seeds the meeting's notes page in code (contract-
phase3.md: "notes wiki page per kind template (seeded in code)").

### `func (Service) ListMeetings`

ListMeetings cursor-paginates a project's meetings, newest-scheduled first.

### `func (Service) ScheduleMeeting`

ScheduleMeeting is manager+ scheduling any meeting kind.

### `func (Service) scheduleMeetingTx`

scheduleMeetingTx is the shared core behind ScheduleMeeting and
ScheduleDesignReview (service_doc.go) — the caller has already checked who
may schedule; this only validates the request and does the two-commit
create.

### `func (Service) RecordAttendance`

RecordAttendance is manager+ marking attendance for one occurrence.

### `func (Service) ConvertActionItem`

ConvertActionItem turns a meeting action item into a ticket, dup-checked
against the project's open items first (contract-phase3.md).

### `var blockerKeyPattern`

blockerKeyPattern matches ticket-key-shaped tokens in free text
(contract-phase3.md "Standups"); resolveBlockerKeys keeps only the ones
matching this project's own key prefix.

### `func (Service) PostStandup`

PostStandup upserts the caller's own standup for today (UTC).

### `func (Service) ListStandups`

ListStandups returns every standup posted for one project+day (default
today, UTC).

## service_onboarding.go

### `func (Service) ListMembers`

─── members ────────────────────────────────────────────────────────────────

ListMembers hides email addresses from below-manager callers (02 §3
"Emails only for manager+").

### `func (Service) AddMember`

AddMember adds an existing, active org member to the project as invited
(they confirm via RespondToInvite). Only the owner may add someone as
manager.

### `func (Service) RespondToInvite`

RespondToInvite is the invitee's own accept/decline of a pending
project_members row — no RequireProjectRole, since a not-yet-accepted
invitee isn't a member yet. Accepting into a GitLab-provisioned project
grants roster access best-effort (contract-phase4.md 4c) — declining
leaves the invite row a plain 'left' status with nothing on GitLab to grant.

### `func (Service) ListMyInvitations`

ListMyInvitations lists every project the caller has a pending invite on.

### `func (Service) UpdateMemberRole`

UpdateMemberRole: a manager may only set member/viewer; only the owner may
grant or revoke manager; the owner role itself never changes here
(TransferOwner is the only path to it).

### `func (Service) RemoveMember`

RemoveMember: nobody removes the owner; managers remove member/viewer;
only the owner removes a manager; anyone may remove themselves (leave).
Phase 4 (contract-phase4.md 4c) extends this with the leave/removal
cascade: every open item's assignments for this user are dropped (an
owner drop is a real unassign event, managers are notified), a track this
user led becomes leaderless, and GitLab access is revoked best-effort
after commit. Re-adding a left/removed row (AddMember) reactivates it in
place — history (past events, past reviews) is never deleted.

### `func (Service) notifyMemberLeftCascade`

notifyMemberLeftCascade tells the project's managers what the leave/removal
disturbed — best-effort, after commit, never fails the removal itself.

### `func (Service) ListTracks`

─── tracks ─────────────────────────────────────────────────────────────────

### `func (Service) trackPrivilege`

trackPrivilege reports whether the caller may act on a track without
being the target themselves — manager+, or that track's own lead.

### `func (Service) JoinTrack`

JoinTrack: a self pick lands pending; a manager/lead pick (of self or
someone else) is approved immediately.

### `func (Service) ApproveTrackMember`

ApproveTrackMember flips a pending pick to approved — manager+ or that
track's lead only.

### `func (Service) LeaveTrack`

LeaveTrack: self, that track's lead, or manager+.

### `func (Service) IsTrackLead`

IsTrackLead delegates to the repo — kept on Service per the contract so
callers never reach into s.Repo() for this one check.

### `func (Service) ListOnboarding`

─── onboarding ─────────────────────────────────────────────────────────────

### `func (Service) SetOnboardingStepDone`

SetOnboardingStepDone always acts on the caller's own progress.

### `func (Service) CanSelfAssign`

CanSelfAssign reports whether userID has completed every required
onboarding step of projectID — Phase 2's self-assign gate.

## service_planning.go

### `type AeBoardUser`

service_planning.go replaces internal/gitlab's embedded board.json/issues.json
fixtures (contract-phase2.md "Planning fixtures"): same response shapes the
frontend already expects (frontend/lib/server/gitlab-planning.ts AeBoard /
AeIssuesPage), built from the caller's real assigned open work items across
every workspace they're an active member of. Fields with no Phase 2 data
source yet (GitLab branch/MR/discussion, per-item checklist steps, comment
files) are left at their honest empty value rather than invented.

─── AeBoard (Eisenhower planning board) ───────────────────────────────────

### `type AeIssueLabel`

─── AeIssuesPage (GitLab-style issue list) ────────────────────────────────

### `type AeIssueDetail`

AeIssueDetail is currently always nil on every issue — the GitLab branch/MR/
discussion data it carries doesn't exist until Phase 4's linking lands. The
type stays defined so that phase only has to fill it in, not invent the shape.

### `const planningItemLimit`

planningItemLimit caps the cross-project scan — plenty for a personal
planning view; a heavier paginated version can follow if this is ever
measured to be too small.

### `func planningQuadrant`

planningQuadrant buckets an item into one of the board's four fixed
quadrants (contract-phase2.md): urgent/high priority due within 3 days is
"do_now"; urgent/high otherwise is "plan" (schedule for later); anything
else due within 3 days is "park" (delegate); everything remaining is
"eliminate". Quadrant keys match the ones the original board.json fixture
used, not the generic Eisenhower labels contract-phase2.md names them by;
the titles shown are the Eisenhower ones (Do it Now, Schedule, Delegate,
Eliminate). BuildPlanningBoard emits them in the 2x2 reading order the
matrix axes assume (top: plan, do_now; bottom: eliminate, park), so
"Urgent" is the right column and "Unimportant" the bottom row.

### `func stableIntID`

stableIntID derives a small stable int from an item's uuid — AeIssue.ID's
GitLab-style numeric id has no real backing before Phase 4 links items to
GitLab issues, so this stands in as a collision-resistant placeholder
rather than the project-local key_num (which can repeat across projects).

### `func (Service) BuildPlanningBoard`

BuildPlanningBoard assembles GET /api/gitlab/planning/board from userID's
real assigned open work items.

### `func (Service) BuildPlanningIssues`

BuildPlanningIssues assembles GET /api/gitlab/planning/issues from userID's
real assigned open work items.

## service_project.go

### `const CompletionFeedbackWindow`

CompletionFeedbackWindow is how long after completion peer feedback stays
open (00-decisions D11, 02 §7.1).

### `var keyPrefixPattern`

keyPrefixPattern mirrors workspace_projects.key_prefix's own CHECK.

### `func deriveKeyPrefix`

deriveKeyPrefix builds a default key prefix from a title's word-initials,
upper-cased and padded to keyPrefixPattern's 2-char floor with X.

### `func generateShareToken`

generateShareToken mints a 256-bit crypto/rand token, base64url-encoded
(02 §4.2).

### `func normalizeSkills`

normalizeSkills trims/drops empties and enforces the length caps, returning
a field-error message on violation.

### `func clampLimit`

clampLimit applies the shared page-size defaults/ceiling to a list request.

### `func writeAudit`

writeAudit is the workspace package's one audit_logs writer — project
lifecycle/security events (agent-hard-rules.md), mirroring orgs.writeAuditLog's
shape without pulling in that package for one INSERT. Best-effort: an audit
failure never fails the mutation that triggered it.

### `func validateTeamSize`

validateTeamSize checks the shared min/max rule (00-decisions: create and
update both enforce "2 <= min <= max <= 50").

### `func (Service) CreateProject`

CreateProject validates req, then provisions the project row, its owner
membership, requirement v1, and its project-scoped wiki space in one
transaction.

The key prefix is already unique per org, so appending it keeps the
wiki space's slug unique too — wiki_spaces.slug has no DB constraint of
its own, so a genuine collision would otherwise make GetSpaceBySlug's
single-row lookup non-deterministic.

### `func (Service) insertProjectTx`

insertProjectTx writes the project row, its owner membership, requirement
v1 and wiki space inside tx — shared by CreateProject and CreateAssignmentWorkspace.

### `func (Service) ListProjects`

ListProjects returns every project the caller is an active member of, or
(with projects.oversee) every project in the org.

### `func (Service) GetProject`

GetProject assembles the detail view: the row plus the caller's live role,
track memberships, seat count and wiki space pointer.

### `func (Service) UpdateProject`

UpdateProject applies a partial settings patch (owner only, requirement
text goes through UpdateRequirement instead).

### `func (Service) SetProjectStatus`

SetProjectStatus is the single entry point for every project lifecycle
transition (00-decisions, contract-phase1.md).

contract-phase5.md 5b: a project can't be marked completed while
work is still actively moving — finish it, send it back to
backlog (todo/blocked), or explicitly close it (wont_do) first.

contract-phase5.md 5b: archive the project's GitLab repo once it's
actually completed — best-effort and after commit, since a slow or
failing GitLab API call must never roll back (or block) the status
change itself.

### `func (Service) archiveGitlabRepoBestEffort`

archiveGitlabRepoBestEffort mirrors ProvisionGitlab/syncMRReviewers' own
"resolve team, resolve client, one API call, log-only on failure" shape
(service_gitlab.go) — never returns an error, since nothing downstream of
SetProjectStatus should be able to fail on a GitLab archive attempt.

### `func (Service) RotateShareToken`

RotateShareToken mints a new token, invalidating the old link immediately.

### `func (Service) TransferOwner`

TransferOwner swaps the owner role onto an existing active manager.

### `func (Service) GetRequirement`

GetRequirement returns the current requirement plus its version history.

### `func (Service) UpdateRequirement`

UpdateRequirement (owner) appends a new requirement version and reopens
brief review if it had already been agreed.

contract-phase3.md "UpdateRequirement (extend Phase 1)": a new
requirement version reopens every feature spec that was already
approved, since the spec may no longer match what's being asked for.

## service_recruiting.go

### `const jobWorkspaceProjectInviteEmail`

jobWorkspaceProjectInviteEmail must stay in sync with
handlers.HandlerWorkspaceProjectInviteEmail in
internal/jobs/handlers/constants.go — this package can't import that one
back (it would import workspace to build the handler).

### `var controlCharPattern`

controlCharPattern strips characters that have no business in free-text
form fields (02 §4.3's "control chars stripped").

### `func isAcceptingStatus`

isAccepting reports whether a project's *status* currently allows public
interest at all (recruiting, or active). accepting_interests, the
deadline, and seats are checked separately so each can render its own
closed reason on the public page.

### `func (Service) GetPublicProject`

GetPublicProject is the anonymous share page (02 §4.2). ErrNotFound for an
unknown token, or a project that's draft/paused/completed/cancelled/
archived. A recognized, live project is always shown — accepting_interests
off, a passed deadline, or full seats are rendered as Open=false with a
ClosedReason instead of a 404, so a shared link never just disappears out
from under someone who already has it.

### `type validatedInterest`

validatedInterest is a SubmitInterestRequest after trimming, normalizing
and bounds-checking — shared by the anonymous and logged-in apply paths.

### `func validateInterest`

validateInterest applies the field rules to a submission; a bad field set
comes back as *FieldError.

### `func (Service) SubmitInterest`

SubmitInterest validates the public form and upserts an interest row.
Every accepted-shape outcome — new, duplicate, already a member, inside
the reject cooldown, honeypot, or the project being closed — returns nil
(D14): the public form never reveals which case it hit. Only a malformed
token (ErrNotFound) or a genuinely invalid submission (*FieldError) differ.

honeypot: silently drop, still 202

page already shows this as closed; the submission is a silent no-op

### `func (Service) ListInterests`

ListInterests is the manager+ review list.

### `func (Service) ReviewInterest`

ReviewInterest accepts or rejects a pending interest.

### `func (Service) acceptInterest`

acceptInterest locks the project row, checks the seat cap, and either adds
an existing org member directly (status invited) or issues a pending org
invite — all inside one transaction, per contract-phase1.md.

### `func (Service) notifyAddedToProject`

notifyAddedToProject best-effort notifies an existing org member they were
added to a project — a notification failure never fails the accept itself.

### `func (Service) enqueueInviteEmail`

enqueueInviteEmail fires the one-time invite-email job after commit — the
invite token itself is minted later, inside the job, so a plaintext
credential never sits in a job payload.

### `func (Service) SeatsUsed`

SeatsUsed = active/invited manager+member rows, plus accepted interests
whose linked invite hasn't resolved yet (contract-phase1.md).

### `func (Service) ExpireInvitedInterests`

ExpireInvitedInterests is the daily job's first step: release seats an
invite can no longer claim (revoked or expired).

### `func (Service) PurgeInterests`

PurgeInterests is the daily job's second step (02 §4.7).

### `func (Service) ListDiscoverable`

ListDiscoverable is GET /api/workspaces/discover.

### `func (Service) ApplyInterest`

ApplyInterest is the logged-in apply: name/email come from the user row,
user_id is recorded, the honeypot is skipped, and validation, the per-email
limit and the open/seat checks match the anonymous path. Unlike the public
form it can say why it failed — the caller is authenticated, so there is no
enumeration risk.

### `func (Service) WithdrawInterest`

WithdrawInterest removes the caller's own interest while it is still new.

### `func (Service) ListMyInterests`

ListMyInterests is GET /api/my/workspace-interests.

## service_release.go

### `func (Service) ListReleases`

service_release.go — Phase 5 (contract-phase5.md 5a): release CRUD and the
planned→frozen→released lifecycle.

ListReleases is GET …/releases (viewer, no status gate).

### `func (Service) CreateRelease`

CreateRelease is POST …/releases (manager+, StatusesPlanning).

### `func (Service) UpdateRelease`

UpdateRelease is PATCH …/releases/{releaseID} (manager+, StatusesPlanning):
version/target_at edits and the planned→frozen→released lifecycle, all
under the release row's own FOR UPDATE lock.

### `func (Service) SetItemRelease`

SetItemRelease is PUT …/items/{itemID}/release (route min member; the
service applies the same editor rule UpdateWorkItem uses — creator, any
assignee, manager+, or the item's track lead). A frozen target release only
accepts bugs (hotfix pattern); any other type gets ErrReleaseFrozen.

contract-phase5.md's route table: route min is member, but a feature's
release is manager+/track-lead only (release planning is a leadership
call); any other item type follows the ordinary editor rule
(UpdateWorkItem's own creator/assignee/manager+/track-lead check).

### `const releaseNotesCacheKind`

releaseNotesCacheKind is workspace_ai_cache's kind for GetReleaseNotes'
polished text — cached forever per release (a released version's shipped
set never changes), matching the "AI called once" convention.

### `func (Service) GetReleaseNotes`

GetReleaseNotes is GET …/releases/{releaseID}/notes?polish= (viewer;
polish requires manager+). Items come from release_snapshots once
released, or live from work_items before that.

## service_reminders.go

### `func (Service) RunInactivitySweep`

RunInactivitySweep is the workspace.inactivity_sweep daily 03:00 job
(contract-phase4.md 4c): an active member with no activity for
InactivityAlertAfter (7d) gets their managers notified; past
InactivitySuggestAfter (14d), a stronger "consider removal" nudge. Dedupe
keys are per member+stage+ISO week, so the same stage isn't renotified
every single day it stays true — only once per calendar week it's observed.

### `func (Service) SendBriefReminders`

service_reminders.go backs the two hourly cron jobs registered in
cmd/server/main.go (contract-phase3.md "Jobs"). Both scan across every
project — there is no ProjectCtx here — and notify best-effort per row: one
failed notify logs and moves on rather than aborting the whole sweep.

SendBriefReminders nudges unanswered clarifying questions: the project
owner after QuestionReminderAfter, managers (who may then record an
assumption) after QuestionAssumptionAfter.

### `func (Service) SendDocReviewReminders`

SendDocReviewReminders nudges feature specs stuck in_review: current
reviewers after DocReviewReminderAfter, managers after
DocReviewEscalateAfter.

## service_requirement.go

### `func (Service) ListQuestions`

service_requirement.go extends service_project.go's Phase 1 requirement
flow with Phase 3's Q&A clarification loop and the AI gap-check
(contract-phase3.md).

ListQuestions cursor-paginates a project's question log, newest first.

### `func (Service) AskQuestion`

AskQuestion appends a clarifying question, or — when a near-identical one
already exists (trgm, SimilarityThreshold) — returns it instead with
Duplicate=true so the composer can point the asker at the existing thread.
Only while the brief is raw or clarifying (route gate StatusesDiscuss
covers project status; brief-status is checked here since the gate can't
express it).

### `func (Service) SimilarQuestions`

SimilarQuestions is the composer's debounced "already asked?" check.

### `func (Service) AnswerQuestion`

AnswerQuestion records the owner's answer (or a manager's "you decide"
assumption after QuestionAssumptionAfter of silence).

contract-phase3.md: the project owner may answer for real, any time;
a manager may only record an unanswered question as an assumption,
and only once it's been idle QuestionAssumptionAfter (ErrTooEarly).

### `func (Service) RequirementGaps`

RequirementGaps runs the AI gap-check against the current requirement text
plus its Q&A log, cached per requirement version (D11: AI called once).

## service_sprint.go

### `func (Service) ListSprints`

service_sprint.go — Phase 5 (contract-phase5.md 5a): sprint CRUD, the
planned→active→completed lifecycle, and item sprint assignment.

ListSprints is GET …/sprints (viewer, no status gate).

### `func (Service) CreateSprint`

CreateSprint is POST …/sprints (manager+, StatusesWork; sprints_enabled).

### `func (Service) StartSprint`

StartSprint is POST …/sprints/{sprintID}/start (manager+, StatusesWork):
planned→active, snapshotting commitments. Only one sprint may be active at
once — the uq_sprints_one_active index turns a second attempt into
ErrConflict.

### `func (Service) CloseSprint`

CloseSprint is POST …/sprints/{sprintID}/close (manager+, StatusesWork):
active→completed, requiring an explicit carry_over/backlog choice for any
item still open (ErrUnfinishedChoice) — never a silent drop (design §11).

### `func (Service) SetItemSprint`

SetItemSprint is PUT …/items/{itemID}/sprint (member; the same editor rule
UpdateWorkItem uses — creator, any assignee, manager+, or the item's track
lead). Moving an item into/out of an already-active sprint after it
started is scope churn, surfaced on the dashboard rather than blocked here.

## service_teamgit.go

### `func (Service) teamIDOf`

teamIDOf resolves the workspace's linked GitLab team: ErrInvalidState (409)
when GitLab is not configured or the project has no provisioned team.

### `func mapGitlabErr`

mapGitlabErr translates gitlab sentinels into this package's so
writeDomainError renders 404/409 instead of a 500.

### `func withTeam`

withTeam resolves the team then runs fn, mapping gitlab errors.

### `func (Service) ProposalAction`

ProposalAction runs a vote/unvote/delete on a proposal; the gitlab calls
membership-check the caller against the proposal's own team.

### `func (Service) requireProposalInTeam`

requireProposalInTeam 404s unless the proposal belongs to teamID.

### `func validateOwnerHandoff`

validateOwnerHandoff checks the owner-route request before any side effect.
The owner may only hand the repo to themselves and only by fork: transfer
relocates the team's shared project, which stays staff-only (as before
workspaces existed, when only staff could request a handoff).

### `func (Service) HandoffGitlab`

HandoffGitlab forks the workspace's repo into the calling owner's own GitLab
namespace. Everything is validated first (shape, rate limit, team
membership, namespace visibility via the caller's own GitLab connection â€”
all inside RequestHandoff); the source repo is unarchived later, inside the
handoff job, so a rejected request never touches GitLab state.

## service_timelog.go

### `func (Service) resolveTimeLogVisibility`

service_timelog.go — Phase 4 (contract-phase4.md 4b): per-person time logs
against a work item, with a per-person daily cap enforced under an advisory
lock and a 7-day edit window.

resolveTimeLogVisibility applies 02 §7.2's rule ("member own only, TL own
track, manager+ all") to a ListTimeLogs call: returns the effective user
filter to run the query with, or an error if the caller asked for
something outside what they may see.

Requesting someone else's rows: only that item's track lead may (their
own track's people), and only when itemID scopes the request to a
track the caller actually leads.

### `func (Service) ListTimeLogs`

ListTimeLogs is GET …/time-logs?item=&user=&cursor= (viewer route; visibility
narrows what's actually returned per the rule above).

### `func validateTimeLogRequest`

validateTimeLogRequest checks the shared bounds (contract-phase4.md 4b):
1-720 minutes, note under TimeLogNoteMaxLen, logged_on a real date that's
not in the future and not more than 7 days in the past.

### `func (Service) LogTime`

LogTime is POST …/items/{itemID}/time-logs (member, StatusesWork): always
logs against the caller's own name.

### `func (Service) UpdateTimeLog`

UpdateTimeLog is PATCH …/time-logs/{logID} (member, StatusesWork): own log
only, and only within TimeLogEditWindow of its own creation.

### `func (Service) DeleteTimeLog`

DeleteTimeLog is DELETE …/time-logs/{logID} (member, StatusesWork): own
log only, same edit window as UpdateTimeLog.

## sod.go

### `const SodReviewCode, SodApproveDoc, SodTestPass, ...`

sod.go is the single separation-of-duties check (02 §8, 00-decisions D13).
Every transition, review, approval and assignment path calls it; nobody —
owner, manager or overseer — skips it. It reads the assignee and version
rows inside the caller's transaction, after the item row is locked, so a
concurrent reassignment can't slip between the check and the write.

SoD actions.

approve/request changes on code

approve a feature spec version

testing → done

testing → reopened

any path into done

### `func SodCheck`

SodCheck returns ErrSoD when actorID may not perform action on itemID.
  - review_code: actor holds reviewer and is not a developer on the item.
  - approve_doc: actor holds reviewer and authored no version of the spec
    page since the last approved version (the creator of v1 counts while
    the spec was never approved).
  - test_pass / test_fail / set_done: actor is not a developer on the item.

### `func ValidateAssigneeRoles`

ValidateAssigneeRoles enforces the per-item role rules that don't need the
database: exactly-one-owner is also a partial unique index, but reviewer ≠
developer and tester ≠ developer can only be checked here (design §7).

## statemachine.go

### `type Machine`

statemachine.go is the only place the workspace lifecycle rules live:
project status, brief status, feature-doc status, work-item status and the
item hierarchy. Services ask these tables; nothing else hard-codes an edge.

Machine is an allow-list of from→to edges.

### `func (Machine) Allowed`

Allowed reports whether from→to is a legal edge.

### `func (Machine) Next`

Next lists the legal targets from a state (unordered).

### `var ProjectStatusMachine`

ProjectStatusMachine is the project lifecycle (design §4).

### `var BriefStatusMachine`

BriefStatusMachine is the vague-requirement → agreed-brief flow (design §6b).

### `var DocStatusMachine`

DocStatusMachine is the feature-spec review gate (design §8).

### `var WorkItemStatusMachine`

WorkItemStatusMachine covers task/bug/subtask. Epic and feature status is a
roll-up of children and is never transitioned by hand.

### `var HierarchyRules`

HierarchyRules maps a parent type ("" = project root) to the child types it
may hold: epic > feature > task|bug > subtask. Because a parent is always a
strictly higher level, parent chains can't form cycles.

### `func ChildAllowed`

ChildAllowed reports whether childType may sit under parentType ("" = root).

### `func IsRollupType`

IsRollupType reports whether an item's status is computed from children.

### `func HasPath`

HasPath reports whether target is reachable from start over edges — the
shared DFS used for blocks-link cycle checks once the graph is loaded
under the project graph lock.

## teamgit_test.go

### `func TestTeamGitRolesRejectAnonymous`

Unauthenticated callers never reach a team-git handler.

### `func TestProposalActionRequiresTeam`

ProposalAction must stop at a missing team before touching any proposal.
