import "server-only";

import { apiGet } from "@/lib/server/api";

export interface SRSCard {
  id: string;
  user_id: string;
  question_id: string;
  annotation_id: string | null;
  front: string;
  back: string;
  source_type: string;
  interval_days: number;
  repetitions: number;
  ease_factor: number;
  lapses: number;
  due_date: string;
  last_reviewed_at: string | null;
  created_at: string;
}

interface CardsResponse {
  cards: SRSCard[];
  total: number;
}

async function getCards(path: string): Promise<CardsResponse> {
  const data = await apiGet<CardsResponse>(path);
  return { cards: data.cards ?? [], total: data.total ?? 0 };
}

export function getDueCards(): Promise<CardsResponse> {
  return getCards("/api/srs/due");
}

export function getStrugglingCards(): Promise<CardsResponse> {
  return getCards("/api/srs/struggling").catch(() => ({ cards: [], total: 0 }));
}
