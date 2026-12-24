"use server";

import { apiAction } from "@/lib/server/api";
import type { ActionResult as ApiActionResult } from "@/lib/server/api";
import type { RunResult } from "@/lib/assessments/types";

export interface ActionResult {
  ok: boolean;
  error?: string;
}

export async function saveAnswerAction(
  attemptId: string,
  sessionToken: string,
  assessmentQuestionId: string,
  answer: unknown,
  timeSpentSeconds: number,
  transcript?: string,
): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/attempts/${attemptId}/answers`, {
    assessment_question_id: assessmentQuestionId,
    answer,
    transcript: transcript ?? null,
    time_spent_seconds: timeSpentSeconds,
    session_token: sessionToken,
  });
  return { ok: !!result.ok, error: result.error };
}

export async function saveMarksAction(
  attemptId: string,
  sessionToken: string,
  marks: Record<string, boolean>,
): Promise<ActionResult> {
  const result = await apiAction("PUT", `/api/attempts/${attemptId}/marks`, {
    marks,
    session_token: sessionToken,
  });
  return { ok: !!result.ok, error: result.error };
}

export async function recordEventAction(
  attemptId: string,
  sessionToken: string,
  eventType: string,
  severity: "info" | "warning" | "critical",
  metadata: Record<string, unknown>,
): Promise<{ ok: boolean; autoSubmitted: boolean; error?: string }> {
  const result = await apiAction<{ auto_submitted?: boolean }>("POST", `/api/attempts/${attemptId}/events`, {
    event_type: eventType,
    severity,
    metadata,
    client_ts: new Date().toISOString(),
    session_token: sessionToken,
  });
  return { ok: !!result.ok, autoSubmitted: Boolean(result.data?.auto_submitted), error: result.error };
}

export async function submitAttemptAction(attemptId: string, sessionToken: string): Promise<ActionResult> {
  const result = await apiAction("POST", `/api/attempts/${attemptId}/submit`, {
    session_token: sessionToken,
  });
  return { ok: !!result.ok, error: result.error };
}

export async function runCodeAction(
  attemptId: string,
  sessionToken: string,
  assessmentQuestionId: string,
  language: string,
  code: string,
): Promise<ApiActionResult<RunResult>> {
  return apiAction<RunResult>(
    "POST",
    `/api/attempts/${attemptId}/questions/${assessmentQuestionId}/run`,
    { language, code, session_token: sessionToken },
  );
}
