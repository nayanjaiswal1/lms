import { notFound, redirect } from "next/navigation";
import { Badge } from "@/components/ui/badge";
import { GroupAvatar } from "@/components/groups/group-avatar";
import { GroupBreadcrumb, type GroupTrailItem } from "@/app/(app)/groups/[groupId]/group-breadcrumb";
import { GroupNameProvider } from "@/app/(app)/groups/[groupId]/group-name-context";
import { GroupTabs } from "@/app/(app)/groups/[groupId]/group-tabs";
import { ScheduleGroupSession } from "@/app/(app)/groups/[groupId]/schedule-group-session";
import { getGroup, getGroups, type Group } from "@/lib/server/groups";
import { getCurrentOrgId } from "@/lib/server/claims";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { groupTabs } from "@/lib/groups/group-tabs";
import { resolveTerminology } from "@/lib/terminology";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ groupId: string }>;
  children: React.ReactNode;
}

export async function generateMetadata({ params }: Props) {
  const { groupId } = await params;
  const group = await getGroup(groupId).catch(() => null);
  return { title: group ? group.name : "Group" };
}

// Root-to-leaf chain built from the flat list, which carries the viewer's
// ancestors even when they hold no access to them.
function parentChain(all: Group[], leaf: Group): GroupTrailItem[] {
  const byId = new Map(all.map((g) => [g.id, g]));
  const chain: GroupTrailItem[] = [];
  const seen = new Set<string>();
  for (let g: Group | undefined = leaf; g && !seen.has(g.id); g = g.parent_id ? byId.get(g.parent_id) : undefined) {
    seen.add(g.id);
    chain.unshift({ id: g.id, name: g.name, levelLabel: g.level_label });
  }
  return chain;
}

export default async function GroupLayout({ params, children }: Props) {
  const { groupId } = await params;
  const [orgId, orgType, permissions, { orgFeatures }, allGroups] = await Promise.all([
    getCurrentOrgId(),
    getCurrentOrgType(),
    getMyPermissions(),
    getFeatureConfig(),
    getGroups().catch(() => []),
  ]);

  if (!orgId) redirect(ROUTES.ORG_SELECT);

  const group = await getGroup(groupId).catch(() => null);
  if (!group) notFound();

  const t = resolveTerminology(orgType);
  const testsLabel = `${t.class_} Tests`;
  const tabs = groupTabs(new Set(permissions), orgFeatures, group.access);
  const trail = parentChain(allGroups, group);

  return (
    <main className="page-container">
      <GroupBreadcrumb rootLabel={t.classPlural} testsLabel={testsLabel} trail={trail} />
      <div className="page-header">
        <div className="flex items-center gap-3">
          <GroupAvatar groupId={group.id} imageUrl={group.image_url} name={group.name} size="md" />
          <div className="flex flex-col gap-2">
            <div className="flex items-center gap-2">
              <h1 className="page-title">{group.name}</h1>
              <Badge variant={group.status === "active" ? "default" : "secondary"}>
                {group.status}
              </Badge>
              {group.level_label && <Badge variant="outline">{group.level_label}</Badge>}
            </div>
            {group.description && (
              <p className="text-sm text-muted-foreground">{group.description}</p>
            )}
            {(group.starts_at || group.ends_at) && (
              <p className="text-xs text-muted-foreground">
                {group.starts_at && new Date(group.starts_at).toLocaleDateString()}
                {group.ends_at && ` – ${new Date(group.ends_at).toLocaleDateString()}`}
              </p>
            )}
          </div>
        </div>
        <ScheduleGroupSession groupId={groupId} />
      </div>

      <GroupTabs groupId={groupId} tabs={tabs} testsLabel={testsLabel} />

      <GroupNameProvider name={group.name}>
        <div>{children}</div>
      </GroupNameProvider>
    </main>
  );
}
