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
import { ArchivedGroupList } from "@/components/groups/archived-group-list";
import { CreateGroupPanel } from "@/components/groups/create-group-panel";
import { GroupsAreaSwitch } from "@/components/groups/groups-area-switch";
import { StatCard } from "@nayanjaiswal1/kit/ui/stat-card";
import { MentorGroupList } from "@/components/groups/mentor-group-list";
import { getMyPermissions, requireAnyPermission } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";

export async function generateMetadata(): Promise<Metadata> {
  const t = resolveTerminology(await getCurrentOrgType());
  return {
    title: t.classPlural,
    description: `${t.classPlural} and the hierarchy above them (e.g. Class 10 → Section A).`,
  };
}

const FILTERS = ["unresolved", "unmentored"] as const;
const ARCHIVED = "archived";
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
  const canManage = permissions.includes(PERMISSIONS.GROUPS.MANAGE);
  const archived = canManage ? await getGroups(ARCHIVED) : [];
  const showArchived = rawFilter === ARCHIVED && archived.length > 0;
  const showProjects = canOpenProjects(new Set(permissions), entitlements);
  const t = resolveTerminology(orgType);
  const scoped = canManage ? allGroups : allGroups.filter((g) => g.access === "mentor" || g.access === "head");
  const matches: Record<Filter, (g: (typeof scoped)[number]) => boolean> = {
    unresolved: (g) => g.unresolved_count > 0,
    unmentored: (g) => g.status === "active" && !g.lead_mentor_id,
  };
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
        href={filter || showArchived ? ROUTES.GROUPS : archived.length > 0 ? `${ROUTES.GROUPS}?filter=${ARCHIVED}` : undefined}
        label={t.classPlural}
        unit={`active · ${archived.length} archived`}
        value={String(activeGroups.length)}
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
      <div className="page-container">
        <PageHeader title={t.classPlural} description={<p className="page-description">Your assigned {t.classPlural.toLowerCase()}, students, and open questions.</p>} />
        {stats}
        {filterBar}
        <MentorGroupList groups={shown} />
      </div>
    );
  }

  const orgMembers = await getOrgMembersAll(orgId).catch(() => []);
  const tree = buildGroupTree(shown);
  const options = flattenGroupOptions(buildGroupTree(allGroups));

  return (
    <div className="page-container">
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
      {archived.length > 0 && (
        <p className="mb-4 text-sm">
          <Link className="font-medium text-primary underline-offset-4 hover:underline" href={showArchived ? ROUTES.GROUPS : `${ROUTES.GROUPS}?filter=${ARCHIVED}`}>
            {showArchived ? `Back to active ${t.classPlural.toLowerCase()}` : `Show ${archived.length} archived`}
          </Link>
        </p>
      )}
      <section>
        {showArchived ? (
          <ArchivedGroupList groups={archived} />
        ) : allGroups.length === 0 ? (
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
    </div>
  );
}
