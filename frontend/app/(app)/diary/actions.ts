"use server";

import { revalidatePath } from "next/cache";

import { apiAction, type ActionResult } from "@/lib/server/api";
import ROUTES from "@/lib/routes";
import type {
  AnalyzePreviewResponse,
  DiaryDay,
  DiaryHighlight,
  FixEnglishSegment,
} from "@/lib/server/entries";
import type { Habit, HabitCadence } from "@/lib/server/habits";
import { DIARY_VIEWS, type DiaryView } from "@/lib/diary/views";

export async function saveDiaryEntryAction(date: string, content: string): Promise<ActionResult<DiaryDay>> {
  const result = await apiAction<DiaryDay>("PATCH", `/api/entries/diary/${encodeURIComponent(date)}`, { content });
  if (result.ok) {
    revalidatePath(ROUTES.DIARY);
    revalidatePath(ROUTES.diaryEntry(date));
  }
  return result;
}

export async function analyzePreviewAction(date: string, content: string): Promise<ActionResult<AnalyzePreviewResponse>> {
  return apiAction<AnalyzePreviewResponse>("POST", `/api/entries/diary/${encodeURIComponent(date)}/analyze/preview`, {
    content,
  });
}

export async function applyAnalysisAction(
  date: string,
  highlights: DiaryHighlight[],
): Promise<ActionResult<DiaryDay>> {
  const result = await apiAction<DiaryDay>("POST", `/api/entries/diary/${encodeURIComponent(date)}/analyze/apply`, {
    highlights,
  });
  if (result.ok) {
    revalidatePath(ROUTES.DIARY);
    revalidatePath(ROUTES.diaryEntry(date));
    revalidatePath(ROUTES.JOURNAL);
  }
  return result;
}

export async function fixEnglishAction(
  date: string,
  content: string,
): Promise<ActionResult<{ segments: FixEnglishSegment[] }>> {
  return apiAction<{ segments: FixEnglishSegment[] }>(
    "POST",
    `/api/entries/diary/${encodeURIComponent(date)}/fix-english`,
    { content },
  );
}

export async function createDiaryGoalAction(
  date: string,
  name: string,
  cadence: HabitCadence,
): Promise<ActionResult<DiaryDay>> {
  const created = await apiAction<Habit>("POST", "/api/habits", { name, cadence });
  if (!created.ok) return { ok: false, error: created.error, fieldErrors: created.fieldErrors };
  const result = await apiAction<DiaryDay>("GET", `/api/entries/diary/${encodeURIComponent(date)}`);
  if (result.ok) revalidatePath(ROUTES.DIARY);
  return result;
}

export async function toggleDiaryGoalAction(
  habitId: string,
  period: string,
  done: boolean,
): Promise<ActionResult<null>> {
  const result = done
    ? await apiAction<null>("PUT", `/api/habits/${encodeURIComponent(habitId)}/completions/${encodeURIComponent(period)}`)
    : await apiAction<null>("DELETE", `/api/habits/${encodeURIComponent(habitId)}/completions/${encodeURIComponent(period)}`);
  if (result.ok) revalidatePath(ROUTES.DIARY);
  return result;
}

export async function deleteDiaryGoalAction(habitId: string): Promise<ActionResult<null>> {
  const result = await apiAction<null>("DELETE", `/api/habits/${encodeURIComponent(habitId)}`);
  if (result.ok) revalidatePath(ROUTES.DIARY);
  return result;
}

export async function saveDiaryViewAction(view: DiaryView): Promise<ActionResult> {
  if (!DIARY_VIEWS.includes(view)) return { ok: false, error: "Unknown view." };
  return apiAction("POST", "/api/user/onboarding", { ui_prefs: { diary_view: view } });
}
