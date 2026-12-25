import Link from "next/link";
import { ChartNoAxesColumn, Flame, List, NotebookText, RotateCcw } from "lucide-react";
import { InsightsPanel } from "@/components/paths/insights-panel";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { Insights } from "@/lib/paths/insights";
import ROUTES from "@/lib/routes";

const ACTIONS = [
  { label: "All problems", href: "?", icon: List },
  { label: "My notes", href: "?view=notes", icon: NotebookText },
  { label: "Analytics", href: "?view=analytics", icon: ChartNoAxesColumn },
  { label: "All my reviews", href: ROUTES.REVIEW, icon: RotateCcw },
] as const;

const plural = (n: number, unit: string) => `${n} ${unit}${n === 1 ? "" : "s"}`;
const weekday = (date: string) => new Date(`${date}T12:00:00`).toLocaleDateString(undefined, { weekday: "short", month: "short", day: "numeric" });

export function InsightSidebar({ streak, schedule, week }: Pick<Insights, "streak" | "schedule" | "week">) {
  const planned = schedule.filter((d) => d.count > 0);
  const done = week.solved + week.revised;
  return (
    <aside className="flex min-w-0 flex-col gap-5">
      <InsightsPanel caption={streak === 0 ? "Solve or revise something today to start one" : "In a row, on this path"} title="Streak">
        <p className="flex items-center gap-2 text-2xl font-semibold tabular-nums">
          <Flame aria-hidden className="h-5 w-5 text-warning" />
          {plural(streak, "day")}
        </p>
      </InsightsPanel>
      <InsightsPanel caption={planned.length === 0 ? "Nothing planned for the next 7 days" : "Coming up in the next 7 days"} title="Revision schedule">
        {planned.length > 0 && (
          <ul className="flex flex-col gap-2 text-sm">
            {planned.map((d) => (
              <li className="flex justify-between gap-3" key={d.date}>
                <span className="text-muted-foreground">{weekday(d.date)}</span>
                <span className="tabular-nums">{plural(d.count, "problem")}</span>
              </li>
            ))}
          </ul>
        )}
      </InsightsPanel>
      <InsightsPanel caption={`${done} done, ${week.previous} in the 7 days before`} title="Last 7 days">
        <dl className="grid grid-cols-2 gap-4">
          <div className="flex flex-col">
            <dd className="text-2xl font-semibold tabular-nums">{week.solved}</dd>
            <dt className="text-xs text-muted-foreground">solved</dt>
          </div>
          <div className="flex flex-col">
            <dd className="text-2xl font-semibold tabular-nums">{week.revised}</dd>
            <dt className="text-xs text-muted-foreground">revised</dt>
          </div>
        </dl>
      </InsightsPanel>
      <InsightsPanel caption="Jump to another part of your work" title="Quick actions">
        <div className="grid grid-cols-2 gap-2">
          {ACTIONS.map(({ label, href, icon: Icon }) => (
            <Button asChild key={label} size="sm" variant="outline">
              <Link href={href}>
                <Icon aria-hidden className="h-4 w-4" />
                {label}
              </Link>
            </Button>
          ))}
        </div>
      </InsightsPanel>
    </aside>
  );
}
