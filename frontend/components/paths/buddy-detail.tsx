import { BUDDY_COPY } from "@/lib/constants";
import { cn } from "@/lib/utils";
import type { BuddyProgress as BuddyProgressData } from "@/lib/server/paths";

/** Everything about one buddy on this path: name, totals, today, next up, recent items, the last 14 days, and notes only when they chose to share. */
export function BuddyDetail({ progress }: { progress: BuddyProgressData }) {
  const percent = progress.total > 0 ? Math.round((progress.done / progress.total) * 100) : 0;
  return (
    <div className="flex flex-col gap-3">
      <p className="text-sm font-semibold">{progress.display_name}</p>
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
      <p className="text-sm">
        <span className="text-xs text-muted-foreground">{BUDDY_COPY.nextUp}: </span>
        <span className="font-medium">{progress.next_up || BUDDY_COPY.pathComplete}</span>
      </p>
      {progress.recent_done.length > 0 && (
        <div className="flex flex-col gap-1">
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.recentDone}</span>
          <ul className="flex flex-col gap-0.5 text-sm">
            {progress.recent_done.map((d) => (
              <li key={`${d.date}-${d.title}`} className="flex justify-between gap-2">
                <span className="min-w-0 truncate">{d.title}</span>
                <span className="shrink-0 text-xs text-muted-foreground">{d.date}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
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
