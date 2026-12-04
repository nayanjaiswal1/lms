import type { Metadata } from "next";

import { getProjects, requireProjectsAccess } from "@/lib/workspace/project-server";
import { ProjectsOverview } from "@/components/workspace/project/projects-overview";
import { GroupsAreaSwitch } from "@/components/groups/groups-area-switch";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = {
  title: "Projects",
  description: "GitLab-backed group projects whose teams are workspaces.",
};

export default async function ProjectsPage() {
  await requireProjectsAccess();
  const projects = await getProjects();

  return (
    <main className="page-container">
      <PageHeader title="Projects" description="GitLab-backed projects whose teams are workspaces, across every group." />
      <GroupsAreaSwitch area="projects" showProjects />
      <ProjectsOverview newHref={ROUTES.GROUP_PROJECTS_NEW} projects={projects} />
    </main>
  );
}
