import "server-only";

import { apiGet } from "@/lib/server/api";
import type { DiaryView } from "@/lib/diary/views";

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

export interface DiaryDay {
  id: string;
  entry_date: string;
  content: string;
  highlights: DiaryHighlight[];
  analyzed_at: string | null;
  created_at: string;
  updated_at: string;
  goals: DiaryGoal[];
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

export async function getTodayEntry(): Promise<DiaryDay> {
  return apiGet<DiaryDay>("/api/entries/diary/today");
}

export async function getEntryByDate(date: string): Promise<DiaryDay> {
  return apiGet<DiaryDay>(`/api/entries/diary/${encodeURIComponent(date)}`);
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
  return apiGet<DiaryHistoryPage>(`/api/entries/diary${query ? `?${query}` : ""}`);
}

export interface JournalEntry {
  id: string;
  user_id: string;
  entry_date: string;
  category: string;
  subcategory: string;
  title: string;
  content: string;
  created_at: string;
  updated_at: string;
  // "task" = a read-only projection of a completed What Now? task onto the
  // day it was finished, not a real journal row — no edit/delete/merge.
  source: "entry" | "task";
  source_task_id?: string;
}

export interface CreateJournalEntryResult {
  entry: JournalEntry;
  similar_entries: JournalEntry[];
}

/** Result of merging two same-day entries — `removed`'s full pre-delete
 * fields are returned so the caller can hold them for a Ctrl+Z undo. */
export interface MergeJournalEntriesResult {
  entry: JournalEntry;
  removed: JournalEntry;
}

export interface CreateJournalEntryInput {
  entry_date?: string;
  category: string;
  subcategory: string;
  title: string;
  content: string;
}

export interface UpdateJournalEntryInput {
  entry_date?: string;
  category?: string;
  subcategory?: string;
  title?: string;
  content?: string;
}

interface JournalEntriesFilter {
  category?: string;
  subcategory?: string;
  search?: string;
  limit?: number;
}

/** One entry in the caller's category -> subcategories tree. */
export interface JournalCategoryNode {
  category: string;
  subcategories: string[];
}

/** AI's suggested category/subcategory/title, plus a cleaned-up rewrite of
 * the pasted text, for a block of pasted text — a suggestion only, reviewed
 * and editable before the caller actually creates the entry. */
export interface StructureJournalEntryResult {
  category: string;
  subcategory: string;
  title: string;
  content: string;
}

export async function getJournalEntries(filter?: JournalEntriesFilter): Promise<JournalEntry[]> {
  const params = new URLSearchParams();
  if (filter?.category) params.set("category", filter.category);
  if (filter?.subcategory) params.set("subcategory", filter.subcategory);
  if (filter?.search) params.set("q", filter.search);
  if (filter?.limit) params.set("limit", String(filter.limit));
  const query = params.toString();
  return apiGet<JournalEntry[]>(`/api/entries${query ? `?${query}` : ""}`);
}

export async function getJournalCategories(): Promise<JournalCategoryNode[]> {
  return apiGet<JournalCategoryNode[]>("/api/entries/categories");
}

export async function getJournalEntry(id: string): Promise<JournalEntry> {
  return apiGet<JournalEntry>(`/api/entries/${encodeURIComponent(id)}`);
}
