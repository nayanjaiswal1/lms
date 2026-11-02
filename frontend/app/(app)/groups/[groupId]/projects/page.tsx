import type { Metadata } from "next";

import { getProjects, requireProjectsAccess } from "@/lib/workspace/project-server";
import { ProjectsOverview } from "@/components/workspace/project/projects-overview";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Projects",
};

interface PageProps {
  params: Promise<{ groupId: string }>;
}

export default async function GroupProjectsPage({ params }: PageProps) {
  await requireProjectsAccess();
  const { groupId } = await params;
  const projects = await getProjects(groupId);
  return <ProjectsOverview newHref={ROUTES.groupProjectsNew(groupId)} projects={projects} />;
}
