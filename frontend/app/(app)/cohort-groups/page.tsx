import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { FolderTree, MessageSquare, UserX, Users } from "lucide-react";

import { getBatches, getOrgId, getOrgMembersAll } from "@/lib/server/batches";
import { getCohortGroups, buildCohortTree, flattenCohortOptions } from "@/lib/server/cohorts";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { resolveTerminology } from "@/lib/terminology";
import { CohortGroupTree } from "@/components/cohorts/cohort-group-tree";
import { CohortGroupsPanel } from "@/app/(app)/cohort-groups/cohort-groups-panel";
import { BatchesPanel } from "@/app/(app)/batches/batches-panel";
import { StatCard } from "@/components/shared/stat-card";
import { MentorBatchList } from "@/components/batches/mentor-batch-list";
import { getMyPermissions, requireAnyPermission } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@/components/shared/page-header";

export async function generateMetadata(): Promise<Metadata> {
  const t = resolveTerminology(await getCurrentOrgType());
  return {
    title: t.classPlural,
    description: `${t.classPlural} and the optional group hierarchy above them (e.g. Class 10 → Section A).`,
  };
}

const FILTERS = ["unresolved", "unmentored"] as const;
type Filter = (typeof FILTERS)[number];

export default async function CohortGroupsPage({ searchParams }: { searchParams: Promise<{ filter?: string }> }) {
  const { filter: rawFilter } = await searchParams;
  const filter = FILTERS.find((f) => f === rawFilter);
  await requireAnyPermission([PERMISSIONS.ASSESSMENTS.MANAGE_BATCHES, PERMISSIONS.MENTORING.MANAGE_BATCHES]);
  const orgId = await getOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const [permissions, orgType, allBatches] = await Promise.all([getMyPermissions(), getCurrentOrgType(), getBatches()]);
  // Authors manage the whole hierarchy; mentors only see the batches they're assigned to.
  const canManage = permissions.includes(PERMISSIONS.ASSESSMENTS.MANAGE_BATCHES);
  const t = resolveTerminology(orgType);
  const matches: Record<Filter, (b: (typeof allBatches)[number]) => boolean> = {
    unresolved: (b) => b.unresolved_count > 0,
    unmentored: (b) => b.status === "active" && !b.mentor_id,
  };
  // Stats always describe the full set; the filter only narrows the list below.
  const batches = filter ? allBatches.filter(matches[filter]) : allBatches;
  const activeBatches = allBatches.filter((b) => b.status === "active");
  const totalStudents = allBatches.reduce((sum, b) => sum + b.member_count, 0);
  const totalUnresolved = allBatches.reduce((sum, b) => sum + b.unresolved_count, 0);
  const needAttention = activeBatches.filter((b) => b.unresolved_count > 0).length;
  const unassigned = activeBatches.filter((b) => !b.mentor_id).length;
  const avgSize = activeBatches.length ? Math.round(activeBatches.reduce((s, b) => s + b.member_count, 0) / activeBatches.length) : 0;
  const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

  const stats = (
    <section aria-label="Summary" className="grid-stats mb-8">
      <StatCard
        icon={FolderTree}
        href={filter ? ROUTES.COHORT_GROUPS : undefined}
        label={t.classPlural}
        unit={`${activeBatches.length} active · ${allBatches.length - activeBatches.length} archived`}
        value={String(allBatches.length)}
      />
      <StatCard
        icon={Users}
        label="Students"
        unit={activeBatches.length ? `avg ${avgSize} per ${t.class_.toLowerCase()}` : "none enrolled yet"}
        value={totalStudents.toLocaleString()}
      />
      <StatCard
        highlighted={totalUnresolved > 0}
        icon={MessageSquare}
        href={totalUnresolved ? `${ROUTES.COHORT_GROUPS}?filter=unresolved` : undefined}
        label="Unresolved questions"
        unit={totalUnresolved ? `need a reply · across ${needAttention} ${plural(needAttention, t.class_.toLowerCase(), t.classPlural.toLowerCase())}` : "all caught up"}
        value={String(totalUnresolved)}
      />
      <StatCard
        highlighted={unassigned > 0}
        icon={UserX}
        href={unassigned ? `${ROUTES.COHORT_GROUPS}?filter=unmentored` : undefined}
        label="Without mentor"
        unit={unassigned ? `active ${plural(unassigned, t.class_.toLowerCase(), t.classPlural.toLowerCase())} need a mentor` : "all have a mentor"}
        value={String(unassigned)}
      />
    </section>
  );

  const filterBar = filter && (
    <p aria-live="polite" className="mb-4 flex items-center gap-2 text-sm text-muted-foreground">
      Showing {batches.length} of {allBatches.length} {filter === "unresolved" ? "with unresolved questions" : "without a mentor"} ·
      <Link className="font-medium text-primary underline-offset-4 hover:underline" href={ROUTES.COHORT_GROUPS}>Clear filter</Link>
    </p>
  );

  if (!canManage) {
    return (
      <main className="page-container">
        <PageHeader title={t.classPlural} description={<p className="page-description">Your assigned {t.classPlural.toLowerCase()}, students, and open questions.</p>} />
        {stats}
        {filterBar}
        <MentorBatchList batches={batches} />
      </main>
    );
  }

  const [groups, orgMembers] = await Promise.all([getCohortGroups(), getOrgMembersAll(orgId).catch(() => [])]);
  const tree = buildCohortTree(groups);
  const options = flattenCohortOptions(tree);

  return (
    <main className="page-container">
      <PageHeader
        title={t.classPlural}
        description={<p className="page-description">
            Drag a {t.class_.toLowerCase()} onto a group to move it, or open one to edit or manage it directly.
          </p>}>
        <div className="flex gap-2">
          <BatchesPanel />
          <CohortGroupsPanel groups={groups} />
        </div>
      </PageHeader>
      {stats}
      {filterBar}
      <section>
        {allBatches.length === 0 && groups.length === 0 ? (
          <div className="empty-state">
            <FolderTree aria-hidden className="h-10 w-10 text-muted-foreground" />
            <p className="mt-3 font-medium">No {t.classPlural.toLowerCase()} yet</p>
            <p className="text-sm text-muted-foreground">
              Create a {t.class_.toLowerCase()}, then group it under a hierarchy if you need one.
            </p>
            <div className="mt-4 flex gap-2">
              <BatchesPanel />
              <CohortGroupsPanel groups={groups} triggerVariant="outline" />
            </div>
          </div>
        ) : (
          <div className="card-base p-4">
            <CohortGroupTree allGroups={groups} batches={batches} mode="manage" options={options} orgMembers={orgMembers} roots={tree} />
          </div>
        )}
      </section>
    </main>
  );
}
