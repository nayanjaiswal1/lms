# frontend/lib/workspace

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `interface SetStatusInput {`

── Request-body shapes the contract names but that types.ts (lead-owned)
doesn't declare. ──────────────────────────

### `export async function createWorkspaceAction(input: CreateProjectInput): Promise<ActionR...`

── Projects ─────────────────────────────────────────────────────────────────

### `export async function updateRequirementAction(workspaceId: string, requirement: string)...`

── Requirement ──────────────────────────────────────────────────────────────

### `export async function acceptInterestAction(workspaceId: string, interestId: string): Pr...`

── Interests ────────────────────────────────────────────────────────────────

### `export async function addMemberAction(workspaceId: string, input: AddMemberInput): Prom...`

── Members ──────────────────────────────────────────────────────────────────

### `export async function createTrackAction(workspaceId: string, input: TrackInput): Promis...`

── Tracks ───────────────────────────────────────────────────────────────────

### `export async function createOnboardingStepAction(workspaceId: string, input: Onboarding...`

── Onboarding ───────────────────────────────────────────────────────────────

### `export async function submitWorkspaceInterestAction(`

── Public interest form ─────────────────────────────────────────────────────

## discover-types.ts

### `export interface DiscoverWorkspace {`

GET /api/workspaces/discover row.

### `export interface MyInterest {`

GET /api/my/workspace-interests row.

## gitlab-actions.ts

### `export async function requestWorkspaceHandoffAction(workspaceId: string, input: Handoff...`

Completion arrives via the gitlab.handoff_complete notification; the
response is only the "pending" snapshot.

## gitlab-server.ts

### `export async function listWorkspaceProposals(workspaceId: string, checkpointId: string)...`

Member-scoped — the caller's own workspace team only.

## items-actions.ts

### `interface SetAssigneesInput {`

── Request-body shapes the contract names (MoveWorkItemRequest,
SetAssigneesRequest, CreateLinkRequest) but that types.ts (lead-owned)
doesn't declare. ──

### `function revalidateItem(workspaceId: string, _itemKeyOrId: string) {`

The item detail route is keyed by `key` (PAY-12), not the `itemId` (uuid)
these actions receive, so it can't be targeted with revalidatePath from
here — callers on that page call router.refresh() themselves after a
successful mutation instead (see transition-buttons.tsx etc). This only
keeps the board/list caches (keyed by workspaceId, which we do have) fresh.

### `export async function searchWorkItemsAction(workspaceId: string, filter: ItemListFilter...`

── Reads exposed as actions so client components can call them without an
effect-driven fetch (search-as-you-type parent/blocker pickers, similar-item
duplicate check) — apiAction never throws, unlike apiGet, which is what a
debounced client call needs. ──────────────────────────────────────────────

### `export async function createWorkItemAction(workspaceId: string, input: CreateWorkItemIn...`

── Mutations ────────────────────────────────────────────────────────────────

## items-constants.ts

### `import {`

Presentation maps for work items — colocated with lib/workspace/roles.ts's
existing STATUS_LABEL/VARIANT pattern, kept in this feature's own lib file
(items-server.ts/items-actions.ts) rather than roles.ts since that file is
lead-owned territory for the Phase 1 project-level types.

### `export const BOARD_STATUSES: ItemStatus[] = ["todo", "in_progress", "in_review", "testi...`

Board columns exclude epic/feature (roll-up only, no direct board card) and
wont_do (closed, lives in the list/filter view instead of taking board space).

### `export const DOC_STATUS_LABEL: Record<DocStatus, string> = {`

Phase 3 — feature doc-review gate (contract-phase3.md's DocStatusMachine).

### `export const PARENT_TYPE_OPTIONS: Record<ItemType, ItemType[]> = {`

Derived from statemachine.go HierarchyRules (ITEM_CHILD_TYPES in types.ts):
which parent *type(s)* a given item type may attach to, and whether a
parent is mandatory. Root-level creation (no parent) is allowed only where
ITEM_CHILD_TYPES[""] lists the type (epic, bug).

### `export const TRANSITION_NEEDS_REASON = new Set<ItemStatus>(["blocked", "wont_do", "reop...`

Transitions the UI must collect a reason for before calling the backend
(statemachine.go rules — see contract-phase2.md "Transition"); blocked also
needs a blocker item.

## items-server.ts

### `severity?: "none" | "S1" | "S2" | "S3" | "S4";`

One bug severity, or "none" for bugs not triaged yet.

### `export async function getItemAncestors(`

Item detail's breadcrumb (04-frontend.md §4: "Project / Epic / Feature / KEY")
needs the epic/feature *titles*, but ItemDetail only carries their ids
(epic_id/feature_id) plus the immediate parent's ItemRef. Reuse `parent`
when it already *is* the epic/feature (saves a round trip for
feature/epic-level items and root bugs) and fetch the rest — at most two
extra GETs, only for the ids that aren't already covered by `parent`.

## meetings-constants.ts

### `import type { MeetingKind } from "@/lib/workspace/types";`

Presentation map for Meeting.kind (models_phase3.go MeetingKinds) — same
colocated-constants pattern as items-constants.ts.

## phase3-actions.ts

### `interface AskQuestionInput {`

── Request-body shapes the contract names (AskQuestionRequest,
AnswerQuestionRequest, ReviewDocRequest, RecordAttendanceRequest,
ActionItemRequest, PostStandupRequest) but that types.ts (lead-owned)
doesn't declare. ──

### `export async function askQuestionAction(workspaceId: string, question: string): Promise...`

── Requirement Q&A ──────────────────────────────────────────────────────────

### `export async function createBriefAction(workspaceId: string): Promise<ActionResult<Brie...`

── Brief ────────────────────────────────────────────────────────────────────

### `export async function submitDocAction(workspaceId: string, itemId: string): Promise<Act...`

── Doc gate ─────────────────────────────────────────────────────────────────

### `export async function triageBugAction(`

── Bug triage ───────────────────────────────────────────────────────────────

### `export async function scheduleMeetingAction(workspaceId: string, input: ScheduleMeeting...`

── Meetings & standups ──────────────────────────────────────────────────────

### `export async function createQuestionCommentAction(`

── Comments (items + questions) ────────────────────────────────────────────

## phase3-server.ts

### `export interface WorkspaceComment {`

The contract's Phase 3 comment routes (questions/{id}/comments,
items/{id}/comments) reuse the existing `comments` table with
`subject_type` widened to `work_item` | `requirement_question`, but
types.ts (lead-owned) has no response shape for it — WikiComment
(lib/server/wiki.ts) is page-scoped and threaded, which this flat,
unthreaded contract doesn't ask for.

## phase4-actions.ts

### `return apiAction<TimeLog>("POST", '/api/workspaces/${workspaceId}/items/${itemId}/time-...`

Revalidated by the caller's own router.refresh() (same pattern
item-overview-tabs.tsx already uses for description edits) — this
action doesn't know the item's display key, only its id, so it can't
build ROUTES.workspaceItem() itself.

## phase5-actions.ts

### `export async function createReleaseAction(workspaceId: string, input: CreateReleaseInpu...`

── Releases ─────────────────────────────────────────────────────────────────

### `export async function createSprintAction(workspaceId: string, input: CreateSprintInput)...`

── Sprints ──────────────────────────────────────────────────────────────────

### `export async function submitPeerFeedbackAction(workspaceId: string, input: PeerFeedback...`

── Completion: feedback, member report, certificates, showcase ─────────────

### `export async function suggestEpicsAction(workspaceId: string, idempotencyKey: string): ...`

── AI suggestions (contract-phase5.md 5c) — suggest-only, never auto-applied ─

### `export async function exportWorkspaceCSVAction(workspaceId: string, kind: ExportKind): ...`

── CSV export (contract-phase5.md 5d) ───────────────────────────────────────
apiAction/apiGet assume a JSON {data} envelope; the export endpoint streams
plain text/csv, so this does its own minimal fetch reusing baseURL()/
authHeaders() (the same building blocks, not a raw hand-built Cookie
header) rather than forcing a non-JSON response through the JSON helpers.

## project-actions.ts

### `const refreshProject = () => revalidatePath("/groups/[groupId]/projects/[projectId]/[[....`

Project pages live under /groups/[groupId]/projects/[projectId]; actions only
know the project id, so every project page is revalidated.

### `interface CreateProjectInput {`

─── Projects ────────────────────────────────────────────────────────────────

### `installation_id?: string;`

Pins the project to one of the org's GitLab pool entries; omit to follow
the org default.

### `export async function createProjectWorkspaceAction(`

Creates a team workspace inside the project.

### `export async function reprovisionProjectTeamAction(teamId: string): Promise<ActionResul...`

─── Teams ───────────────────────────────────────────────────────────────────

### `interface CheckpointInput {`

─── Checkpoints (staff) ─────────────────────────────────────────────────────

### `export async function gradeProjectSubmissionAction(`

─── Submissions & peer review (staff) ──────────────────────────────────────

### `export async function acceptProjectProposalAction(proposalId: string): Promise<ActionRe...`

Staff-only — settles a design/architecture review checkpoint on one team's
winning proposal.

### `export async function runProjectOriginalityScanAction(projectId: string): Promise<Actio...`

─── Originality & template sync ────────────────────────────────────────────
Enqueues the scan and returns the created "pending" report.

### `export async function runProjectTemplateSyncAction(projectId: string): Promise<ActionRe...`

Fire-and-confirm: MRs land directly on each team's GitLab project.

## project-server.ts

### `export async function getProjects(groupId?: string): Promise<ProjectAssignment[]> {`

Org-wide list (mentors see their subtree only); groupId narrows to one group's subtree.

### `export async function getProjectOr404(projectId: string): Promise<ProjectAssignment> {`

Detail pages: only a missing/forbidden project is a 404; an outage must reach error.tsx.

### `export async function getProjectDashboard(projectId: string): Promise<AssignmentDashboa...`

Each team row embeds its member roster and activity feed.

### `export async function getProjectCheckpoints(projectId: string): Promise<ProjectCheckpoi...`

Each checkpoint row embeds every team's submission against it.

### `export async function listAllDesignProposals(checkpointId: string): Promise<DesignPropo...`

Staff-only — every team's proposals against one checkpoint.

### `export async function requireProjectsAccess(): Promise<void> {`

Shared page guard: GitLab integration on, and the viewer holds projects.manage.

### `export async function getGroupStudents(groupId: string): Promise<GroupMember[]> {`

Students of one group (group access, not assessments.view_results), used as the team roster.

### `export async function getAllowInstallationOverride(): Promise<boolean> {`

GET /api/gitlab/org-config 404s for an org that has never set a policy;
normalized to the column's own default.

## project-types.ts

### `type ProjectVisibility = "private" | "internal";`

Shared types for the GitLab project-assignment domain (Batch 2: teams &
provisioning). These mirror backend/internal/gitlab/models.go exactly —
see handler_assignment.go / handler_team.go for the request/response
shapes this was verified against.

### `group_name: string | null;`

null = workspace-origin project with no group

### `name?: string;`

Populated only by ListTeamMembers' joined query.

### `type MergeRequestState = "opened" | "merged" | "closed" | "locked";`

Batch 3 add-on: read-only team activity feed (GET
/api/workspaces/{id}/gitlab/activity) — see backend/internal/gitlab/
models.go's own "Batch 3 add-on" section for why these are a narrower
projection than the full mirrored gitlab_commits/gitlab_merge_requests/
gitlab_pipelines rows.

### `status: string;`

GitLab's pipeline status enum (created/pending/running/success/failed/
canceled/skipped/manual/scheduled/...) isn't pinned to a union here — the
backend has no CHECK constraint on it either, so a new GitLab status
value shows up as plain text rather than a type error.

### `export interface ContributionRow {`

Batch 4: contribution tracking & dashboards — mirrors backend/internal/
gitlab/models.go's own "Batch 4" section exactly. No rollup table backs
these; every view is a direct aggregation read (see repo_dashboard.go).

### `export interface TeamContributionsView {`

GET /api/workspaces/{id}/gitlab/contributions.

### `export interface LeaderboardRow {`

One student's ranked commit totals across every team under an assignment —
note this shape has no is_free_rider field of its own (unlike
ContributionRow above); the same "zero commits" signal is derived from
commit_count === 0 where the leaderboard needs to show it.

### `export interface BurndownCheckpoint {`

One checkpoint's issue open/close tally. Correctly empty until Batch 5
wires up checkpoint CRUD and milestone->checkpoint issue mapping — not a
bug, nothing to match yet (see backend's own doc comment on this type).

### `interface TeamDashboardSummary {`

One team's rolled-up commit/MR/pipeline/free-rider summary — the
assignment-wide, aggregated counterpart to TeamActivityView above (which
stays unaggregated recent-activity, on purpose).
members/activity are embedded by the backend (Service.GetAssignmentDashboard,
backed by one extra assignment-wide query each — never per-team) so the
assignment detail page can render every team's roster and activity feed
straight from this one dashboard response instead of fanning out
getProjectTeamMembers/getTeamActivity across every team itself.

### `type CheckpointStatus = "open" | "submitted" | "approved" | "merged" | "graded";`

─── Batch 5: checkpoints & peer review ────────────────────────────────────
Mirrors backend/internal/gitlab/models.go's own "Batch 5" section exactly —
verified directly against models.go/handler_checkpoint.go, not guessed.
required_approvals lives on ProjectAssignment above, not on
ProjectCheckpoint — there is no such column on project_checkpoints.

### `type CheckpointKind = "requirement_doc" | "design_review" | "architecture_review" | "mr...`

Batch 7 (Phase B) — the SDLC gate a checkpoint represents. "milestone" is
the original default kind.

### `export interface ProjectTeamCheckpoint {`

One team's submission state against one checkpoint — MR-as-submission, CI
result, approval count, and grade all live on this one row.

### `export interface ProjectCheckpointWithSubmissions extends ProjectCheckpoint {`

GET /api/group-projects/{projectID}/checkpoints' response row —
Go embeds ProjectCheckpoint's fields directly (untagged struct embedding,
same pattern OriginalityReportView below uses), so this flattens the same
way on the wire; submissions is the only field added on top. Replaces the
assignment detail page's former per-checkpoint GetCheckpointSubmissions
call (Promise.all(checkpoints.map(getCheckpointSubmissions))).

### `type OriginalityReportStatus = "pending" | "running" | "complete" | "failed";`

─── Batch 6: originality + handoff ────────────────────────────────────────
Mirrors backend/internal/gitlab/models.go's own "Batch 6" section exactly.

### `export interface ProjectOriginalityMatch {`

One file-pair whose Jaccard similarity crossed the backend's threshold
(0.6 — see originality.go's originalityMatchThreshold). team_b_id null
means the match is against the assignment's template project, not another
team.

### `export interface OriginalityReportView extends ProjectOriginalityReport {`

GET .../originality's response row — Go embeds ProjectOriginalityReport's
fields directly (untagged struct embedding), so this flattens the same way
on the wire; matches is the only field added on top.

### `export interface ProjectDesignProposal {`

─── Batch 7 (Phase B): design proposals/voting, task board ───────────────
Mirrors backend/internal/gitlab/models.go's own "Batch 7" section.

### `export interface DesignProposalView extends ProjectDesignProposal {`

GET .../proposals' response row — a proposal plus its vote count and
whether the caller has voted.

### `export interface FileOwnershipRow {`

─── Batch 8 (Phase C): AI MR review + feature ownership ───────────────────
Mirrors backend/internal/gitlab/models.go's own "Batch 8" section.

### `export interface MyCheckpointRow {`

Student-scoped checkpoint row: a checkpoint's own fields LEFT JOINed with
the caller's team submission (submission fields null until submitted).

## roles.ts

### `type Variant = "default" | "secondary" | "destructive" | "outline";`

── Status/role display maps ────────────────────────────────────────────────
Small static presentation maps, colocated with the role helpers rather than
lib/constants.ts (not an owned file for this feature) — same shape as
APPLICATION_STATUS_LABEL/VARIANT elsewhere in the codebase.
Mirrors components/ui/badge.tsx's variant union — not imported from there
directly (a lib/ file can't depend on components/ui/ under the

## server.ts

### `export async function listWorkspaces(cursor?: string, limit?: number, projectId?: strin...`

Every list route returns `{"data": {...Page}}` (cursor pagination) except
the ones the contract marks "array directly under data" (members, tracks,
onboarding, invitations) — mirrors the same split already used in
lib/projects/server.ts.

### `export async function listProjectWorkspaces(projectId: string): Promise<Page<ProjectSum...`

Team workspaces of one project.

### `export async function getPublicWorkspace(shareToken: string): Promise<PublicProject> {`

── Public share page ───────────────────────────────────────────────────────
revalidate: 0 opts this fetch out of the Next Data Cache entirely (matches
the backend's own `Cache-Control: no-store` on this route — seats-left and
deadline must never be served stale, and the response must never be shared
across visitors/tokens).

## types.ts

### `export type ProjectStatus =`

Mirrors backend/internal/workspace/models.go (Project Workspace). Lead-owned:
feature agents import from here and never redeclare these shapes.

### `export const PROJECT_STATUS_NEXT: Record<ProjectStatus, ProjectStatus[]> = {`

Legal lifecycle edges — same table as statemachine.go ProjectStatusMachine.

### `export interface CreateProjectInput {`

─── Request bodies ───────────────────────────────────────────────────────────

### `}`

honeypot — always sent empty by the real form

### `export type ItemType = "epic" | "feature" | "task" | "bug" | "subtask";`

─── Phase 2: work items (models_items.go) ────────────────────────────────────

### `export const ITEM_STATUS_NEXT: Record<ItemStatus, ItemStatus[]> = {`

Same edges as statemachine.go WorkItemStatusMachine (task/bug/subtask only).

### `export const ITEM_CHILD_TYPES: Record<ItemType | "", ItemType[]> = {`

Same table as statemachine.go HierarchyRules ("" = project root).

### `export type MeetingKind = "kickoff" | "sprint_planning" | "standup" | "design_review" |...`

─── Phase 3: clarification, brief, doc gate, triage, meetings (models_phase3.go) ─

### `type GitlabLinkKind = "branch" | "mr" | "commit";`

─── Phase 4: GitLab linking, time logs, dashboard (models_phase4.go) ─────────

### `export type ReleaseStatus = "planned" | "frozen" | "released";`

─── Phase 5: releases, sprints, completion, feedback, AI (models_phase5.go) ──

### `export interface GitlabInstallationOption {`

Minimal GitLab installation shape for the provision picker.
