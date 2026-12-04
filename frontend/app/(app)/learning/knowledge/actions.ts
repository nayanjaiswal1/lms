"use server";

import { revalidatePath } from "next/cache";
import { z } from "zod";
import { apiAction, apiGet } from "@/lib/server/api";
import ROUTES from "@/lib/routes";

const MAX_EDITS = 100;
const MAX_REVIEW_CAP = 200;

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

export async function editKnowledgePointsAction(edits: PointEdit[]): Promise<{ ok: boolean; error?: string }> {
  const parsed = editsSchema.safeParse(edits);
  if (!parsed.success) return { ok: false, error: "Those changes are not valid." };
  const result = await apiAction("PATCH", "/api/knowledge/points", { edits: parsed.data });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your changes." };
  revalidatePath(ROUTES.LEARNING_KNOWLEDGE);
  return { ok: true };
}

export async function saveReviewCapAction(cap: number): Promise<{ ok: boolean; error?: string }> {
  if (!Number.isInteger(cap) || cap < 1 || cap > MAX_REVIEW_CAP) return { ok: false, error: `Pick a number from 1 to ${MAX_REVIEW_CAP}.` };
  const profile = await apiGet<{ learning: Record<string, number> }>("/api/profile/me");
  const result = await apiAction("PATCH", "/api/profile/me", { learning: { ...profile.learning, daily_review_cap: cap } });
  if (!result.ok) return { ok: false, error: result.error ?? "Couldn't save your review limit." };
  revalidatePath(ROUTES.LEARNING_KNOWLEDGE);
  return { ok: true };
}
