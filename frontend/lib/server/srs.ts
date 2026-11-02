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
}

async function getCards(path: string): Promise<CardsResponse> {
  const data = await apiGet<CardsResponse>(path);
  return { cards: data.cards ?? [] };
}

// Due cards, weakest first, uncapped.
export function getDueCards(): Promise<CardsResponse> {
  return getCards("/api/srs/due");
}

// Up to 5 cards the learner keeps failing (>= 4 lapses), most lapses first.
// A failure is an empty list: the panel is an extra, never a blocker.
export function getStrugglingCards(): Promise<CardsResponse> {
  return getCards("/api/srs/struggling").catch(() => ({ cards: [] }));
}
