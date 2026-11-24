import "server-only";

import { apiAction } from "@/lib/server/api";

/** timeline.Item, events only (Kind/Status/Company/Round are set on events). */
export interface TimelineEvent {
  at: string;
  type: "event";
  id: string;
  title: string;
  kind?: string;
  status?: string;
  company?: string;
  round?: string;
}

interface Feed {
  items: { type: string }[];
}

/** The calendar events in the default window (last 7 and next 14 days), by time ascending; `error` when the feed could not load. */
export async function getTimelineEvents(): Promise<{ events: TimelineEvent[]; error?: string }> {
  const res = await apiAction<Feed>("GET", "/api/timeline");
  if (!res.ok || !res.data) return { events: [], error: res.error ?? "Could not load the timeline." };
  return { events: res.data.items.filter((i): i is TimelineEvent => i.type === "event") };
}
