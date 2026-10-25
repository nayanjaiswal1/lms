import Link from "next/link";
import type { ReactNode } from "react";
import { CalendarDays } from "lucide-react";
import { formatDuration } from "@/lib/paths/duration";
import { PathIcon } from "@/lib/paths/icons";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { LearningPath } from "@/lib/server/paths";

interface PathRowCardProps {
  path: LearningPath;
  /** Items done: shows `done/total` and `% complete`; omit for a viewer with no progress (public, undiscovered). */
  solvedCount?: number;
  /** Call to action, bottom right (button); the card itself links to the path. */
  children?: ReactNode;
  /** Overflow menu, top right. */
  menu?: ReactNode;
}

// The one path card, for members and anonymous visitors: cover tile left, stats + CTA right,
// chips along the bottom. The title link is stretched over the whole card.
export function PathRowCard({ path, solvedCount, children, menu }: PathRowCardProps) {
  const isRoadmap = path.kind === "roadmap";
  const unit = isRoadmap ? "modules" : "questions";
  const tracked = solvedCount !== undefined;
  const pct = tracked && path.item_count > 0 ? Math.round((solvedCount / path.item_count) * 100) : 0;
  const summary = path.goal_description ?? path.description;

  return (
    <li className="card-interactive relative flex flex-col gap-4 p-4">
      {menu && <div className="absolute right-2 top-2 z-10">{menu}</div>}
      <div className="flex items-start gap-4">
        <div className="flex aspect-[3/4] w-20 shrink-0 items-center justify-center rounded-md bg-gradient-to-br from-primary/20 to-muted">
          <PathIcon className="h-8 w-8 text-primary/60" kind={path.kind} name={path.icon} />
        </div>

        <div className="flex min-w-0 flex-1 flex-col gap-1">
          <h3 className={cn("truncate text-base font-semibold", menu && "pr-8")}>
            <Link className="after:absolute after:inset-0 after:content-['']" href={ROUTES.learningPath(path.slug)}>
              {path.name}
            </Link>
          </h3>
          <p className="flex items-center gap-1.5 font-mono text-xs text-muted-foreground">
            <PathIcon className="h-3.5 w-3.5" kind={path.kind} name={path.icon} />
            {tracked ? `${solvedCount}/${path.item_count}` : path.item_count} {unit}
            {path.duration_days ? (
              <>
                <span aria-hidden>·</span>
                <CalendarDays aria-hidden className="h-3.5 w-3.5" />
                {formatDuration(path.duration_days)}
              </>
            ) : null}
          </p>
          {summary && <p className="line-clamp-1 text-sm text-muted-foreground">{summary}</p>}
        </div>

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
        {children && <div className="relative z-10 ml-auto flex items-center gap-2">{children}</div>}
      </div>
    </li>
  );
}
