import "server-only";

import { apiAction } from "@/lib/server/api";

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

export async function getTimelineEvents(): Promise<{ events: TimelineEvent[]; error?: string }> {
  const res = await apiAction<Feed>("GET", "/api/timeline");
  if (!res.ok || !res.data) return { events: [], error: res.error ?? "Could not load the timeline." };
  return { events: res.data.items.filter((i): i is TimelineEvent => i.type === "event") };
}
