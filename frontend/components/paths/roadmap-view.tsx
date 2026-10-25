"use client";

import { useMemo } from "react";
import { List, Map as MapIcon } from "lucide-react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { ReplanBanner } from "@/components/paths/replan-banner";
import { RoadmapGraph } from "@/components/paths/roadmap-graph";
import { RoadmapTree } from "@/components/paths/roadmap-tree";
import { useOptimisticItems } from "@/components/paths/progress-sync-context";
import { buildRoadmapTree } from "@/lib/paths/roadmap-tree";
import type { LearningPath, PathItem } from "@/lib/server/paths";

const VIEWS = ["list", "map"] as const;
const VIEW_OPTIONS = [
  { value: "list", label: "List", icon: List },
  { value: "map", label: "Map", icon: MapIcon },
] as const;

interface RoadmapViewProps {
  path: LearningPath;
  items: PathItem[];
}

/** The owner's interactive roadmap: pace banner, progress, and the tree or graph over the optimistic item state. */
export function RoadmapView({ path, items }: RoadmapViewProps) {
  const [view, setView] = useQueryState("view", parseAsStringLiteral(VIEWS).withDefault("list"));
  const live = useOptimisticItems(items);
  const phases = useMemo(() => buildRoadmapTree(live, path.group_meta), [live, path.group_meta]);
  const done = live.filter((i) => i.status === "done").length;
  const pct = live.length > 0 ? Math.round((done / live.length) * 100) : 0;
  const activeIndex = VIEW_OPTIONS.findIndex((o) => o.value === view);

  return (
    <div className="flex flex-col gap-4">
      {path.is_behind && path.status === "active" && <ReplanBanner path={path} />}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex items-center gap-2">
          <div className="progress-track w-40">
            <div className="progress-fill" style={{ "--progress": `${pct}%` } as React.CSSProperties} />
          </div>
          <span className="text-sm text-muted-foreground">
            {done}/{live.length} modules done
          </span>
        </div>
        <div aria-label="View" className="segmented" role="group">
          <span aria-hidden className="segmented-pill" style={{ "--i": activeIndex } as React.CSSProperties} />
          {VIEW_OPTIONS.map(({ value, label, icon: Icon }) => (
            <button
              aria-label={`${label} view`}
              aria-pressed={value === view}
              className="segmented-item"
              key={value}
              title={`${label} view`}
              type="button"
              onClick={() => setView(value)}
            >
              <Icon aria-hidden className="h-4 w-4" />
            </button>
          ))}
        </div>
      </div>
      {view === "map" ? <RoadmapGraph phases={phases} /> : <RoadmapTree phases={phases} />}
    </div>
  );
}
