import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { FolderGit2, Plus } from "lucide-react";

import { Button } from "@/components/ui/button";
import { requireAccess } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import { FEATURES } from "@/lib/features";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { getCohorts } from "@/lib/workspace/cohort-server";
import { getBatches } from "@/lib/server/batches";
import { AssignmentList } from "@/components/workspace/cohort/assignment-list";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@/components/shared/page-header";

export const metadata: Metadata = {
  title: "Cohorts",
  description: "GitLab-backed class projects whose teams are workspaces.",
};

export default async function CohortsPage() {
  await requireAccess(FEATURES.GITLAB_INTEGRATION);
  const permissions = await getMyPermissions();
  if (!permissions.includes(PERMISSIONS.PROJECTS.MANAGE)) redirect(ROUTES.WORKSPACES);

  // Batch names are labels only; the batch list needs view_results or manage_batches
  const canListBatches = [PERMISSIONS.ASSESSMENTS.VIEW_RESULTS, PERMISSIONS.ASSESSMENTS.MANAGE_BATCHES].some((c) => permissions.includes(c));
  const [cohorts, batches] = await Promise.all([getCohorts(), canListBatches ? getBatches() : []]);
  const batchNameById = Object.fromEntries(batches.map((b) => [b.id, b.name]));

  return (
    <main className="page-container">
      <PageHeader
        title="Cohorts"
        description={<p className="page-description">
            {cohorts.length} cohort{cohorts.length === 1 ? "" : "s"}
          </p>}>
        <Button asChild>
          <Link href={ROUTES.WORKSPACES_COHORTS_NEW}>
            <Plus aria-hidden /> New cohort
          </Link>
        </Button>
      </PageHeader>

      {cohorts.length === 0 ? (
        <div className="empty-state mt-10">
          <FolderGit2 aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No cohorts yet</p>
          <p className="text-sm text-muted-foreground">Create one, then publish it so teams provision real GitLab repos.</p>
          <Button asChild className="mt-4">
            <Link href={ROUTES.WORKSPACES_COHORTS_NEW}>
              <Plus aria-hidden /> New cohort
            </Link>
          </Button>
        </div>
      ) : (
        <div className="mt-8">
          <AssignmentList assignments={cohorts} batchNameById={batchNameById} />
        </div>
      )}
    </main>
  );
}
