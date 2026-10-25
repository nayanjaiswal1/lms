import "server-only";

import { cache } from "react";

import { getGradingQueue } from "@/lib/assessments/server";
import { FEATURES } from "@/lib/features";
import { getBatchAnalytics, getBatches, getMyBatches } from "@/lib/server/batches";
import type { BatchAnalytics, MemberProgress } from "@/lib/server/batches";
import { getFeatureConfig } from "@/lib/server/features";
import { getMyAvailability, listSessions } from "@/lib/server/sessions";
import { getTicketQueue } from "@/lib/server/tickets";
import { TICKET_KIND } from "@/lib/constants";

// Every mentor-dashboard section reads through these request-scoped loaders, so the
// briefing row and the sections below it share one fetch per resource. Args are
// primitives because React cache() keys on argument identity.

const ANALYTICS_BATCH_LIMIT = 6;
// The briefing needs only the total; the list itself comes from GradingQueue.
const GRADING_LIMIT = 1;
const DAY_MS = 24 * 60 * 60 * 1000;

/** What the viewer may see, resolved once from permission codes in MentorDashboard. */
export interface MentorScope {
  userId: string;
  canTickets: boolean;
  canGrade: boolean;
  /** assessments.view_results: batch progress and analytics. */
  canResults: boolean;
  /** May call /api/batches (view_results or mentoring.manage_batches). */
  canListBatches: boolean;
}

export interface MentorBatch {
  id: string;
  name: string;
  status: string;
  member_count: number;
  unresolved_count: number;
}

export interface BatchPulse {
  batch: MentorBatch;
  analytics: BatchAnalytics;
}

export interface AtRiskStudent extends MemberProgress {
  batch_id: string;
  batch_name: string;
  reason: string;
}

/** /api/batches carries unresolved_count; mentors without a list permission fall back to /api/my/batches. */
export const loadMentorBatches = cache(async (canList: boolean): Promise<MentorBatch[]> => {
  const batches = canList
    ? await getBatches().catch(() => [])
    : (await getMyBatches()).map((b) => ({ ...b, unresolved_count: 0 }));
  return [...batches].sort((a, b) => Number(b.status === "active") - Number(a.status === "active"));
});

export const loadBatchPulse = cache(async (canList: boolean, canResults: boolean): Promise<BatchPulse[]> => {
  if (!canResults) return [];
  const active = (await loadMentorBatches(canList)).filter((b) => b.status === "active").slice(0, ANALYTICS_BATCH_LIMIT);
  const rows = await Promise.all(
    active.map(async (batch) => {
      const analytics = await getBatchAnalytics(batch.id).catch(() => null);
      return analytics ? { batch, analytics } : null;
    }),
  );
  return rows.filter((r) => r !== null);
});

export const loadMentorSessions = cache(async (userId: string) => {
  const features = await getFeatureConfig();
  const enabled =
    features.orgFeatures.includes(FEATURES.SESSION_BOOKING) && features.entitlements.includes(FEATURES.SESSION_BOOKING);
  if (!enabled) return null;
  const [upcoming, past, availability] = await Promise.all([
    listSessions("upcoming"),
    listSessions("past"),
    getMyAvailability().catch(() => null),
  ]);
  const mine = (s: { mentor_id: string }) => s.mentor_id === userId;
  return {
    upcoming: upcoming.filter(mine),
    // A scheduled session whose end has passed still needs completed / no-show.
    needsOutcome: past.filter((s) => mine(s) && s.status === "scheduled"),
    hasAvailability: availability ? availability.rules.some((r) => r.active) : true,
  };
});

export const loadMentorTickets = cache(async (userId: string, canTickets: boolean) => {
  if (!canTickets) return null;
  const tickets = await getTicketQueue(TICKET_KIND.MENTORSHIP).catch(() => null);
  if (!tickets) return null;
  const oldestFirst = [...tickets].sort((a, b) => a.created_at.localeCompare(b.created_at));
  return {
    mine: oldestFirst.filter((t) => t.assigned_to === userId && t.status === "assigned"),
    unclaimed: oldestFirst.filter((t) => t.status === "open" && !t.assigned_to),
  };
});

export const loadGradingQueue = cache(async (canGrade: boolean) =>
  canGrade ? getGradingQueue(GRADING_LIMIT).catch(() => null) : null,
);

function daysSince(iso: string): number {
  return Math.floor((Date.now() - new Date(iso).getTime()) / DAY_MS);
}

// Mirrors the backend buckets (assessment.MemberStatus): no activity at all, or a course completion ratio.
function riskReason(m: MemberProgress): string {
  if (m.courses_enrolled === 0 && m.tests_passed === 0 && m.avg_hints === 0) return "Hasn't started anything yet";
  const completed = `${m.courses_completed} of ${m.courses_enrolled} courses done`;
  if (!m.last_active_at) return completed;
  const idle = daysSince(m.last_active_at);
  return idle >= 7 ? `${completed}, idle ${idle} days` : completed;
}

/** Students not on track across the mentor's batches, least engaged and longest idle first. */
export function atRiskStudents(pulse: BatchPulse[]): AtRiskStudent[] {
  const seen = new Set<string>();
  const rows: AtRiskStudent[] = [];
  for (const { batch, analytics } of pulse) {
    for (const m of analytics.roster) {
      if (m.status === "on_track" || seen.has(m.user_id)) continue;
      seen.add(m.user_id);
      rows.push({ ...m, batch_id: batch.id, batch_name: batch.name, reason: riskReason(m) });
    }
  }
  const idleMs = (m: MemberProgress) => (m.last_active_at ? new Date(m.last_active_at).getTime() : 0);
  return rows.sort(
    (a, b) => Number(b.status === "not_engaged") - Number(a.status === "not_engaged") || idleMs(a) - idleMs(b),
  );
}
