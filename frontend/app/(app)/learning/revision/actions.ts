"use server";

import { revalidatePath } from "next/cache";
import { apiAction, apiGet } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

const MAX_REVIEW_CAP = 200;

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

export async function saveReviewCapAction(cap: number): Promise<{ ok: boolean; error?: string }> {
  if (!Number.isInteger(cap) || cap < 1 || cap > MAX_REVIEW_CAP) return { ok: false, error: `Pick a number from 1 to ${MAX_REVIEW_CAP}.` };
  const profile = await apiGet<{ learning: Record<string, number> }>("/api/profile/me");
  const result = await apiAction("PATCH", "/api/profile/me", { learning: { ...profile.learning, daily_review_cap: cap } });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your review limit." };
  revalidatePath(ROUTES.REVIEW);
  return { ok: true };
}
