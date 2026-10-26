import "server-only";

import { buildLoadItems } from "@/lib/learning-load/load";
import type { LearningLoad } from "@/lib/learning-load/load";
import { apiGet } from "@/lib/server/api";
import { getEnrollments } from "@/lib/server/courses";
import type { Enrollment } from "@/lib/server/courses";
import { getUserPaths } from "@/lib/server/paths";
import type { UserPathSummary } from "@/lib/server/paths";

interface ProfilePrefs {
  profile: { ui_prefs: { focus_nudge?: string } | null };
}

/** False once the learner chose "Don't show this again". */
export async function fetchFocusRemind(): Promise<boolean> {
  const prefs = await apiGet<ProfilePrefs>("/api/user/onboarding").catch(() => null);
  return prefs?.profile.ui_prefs?.focus_nudge !== "off";
}

/** Everything the learner has in progress plus whether they still want the reminder. Paths off → courses only. */
export async function fetchLearningLoad(): Promise<LearningLoad> {
  const [enrollments, tracked, remind] = await Promise.all([
    getEnrollments().catch((): Enrollment[] => []),
    getUserPaths().catch((): UserPathSummary[] => []),
    fetchFocusRemind(),
  ]);
  return { items: buildLoadItems(enrollments, tracked), remind };
}
