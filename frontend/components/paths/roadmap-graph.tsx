"use client";

import { useMemo } from "react";
import { MilestoneBoxNode, ModuleBoxNode, PhaseBoxNode } from "@/components/paths/roadmap-graph-nodes";
import { buildRoadmapLayout } from "@/lib/paths/roadmap-graph-layout";
import type { RoadmapPhase } from "@/lib/paths/roadmap-tree";

interface RoadmapGraphProps {
  phases: RoadmapPhase[];
}

export function RoadmapGraph({ phases }: RoadmapGraphProps) {
  const layout = useMemo(() => buildRoadmapLayout(phases), [phases]);

  return (
    <div className="h-[650px] w-full overflow-auto rounded-lg border border-border bg-muted/20">
      <svg height={layout.height} width={layout.width}>
        {layout.connectors.map((connector) => (
          <path
            className="fill-none stroke-border"
            d={connector.path}
            key={connector.id}
            strokeDasharray="4 4"
            strokeWidth={2}
          />
        ))}
        {layout.phases.map((phaseBox) => (
          <g key={phaseBox.phase.key}>
            <PhaseBoxNode box={phaseBox} />
            {phaseBox.milestones.map((milestoneBox) => (
              <g key={milestoneBox.milestone.key}>
                <MilestoneBoxNode box={milestoneBox} />
                {milestoneBox.modules.map((moduleBox) => (
                  <ModuleBoxNode box={moduleBox} key={moduleBox.module.id} />
                ))}
              </g>
            ))}
          </g>
        ))}
      </svg>
    </div>
  );
}
