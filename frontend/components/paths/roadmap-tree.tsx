import { RoadmapModuleRow } from "@/components/paths/roadmap-module-row";
import type { RoadmapPhase } from "@/lib/paths/roadmap-tree";

export function RoadmapTree({ phases, readOnly, guest }: { phases: RoadmapPhase[]; readOnly?: boolean; guest?: boolean }) {
  return (
    <ol aria-label="Roadmap phases" className="flex flex-col gap-8">
      {phases.map((phase, phaseIdx) => (
        <li key={phase.key}>
          <div className="mb-3 flex items-baseline gap-2">
            <span className="ai-badge">Phase {phaseIdx + 1}</span>
            <h2 className="section-title">{phase.title}</h2>
            {phase.estimatedWeeks ? <span className="text-sm text-muted-foreground">~{phase.estimatedWeeks}w</span> : null}
          </div>
          {phase.description && <p className="mb-4 text-muted-foreground">{phase.description}</p>}

          <ol aria-label={`${phase.title} milestones`} className="flex flex-col gap-5 border-l border-border pl-5">
            {phase.milestones.map((milestone) => (
              <li key={milestone.key}>
                {milestone.title && (
                  <div className="mb-2 flex items-baseline gap-2">
                    <h3 className="font-semibold">{milestone.title}</h3>
                    {milestone.estimatedHours ? (
                      <span className="text-xs text-muted-foreground">~{milestone.estimatedHours}h</span>
                    ) : null}
                  </div>
                )}
                {milestone.description && <p className="mb-2 text-sm text-muted-foreground">{milestone.description}</p>}
                <ul aria-label={`${milestone.title || phase.title} modules`} className="flex flex-col gap-2">
                  {milestone.items.map((mod) => (
                    <RoadmapModuleRow key={mod.id} mod={mod} readOnly={readOnly} guest={guest} />
                  ))}
                </ul>
              </li>
            ))}
          </ol>
        </li>
      ))}
    </ol>
  );
}
