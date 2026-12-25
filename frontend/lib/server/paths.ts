import "server-only";

import type { JSONContent } from "@tiptap/react";
import { apiGet } from "@/lib/server/api";

type PathStatus = "generating" | "active" | "completed" | "archived" | "failed";
export type ItemType = "course" | "lab" | "dsa_problem" | "project" | "reading" | "quiz";

export interface GroupMeta {
  description?: string | null;
  estimated_weeks?: number | null;
  estimated_hours?: number | null;
  icon?: string | null;
}

export type { ProgressStatus } from "@/lib/paths/status";
import type { ProgressStatus } from "@/lib/paths/status";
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
  is_ahead?: boolean;
  weeks_remaining?: number;
  group_meta?: Record<string, GroupMeta>;
  icon?: string | null;
  duration_days?: number | null;
  shared_start_on?: string | null;
  started_on?: string | null;
  remind_time?: string | null;
  current_day?: number;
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
  shared_start_on?: string;
  name?: string;
  description?: string;
  status?: "active" | "archived";
  is_public?: boolean;
  duration_days?: number;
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
  group_path?: string[];
  description?: string | null;
  item_type?: ItemType | null;
  resource_type?: "course" | "lab" | "question" | null;
  resource_id?: string | null;
  resource_title?: string | null;
  resource_slug?: string | null;
  estimated_minutes?: number | null;
  day_offset?: number | null;
  cue_text?: string | null;
  due_on?: string | null;
  metadata?: Record<string, unknown> | null;
  status: ProgressStatus;
  solved_at: string | null;
  revision_at: string | null;
  review_count: number;
  reviews: string[];
  notes: JSONContent;
  is_starred: boolean;
  no_revision: boolean;
  subject?: string;
  created_at: string;
}

interface PathItemsResponse {
  path: LearningPath;
  items: PathItem[];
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

export interface UpdateItemInput {
  title?: string;
  description?: string;
  category?: string;
  difficulty?: Difficulty;
  item_type?: ItemType;
  group_path?: string[];
  external_url?: string | null;
  day_offset?: number | null;
  cue_text?: string | null;
  estimated_minutes?: number | null;
}

export interface UpdateGroupInput {
  path: string[];
  name?: string;
  description?: string;
  estimated_weeks?: number;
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

export interface PathPreferences {
  view: "list" | "table" | null;
  group_by: string | null;
  index_view: "cards" | "sheet" | null;
  show_buddies: boolean | null;
  dismissed_notices: string[];
}

export async function getPathPreferences(): Promise<PathPreferences> {
  return apiGet<PathPreferences>("/api/paths/preferences");
}

export interface PlanItem {
  item_id: string;
  topic_tag: string;
  title: string;
  cue?: string;
  estimated_minutes?: number;
  skill?: string;
  day_offset: number;
  done: boolean;
  notes?: string;
}

interface DayPlan {
  path_id: string;
  path_slug: string;
  path_title: string;
  day: number;
  local_date: string;
  today: PlanItem[];
  carried_over: PlanItem[];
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

export interface PathBuddy {
  id: string;
  path_id: string;
  path_title: string;
  role: "inviter" | "invitee";
  status: BuddyStatus;
  display_name: string | null;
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
  last_14_days: { date: string; done: number }[];
  recent_done: { title: string; date: string }[];
  next_up: string;
  done_tags: string[];
  next_tag: string;
  shares_notes: boolean;
  notes: { item_title: string; notes: string }[];
}

export interface BuddyInvitePreview {
  inviter_name: string;
  path_title: string;
  path_slug: string;
  description: string;
  items: number;
}

export interface BuddyLink {
  enabled: boolean;
  token?: string;
}

export async function getPathBuddies(pathId: string): Promise<{ buddies: PathBuddy[]; link: BuddyLink }> {
  const { buddies, link } = await apiGet<{ buddies: PathBuddy[]; link: BuddyLink }>(`/api/paths/${pathId}/buddies`);
  return { buddies: buddies.filter((b) => b.status === "pending" || b.status === "accepted"), link };
}

export async function getBuddyProgress(pathId: string): Promise<BuddyProgress[]> {
  const { buddies } = await apiGet<{ buddies: BuddyProgress[] }>(`/api/paths/${pathId}/buddies/progress`);
  return buddies;
}

export type BuddyAction = "accept" | "decline" | "cancel" | "revoke";

export interface PathCohort {
  people: number;
  days: { day: number; finished_pct: number }[];
}

export async function getPathCohort(pathId: string): Promise<PathCohort> {
  return apiGet<PathCohort>(`/api/paths/${pathId}/cohort`);
}

export async function getDailyLog(pathId: string): Promise<string> {
  return (await apiGet<{ text: string }>(`/api/paths/${pathId}/daily-log`)).text;
}
