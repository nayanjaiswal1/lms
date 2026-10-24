import Link from "next/link";
import type { CSSProperties } from "react";
import { AccessGate } from "@/components/shared/access-gate";
import { ACCESS, PERMISSIONS } from "@/lib/auth/permission-codes";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getMyPermissions } from "@/lib/server/permissions";
import { listRoadmaps } from "@/lib/server/roadmap";
import { getUserSheets } from "@/lib/server/sheets";
import { DashboardSectionHeader } from "./section-header";

const MAX_ROWS = 3;

const hasAny = (held: string[], needed: readonly string[]) => needed.some((c) => held.includes(c));

function TrackRow({ href, title, meta, pct }: { href: string; title: string; meta: string; pct: number }) {
  return (
    <li className="relative flex items-center gap-3 py-2.5">
      <div className="min-w-0 flex-1">
        <Link
          className="block truncate text-sm font-medium text-foreground no-underline after:absolute after:inset-0 after:content-['']"
          href={href}
        >
          {title}
        </Link>
        <p className="truncate text-xs text-muted-foreground">{meta}</p>
      </div>
      <div
        aria-label={`${pct}% complete`}
        aria-valuemax={100}
        aria-valuemin={0}
        aria-valuenow={pct}
        className="progress-track hidden w-24 sm:block"
        role="progressbar"
      >
        <div className="progress-fill" style={{ "--progress": `${pct}%` } as CSSProperties} />
      </div>
      <span className="w-10 text-right text-xs font-semibold tabular-nums text-foreground">{pct}%</span>
    </li>
  );
}

// Shown only when the learner actually has one running; nothing otherwise.
export async function RoadmapSection() {
  if (!hasAny(await getMyPermissions(), ACCESS.PRACTICE)) return null;
  const running = (await listRoadmaps().catch(() => [])).filter((r) => r.status === "active").slice(0, MAX_ROWS);
  if (running.length === 0) return null;

  return (
    <section>
      <DashboardSectionHeader link={{ href: ROUTES.ROADMAP, label: "All roadmaps" }} title="Running roadmap" />
      <ul className="divide-y divide-border">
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
    </section>
  );
}

export async function SheetsSection() {
  if (!hasAny(await getMyPermissions(), [PERMISSIONS.CONTENT.SHEETS])) return null;
  const sheets = (await getUserSheets().catch(() => [])).filter((s) => s.solved_count < s.item_count).slice(0, MAX_ROWS);
  if (sheets.length === 0) return null;

  return (
    <AccessGate feature={FEATURES.SHEET_TRACKER} mode="hide">
      <section>
        <DashboardSectionHeader link={{ href: ROUTES.SHEETS, label: "All sheets" }} title="Sheets" />
        <ul className="divide-y divide-border">
          {sheets.map((s) => (
            <TrackRow
              href={ROUTES.sheet(s.slug)}
              key={s.id}
              meta={`${s.solved_count}/${s.item_count} solved`}
              pct={Math.round((s.solved_count / s.item_count) * 100)}
              title={s.name}
            />
          ))}
        </ul>
      </section>
    </AccessGate>
  );
}
