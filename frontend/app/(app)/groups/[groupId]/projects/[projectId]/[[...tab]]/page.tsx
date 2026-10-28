import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { getProjectOr404, requireProjectsAccess } from "@/lib/workspace/project-server";
import { ProjectDetail } from "@/components/workspace/project/project-detail";
import { isAssignmentTab, type AssignmentTab } from "@/components/workspace/project/assignment-tabs";

export const metadata: Metadata = { title: "Project" };

interface PageProps {
  params: Promise<{ groupId: string; projectId: string; tab?: string[] }>;
}

export default async function ProjectPage({ params }: PageProps) {
  await requireProjectsAccess();
  const { groupId, projectId, tab: segments = [] } = await params;
  if (segments.length > 1 || (segments[0] && !isAssignmentTab(segments[0]))) notFound();
  if (segments[0] === "teams") redirect(ROUTES.groupProject(groupId, projectId));
  const activeTab: AssignmentTab = isAssignmentTab(segments[0]) ? segments[0] : "teams";

  const project = await getProjectOr404(projectId);
  // A project lives under exactly one URL: its own group, or the group-less space.
  if (project.group_id !== groupId) redirect(ROUTES.projectTab(project.group_id, project.id, activeTab));

  return <ProjectDetail activeTab={activeTab} project={project} />;
}
