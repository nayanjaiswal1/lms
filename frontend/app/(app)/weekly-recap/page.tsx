import type { Metadata } from "next";
import Link from "next/link";
import { CalendarRange, ChevronLeft, ChevronRight } from "lucide-react";

import { PageHeader } from "@/components/shared/page-header";
import { Button } from "@/components/ui/button";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import ROUTES from "@/lib/routes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getWeeklyRecap, type RecapStat } from "@/lib/server/weekly-recap";

export const metadata: Metadata = { title: "Weekly recap" };

const CADENCE_UNIT = { daily: "day", weekly: "week", monthly: "month" } as const;

const formatDay = (iso: string) => new Date(iso).toLocaleDateString(undefined, { month: "short", day: "numeric", timeZone: "UTC" });

const weekHref = (week: string) => `${ROUTES.WEEKLY_RECAP}?week=${week}`;

/** Mirrors the email wording (weeklyrecap.Change on the backend). */
function change({ count, previous }: RecapStat) {
  if (previous === 0) return "none last week";
  const d = count - previous;
  return d === 0 ? "same as last week" : `${d > 0 ? "+" : ""}${d} vs last week`;
}

export default async function WeeklyRecapPage({ searchParams }: { searchParams: Promise<{ week?: string }> }) {
  await requireAnyPermission([PERMISSIONS.CONTENT.SRS]);
  const recap = await getWeeklyRecap((await searchParams).week);
  const empty = recap.stats.length === 0 && recap.streaks.length === 0 && recap.paths.length === 0;

  return (
    <main className="page-container-sm">
      <PageHeader
        description={`${formatDay(recap.start)} to ${formatDay(recap.end)}, compared with the week before.`}
        icon={<CalendarRange aria-hidden className="size-6 text-primary" />}
        title="Weekly recap"
      >
        <div className="flex items-center gap-2">
          <Button asChild size="icon" variant="outline">
            <Link aria-label="Previous week" href={weekHref(recap.prev_week)}>
              <ChevronLeft aria-hidden className="size-4" />
            </Link>
          </Button>
          {recap.next_week ? (
            <Button asChild size="icon" variant="outline">
              <Link aria-label="Next week" href={weekHref(recap.next_week)}>
                <ChevronRight aria-hidden className="size-4" />
              </Link>
            </Button>
          ) : (
            <Button aria-label="Next week" disabled size="icon" variant="outline">
              <ChevronRight aria-hidden className="size-4" />
            </Button>
          )}
        </div>
      </PageHeader>

      {empty && <p className="empty-state text-muted-foreground">Nothing recorded this week.</p>}

      {recap.stats.length > 0 && (
        <ul className="grid-stats">
          {recap.stats.map((s) => (
            <li className="card-base flex flex-col gap-1 p-4" key={s.kind}>
              <span className="text-2xl font-semibold">{s.count}</span>
              <span className="text-sm">{s.label}</span>
              <span className="text-xs text-muted-foreground">{change(s)}</span>
            </li>
          ))}
        </ul>
      )}

      {recap.paths.map((p) => (
        <section className="card-base flex flex-col gap-2 p-5" key={p.path_title}>
          <h2 className="subsection-title">{p.path_title}</h2>
          <p className="text-sm text-muted-foreground">Studied on {p.days_active} of the last 7 days.</p>
          <ul className="flex flex-col gap-1 text-sm">
            {p.notes.map((n) => (
              <li key={n.title}>
                <span className="font-medium">{n.title}</span>: {n.notes}
              </li>
            ))}
          </ul>
          {p.most_slipped && <p className="text-sm">Most slipped: {p.most_slipped}</p>}
        </section>
      ))}

      {recap.streaks.length > 0 && (
        <section className="card-base flex flex-col gap-2 p-5">
          <h2 className="subsection-title">Habit streaks</h2>
          <ul className="flex flex-col gap-1 text-sm">
            {recap.streaks.map((s) => (
              <li key={s.name}>
                {s.name}: {s.streak} {CADENCE_UNIT[s.cadence]}
                {s.streak === 1 ? "" : "s"}
              </li>
            ))}
          </ul>
        </section>
      )}
    </main>
  );
}
