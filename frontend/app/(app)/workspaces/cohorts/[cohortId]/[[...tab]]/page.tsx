import { notFound, redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { BackendUnavailableError } from "@/lib/server/api";
import { getProject, requireProjectsAccess } from "@/lib/workspace/project-server";
import { isAssignmentTab } from "@/components/workspace/project/assignment-tabs";

interface PageProps {
  params: Promise<{ cohortId: string; tab?: string[] }>;
}

// Legacy /workspaces/cohorts/<id>[/<tab>] links (bookmarks, emails): forward to the
// project's group URL, or to the project list when the project has no group.
export default async function LegacyCohortRedirect({ params }: PageProps) {
  await requireProjectsAccess();
  const { cohortId, tab: segments = [] } = await params;
  let project: Awaited<ReturnType<typeof getProject>>;
  try {
    project = await getProject(cohortId);
  } catch (err) {
    if (err instanceof BackendUnavailableError) throw err;
    notFound();
  }
  if (!project.group_id) redirect(ROUTES.GROUP_PROJECTS);
  redirect(ROUTES.groupProjectTab(project.group_id, project.id, isAssignmentTab(segments[0]) ? segments[0] : "teams"));
}
