"use server";

import { revalidatePath } from "next/cache";
import { z } from "zod";
import { apiAction, apiGet } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

const MAX_EDITS = 100; // knowledge.MaxEdits
const MAX_REVIEW_CAP = 200; // knowledge.maxDailyReviewCap

const editsSchema = z
  .array(
    z.strictObject({
      concept: z.string().min(1),
      point: z.string().min(1),
      op: z.enum(["reset", "known", "suppress", "relabel"]),
      label: z.string().trim().min(1).max(200).optional(),
    }),
  )
  .min(1)
  .max(MAX_EDITS);

export type PointEdit = z.infer<typeof editsSchema>[number];

/** Applies a debounced batch of point edits in one request (one transaction on the server). */
export async function editKnowledgePointsAction(edits: PointEdit[]): Promise<{ ok: boolean; error?: string }> {
  const parsed = editsSchema.safeParse(edits);
  if (!parsed.success) return { ok: false, error: "Those changes are not valid." };
  const result = await apiAction("PATCH", "/api/knowledge/points", { edits: parsed.data });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your changes." };
  revalidatePath(ROUTES.LEARNING_KNOWLEDGE);
  return { ok: true };
}

/** Saves the daily review cap on the account; the other learning preferences stay as they are. */
export async function saveReviewCapAction(cap: number): Promise<{ ok: boolean; error?: string }> {
  if (!Number.isInteger(cap) || cap < 1 || cap > MAX_REVIEW_CAP) return { ok: false, error: `Pick a number from 1 to ${MAX_REVIEW_CAP}.` };
  // The backend replaces the whole learning object, so send the current one with the cap changed.
  const profile = await apiGet<{ learning: Record<string, number> }>("/api/profile/me");
  const result = await apiAction("PATCH", "/api/profile/me", { learning: { ...profile.learning, daily_review_cap: cap } });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your review limit." };
  revalidatePath(ROUTES.LEARNING_KNOWLEDGE);
  return { ok: true };
}
