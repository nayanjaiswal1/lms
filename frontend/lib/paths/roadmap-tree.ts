import type { GroupMeta, PathItem } from "@/lib/server/paths";

export interface RoadmapMilestone {
  /** group_path joined with "/" (the key of LearningPath.group_meta). */
  key: string;
  /** Empty when the items sit directly under the phase. */
  title: string;
  description: string | null;
  estimatedHours: number | null;
  items: PathItem[];
}

export interface RoadmapPhase {
  key: string;
  title: string;
  description: string | null;
  estimatedWeeks: number | null;
  milestones: RoadmapMilestone[];
}

const UNGROUPED = "Other";

/**
 * Turns a roadmap's flat items (group_path = [phase, milestone]) into phase -> milestone -> module, in the order
 * items first appear by order_index. Items with no path land in one trailing "Other" phase.
 */
export function buildRoadmapTree(items: PathItem[], groupMeta: Record<string, GroupMeta> = {}): RoadmapPhase[] {
  const phases = new Map<string, RoadmapPhase>();
  const milestones = new Map<string, RoadmapMilestone>();

  for (const item of [...items].sort((a, b) => a.order_index - b.order_index)) {
    const [phaseTitle = UNGROUPED, milestoneTitle = ""] = item.group_path ?? [];
    let phase = phases.get(phaseTitle);
    if (!phase) {
      const meta = groupMeta[phaseTitle];
      phase = {
        key: phaseTitle,
        title: phaseTitle,
        description: meta?.description ?? null,
        estimatedWeeks: meta?.estimated_weeks ?? null,
        milestones: [],
      };
      phases.set(phaseTitle, phase);
    }
    const milestoneKey = milestoneTitle ? `${phaseTitle}/${milestoneTitle}` : phaseTitle;
    const mapKey = `${phaseTitle}\u0000${milestoneTitle}`;
    let milestone = milestones.get(mapKey);
    if (!milestone) {
      const meta = milestoneTitle ? groupMeta[milestoneKey] : undefined;
      milestone = {
        key: milestoneKey,
        title: milestoneTitle,
        description: meta?.description ?? null,
        estimatedHours: meta?.estimated_hours ?? null,
        items: [],
      };
      milestones.set(mapKey, milestone);
      phase.milestones.push(milestone);
    }
    milestone.items.push(item);
  }
  return [...phases.values()];
}

/** The first module not yet done, with the milestone it belongs to. */
export function nextModule(phases: RoadmapPhase[]): { milestone: RoadmapMilestone; item: PathItem } | null {
  for (const phase of phases) {
    for (const milestone of phase.milestones) {
      const item = milestone.items.find((i) => i.status !== "done");
      if (item) return { milestone, item };
    }
  }
  return null;
}
