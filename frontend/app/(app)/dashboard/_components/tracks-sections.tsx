import Link from "next/link";
import type { CSSProperties } from "react";
import { ListChecks, Map } from "lucide-react";
import { AccessGate } from "@/components/shared/access-gate";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";
import { listRoadmaps } from "@/lib/server/roadmap";
import { getUserSheets } from "@/lib/server/sheets";
import { DashboardEmptyState } from "./empty-state";
import { DashboardSectionHeader } from "./section-header";

const MAX_ROWS = 3;

const hasAny = (held: string[], needed: readonly string[]) => needed.some((c) => held.includes(c));

function TrackRow({ href, title, meta, pct }: { href: string; title: string; meta: string; pct: number }) {
  return (
    <li className="card-interactive relative flex flex-col gap-2 p-4">
      <Link
        className="truncate text-sm font-semibold text-foreground no-underline after:absolute after:inset-0 after:content-['']"
        href={href}
      >
        {title}
      </Link>
      <div className="flex items-center gap-3">
        <div
          aria-label={`${pct}% complete`}
          aria-valuemax={100}
          aria-valuemin={0}
          aria-valuenow={pct}
          className="progress-track flex-1"
          role="progressbar"
        >
          <div className="progress-fill" style={{ "--progress": `${pct}%` } as CSSProperties} />
        </div>
        <span className="w-10 text-right text-xs font-semibold tabular-nums text-foreground">{pct}%</span>
      </div>
      <p className="text-xs text-muted-foreground">{meta}</p>
    </li>
  );
}

// Roadmaps still in progress; a failed or archived one is not "running".
export async function RoadmapSection() {
  if (!hasAny(await getMyPermissions(), ACCESS.PRACTICE)) return null;
  const running = (await listRoadmaps().catch(() => [])).filter((r) => r.status === "active").slice(0, MAX_ROWS);

  return (
    <section>
      <DashboardSectionHeader link={{ href: ROUTES.ROADMAP, label: "All roadmaps" }} title="Running roadmap" />
      {running.length === 0 ? (
        <DashboardEmptyState
          action={{ href: ROUTES.ROADMAP_NEW, label: "Create roadmap" }}
          icon={Map}
          message="No roadmap in progress."
        />
      ) : (
        <ul className="grid gap-3 sm:grid-cols-2">
          {running.map((r) => (
            <TrackRow
              href={ROUTES.roadmap(r.id)}
              key={r.id}
              meta={`${r.completed_count}/${r.module_count} modules${r.is_behind ? " · behind plan" : ""}`}
              pct={Math.round(r.progress_pct)}
              title={r.title}
            />
          ))}
        </ul>
      )}
    </section>
  );
}

export async function SheetsSection() {
  if (!hasAny(await getMyPermissions(), [PERMISSIONS.CONTENT.SHEETS])) return null;
  const sheets = (await getUserSheets().catch(() => [])).slice(0, MAX_ROWS);

  return (
    <AccessGate feature={FEATURES.SHEET_TRACKER} mode="hide">
      <section>
        <DashboardSectionHeader link={{ href: ROUTES.SHEETS, label: "All sheets" }} title="Sheets" />
        {sheets.length === 0 ? (
          <DashboardEmptyState
            action={{ href: ROUTES.SHEETS, label: "Browse sheets" }}
            icon={ListChecks}
            message="You haven't started a sheet yet."
          />
        ) : (
          <ul className="grid gap-3 sm:grid-cols-2">
            {sheets.map((s) => (
              <TrackRow
                href={ROUTES.sheet(s.slug)}
                key={s.id}
                meta={`${s.solved_count}/${s.item_count} solved`}
                pct={s.item_count ? Math.round((s.solved_count / s.item_count) * 100) : 0}
                title={s.name}
              />
            ))}
          </ul>
        )}
      </section>
    </AccessGate>
  );
}
