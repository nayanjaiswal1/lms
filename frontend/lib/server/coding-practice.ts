import { apiAction, apiGet, type ActionResult } from "@/lib/server/api";
import type { PracticeProblem } from "@/lib/courses/practice-types";
import { readPracticeSettings } from "@/lib/courses/practice-settings";

export function getPracticeProblems(moduleId: string): Promise<ActionResult<PracticeProblem[]>> {
  return apiAction<PracticeProblem[]>("GET", `/api/modules/${moduleId}/problems`);
}

const PERMISSION_DENIED = "insufficient permissions";

export function practiceLoadMessage(result: ActionResult<PracticeProblem[]>): string {
  if (result.status === 403 && result.error === PERMISSION_DENIED) return "Your account doesn't include coding practice. Ask an admin of your organization to give your role access.";
  if (result.status !== undefined && result.status < 500 && result.error) return result.error;
  return "Couldn't load the problems because the server didn't respond. Reload the page to try again.";
}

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
