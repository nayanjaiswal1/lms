import { BarChart3 } from "lucide-react";
import { GroupProgressTable } from "@/components/groups/group-progress-table";
import { ClassHealthWidgets } from "@/components/groups/class-health-widgets";
import { getGroupAnalytics } from "@/lib/server/groups";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { resolveTerminology } from "@/lib/terminology";
import type { GroupAnalytics } from "@/lib/server/groups";

interface Props {
  params: Promise<{ groupId: string }>;
}

const EMPTY_ANALYTICS: GroupAnalytics = {
  health: { total_students: 0, on_track_pct: 0, needs_support_pct: 0, not_engaged_pct: 0 },
  roster: [],
  chapter_mastery: [],
  chapter_hint_ranking: [],
  blockers: { buckets: [], estimated: true },
  engagement: [],
};

export default async function GroupProgressPage({ params }: Props) {
  const { groupId: id } = await params;
  const [analytics, orgType] = await Promise.all([
    getGroupAnalytics(id).catch(() => EMPTY_ANALYTICS),
    getCurrentOrgType(),
  ]);
  const t = resolveTerminology(orgType);

  return (
    <section className="flex flex-col gap-6">
      <div className="flex items-center gap-2">
        <BarChart3 aria-hidden className="h-5 w-5 text-muted-foreground" />
        <h2 className="section-title">{t.class_} Health</h2>
      </div>
      <ClassHealthWidgets health={analytics.health} t={t} />
      <GroupProgressTable progress={analytics.roster} t={t} />
    </section>
  );
}
