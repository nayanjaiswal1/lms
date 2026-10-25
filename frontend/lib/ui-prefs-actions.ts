"use server";

import { apiAction } from "@/lib/server/api";
import type { UiPreferences } from "@/lib/constants";

export async function saveUiPreferencesAction(changes: Partial<UiPreferences>): Promise<{ ok: boolean; error?: string }> {
  const result = await apiAction("POST", "/api/user/onboarding", {
    ui_density: changes.density,
    ui_accent: changes.accent,
    ui_nav: changes.nav,
  });
  return { ok: Boolean(result.ok), error: result.error };
}
