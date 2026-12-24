"use server";

import { revalidatePath } from "next/cache";
import { apiAction, idempotencyHeader, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { AnalysisDetail, Attempt, Question } from "@/lib/questions/types";

const BASE = "/api/learning/questions";

function refresh() {
  revalidatePath(ROUTES.LEARNING, "layout");
}

export async function saveQuestionAction(
  input: { topic: string; title: string; importance: string },
  idempotencyKey: string,
): Promise<ActionResult<{ question: Question; duplicate: boolean }>> {
  const res = await apiAction<{ question: Question; duplicate: boolean }>("POST", BASE, input, idempotencyHeader(idempotencyKey));
  if (res.ok) refresh();
  return res;
}

export async function updateQuestionAction(
  id: string,
  patch: Partial<Pick<Question, "starred" | "notes" | "importance" | "answer" | "title">> & { topic?: string },
): Promise<ActionResult<Question>> {
  const res = await apiAction<Question>("PATCH", `${BASE}/${encodeURIComponent(id)}`, patch);
  if (res.ok) refresh();
  return res;
}

export async function deleteQuestionAction(id: string): Promise<ActionResult<null>> {
  const res = await apiAction<null>("DELETE", `${BASE}/${encodeURIComponent(id)}`);
  if (res.ok) refresh();
  return res;
}

export async function attemptAction(
  id: string,
  input: { answer: string; score?: number },
  idempotencyKey: string,
): Promise<ActionResult<{ question: Question; attempt: Attempt }>> {
  const path = `${BASE}/${encodeURIComponent(id)}/${input.score === undefined ? "grade" : "attempts"}`;
  const res = await apiAction<{ question: Question; attempt: Attempt }>("POST", path, input, idempotencyHeader(idempotencyKey));
  if (res.ok) refresh();
  return res;
}

export async function generateAnswerAction(id: string): Promise<ActionResult<Question>> {
  const res = await apiAction<Question>("POST", `${BASE}/${encodeURIComponent(id)}/answer`);
  if (res.ok) refresh();
  return res;
}

export async function analyzeJDAction(
  input: { jd_text: string; title?: string; company?: string },
  idempotencyKey: string,
): Promise<ActionResult<AnalysisDetail>> {
  const res = await apiAction<AnalysisDetail>("POST", "/api/learning/jd", input, idempotencyHeader(idempotencyKey));
  if (res.ok) refresh();
  return res;
}
