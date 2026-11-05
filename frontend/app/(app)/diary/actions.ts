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

// Synchronous, unpersisted habit/task detection over content (the writer's
// current text, which may not be saved yet) — mirrors fixEnglishAction.
// Nothing is written to habits/tasks until the reviewed result is confirmed
// via applyAnalysisAction below.
export async function analyzePreviewAction(date: string, content: string): Promise<ActionResult<AnalyzePreviewResponse>> {
  return apiAction<AnalyzePreviewResponse>("POST", `/api/entries/diary/${encodeURIComponent(date)}/analyze/preview`, {
    content,
  });
}

// Commits the writer-reviewed (possibly edited/filtered) highlight list from
// analyzePreviewAction into the real habit/task records.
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
    // "learned" spans are filed as journal entries.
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

// ─── Diary "Goals" strip (a read display over the habit tracker — see
// GoalStatus in internal/diary/models.go) ───────────────────────────────────
//
// These call the habit domain's own endpoints directly (no diary-owned
// goal table) so creating/completing/removing a goal from the diary page
// stays the exact same habit the Habits page shows.

// Creates a habit, then re-fetches the entry so the new goal comes back
// with its server-computed `period` (daily/ISO-week-Monday/month-1st
// alignment — see alignPeriod in internal/diary/service.go) instead of
// reimplementing that alignment on the frontend.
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

/** Remembers which /diary view (diary or journal) opens next time; saved on the account (ui_prefs.diary_view). */
export async function saveDiaryViewAction(view: DiaryView): Promise<ActionResult> {
  if (!DIARY_VIEWS.includes(view)) return { ok: false, error: "Unknown view." };
  return apiAction("POST", "/api/user/onboarding", { ui_prefs: { diary_view: view } });
}
