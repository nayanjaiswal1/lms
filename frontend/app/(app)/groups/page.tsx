import type { Metadata } from "next";
import Link from "next/link";
import { redirect } from "next/navigation";
import { FolderTree, MessageSquare, UserX, Users } from "lucide-react";

import { getGroups, getOrgMembersAll, buildGroupTree, flattenGroupOptions } from "@/lib/server/groups";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { getFeatureConfig } from "@/lib/server/features";
import { resolveTerminology } from "@/lib/terminology";
import { canOpenProjects } from "@/lib/groups/group-tabs";
import { GroupTree } from "@/components/groups/group-tree";
import { CreateGroupPanel } from "@/components/groups/create-group-panel";
import { GroupsAreaSwitch } from "@/components/groups/groups-area-switch";
import { StatCard } from "@/components/shared/stat-card";
import { MentorGroupList } from "@/components/groups/mentor-group-list";
import { getMyPermissions, requireAnyPermission } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@/components/shared/page-header";

export async function generateMetadata(): Promise<Metadata> {
  const t = resolveTerminology(await getCurrentOrgType());
  return {
    title: t.classPlural,
    description: `${t.classPlural} and the hierarchy above them (e.g. Class 10 → Section A).`,
  };
}

const FILTERS = ["unresolved", "unmentored"] as const;
type Filter = (typeof FILTERS)[number];

export default async function GroupsPage({ searchParams }: { searchParams: Promise<{ filter?: string }> }) {
  const { filter: rawFilter } = await searchParams;
  const filter = FILTERS.find((f) => f === rawFilter);
  await requireAnyPermission([PERMISSIONS.GROUPS.MANAGE, PERMISSIONS.MENTORING.MANAGE_BATCHES]);
  const orgId = await getCurrentOrgId();
  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const [permissions, orgType, allGroups, { entitlements }] = await Promise.all([
    getMyPermissions(),
    getCurrentOrgType(),
    getGroups(),
    getFeatureConfig(),
  ]);
  // Managers see and edit the whole hierarchy; mentors only the groups they mentor (and their sub-groups).
  const canManage = permissions.includes(PERMISSIONS.GROUPS.MANAGE);
  const showProjects = canOpenProjects(new Set(permissions), entitlements);
  const t = resolveTerminology(orgType);
  const scoped = canManage ? allGroups : allGroups.filter((g) => g.access === "mentor");
  const matches: Record<Filter, (g: (typeof scoped)[number]) => boolean> = {
    unresolved: (g) => g.unresolved_count > 0,
    unmentored: (g) => g.status === "active" && !g.lead_mentor_id,
  };
  // Stats always describe the full set; the filter only narrows the list below.
  const shown = filter ? scoped.filter(matches[filter]) : scoped;
  const activeGroups = scoped.filter((g) => g.status === "active");
  const totalStudents = scoped.reduce((sum, g) => sum + g.member_count, 0);
  const totalUnresolved = scoped.reduce((sum, g) => sum + g.unresolved_count, 0);
  const needAttention = activeGroups.filter((g) => g.unresolved_count > 0).length;
  const unassigned = activeGroups.filter((g) => !g.lead_mentor_id).length;
  const avgSize = activeGroups.length ? Math.round(activeGroups.reduce((s, g) => s + g.member_count, 0) / activeGroups.length) : 0;
  const plural = (n: number, one: string, many: string) => (n === 1 ? one : many);

  const stats = (
    <section aria-label="Summary" className="grid-stats mb-8">
      <StatCard
        icon={FolderTree}
        href={filter ? ROUTES.GROUPS : undefined}
        label={t.classPlural}
        unit={`${activeGroups.length} active · ${scoped.length - activeGroups.length} archived`}
        value={String(scoped.length)}
      />
      <StatCard
        icon={Users}
        label="Students"
        unit={activeGroups.length ? `avg ${avgSize} per ${t.class_.toLowerCase()}` : "none enrolled yet"}
        value={totalStudents.toLocaleString()}
      />
      <StatCard
        highlighted={totalUnresolved > 0}
        icon={MessageSquare}
        href={totalUnresolved ? `${ROUTES.GROUPS}?filter=unresolved` : undefined}
        label="Unresolved questions"
        unit={totalUnresolved ? `need a reply · across ${needAttention} ${plural(needAttention, t.class_.toLowerCase(), t.classPlural.toLowerCase())}` : "all caught up"}
        value={String(totalUnresolved)}
      />
      <StatCard
        highlighted={unassigned > 0}
        icon={UserX}
        href={unassigned ? `${ROUTES.GROUPS}?filter=unmentored` : undefined}
        label="Without mentor"
        unit={unassigned ? `active ${plural(unassigned, t.class_.toLowerCase(), t.classPlural.toLowerCase())} need a mentor` : "all have a mentor"}
        value={String(unassigned)}
      />
    </section>
  );

  const filterBar = filter && (
    <p aria-live="polite" className="mb-4 flex items-center gap-2 text-sm text-muted-foreground">
      Showing {shown.length} of {scoped.length} {filter === "unresolved" ? "with unresolved questions" : "without a mentor"} ·
      <Link className="font-medium text-primary underline-offset-4 hover:underline" href={ROUTES.GROUPS}>Clear filter</Link>
    </p>
  );

  if (!canManage) {
    return (
      <main className="page-container">
        <PageHeader title={t.classPlural} description={<p className="page-description">Your assigned {t.classPlural.toLowerCase()}, students, and open questions.</p>} />
        {stats}
        {filterBar}
        <MentorGroupList groups={shown} />
      </main>
    );
  }

  const orgMembers = await getOrgMembersAll(orgId).catch(() => []);
  // A filter shows only matching groups, so their parents are dropped from the
  // tree: matches then list as roots rather than disappear.
  const tree = buildGroupTree(shown);
  const options = flattenGroupOptions(buildGroupTree(allGroups));

  return (
    <main className="page-container">
      <PageHeader
        title={t.classPlural}
        description={<p className="page-description">
            Drag a {t.class_.toLowerCase()} onto another to nest it, or open one to manage it directly.
          </p>}>
        <CreateGroupPanel groups={allGroups} orgMembers={orgMembers} />
      </PageHeader>
      <GroupsAreaSwitch area="groups" showProjects={showProjects} />
      {stats}
      {filterBar}
      <section>
        {allGroups.length === 0 ? (
          <div className="empty-state">
            <FolderTree aria-hidden className="h-10 w-10 text-muted-foreground" />
            <p className="mt-3 font-medium">No {t.classPlural.toLowerCase()} yet</p>
            <p className="text-sm text-muted-foreground">
              Create a {t.class_.toLowerCase()}, then nest others under it if you need a hierarchy.
            </p>
            <div className="mt-4">
              <CreateGroupPanel groups={allGroups} orgMembers={orgMembers} />
            </div>
          </div>
        ) : (
          <div className="card-base p-4">
            <GroupTree allGroups={allGroups} mode="manage" options={options} orgMembers={orgMembers} roots={tree} />
          </div>
        )}
      </section>
    </main>
  );
}
