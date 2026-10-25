import Link from "next/link";
import type { ReactNode } from "react";

import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

// One route per tab (/workspaces/cohorts/<id>, …/checkpoints, …/originality, …/insights) so a shared link or a
// refresh lands on the same section. Only the active tab's content is rendered.
const TAB_VALUES = ["teams", "checkpoints", "originality", "insights"] as const;
export type AssignmentTab = (typeof TAB_VALUES)[number];

export function isAssignmentTab(value: string | undefined): value is AssignmentTab {
  return TAB_VALUES.includes(value as AssignmentTab);
}

interface AssignmentTabsProps {
  active: AssignmentTab;
  cohortId: string;
  teamCount: number;
  checkpointCount: number;
  teamsTab: ReactNode;
  checkpointsTab: ReactNode;
  originalityTab: ReactNode;
  insightsTab: ReactNode;
}

export function AssignmentTabs({ active, cohortId, teamCount, checkpointCount, teamsTab, checkpointsTab, originalityTab, insightsTab }: AssignmentTabsProps) {
  const tabs: { value: AssignmentTab; label: string; content: ReactNode }[] = [
    { value: "teams", label: `Teams (${teamCount})`, content: teamsTab },
    { value: "checkpoints", label: `Checkpoints (${checkpointCount})`, content: checkpointsTab },
    { value: "originality", label: "Originality", content: originalityTab },
    { value: "insights", label: "Leaderboard & burndown", content: insightsTab },
  ];

  return (
    <div className="mt-8">
      <nav aria-label="Cohort sections" className="inline-flex flex-wrap rounded-lg bg-muted p-1">
        {tabs.map((t) => (
          <Link
            aria-current={t.value === active ? "page" : undefined}
            className={cn(
              "rounded-md px-3 py-1.5 text-sm font-medium transition-colors duration-fast ease-smooth",
              t.value === active ? "bg-background text-foreground shadow-raised" : "text-muted-foreground hover:text-foreground",
            )}
            href={ROUTES.workspaceCohortTab(cohortId, t.value)}
            key={t.value}
          >
            {t.label}
          </Link>
        ))}
      </nav>
      <div className="mt-6">{tabs.find((t) => t.value === active)?.content}</div>
    </div>
  );
}
