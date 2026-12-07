"use server";

import { revalidatePath } from "next/cache";
import { apiAction, idempotencyHeader, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type { AnalysisDetail, Attempt, Question } from "@/lib/interview-bank/types";

function refresh(id?: string) {
  revalidatePath(ROUTES.INTERVIEW_QUESTIONS, "layout");
  revalidatePath(ROUTES.INTERVIEW_OVERVIEW);
  if (id) revalidatePath(ROUTES.bankQuestion(id));
}

export async function saveQuestionAction(
  input: { topic: string; title: string; importance: string },
  idempotencyKey: string,
): Promise<ActionResult<{ question: Question; duplicate: boolean }>> {
  const res = await apiAction<{ question: Question; duplicate: boolean }>(
    "POST", "/api/question-bank", input, idempotencyHeader(idempotencyKey),
  );
  if (res.ok) refresh();
  return res;
}

export async function updateQuestionAction(
  id: string,
  patch: Partial<Pick<Question, "starred" | "notes" | "importance" | "answer" | "topic" | "title">>,
): Promise<ActionResult<Question>> {
  const res = await apiAction<Question>("PATCH", `/api/question-bank/${encodeURIComponent(id)}`, patch);
  if (res.ok) refresh(id);
  return res;
}

export async function attemptAction(
  id: string,
  answer: string,
  idempotencyKey: string,
): Promise<ActionResult<{ question: Question; attempt: Attempt }>> {
  const res = await apiAction<{ question: Question; attempt: Attempt }>(
    "POST", `/api/question-bank/${encodeURIComponent(id)}/attempts`, { answer }, idempotencyHeader(idempotencyKey),
  );
  if (res.ok) refresh(id);
  return res;
}

export async function generateAnswerAction(id: string): Promise<ActionResult<Question>> {
  const res = await apiAction<Question>("POST", `/api/question-bank/${encodeURIComponent(id)}/answer`);
  if (res.ok) refresh(id);
  return res;
}

export async function analyzeJDAction(
  input: { jd_text: string; title?: string; company?: string },
  idempotencyKey: string,
): Promise<ActionResult<AnalysisDetail>> {
  const res = await apiAction<AnalysisDetail>("POST", "/api/question-bank/jd", input, idempotencyHeader(idempotencyKey));
  if (res.ok) {
    refresh();
    revalidatePath(ROUTES.JD_PREP);
  }
  return res;
}
