import type { ReactNode } from "react";
import { Badge } from "@/components/ui/badge";
import type { LearningPath } from "@/lib/server/paths";

/** One public roadmap in a Discover gallery; `children` is the call to action (view link or fork button). */
export function RoadmapGalleryCard({ roadmap, children }: { roadmap: LearningPath; children: ReactNode }) {
  return (
    <li className="card-base flex flex-col gap-3 p-6">
      <div className="flex flex-col gap-1.5">
        <span className="font-medium">{roadmap.name}</span>
        <p className="line-clamp-2 text-sm text-muted-foreground">{roadmap.goal_description}</p>
      </div>
      <div className="flex flex-wrap gap-2">
        {roadmap.target_role && <Badge variant="outline">{roadmap.target_role}</Badge>}
        {roadmap.skill_level && <Badge variant="outline">{roadmap.skill_level}</Badge>}
        <Badge variant="outline">{roadmap.item_count} modules</Badge>
      </div>
      <div className="flex flex-wrap gap-2">{children}</div>
    </li>
  );
}
