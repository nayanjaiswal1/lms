import { redirect } from "next/navigation";

import ROUTES from "@/lib/routes";
import { getProjectOr404, requireProjectsAccess } from "@/lib/workspace/project-server";
import { isAssignmentTab } from "@/components/workspace/project/assignment-tabs";

interface PageProps {
  params: Promise<{ cohortId: string; tab?: string[] }>;
}

// Legacy /workspaces/cohorts/<id>[/<tab>] links (bookmarks, emails): forward to the
// project's detail URL, under its group or the group-less space.
export default async function LegacyCohortRedirect({ params }: PageProps) {
  await requireProjectsAccess();
  const { cohortId, tab: segments = [] } = await params;
  const project = await getProjectOr404(cohortId);
  redirect(ROUTES.projectTab(project.group_id, project.id, isAssignmentTab(segments[0]) ? segments[0] : "teams"));
}
