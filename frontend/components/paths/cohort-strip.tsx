import { Users } from "lucide-react";
import type { PathCohort } from "@/lib/server/paths";

export function CohortStrip({ cohort }: { cohort: PathCohort }) {
  const latest = cohort.days[0];
  if (!latest) return null;
  return (
    <p className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
      <Users aria-hidden className="size-4 shrink-0" />
      <span>
        {cohort.people} people started with you. About {latest.finished_pct}% finished day {latest.day}.
      </span>
    </p>
  );
}
