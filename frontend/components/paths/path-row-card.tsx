import Link from "next/link";
import type { ReactNode } from "react";
import { ListChecks, Map as MapIcon } from "lucide-react";
import ROUTES from "@/lib/routes";
import type { LearningPath } from "@/lib/server/paths";

interface PathRowCardProps {
  path: LearningPath;
  /** Items done: shows `done/total` and `% complete`; omit for a viewer with no progress (public, undiscovered). */
  solvedCount?: number;
  /** Call to action on the right (button); the card itself links to the path. */
  children?: ReactNode;
  /** Overflow menu, bottom right. */
  menu?: ReactNode;
}

// The one path card, for members and anonymous visitors: cover tile left, stats + CTA right,
// chips along the bottom. The title link is stretched over the whole card.
export function PathRowCard({ path, solvedCount, children, menu }: PathRowCardProps) {
  const isRoadmap = path.kind === "roadmap";
  const KindIcon = isRoadmap ? MapIcon : ListChecks;
  const unit = isRoadmap ? "modules" : "questions";
  const tracked = solvedCount !== undefined;
  const pct = tracked && path.item_count > 0 ? Math.round((solvedCount / path.item_count) * 100) : 0;
  const summary = path.goal_description ?? path.description;

  return (
    <li className="card-interactive relative flex flex-col gap-4 p-4">
      <div className="flex items-start gap-4">
        <div className="flex aspect-[3/4] w-20 shrink-0 items-center justify-center rounded-md bg-gradient-to-br from-primary/20 to-muted">
          <KindIcon aria-hidden className="h-8 w-8 text-primary/60" />
        </div>

        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <h3 className="truncate text-base font-semibold">
            <Link className="after:absolute after:inset-0 after:content-['']" href={ROUTES.learningPath(path.slug)}>
              {path.name}
            </Link>
          </h3>
          <p className="flex items-center gap-1.5 font-mono text-xs text-muted-foreground">
            <KindIcon aria-hidden className="h-3.5 w-3.5" />
            {tracked ? `${solvedCount}/${path.item_count}` : path.item_count} {unit}
          </p>
          {summary && <p className="line-clamp-1 text-sm text-muted-foreground">{summary}</p>}
        </div>

        {children && <div className="relative z-10 flex shrink-0 gap-2">{children}</div>}
      </div>

      <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
        {path.category && <span className="rounded-full bg-muted px-2 py-0.5">{path.category}</span>}
        {path.target_role && <span className="rounded-full bg-muted px-2 py-0.5">{path.target_role}</span>}
        {path.skill_level && <span className="rounded-full bg-muted px-2 py-0.5 capitalize">{path.skill_level}</span>}
        {isRoadmap && path.status && path.status !== "active" && (
          <span className="rounded-full border px-2 py-0.5 capitalize">{path.status}</span>
        )}
        {isRoadmap && path.is_behind && path.status === "active" && (
          <span className="rounded-full border px-2 py-0.5">behind plan</span>
        )}
        {tracked && <span className="rounded-full bg-muted px-2 py-0.5">{pct}% complete</span>}
        {menu && <div className="relative z-10 ml-auto">{menu}</div>}
      </div>
    </li>
  );
}
