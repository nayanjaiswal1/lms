import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import {
  getProject,
  getProjectBurndown,
  getProjectCheckpoints,
  getProjectDashboard,
  getProjectLeaderboard,
  getProjectOriginalityReports,
  getProjectOwnership,
  getGroupStudents,
  getProjectTeams,
  requireProjectsAccess,
  listAllDesignProposals,
} from "@/lib/workspace/project-server";
import { listProjectWorkspaces } from "@/lib/workspace/server";
import { BackendUnavailableError } from "@/lib/server/api";
import { PublishAssignmentButton } from "@/components/workspace/project/publish-assignment-button";
import { EditAssignmentPanel } from "@/components/workspace/project/edit-assignment-panel";
import { DeleteAssignmentButton } from "@/components/workspace/project/delete-assignment-button";
import { TemplateSyncButton } from "@/components/workspace/project/template-sync-button";
import { CreateTeamWorkspaceDialog } from "@/components/workspace/project/create-team-workspace-dialog";
import { ProjectWorkspaceList } from "@/components/workspace/project/project-workspace-list";
import { CheckpointList } from "@/components/workspace/project/checkpoint-list";
import { OriginalityReport } from "@/components/workspace/project/originality-report";
import { AssignmentLeaderboard } from "@/components/workspace/project/assignment-leaderboard";
import { AssignmentBurndown } from "@/components/workspace/project/assignment-burndown";
import { OwnershipTable } from "@/components/workspace/gitlab/ownership-table";
import { AssignmentTabs, isAssignmentTab, type AssignmentTab } from "@/components/workspace/project/assignment-tabs";
import { Badge } from "@/components/ui/badge";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = { title: "Project" };

interface PageProps {
  params: Promise<{ groupId: string; projectId: string; tab?: string[] }>;
}

const STATUS_VARIANT: Record<string, "default" | "secondary" | "destructive" | "outline"> = {
  draft:    "outline",
  active:   "default",
  archived: "secondary",
};

export default async function ProjectPage({ params }: PageProps) {
  await requireProjectsAccess();
  const { groupId, projectId, tab: segments = [] } = await params;
  if (segments.length > 1 || (segments[0] && !isAssignmentTab(segments[0]))) notFound();
  if (segments[0] === "teams") redirect(ROUTES.groupProject(groupId, projectId));
  const activeTab: AssignmentTab = isAssignmentTab(segments[0]) ? segments[0] : "teams";

  let project: Awaited<ReturnType<typeof getProject>>;
  let teams: Awaited<ReturnType<typeof getProjectTeams>>;
  try {
    [project, teams] = await Promise.all([getProject(projectId), getProjectTeams(projectId)]);
  } catch (err) {
    // Only a missing/forbidden project is a 404; an outage must reach error.tsx.
    if (err instanceof BackendUnavailableError) throw err;
    notFound();
  }
  // A project is only reachable under its own group; group-less projects have no detail route.
  if (project.group_id !== groupId) {
    if (project.group_id) redirect(ROUTES.groupProjectTab(project.group_id, project.id, activeTab));
    notFound();
  }

  const [students, dashboard, leaderboard, burndown, checkpoints, originalityReports, workspaces, ownership] = await Promise.all([
    getGroupStudents(groupId),
    getProjectDashboard(project.id),
    getProjectLeaderboard(project.id),
    getProjectBurndown(project.id),
    getProjectCheckpoints(project.id),
    getProjectOriginalityReports(project.id),
    listProjectWorkspaces(project.id),
    getProjectOwnership(project.id),
  ]);

  const submissionsByCheckpoint = Object.fromEntries(checkpoints.map((cp) => [cp.id, cp.submissions]));

  // design_review/architecture_review checkpoints are settled by proposal
  // voting, not an MR submission.
  const proposalCheckpoints = checkpoints.filter((cp) => cp.kind === "design_review" || cp.kind === "architecture_review");
  const proposalLists = await Promise.all(proposalCheckpoints.map((cp) => listAllDesignProposals(cp.id)));
  const proposalsByCheckpoint = Object.fromEntries(proposalCheckpoints.map((cp, i) => [cp.id, proposalLists[i]]));

  const assignedUserIds = new Set(dashboard.teams.flatMap((t) => t.members).map((m) => m.user_id));
  const availableStudents = students.filter((m) => !assignedUserIds.has(m.user_id));
  const ownershipByTeam = Object.fromEntries(ownership.teams.map((o) => [o.team_id, o.files]));
  const teamsById = Object.fromEntries(teams.map((t) => [t.id, t]));

  return (
    <main className="page-container">
      <Breadcrumb items={[{ label: "Projects", href: ROUTES.groupProjects(groupId) }, { label: project.title }]} />
      <PageHeader
        title={project.title}
        description={<p className="page-description">{project.group_name}</p>}
        badge={<Badge variant={STATUS_VARIANT[project.status] ?? "outline"}>{project.status}</Badge>}
        alignStart
        meta={
          <>
          {project.description && <p className="max-w-2xl text-sm text-muted-foreground">{project.description}</p>}
          <div className="mt-1 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
            <span className="capitalize">{project.visibility}</span>
            <span>{project.required_approvals} approval{project.required_approvals === 1 ? "" : "s"}</span>
            <span>Branch: {project.default_branch}{project.protect_default_branch ? " (protected)" : ""}</span>
            {project.template_project_path && <span>Template: {project.template_project_path}</span>}
            {project.due_at && <span>Due {new Date(project.due_at).toLocaleString()}</span>}
          </div>
          </>}>
        <div className="flex shrink-0 flex-wrap gap-2">
          {project.status === "draft" && <PublishAssignmentButton assignmentId={project.id} />}
          {project.status === "active" && <TemplateSyncButton assignmentId={project.id} />}
          <EditAssignmentPanel assignment={project} />
          {project.status === "draft" && <DeleteAssignmentButton assignmentId={project.id} groupId={groupId} />}
        </div>
      </PageHeader>

      {project.status === "draft" && (
        <p className="mt-6 rounded-lg border border-border bg-muted px-4 py-3 text-sm text-muted-foreground" role="status">
          Draft: teams have no GitLab repos yet. Publish this project to provision them; submissions, originality scans and the leaderboard fill in after that.
        </p>
      )}

      <AssignmentTabs
        active={activeTab}
        hrefFor={(t) => ROUTES.groupProjectTab(groupId, project.id, t)}
        checkpointCount={checkpoints.length}
        checkpointsTab={
          <CheckpointList
            assignmentId={project.id}
            checkpoints={checkpoints}
            proposalsByCheckpoint={proposalsByCheckpoint}
            requiredApprovals={project.required_approvals}
            submissionsByCheckpoint={submissionsByCheckpoint}
            teamsById={teamsById}
          />
        }
        insightsTab={
          <div className="grid-responsive-2 grid gap-6">
            <section className="card-base flex flex-col gap-4 p-6">
              <h3 className="text-sm font-semibold">Commit leaderboard</h3>
              <AssignmentLeaderboard leaderboard={leaderboard.leaderboard} />
            </section>
            <section className="card-base flex flex-col gap-4 p-6">
              <h3 className="text-sm font-semibold">Checkpoint burndown</h3>
              <AssignmentBurndown checkpoints={burndown.checkpoints} />
            </section>
            <section className="card-base flex flex-col gap-4 p-6 sm:col-span-2">
              <h3 className="text-sm font-semibold">File ownership by team</h3>
              {teams.length === 0 ? (
                <p className="text-sm text-muted-foreground">No teams yet.</p>
              ) : (
                <div className="flex flex-col gap-6">
                  {teams.map((t) => (
                    <div className="flex flex-col gap-2" key={t.id}>
                      <span className="text-xs font-semibold text-muted-foreground">{t.name}</span>
                      <OwnershipTable files={ownershipByTeam[t.id] ?? []} />
                    </div>
                  ))}
                </div>
              )}
            </section>
          </div>
        }
        originalityTab={
          <OriginalityReport
            assignmentId={project.id}
            reports={originalityReports}
            teamsById={Object.fromEntries(teams.map((t) => [t.id, t.name]))}
          />
        }
        teamCount={workspaces.items.length}
        teamsTab={
          <div className="flex flex-col gap-4">
            <div className="flex-between gap-4">
              <p className="text-sm text-muted-foreground">
                {workspaces.items.length} team workspace{workspaces.items.length === 1 ? "" : "s"} · {availableStudents.length} unassigned student
                {availableStudents.length === 1 ? "" : "s"}
              </p>
              <CreateTeamWorkspaceDialog availableStudents={availableStudents} projectId={project.id} />
            </div>
            <ProjectWorkspaceList workspaces={workspaces.items} />
          </div>
        }
      />
    </main>
  );
}
