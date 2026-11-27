import { apiGet } from "@/lib/server/api";
import type { PracticeProblem } from "@/lib/courses/practice-types";
import { readPracticeSettings } from "@/lib/courses/practice-settings";

export function getPracticeProblems(moduleId: string): Promise<PracticeProblem[]> {
  return apiGet<PracticeProblem[]>(`/api/modules/${moduleId}/problems`);
}

/** The learner's saved practice settings and daily streak; the page still works when either fails to load. */
export async function getPracticeAccount() {
  const [saved, streak] = await Promise.all([
    apiGet<{ profile: { ui_prefs: Record<string, unknown> | null } }>("/api/user/onboarding")
      .then((r) => r.profile.ui_prefs)
      .catch(() => null),
    apiGet<{ stats: { current_streak_days: number } | null }>("/api/profile/me")
      .then((r) => r.stats?.current_streak_days ?? 0)
      .catch(() => null),
  ]);
  return { settings: readPracticeSettings(saved), streak };
}
