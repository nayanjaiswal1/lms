import "server-only";

import { apiGet } from "@/lib/server/api";

export interface DayItem {
  id: string;
  type: "note" | "path" | "course";
  title: string;
  context: string;
  subject: string;
  concept: string;
  slug: string;
  detail: string;
  sub: string;
}

export interface LearningDay {
  date: string;
  items: DayItem[];
}

export interface LearningDaysPage {
  days: LearningDay[];
  next_before: string;
}

export async function getLearningDays(before?: string): Promise<LearningDaysPage> {
  const query = before ? `?before=${encodeURIComponent(before)}` : "";
  return apiGet<LearningDaysPage>(`/api/knowledge/days${query}`);
}
