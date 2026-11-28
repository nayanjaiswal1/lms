"use server";

import { apiAction } from "@/lib/server/api";

export interface ReviewAttempt {
  mode: "flashcard" | "mcq" | "free_text";
  answer?: string;
}

interface ReviewResult {
  ok: boolean;
  nextDue?: string;
  error?: string;
}

// submitReviewAction records a card review with a quality rating.
// quality: 0=Again, 1=Hard, 2=Good, 3=Easy. attempt is the option picked / text typed, when there was one.
export async function submitReviewAction(
  cardId: string,
  quality: number,
  attempt?: ReviewAttempt,
): Promise<ReviewResult> {
  const result = await apiAction<{ next_due: string; interval_days: number; ease_factor: number }>(
    "POST",
    "/api/srs/review",
    { card_id: cardId, quality, ...attempt },
  );
  return { ok: !!result.ok, nextDue: result.data?.next_due, error: result.error };
}
