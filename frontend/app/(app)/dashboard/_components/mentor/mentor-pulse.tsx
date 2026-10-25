import Link from "next/link";
import { Users } from "lucide-react";
import type { CSSProperties } from "react";

import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import { DashboardEmptyState } from "../empty-state";
import { DashboardSectionHeader } from "../section-header";
import { loadBatchPulse, loadMentorBatches } from "./mentor-data";
import type { BatchPulse, MentorBatch } from "./mentor-data";

const STUCK_LIMIT = 5;

const SEGMENTS = [
  { key: "on_track_pct", label: "On track", className: "bg-success" },
  { key: "needs_support_pct", label: "Needs support", className: "bg-warning" },
  { key: "not_engaged_pct", label: "Not engaged", className: "bg-destructive" },
] as const;

function HealthBar({ pulse }: { pulse: BatchPulse }) {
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

function BatchRow({ batch, pulse }: { batch: MentorBatch; pulse?: BatchPulse }) {
  const onTrack = pulse ? Math.round(pulse.analytics.health.on_track_pct) : null;
  return (
    <li>
      <Link className="flex flex-col gap-2 rounded-lg p-3 transition-colors duration-fast ease-smooth hover:bg-accent" href={ROUTES.batch(batch.id)}>
        <span className="flex min-w-0 items-baseline justify-between gap-3">
          <span className="truncate font-medium">{batch.name}</span>
          <span className="shrink-0 text-xs tabular-nums text-muted-foreground">
            {batch.member_count} {batch.member_count === 1 ? "student" : "students"}
          </span>
        </span>
        {pulse && pulse.analytics.health.total_students > 0 ? (
          <>
            <HealthBar pulse={pulse} />
            <span className="text-xs text-muted-foreground">{onTrack}% on track</span>
          </>
        ) : (
          <span className="text-xs text-muted-foreground">{batch.status === "active" ? "No progress yet" : batch.status}</span>
        )}
      </Link>
    </li>
  );
}

// Right rail: one health bar per batch, then the chapters that cost students the most hints.
export async function MentorPulse({ canList, canResults }: { canList: boolean; canResults: boolean }) {
  const [batches, pulse] = await Promise.all([loadMentorBatches(canList), loadBatchPulse(canList, canResults)]);
  const byId = new Map(pulse.map((p) => [p.batch.id, p]));
  const stuck = pulse
    .flatMap(({ batch, analytics }) => analytics.chapter_hint_ranking.map((c) => ({ ...c, batch })))
    .filter((c) => c.avg_hints > 0)
    .sort((a, b) => b.avg_hints - a.avg_hints)
    .slice(0, STUCK_LIMIT);
  const maxHints = stuck[0]?.avg_hints ?? 1;

  return (
    <>
      <section aria-labelledby="mentor-pulse">
        <DashboardSectionHeader id="mentor-pulse" link={{ href: ROUTES.COHORT_GROUPS, label: "All batches" }} title="Batch pulse" />
        {batches.length === 0 ? (
          <DashboardEmptyState icon={Users} message="No batches yet. An admin assigns you as a batch's mentor." />
        ) : (
          <div className="card-base flex flex-col gap-3 p-2">
            <ul className="flex flex-col">
              {batches.map((b) => (
                <BatchRow batch={b} key={b.id} pulse={byId.get(b.id)} />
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
              <li key={`${c.batch.id}-${c.section_id}`}>
                <Link className="group flex flex-col gap-1.5" href={ROUTES.batchAnalytics(c.batch.id)}>
                  <span className="flex min-w-0 items-baseline justify-between gap-3 text-sm">
                    <span className="truncate font-medium group-hover:underline">{c.section_title}</span>
                    <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{c.avg_hints.toFixed(1)} hints</span>
                  </span>
                  <span className="progress-track block h-1.5">
                    <span className="progress-fill block" style={{ "--progress": `${(c.avg_hints / maxHints) * 100}%` } as CSSProperties} />
                  </span>
                  <span className="truncate text-xs text-muted-foreground">
                    {c.batch.name} · {c.student_count} {c.student_count === 1 ? "student" : "students"}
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
