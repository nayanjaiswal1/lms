import "server-only";

import { cache } from "react";

import { resourceHref } from "@/components/paths/module-meta";
import { getMyAssessments } from "@/lib/assessments/server";
import type { AssignedAssessment } from "@/lib/assessments/types";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import type { CalendarEvent } from "@/lib/calendar/types";
import { weekActivity } from "@/lib/dashboard/learner-next";
import { buildLoadItems } from "@/lib/learning-load/load";
import type { LearningLoad } from "@/lib/learning-load/load";
import { fetchFocusRemind } from "@/lib/learning-load/server";
import type { Translate } from "@/lib/i18n/translate";
import { FEATURES } from "@/lib/features";
import { buildRoadmapTree, nextModule } from "@/lib/paths/roadmap-tree";
import { fetchMyProfile } from "@/lib/profile/server";
import ROUTES from "@/lib/routes";
import { getActivity } from "@/lib/server/activity";
import { listEventsAction } from "@/lib/server/calendar";
import { getEnrollments } from "@/lib/server/courses";
import type { Enrollment } from "@/lib/server/courses";
import { getFeatureConfig } from "@/lib/server/features";
import { getPathItems, getUserPaths } from "@/lib/server/paths";
import { isGenerated } from "@/lib/paths/generated";
import type { PathItem, UserPathSummary } from "@/lib/server/paths";
import { getMyPermissions } from "@/lib/server/permissions";
import { getI18n } from "@/lib/server/i18n";
import { getDueCards, getStrugglingCards } from "@/lib/server/srs";
import { isDone } from "@/lib/paths/status";

const TRACK_ROWS_PER_KIND = 3;
const REVISION_SCAN_LIMIT = 8;
const UPCOMING_EVENTS_WINDOW_DAYS = 7;
const UPCOMING_LIMIT = 5;
const ACTIVITY_SCAN_LIMIT = 200;
const DAY_MS = 24 * 60 * 60 * 1000;

export interface TrackRow {
  key: string;
  kind: "roadmap" | "list";
  title: string;
  next: string | null;
  meta: string;
  pct: number;
  href: string;
  continueHref: string;
}

export interface RevisionDue {
  slug: string;
  name: string;
  count: number;
}

export type UpcomingItem =
  | { kind: "assessment"; sortTime: number; assessment: AssignedAssessment }
  | { kind: "event"; sortTime: number; event: CalendarEvent };

function lastActivity(e: Enrollment): number {
  const touched = e.progress.last_activity_at ? new Date(e.progress.last_activity_at).getTime() : 0;
  return Math.max(new Date(e.enrolled_at).getTime(), touched);
}

export const loadEnrollments = cache(async (): Promise<Enrollment[]> => {
  const enrollments = await getEnrollments().catch((): Enrollment[] => []);
  return [...enrollments].sort((a, b) => lastActivity(b) - lastActivity(a));
});

const loadProfile = cache(fetchMyProfile);

const loadTrackedPaths = cache(async () => getUserPaths().catch((): UserPathSummary[] => []));

export const loadLearningLoad = cache(async (): Promise<LearningLoad> => {
  const [enrollments, tracked, remind] = await Promise.all([loadEnrollments(), loadTrackedPaths(), fetchFocusRemind()]);
  return { items: buildLoadItems(enrollments, tracked), remind };
});

export const loadToday = cache(async (): Promise<string> => {
  const tz = (await loadProfile())?.timezone ?? undefined;
  try {
    return new Intl.DateTimeFormat("en-CA", { timeZone: tz, year: "numeric", month: "2-digit", day: "2-digit" }).format(new Date());
  } catch {
    return new Date().toISOString().slice(0, 10);
  }
});

export const loadWeek = cache(async () => {
  const [today, activity] = await Promise.all([loadToday(), getActivity({ limit: ACTIVITY_SCAN_LIMIT }).catch(() => null)]);
  if (!activity) return null;
  return weekActivity(new Set(activity.items.map((e) => e.day)), today);
});

export const loadDueCards = cache(async () => getDueCards().catch(() => null));

export const loadStrugglingCards = cache(getStrugglingCards);

function roadmapRow(r: UserPathSummary, items: PathItem[] | null, t: Translate["t"]): TrackRow {
  const next = items ? nextModule(buildRoadmapTree(items, r.group_meta)) : null;
  return {
    key: `r-${r.id}`,
    kind: "roadmap",
    title: r.name,
    next: next
      ? `${next.milestone.title ? `${next.milestone.title}: ` : ""}${next.item.title}${next.item.estimated_minutes ? ` · ${t("{count} min", { count: next.item.estimated_minutes })}` : ""}`
      : null,
    meta: `${t("{done}/{total} modules", { done: r.solved_count, total: r.item_count })}${r.is_behind ? ` · ${t("behind plan")}` : ""}`,
    pct: Math.round(r.progress_pct ?? (r.item_count ? (r.solved_count / r.item_count) * 100 : 0)),
    href: ROUTES.learningPath(r.slug),
    continueHref: (next && resourceHref(next.item)) ?? ROUTES.learningPath(r.slug),
  };
}

function listRow(s: UserPathSummary, items: PathItem[] | null, { t, text }: Translate): TrackRow {
  const item = items?.find((i) => !isDone(i.status));
  return {
    key: `s-${s.id}`,
    kind: "list",
    title: s.name,
    next: item ? `${item.title}${item.difficulty ? ` · ${text(item.difficulty)}` : ""}` : null,
    meta: t("{done}/{total} solved", { done: s.solved_count, total: s.item_count }),
    pct: s.item_count ? Math.round((s.solved_count / s.item_count) * 100) : 0,
    href: ROUTES.learningPath(s.slug),
    continueHref: item?.external_url ?? ROUTES.learningPath(s.slug),
  };
}

function revisionsDue(items: PathItem[], today: string): number {
  return items.filter((i) => isDone(i.status) && !i.no_revision && i.revision_at && i.revision_at.slice(0, 10) <= today).length;
}

export const loadTracks = cache(async () => {
  const [perms, { orgFeatures, entitlements }] = await Promise.all([getMyPermissions(), getFeatureConfig()]);
  const enabled = orgFeatures.includes(FEATURES.PATH_TRACKER) && entitlements.includes(FEATURES.PATH_TRACKER);
  if (!enabled || !perms.includes(PERMISSIONS.CONTENT.PATHS)) return null;

  const [tracked, today, i18n] = await Promise.all([loadTrackedPaths(), loadToday(), getI18n()]);
  const relevant = tracked.filter((s) => s.status === "active");
  const scanned = relevant.slice(0, REVISION_SCAN_LIMIT);
  const itemsBySlug = new Map(
    await Promise.all(scanned.map(async (s) => [s.slug, (await getPathItems(s.slug).catch(() => null))?.items ?? null] as const)),
  );
  const items = (s: UserPathSummary) => itemsBySlug.get(s.slug) ?? null;

  const rows = [
    ...relevant.filter(isGenerated).slice(0, TRACK_ROWS_PER_KIND).map((r) => roadmapRow(r, items(r), i18n.t)),
    ...relevant.filter((s) => !isGenerated(s) && s.solved_count < s.item_count).slice(0, TRACK_ROWS_PER_KIND).map((s) => listRow(s, items(s), i18n)),
  ];
  const revisions: RevisionDue[] = scanned
    .map((s) => ({ slug: s.slug, name: s.name, count: revisionsDue(items(s) ?? [], today) }))
    .filter((r) => r.count > 0)
    .sort((a, b) => b.count - a.count);
  return { rows, revisions };
});

export function assessmentHref(a: AssignedAssessment): string | null {
  if (a.active_attempt_id) return ROUTES.assessmentTake(a.id);
  if (a.evaluating_attempt_id) return ROUTES.assessmentResult(a.evaluating_attempt_id);
  if (a.attempts_used < a.max_attempts) return ROUTES.assessmentTake(a.id);
  return null;
}

async function upcomingAssessments(): Promise<AssignedAssessment[]> {
  const assessments = await getMyAssessments().catch((): AssignedAssessment[] => []);
  return assessments.filter((a) => a.status !== "archived" && a.status !== "completed" && !(a.attempts_used >= a.max_attempts && a.best_passed));
}

async function upcomingEvents(): Promise<CalendarEvent[]> {
  const from = new Date();
  const to = new Date(from.getTime() + UPCOMING_EVENTS_WINDOW_DAYS * DAY_MS);
  const result = await listEventsAction(from.toISOString(), to.toISOString());
  if (!result.ok || !result.data) return [];
  return result.data.filter((e) => e.status === "scheduled" && !e.is_virtual);
}

export const loadUpcoming = cache(async (): Promise<UpcomingItem[]> => {
  const [assessments, events] = await Promise.all([upcomingAssessments(), upcomingEvents()]);
  const items: UpcomingItem[] = [
    ...assessments.map((assessment) => ({
      kind: "assessment" as const,
      sortTime: assessment.ends_at ? new Date(assessment.ends_at).getTime() : Infinity,
      assessment,
    })),
    ...events.map((event) => ({ kind: "event" as const, sortTime: new Date(event.starts_at).getTime(), event })),
  ];
  return items.sort((a, b) => a.sortTime - b.sortTime).slice(0, UPCOMING_LIMIT);
});
