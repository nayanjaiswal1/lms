import "server-only";

import { apiGet } from "@/lib/server/api";

type DayItemType = "note" | "question" | "task" | "path" | "course";

export interface DayItem {
  id: string;
  type: DayItemType;
  title: string;
  context: string;
  subject: string;
  concept: string;
  slug: string;
  detail: string;
  body: string;
  sub: string;
  editable: boolean;
}

export interface LearningDay {
  date: string;
  items: DayItem[];
}

export interface LearningDaysPage {
  days: LearningDay[];
  next_before: string;
}

export interface LearningDaysFilter {
  before?: string;
  subject?: string;
  concept?: string;
  q?: string;
  types?: DayItemType[];
}

const DATE = /^\d{4}-\d{2}-\d{2}$/;

export async function getLearningDays(filter: LearningDaysFilter = {}): Promise<LearningDaysPage> {
  const params = new URLSearchParams();
  if (filter.before && DATE.test(filter.before)) params.set("before", filter.before);
  if (filter.subject) params.set("subject", filter.subject);
  if (filter.concept) params.set("concept", filter.concept);
  if (filter.q) params.set("q", filter.q);
  if (filter.types?.length) params.set("types", filter.types.join(","));
  const query = params.toString();
  return apiGet<LearningDaysPage>(`/api/knowledge/days${query ? `?${query}` : ""}`);
}
