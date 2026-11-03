import "server-only";

import { fetchAllPages } from "@/lib/pagination";
import { apiGet } from "@/lib/server/api";
import { getMyPermissions } from "@/lib/server/permissions";
import { DIARY_VIEW_PERMISSION, DIARY_VIEWS, type DiaryView } from "@/lib/diary/views";

export type HighlightKind = "habit" | "task_done" | "task_new" | "buy_new" | "goal" | "learned";

export interface DiaryHighlight {
  start: number;
  end: number;
  text: string;
  kind: HighlightKind;
  ref_id: string | null;
  // Set only for kind "habit", when the habit has a structured entry form
  // (gym/sleep/reading/custom) and the AI extracted values for one or more
  // of its fields from this span — see docs/diary.md.
  metadata?: Record<string, unknown>;
  // Set only for kind "goal": the new habit's name, and one of
  // "daily"/"weekly"/"monthly" — the cadence of the habit ref_id resolves to
  // once applied. Kind "learned" also sets title: the journal entry's title.
  title?: string;
  cadence?: string;
  // Set only for kind "learned": the journal path the entry is filed under.
  category?: string;
  subcategory?: string;
}

/** The /diary views the caller holds the permission for, in switcher order. */
export async function getDiaryViews(): Promise<DiaryView[]> {
  const held = await getMyPermissions();
  return DIARY_VIEWS.filter((v) => held.includes(DIARY_VIEW_PERMISSION[v]));
}

interface DiaryViewPrefs {
  profile: { ui_prefs: { diary_view?: string } | null };
}

/** The view /diary opens on when the URL names none: saved on the account, else "diary". */
export async function getSavedDiaryView(): Promise<DiaryView> {
  const prefs = await apiGet<DiaryViewPrefs>("/api/user/onboarding").catch(() => null);
  return prefs?.profile.ui_prefs?.diary_view === "journal" ? "journal" : "diary";
}

export interface AnalyzePreviewResponse {
  highlights: DiaryHighlight[];
}

export interface DiaryGoal {
  id: string;
  name: string;
  cadence: string;
  done: boolean;
  // Completion period this `done` reflects — pass straight through to
  // PUT/DELETE /api/habits/{id}/completions/{period} to toggle it.
  period: string;
}

export interface DiaryEntry {
  id: string;
  entry_date: string;
  content: string;
  highlights: DiaryHighlight[];
  analyzed_at: string | null;
  created_at: string;
  updated_at: string;
  goals: DiaryGoal[];
}

export type DiaryTaskKind = "todo" | "buy";

export interface DiaryTask {
  id: string;
  title: string;
  description: string;
  kind: DiaryTaskKind;
  tags: string[];
  done: boolean;
  source_entry_id?: string;
  created_at: string;
  updated_at: string;
}

export interface DiaryEntryPreview {
  id: string;
  entry_date: string;
  preview: string;
}

interface DiaryHistoryPage {
  entries: DiaryEntryPreview[];
  next_cursor: string | null;
}

type FixEnglishSegmentKind = "same" | "del" | "add";

export interface FixEnglishSegment {
  kind: FixEnglishSegmentKind;
  text: string;
}

export async function getTodayEntry(): Promise<DiaryEntry> {
  return apiGet<DiaryEntry>("/api/diary/today");
}

export async function getEntryByDate(date: string): Promise<DiaryEntry> {
  return apiGet<DiaryEntry>(`/api/diary/${encodeURIComponent(date)}`);
}

interface DiaryHistoryFilter {
  from?: string;
  to?: string;
  cursor?: string;
  limit?: number;
}

export async function getDiaryHistory(filter?: DiaryHistoryFilter): Promise<DiaryHistoryPage> {
  const params = new URLSearchParams();
  if (filter?.from) params.set("from", filter.from);
  if (filter?.to) params.set("to", filter.to);
  if (filter?.cursor) params.set("cursor", filter.cursor);
  if (filter?.limit) params.set("limit", String(filter.limit));
  const query = params.toString();
  return apiGet<DiaryHistoryPage>(`/api/diary${query ? `?${query}` : ""}`);
}

interface DiaryTaskFilter {
  tag?: string;
  done?: boolean;
}

export async function getDiaryTasks(filter?: DiaryTaskFilter): Promise<{ tasks: DiaryTask[] }> {
  const params = new URLSearchParams();
  if (filter?.tag) params.set("tag", filter.tag);
  if (filter?.done !== undefined) params.set("done", String(filter.done));
  const query = params.toString();
  return { tasks: await fetchAllPages<DiaryTask>(apiGet, `/api/diary/tasks${query ? `?${query}` : ""}`) };
}
