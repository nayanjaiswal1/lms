"use server";

import { apiAction, type ActionResult } from "@/lib/server/api";
import type { RunResult } from "@/lib/assessments/types";
import type { PracticeSettings } from "@/lib/courses/practice-settings";
import type { PracticeSubmission, PracticeSubmitResult } from "@/lib/courses/practice-types";

const problemPath = (problemId: string, leaf: string, contestId?: string) =>
  contestId
    ? `/api/contests/${encodeURIComponent(contestId)}/problems/${encodeURIComponent(problemId)}/${leaf}`
    : `/api/problems/${encodeURIComponent(problemId)}/${leaf}`;

export async function runPracticeAction(problemId: string, language: string, code: string, contestId?: string): Promise<ActionResult<RunResult>> {
  return apiAction<RunResult>("POST", problemPath(problemId, "run", contestId), { language, code });
}

export async function submitPracticeAction(problemId: string, language: string, code: string, contestId?: string): Promise<ActionResult<PracticeSubmitResult>> {
  return apiAction<PracticeSubmitResult>("POST", problemPath(problemId, "submit", contestId), { language, code });
}

export async function listPracticeSubmissionsAction(problemId: string, contestId?: string): Promise<ActionResult<PracticeSubmission[]>> {
  return apiAction<PracticeSubmission[]>("GET", problemPath(problemId, "submissions", contestId));
}

export async function savePracticeSettingsAction(changes: Partial<PracticeSettings>): Promise<{ ok: boolean; error?: string }> {
  const result = await apiAction("POST", "/api/user/onboarding", { ui_prefs: changes });
  return { ok: Boolean(result.ok), error: result.error };
}

export async function savePracticeBookmarksAction(changes: Partial<Record<string, boolean>>): Promise<{ ok: boolean; error?: string }> {
  const result = await apiAction("PUT", "/api/problems/bookmarks", { bookmarks: changes });
  return { ok: Boolean(result.ok), error: result.error };
}
