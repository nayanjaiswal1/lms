import "server-only";

import type { JSONContent } from "@tiptap/react";
import { apiGet } from "@/lib/server/api";

type PathStatus = "generating" | "active" | "completed" | "archived" | "failed";
export type ItemType = "course" | "lab" | "dsa_problem" | "project" | "reading" | "quiz";

/** Metadata of one grouping level; `LearningPath.group_meta` keys it by group path joined with "/". */
export interface GroupMeta {
  description?: string | null;
  /** Phases (level 1). */
  estimated_weeks?: number | null;
  /** Milestones (level 2). */
  estimated_hours?: number | null;
  /** Allow-listed icon name (see lib/paths/icons.ts). */
  icon?: string | null;
}

export type ProgressStatus = "todo" | "done" | "revisit";
export type Difficulty = "easy" | "medium" | "hard";

export interface LearningPath {
  id: string;
  name: string;
  slug: string;
  description: string | null;
  category: string | null;
  is_system: boolean;
  created_by: string | null;
  source_path_ids?: string[];
  created_at: string;
  updated_at: string;
  item_count: number;
  topics?: string[];
  is_public?: boolean;
  status: PathStatus;
  /** Generation fields: set together on a path built from a goal, null/absent on a hand-made one. */
  mode?: "generated" | "defined" | null;
  goal_description?: string | null;
  target_role?: string | null;
  skill_level?: string | null;
  timeframe_weeks?: number | null;
  focus_areas?: string[];
  generation_error?: string | null;
  generated_at?: string | null;
  expected_pct?: number;
  progress_pct?: number;
  is_behind?: boolean;
  weeks_remaining?: number;
  group_meta?: Record<string, GroupMeta>;
  /** Allow-listed icon name; null/absent = the default icon. */
  icon?: string | null;
  /** How long the path takes, in days; null/absent = open ended. */
  duration_days?: number | null;
  /** The caller's "Day 1" (YYYY-MM-DD); null until they pick one. */
  started_on?: string | null;
  /** The caller's daily reminder time (HH:MM, local); null/absent = no reminder. */
  remind_time?: string | null;
  /** The caller's current day (1-based), progress-gated: it waits until the day before is done. */
  current_day?: number;
  /** YYYY-MM-DD the path has been waiting on the current day since; null/absent = not paused. */
  paused_since?: string | null;
  days_behind?: number;
  pause_summary?: { count: number; total_days: number };
}

export interface UserPathSummary extends LearningPath {
  role: "owner" | "subscriber";
  solved_count: number;
}

interface PathPreview extends LearningPath {
  is_subscribed: boolean;
}

export interface UpdatePathInput {
  name?: string;
  description?: string;
  /** Archive / reactivate (completed is derived). */
  status?: "active" | "archived";
  is_public?: boolean;
  /** Days; 0 clears it. */
  duration_days?: number;
  /** "" clears. */
  target_role?: string;
  skill_level?: string;
}

export interface GeneratePathInput {
  title?: string;
  goal_description: string;
  target_role?: string;
  skill_level?: string;
  timeframe_weeks?: number;
  focus_areas?: string[];
}

// Subset of the onboarding profile used to pre-fill the generate-a-path form.
export interface GenerateProfileDefaults {
  career_goal: string | null;
  learning_goal: string | null;
  skill_level: string | null;
}

export interface PathItem {
  id: string;
  path_id: string;
  title: string;
  topic_tag: string;
  category: string | null;
  difficulty: Difficulty | null;
  external_url: string | null;
  order_index: number;
  /** Generated-path items: [] / [phase] / [phase, milestone]. */
  group_path?: string[];
  description?: string | null;
  item_type?: ItemType | null;
  resource_type?: "course" | "lab" | "question" | null;
  resource_id?: string | null;
  /** Resolved from the catalog at read time. */
  resource_title?: string | null;
  resource_slug?: string | null;
  estimated_minutes?: number | null;
  /** Planned day, 0-based: shown as "Day N" with N = day_offset + 1. */
  day_offset?: number | null;
  /** When or where the item fits the day, e.g. "after breakfast". */
  cue_text?: string | null;
  /** Date the viewer meets this day (YYYY-MM-DD): today while paused; null once the day has passed. */
  due_on?: string | null;
  /** Free-form per-item data; `day` is the planned day in a roadmap-style path. */
  metadata?: Record<string, unknown> | null;
  status: ProgressStatus;
  solved_at: string | null;
  revision_at: string | null;
  review_count: number;
  /** Date of each revision done, oldest first. */
  reviews: string[];
  notes: JSONContent;
  is_starred: boolean;
  /** The user marked this solved problem "no revision needed": it never comes due. */
  no_revision: boolean;
  /** Done in the shared progress but not confirmed on this sheet: shown as todo, one click confirms it here. */
  solved_elsewhere: boolean;
  created_at: string;
}

interface PathItemsResponse {
  path: LearningPath;
  items: PathItem[];
  /** The caller's revision schedule for this path: days per step, e.g. [1, 3, 5, 7]. */
  revision_intervals: number[];
}

export interface UserPathSettings {
  revision_intervals: number[];
}

export interface CreatePathInput {
  name: string;
  description?: string;
  category?: string;
  duration_days?: number;
}

export interface CombinePathsInput {
  name: string;
  path_ids: string[];
  exclude_topic_tags?: string[];
}

export interface AddItemInput {
  title: string;
  category?: string;
  difficulty?: Difficulty;
  external_url?: string;
  day_offset?: number;
  cue_text?: string;
  estimated_minutes?: number;
}

/** Edit request: a cleared planning field is sent as null. */
export interface UpdateItemInput {
  title?: string;
  description?: string;
  category?: string;
  difficulty?: Difficulty;
  item_type?: ItemType;
  /** [], [phase] or [phase, milestone]. */
  group_path?: string[];
  external_url?: string | null;
  day_offset?: number | null;
  cue_text?: string | null;
  estimated_minutes?: number | null;
}

/** Edits one phase ([phase]) or milestone ([phase, milestone]); "" clears the description, 0 a span. */
export interface UpdateGroupInput {
  path: string[];
  name?: string;
  description?: string;
  /** Phases only. */
  estimated_weeks?: number;
  /** Milestones only. */
  estimated_hours?: number;
}

export interface ImportedPathItem {
  title: string;
  category?: string;
  difficulty?: Difficulty;
}

export async function getPublicPaths(): Promise<LearningPath[]> {
  return apiGet<LearningPath[]>("/api/paths/public");
}

export async function getUserPaths(): Promise<UserPathSummary[]> {
  return apiGet<UserPathSummary[]>("/api/user/paths");
}

/** The Discover gallery of published paths. */
export async function getDiscoverPaths(): Promise<LearningPath[]> {
  return apiGet<LearningPath[]>("/api/paths/discover");
}

export async function getGenerateProfileDefaults(): Promise<GenerateProfileDefaults> {
  return apiGet<GenerateProfileDefaults>("/api/user/onboarding");
}

export async function getPathPreview(slug: string): Promise<PathPreview> {
  return apiGet<PathPreview>(`/api/paths/${encodeURIComponent(slug)}`);
}

export async function getPathItems(slug: string): Promise<PathItemsResponse> {
  return apiGet<PathItemsResponse>(`/api/paths/${encodeURIComponent(slug)}/items`);
}

/** How the user likes to see paths, saved on their account; null = never chosen. */
export interface PathPreferences {
  view: "list" | "table" | null;
  group_by: string | null;
  index_view: "cards" | "sheet" | null;
  /** Show study buddies' progress on the path page; null = never chosen (off). */
  show_buddies: boolean | null;
  /** Path-page notices the user closed. */
  dismissed_notices: string[];
}

export async function getPathPreferences(): Promise<PathPreferences> {
  return apiGet<PathPreferences>("/api/paths/preferences");
}

/** One scheduled item of a tracked path (GET /api/paths/today). */
export interface PlanItem {
  item_id: string;
  topic_tag: string;
  title: string;
  cue?: string;
  estimated_minutes?: number;
  skill?: string;
  day_offset: number;
  done: boolean;
  /** The user's own item notes as plain text, one line per block. */
  notes?: string;
}

/** One tracked path's plan for the user's local date: today's items, and earlier ones still open ("carried over", never failed). */
interface DayPlan {
  path_id: string;
  path_slug: string;
  path_title: string;
  day: number;
  local_date: string;
  today: PlanItem[];
  carried_over: PlanItem[];
  /** Waiting on an unfinished day; nothing piles up while paused. */
  paused: boolean;
  paused_since: string | null;
  days_behind: number;
}

export interface TodayResponse {
  paths: DayPlan[];
}

export async function getTodayItems(): Promise<TodayResponse> {
  return apiGet<TodayResponse>("/api/paths/today");
}

type BuddyStatus = "pending" | "accepted" | "cancelled" | "revoked";

/** One study-buddy pair as the caller sees it. */
export interface PathBuddy {
  id: string;
  path_id: string;
  path_title: string;
  role: "inviter" | "invitee";
  status: BuddyStatus;
  display_name: string | null;
  /** The caller shares their notes with the buddy. */
  shares_notes: boolean;
  other_shares_notes: boolean;
  created_at: string;
  responded_at: string | null;
}

export interface BuddyProgress {
  buddy_id: string;
  display_name: string;
  done: number;
  total: number;
  current_day: number;
  today_planned: number;
  today_done: number;
  /** 14 entries, oldest first. */
  last_14_days: { date: string; done: number }[];
  /** Latest finished items, newest first. */
  recent_done: { title: string; date: string }[];
  /** First unfinished item; "" when the path is complete. */
  next_up: string;
  /** Topic tags of the items the buddy finished, and of the first one they have not. */
  done_tags: string[];
  next_tag: string;
  shares_notes: boolean;
  /** Filled only when the buddy shares notes. */
  notes: { item_title: string; notes: string }[];
}

/** What a join link points at, shown before the request is sent. */
export interface BuddyInvitePreview {
  inviter_name: string;
  path_title: string;
  path_slug: string;
  description: string;
  items: number;
}

/** The caller's own join link on a path; token only while it is on. */
export interface BuddyLink {
  enabled: boolean;
  token?: string;
}

/** The caller's live (pending or accepted) buddies on a path, plus their join link. */
export async function getPathBuddies(pathId: string): Promise<{ buddies: PathBuddy[]; link: BuddyLink }> {
  const { buddies, link } = await apiGet<{ buddies: PathBuddy[]; link: BuddyLink }>(`/api/paths/${pathId}/buddies`);
  return { buddies: buddies.filter((b) => b.status === "pending" || b.status === "accepted"), link };
}

export async function getBuddyProgress(pathId: string): Promise<BuddyProgress[]> {
  const { buddies } = await apiGet<{ buddies: BuddyProgress[] }>(`/api/paths/${pathId}/buddies/progress`);
  return buddies;
}

export type BuddyAction = "accept" | "decline" | "cancel" | "revoke";

/** The day's study log text for a path ("" when none). */
export async function getDailyLog(pathId: string): Promise<string> {
  return (await apiGet<{ text: string }>(`/api/paths/${pathId}/daily-log`)).text;
}
