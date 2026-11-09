import { toDateInput } from "@/lib/paths/revision";
import { cn } from "@/lib/utils";

const WEEKS = 26;
const LEVEL_CLASS = ["bg-muted", "bg-success/25", "bg-success/50", "bg-success/75", "bg-success"] as const;

interface InsightActivityProps {
  /** Problems solved plus revisions done, by local day (`YYYY-MM-DD`). */
  activity: Map<string, number>;
  today: Date;
}

/** The last 26 weeks, one square per day, darker = more done that day. Weeks run left to right, Sunday at the top. */
export function InsightActivity({ activity, today }: InsightActivityProps) {
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate() - today.getDay() - (WEEKS - 1) * 7);
  const peak = Math.max(1, ...activity.values());
  const days = Array.from({ length: WEEKS * 7 }, (_, i) => new Date(start.getFullYear(), start.getMonth(), start.getDate() + i));
  const todayKey = toDateInput(today);

  return (
    <div className="flex flex-col gap-2">
      <div className="grid auto-cols-fr grid-flow-col grid-rows-7 gap-1">
        {days.map((day) => {
          const key = toDateInput(day);
          if (key > todayKey) return <span aria-hidden key={key} />;
          const count = activity.get(key) ?? 0;
          const level = count === 0 ? 0 : Math.max(1, Math.ceil((count / peak) * 4));
          return (
            <span
              className={cn("aspect-square rounded-sm", LEVEL_CLASS[level])}
              key={key}
              title={`${day.toLocaleDateString(undefined, { month: "short", day: "numeric" })}: ${count === 0 ? "nothing done" : `${count} done`}`}
            />
          );
        })}
      </div>
      <div aria-hidden className="flex items-center justify-end gap-1 text-xs text-muted-foreground">
        Less
        {LEVEL_CLASS.map((c) => (
          <span className={cn("size-2.5 rounded-sm", c)} key={c} />
        ))}
        More
      </div>
    </div>
  );
}
