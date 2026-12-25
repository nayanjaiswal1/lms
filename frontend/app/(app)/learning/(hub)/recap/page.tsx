import type { Metadata } from "next";

import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getLearningDays } from "@/lib/server/days";
import { getWeeklyRecap } from "@/lib/server/weekly-recap";

import { RecapStats } from "../_components/recap-stats";
import { RecapStreaks } from "../_components/recap-streaks";
import { RecapToolbar } from "../_components/recap-toolbar";

export const metadata: Metadata = { title: "Weekly recap" };

const formatDay = (iso: string) => new Date(iso).toLocaleDateString(undefined, { month: "short", day: "numeric", timeZone: "UTC" });

export default async function WeeklyRecapPage({ searchParams }: { searchParams: Promise<{ week?: string }> }) {
  await requireAnyPermission([PERMISSIONS.CONTENT.SRS]);
  const recap = await getWeeklyRecap((await searchParams).week);
  const windowDays = Math.max(1, Math.ceil((Date.parse(recap.end) - Date.parse(recap.start)) / 86_400_000));
  const first = recap.start.slice(0, 10);
  const after = new Date(Date.parse(recap.end) - 1 + 86_400_000).toISOString().slice(0, 10);
  const studied = await getLearningDays({ before: after })
    .then((pg) => pg.days.filter((d) => d.date >= first).length)
    .catch(() => null);
  const empty = recap.stats.length === 0 && recap.streaks.length === 0 && recap.paths.length === 0;

  return (
    <div className="flex flex-col gap-4">
      <RecapToolbar current={recap.week} next={recap.next_week} period="week" previous={recap.prev_week}>
        {formatDay(recap.start)} to {formatDay(recap.end)}, compared with the week before.
        {studied !== null && <> You studied on {studied} of {windowDays} {windowDays === 1 ? "day" : "days"}.</>}
      </RecapToolbar>

      {empty && <p className="empty-state text-muted-foreground">Nothing recorded this week.</p>}

      <RecapStats period="week" stats={recap.stats} />

      {recap.paths.map((p) => (
        <section className="card-base flex flex-col gap-2 p-5" key={p.path_title}>
          <h2 className="subsection-title">{p.path_title}</h2>
          <p className="text-sm text-muted-foreground">On this course: studied on {p.days_active} of the last 7 days.</p>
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

      <RecapStreaks streaks={recap.streaks} />
    </div>
  );
}
