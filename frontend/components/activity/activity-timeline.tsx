"use client";

import { ActivityRow } from "@/components/activity/activity-row";
import { loadMoreActivityAction } from "@/components/activity/actions";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";
import type { ActivityEntry } from "@/lib/server/activity";

function knownZone(timeZone: string | null): string | undefined {
  if (!timeZone) return undefined;
  try {
    new Intl.DateTimeFormat("en", { timeZone });
    return timeZone;
  } catch {
    return undefined;
  }
}

function isoDay(date: Date, timeZone: string | undefined): string {
  return new Intl.DateTimeFormat("en-CA", { year: "numeric", month: "2-digit", day: "2-digit", timeZone }).format(date);
}

function dayHeading(day: string, timeZone: string | undefined): string {
  const date = new Date(`${day}T00:00:00Z`);
  const today = new Date(`${isoDay(new Date(), timeZone)}T00:00:00Z`);
  const diffDays = Math.round((date.getTime() - today.getTime()) / 86_400_000);

  if (diffDays === 0) return "Today";
  if (diffDays === -1) return "Yesterday";
  return date.toLocaleDateString("en-US", { weekday: "long", month: "long", day: "numeric", timeZone: "UTC" });
}

function groupByDay(entries: ActivityEntry[]): { day: string; entries: ActivityEntry[] }[] {
  const groups: { day: string; entries: ActivityEntry[] }[] = [];
  for (const entry of entries) {
    const last = groups[groups.length - 1];
    if (last && last.day === entry.day) {
      last.entries.push(entry);
    } else {
      groups.push({ day: entry.day, entries: [entry] });
    }
  }
  return groups;
}

export function ActivityTimeline({ page, timeZone }: { page: Page<ActivityEntry>; timeZone: string | null }) {
  const zone = knownZone(timeZone);
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreActivityAction);
  const groups = groupByDay(items);

  return (
    <>
      <div className="flex flex-col gap-8">
      {groups.map((group) => (
        <section key={group.day}>
          <h2 className="subsection-title mb-3">{dayHeading(group.day, zone)}</h2>
          <div className="flex flex-col gap-2">
            {group.entries.map((entry) => (
              <ActivityRow entry={entry} key={entry.key} timeZone={zone} />
            ))}
          </div>
        </section>
      ))}
      </div>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
