import Link from "next/link";
import { Users } from "lucide-react";
import type { CSSProperties } from "react";

import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { DashboardEmptyState } from "../empty-state";
import { DashboardSectionHeader } from "../section-header";
import { loadGroupPulse, loadMentorGroups } from "./mentor-data";
import type { GroupPulse, MentorGroup } from "./mentor-data";

const STUCK_LIMIT = 5;

const SEGMENTS = [
  { key: "on_track_pct", label: "On track", className: "bg-success" },
  { key: "needs_support_pct", label: "Needs support", className: "bg-warning" },
  { key: "not_engaged_pct", label: "Not engaged", className: "bg-destructive" },
] as const;

function HealthBar({ pulse }: { pulse: GroupPulse }) {
  const { health } = pulse.analytics;
  const summary = SEGMENTS.map((s) => `${Math.round(health[s.key])}% ${s.label.toLowerCase()}`).join(", ");
  return (
    <div className="flex h-2 w-full overflow-hidden rounded-full bg-muted">
      <span className="sr-only">{summary}</span>
      {SEGMENTS.map((s) => (
        <span
          className={cn(s.className, "h-full")}
          key={s.key}
          // eslint-disable-next-line no-restricted-syntax -- segment width is data-proportional, computed per render
          style={{ width: `${health[s.key]}%` }}
        />
      ))}
    </div>
  );
}

function GroupRow({ group, pulse }: { group: MentorGroup; pulse?: GroupPulse }) {
  const onTrack = pulse ? Math.round(pulse.analytics.health.on_track_pct) : null;
  return (
    <li>
      <Link className="flex flex-col gap-2 rounded-lg p-3 transition-colors duration-fast ease-smooth hover:bg-accent" href={ROUTES.group(group.id)}>
        <span className="flex min-w-0 items-baseline justify-between gap-3">
          <span className="truncate font-medium">{group.name}</span>
          <span className="shrink-0 text-xs tabular-nums text-muted-foreground">
            {group.member_count} {group.member_count === 1 ? "student" : "students"}
          </span>
        </span>
        {pulse && pulse.analytics.health.total_students > 0 ? (
          <>
            <HealthBar pulse={pulse} />
            <span className="text-xs text-muted-foreground">{onTrack}% on track</span>
          </>
        ) : (
          <span className="text-xs text-muted-foreground">{group.status === "active" ? "No progress yet" : group.status}</span>
        )}
      </Link>
    </li>
  );
}

// Right rail: one health bar per group, then the chapters that cost students the most hints.
export async function MentorPulse({ canList, canResults }: { canList: boolean; canResults: boolean }) {
  const [groups, pulse] = await Promise.all([loadMentorGroups(canList), loadGroupPulse(canList, canResults)]);
  const byId = new Map(pulse.map((p) => [p.group.id, p]));
  const stuck = pulse
    .flatMap(({ group, analytics }) => analytics.chapter_hint_ranking.map((c) => ({ ...c, group })))
    .filter((c) => c.avg_hints > 0)
    .sort((a, b) => b.avg_hints - a.avg_hints)
    .slice(0, STUCK_LIMIT);
  const maxHints = stuck[0]?.avg_hints ?? 1;

  return (
    <>
      <section aria-labelledby="mentor-pulse">
        <DashboardSectionHeader id="mentor-pulse" link={{ href: ROUTES.GROUPS, label: "All groups" }} title="Group pulse" />
        {groups.length === 0 ? (
          <DashboardEmptyState icon={Users} message="No groups yet. An admin assigns you as a group's mentor." />
        ) : (
          <div className="card-base flex flex-col gap-3 p-2">
            <ul className="flex flex-col">
              {groups.map((b) => (
                <GroupRow group={b} key={b.id} pulse={byId.get(b.id)} />
              ))}
            </ul>
            {pulse.length > 0 && (
              <ul aria-label="Legend" className="flex flex-wrap gap-x-4 gap-y-1 border-t border-border px-3 pb-1 pt-3 text-xs text-muted-foreground">
                {SEGMENTS.map((s) => (
                  <li className="flex items-center gap-1.5" key={s.key}>
                    <span aria-hidden className={cn("h-2 w-2 rounded-full", s.className)} />
                    {s.label}
                  </li>
                ))}
              </ul>
            )}
          </div>
        )}
      </section>
      {stuck.length > 0 && (
        <section aria-labelledby="mentor-stuck">
          <DashboardSectionHeader id="mentor-stuck" title="Where students get stuck" />
          <ol className="card-base flex flex-col gap-4 p-5">
            {stuck.map((c) => (
              <li key={`${c.group.id}-${c.section_id}`}>
                <Link className="group flex flex-col gap-1.5" href={ROUTES.groupTab(c.group.id, "analytics")}>
                  <span className="flex min-w-0 items-baseline justify-between gap-3 text-sm">
                    <span className="truncate font-medium group-hover:underline">{c.section_title}</span>
                    <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{c.avg_hints.toFixed(1)} hints</span>
                  </span>
                  <span className="progress-track block h-1.5">
                    <span className="progress-fill block" style={{ "--progress": `${(c.avg_hints / maxHints) * 100}%` } as CSSProperties} />
                  </span>
                  <span className="truncate text-xs text-muted-foreground">
                    {c.group.name} · {c.student_count} {c.student_count === 1 ? "student" : "students"}
                  </span>
                </Link>
              </li>
            ))}
          </ol>
          <p className="mt-2 text-xs text-muted-foreground">Average hints used per student. Worth a recap in your next session.</p>
        </section>
      )}
    </>
  );
}
