import Link from "next/link";
import type { CSSProperties } from "react";
import { ArrowRight } from "lucide-react";
import { resourceHref } from "@/components/roadmap/module-row";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyPermissions } from "@/lib/server/permissions";
import { getRoadmap, listRoadmaps } from "@/lib/server/roadmap";
import type { Roadmap } from "@/lib/server/roadmap";
import { getSheetItems, getUserSheets } from "@/lib/server/sheets";
import type { UserSheetSummary } from "@/lib/server/sheets";
import { DashboardSectionHeader } from "./section-header";

const MAX_ROWS = 3;

interface TrackRow {
  key: string;
  kind: "Roadmap" | "Sheet";
  title: string;
  /** What to do next, so the learner can jump straight in. */
  next: string | null;
  meta: string;
  pct: number;
  /** Page for the whole track. */
  href: string;
  /** The next step itself; falls back to the track page. */
  continueHref: string;
}

const hasAny = (held: string[], needed: readonly string[]) => needed.some((c) => held.includes(c));

async function roadmapRow(r: Roadmap): Promise<TrackRow> {
  const detail = await getRoadmap(r.id).catch(() => null);
  let next: string | null = null;
  let continueHref: string = ROUTES.roadmap(r.id);
  for (const phase of detail?.phases ?? []) {
    for (const milestone of phase.milestones) {
      const mod = milestone.modules.find((m) => !m.completed_at);
      if (mod) {
        next = `${milestone.title}: ${mod.title}${mod.estimated_minutes ? ` · ${mod.estimated_minutes} min` : ""}`;
        continueHref = resourceHref(mod) ?? continueHref;
        break;
      }
    }
    if (next) break;
  }
  return {
    key: `r-${r.id}`,
    kind: "Roadmap",
    title: r.title,
    next,
    meta: `${r.completed_count}/${r.module_count} modules${r.is_behind ? " · behind plan" : ""}`,
    pct: Math.round(r.progress_pct),
    href: ROUTES.roadmap(r.id),
    continueHref,
  };
}

async function sheetRow(s: UserSheetSummary): Promise<TrackRow> {
  const items = await getSheetItems(s.slug).catch(() => null);
  const item = items?.items.find((i) => i.status !== "done");
  return {
    key: `s-${s.id}`,
    kind: "Sheet",
    title: s.name,
    next: item ? `${item.title}${item.difficulty ? ` · ${item.difficulty}` : ""}` : null,
    meta: `${s.solved_count}/${s.item_count} solved`,
    pct: Math.round((s.solved_count / s.item_count) * 100),
    href: ROUTES.sheet(s.slug),
    continueHref: item?.external_url ?? ROUTES.sheet(s.slug),
  };
}

function TrackItem({ row }: { row: TrackRow }) {
  const linkTarget = row.continueHref.startsWith("http") ? { target: "_blank", rel: "noopener noreferrer" } : {};
  return (
    <li className="flex items-center gap-3 py-3">
      <div className="min-w-0 flex-1">
        <p className="flex items-baseline gap-2">
          <span className="shrink-0 text-xs font-semibold uppercase tracking-wider text-muted-foreground">{row.kind}</span>
          <Link className="truncate text-sm font-medium text-foreground no-underline hover:underline" href={row.href}>
            {row.title}
          </Link>
        </p>
        {row.next && (
          <p className="truncate text-xs text-foreground/80">
            Next:{" "}
            <Link
              className="font-medium text-foreground underline-offset-2 hover:text-primary hover:underline"
              href={row.continueHref}
              {...linkTarget}
            >
              {row.next}
            </Link>
          </p>
        )}
        <p className="truncate text-xs text-muted-foreground">{row.meta}</p>
      </div>
      <div
        aria-label={`${row.pct}% complete`}
        aria-valuemax={100}
        aria-valuemin={0}
        aria-valuenow={row.pct}
        className="progress-track hidden w-20 sm:block"
        role="progressbar"
      >
        <div className="progress-fill" style={{ "--progress": `${row.pct}%` } as CSSProperties} />
      </div>
      <span className="w-10 text-right text-xs font-semibold tabular-nums text-foreground">{row.pct}%</span>
      <Link
        className="flex shrink-0 items-center gap-1 text-sm font-medium text-primary hover:underline"
        href={row.continueHref}
        {...linkTarget}
      >
        Continue <ArrowRight aria-hidden className="h-3.5 w-3.5" />
      </Link>
    </li>
  );
}

// One list of everything in progress (roadmaps and sheets) with the next step
// inline. Renders nothing when the learner has nothing running.
export async function ContinueSection() {
  const [perms, { orgFeatures, entitlements }] = await Promise.all([getMyPermissions(), getFeatureConfig()]);
  const sheetsEnabled = orgFeatures.includes(FEATURES.SHEET_TRACKER) && entitlements.includes(FEATURES.SHEET_TRACKER);
  const [roadmaps, sheets] = await Promise.all([
    hasAny(perms, ACCESS.PRACTICE) ? listRoadmaps().catch(() => []) : [],
    sheetsEnabled && hasAny(perms, [PERMISSIONS.CONTENT.SHEETS]) ? getUserSheets().catch(() => []) : [],
  ]);
  const rows = await Promise.all([
    ...roadmaps.filter((r) => r.status === "active").slice(0, MAX_ROWS).map(roadmapRow),
    ...sheets.filter((s) => s.solved_count < s.item_count).slice(0, MAX_ROWS).map(sheetRow),
  ]);
  if (rows.length === 0) return null;

  return (
    <section>
      <DashboardSectionHeader link={{ href: ROUTES.ROADMAP, label: "All roadmaps" }} title="Continue learning" />
      <ul className="divide-y divide-border">
        {rows.map((row) => (
          <TrackItem key={row.key} row={row} />
        ))}
      </ul>
    </section>
  );
}
