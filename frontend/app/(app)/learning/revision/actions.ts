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
