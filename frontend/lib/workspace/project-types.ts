type ProjectVisibility = "private" | "internal";
type ProjectAssignmentStatus = "draft" | "active" | "archived";
type TeamProvisionStatus = "pending" | "provisioning" | "ready" | "failed";
type TeamMemberRole = "lead" | "member";
type TeamMemberSyncStatus = "pending" | "synced" | "failed" | "removing";
type GitlabAccessLevel = 20 | 30 | 40;

export interface ProjectAssignment {
  id: string;
  org_id: string;
  group_id: string | null;
  group_name: string | null;
  course_id: string | null;
  lab_id: string | null;
  title: string;
  slug: string;
  description: string | null;
  template_project_id: number | null;
  template_project_path: string | null;
  gitlab_group_id: number | null;
  gitlab_group_path: string | null;
  installation_id: string | null;
  visibility: ProjectVisibility;
  required_approvals: number;
  protect_default_branch: boolean;
  default_branch: string;
  starts_at: string | null;
  due_at: string | null;
  status: ProjectAssignmentStatus;
  created_by: string;
  created_at: string;
  updated_at: string;
}

export interface ProjectTeam {
  id: string;
  org_id: string;
  assignment_id: string;
  name: string;
  slug: string;
  gitlab_project_id: number | null;
  gitlab_project_path: string | null;
  gitlab_web_url: string | null;
  gitlab_hook_id: number | null;
  pages_url: string | null;
  provision_status: TeamProvisionStatus;
  provision_error: string | null;
  provisioned_at: string | null;
  created_by: string | null;
  created_at: string;
  updated_at: string;
}

interface ProjectTeamMember {
  team_id: string;
  user_id: string;
  assignment_id: string;
  role: TeamMemberRole;
  gitlab_access_level: GitlabAccessLevel;
  sync_status: TeamMemberSyncStatus;
  sync_error: string | null;
  synced_at: string | null;
  added_by: string | null;
  added_at: string;
  name?: string;
  email?: string;
}

type MergeRequestState = "opened" | "merged" | "closed" | "locked";

interface TeamActivityCommit {
  sha: string;
  message: string | null;
  author_name: string | null;
  committed_at: string | null;
}

interface TeamActivityMergeRequest {
  title: string;
  state: MergeRequestState;
  web_url: string | null;
  approvals_count: number;
}

interface TeamActivityPipeline {
  status: string;
  web_url: string | null;
}

export interface TeamActivityView {
  commits: TeamActivityCommit[];
  merge_requests: TeamActivityMergeRequest[];
  pipeline: TeamActivityPipeline | null;
}

export interface ContributionRow {
  user_id: string;
  name: string;
  email: string;
  commit_count: number;
  additions: number;
  deletions: number;
  last_commit_at: string | null;
  is_free_rider: boolean;
}

export interface TeamContributionsView {
  team_id: string;
  contributions: ContributionRow[];
}

export interface LeaderboardRow {
  rank: number;
  user_id: string;
  name: string;
  email: string;
  team_id: string;
  team_name: string;
  commit_count: number;
  additions: number;
  deletions: number;
}

export interface AssignmentLeaderboardView {
  assignment_id: string;
  leaderboard: LeaderboardRow[];
}

export interface BurndownCheckpoint {
  checkpoint_id: string;
  title: string;
  position: number;
  due_at: string | null;
  total_issues: number;
  open_issues: number;
  closed_issues: number;
}

export interface AssignmentBurndownView {
  assignment_id: string;
  checkpoints: BurndownCheckpoint[];
}

interface TeamDashboardSummary {
  team_id: string;
  team_name: string;
  member_count: number;
  commit_count: number;
  open_mr_count: number;
  merged_mr_count: number;
  latest_pipeline_status: string | null;
  free_rider_count: number;
  members: ProjectTeamMember[];
  activity: TeamActivityView;
}

export interface AssignmentDashboardView {
  assignment_id: string;
  teams: TeamDashboardSummary[];
}

type CheckpointStatus = "open" | "submitted" | "approved" | "merged" | "graded";
type CIStatus = "none" | "pending" | "running" | "success" | "failed" | "canceled";

type CheckpointKind = "requirement_doc" | "design_review" | "architecture_review" | "mr_review" | "milestone";

export interface ProjectCheckpoint {
  id: string;
  org_id: string;
  assignment_id: string;
  title: string;
  description: string | null;
  position: number;
  due_at: string | null;
  weight: number;
  requires_mr: boolean;
  requires_ci_pass: boolean;
  allow_late: boolean;
  late_penalty_percent: number;
  kind: CheckpointKind;
  gitlab_milestone_id: number | null;
  created_at: string;
  updated_at: string;
}

export interface ProjectTeamCheckpoint {
  id: string;
  org_id: string;
  team_id: string;
  checkpoint_id: string;
  mr_iid: number | null;
  mr_id: number | null;
  mr_web_url: string | null;
  mr_state: MergeRequestState | null;
  approvals_count: number;
  ci_status: CIStatus;
  ci_pipeline_id: number | null;
  snapshot_sha: string | null;
  snapshot_at: string | null;
  is_late: boolean;
  late_commit_count: number;
  score: number | null;
  raw_score: number | null;
  late_penalty_applied_percent: number;
  feedback: string | null;
  graded_by: string | null;
  graded_at: string | null;
  status: CheckpointStatus;
  created_at: string;
  updated_at: string;
}

export interface ProjectCheckpointWithSubmissions extends ProjectCheckpoint {
  submissions: ProjectTeamCheckpoint[];
}

type OriginalityReportStatus = "pending" | "running" | "complete" | "failed";

export interface ProjectOriginalityReport {
  id: string;
  org_id: string;
  assignment_id: string;
  status: OriginalityReportStatus;
  teams_scanned: number;
  files_scanned: number;
  error: string | null;
  requested_by: string | null;
  requested_at: string;
  completed_at: string | null;
}

export interface ProjectOriginalityMatch {
  id: string;
  report_id: string;
  team_a_id: string;
  team_b_id: string | null;
  file_path_a: string;
  file_path_b: string;
  similarity: number;
  matched_lines: number | null;
  sample: string | null;
}

export interface OriginalityReportView extends ProjectOriginalityReport {
  matches: ProjectOriginalityMatch[];
}

export type HandoffMode = "fork" | "transfer";
type HandoffStatus = "pending" | "running" | "complete" | "failed";

export interface ProjectHandoff {
  id: string;
  org_id: string;
  team_id: string;
  user_id: string;
  mode: HandoffMode;
  target_namespace_id: number | null;
  target_namespace_path: string | null;
  new_project_id: number | null;
  new_web_url: string | null;
  status: HandoffStatus;
  error: string | null;
  requested_at: string;
  completed_at: string | null;
}

export interface ProjectDesignProposal {
  id: string;
  org_id: string;
  checkpoint_id: string;
  team_id: string;
  submitted_by: string;
  title: string;
  description: string | null;
  link: string | null;
  is_accepted: boolean;
  created_at: string;
}

export interface DesignProposalView extends ProjectDesignProposal {
  vote_count: number;
  my_vote: boolean;
}

export interface FileOwnershipRow {
  file_path: string;
  author_user_id?: string;
  author_name?: string;
  change_count: number;
}

export interface TeamOwnershipView {
  team_id: string;
  files: FileOwnershipRow[];
}

export interface AssignmentOwnershipView {
  assignment_id: string;
  teams: TeamOwnershipView[];
}

export interface MyCheckpointRow {
  checkpoint_id: string;
  title: string;
  description: string | null;
  position: number;
  due_at: string | null;
  weight: number;
  requires_mr: boolean;
  requires_ci_pass: boolean;
  kind: CheckpointKind;
  mr_web_url: string | null;
  mr_state: MergeRequestState | null;
  approvals_count: number | null;
  ci_status: CIStatus | null;
  score: number | null;
  feedback: string | null;
  status: CheckpointStatus | null;
  required_approvals: number;
}

export interface MyProjectCheckpointsView {
  team_id: string;
  checkpoints: MyCheckpointRow[];
}
