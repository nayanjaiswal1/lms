import { BUDDY_COPY } from "@/lib/constants";
import { cn } from "@/lib/utils";
import type { BuddyProgress as BuddyProgressData } from "@/lib/server/paths";

/** What a buddy has done: totals, today, the last 14 days, and notes only when they chose to share. */
export function BuddyProgress({ progress }: { progress: BuddyProgressData }) {
  const percent = progress.total > 0 ? Math.round((progress.done / progress.total) * 100) : 0;
  return (
    <div className="flex flex-col gap-3">
      <div className="flex flex-col gap-1.5">
        <div className="flex items-baseline justify-between gap-2 text-sm">
          <span className="font-medium">{BUDDY_COPY.doneOf(progress.done, progress.total)}</span>
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.day(progress.current_day)}</span>
        </div>
        <div className="progress-track" role="presentation">
          <div className="progress-fill" style={{ width: `${percent}%` }} />
        </div>
      </div>
      <p className="text-xs text-muted-foreground">
        {BUDDY_COPY.todayDone}: {progress.today_done} · {BUDDY_COPY.todayOpen}: {Math.max(progress.today_planned - progress.today_done, 0)}
      </p>
      <div className="flex flex-col gap-1">
        <span className="text-xs text-muted-foreground">{BUDDY_COPY.last14}</span>
        <ul className="flex flex-wrap gap-1">
          {progress.last_14_days.map((d) => (
            <li key={d.date} className={cn("h-3.5 w-3.5 rounded-sm", d.done > 0 ? "bg-primary" : "bg-muted")} title={d.date} />
          ))}
        </ul>
      </div>
      {progress.notes.length > 0 && (
        <div className="flex flex-col gap-1.5">
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.buddyNotes}</span>
          <ul className="flex flex-col gap-1.5 text-sm">
            {progress.notes.map((n) => (
              <li key={n.item_title}>
                <span className="font-medium">{n.item_title}</span>
                <span className="text-muted-foreground">: {n.notes}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </div>
  );
}
