"use server";

import { apiAction } from "@/lib/server/api";
import { UI_FONT_SIZE_PRESETS, type UiPreferences } from "@/lib/constants";

export async function saveUiPreferencesAction(changes: Partial<UiPreferences>): Promise<{ ok: boolean; error?: string }> {
  const comfortable = UI_FONT_SIZE_PRESETS[1].value;
  const prefs = {
    font_size: changes.fontSize,
    density: changes.fontSize === undefined ? undefined : changes.fontSize >= comfortable ? "comfortable" : "compact",
    font: changes.font,
    leading: changes.leading,
    radius: changes.radius,
    motion: changes.motion,
    accent: changes.accent,
    nav: changes.nav,
  };
  const result = await apiAction("POST", "/api/user/onboarding", { ui_prefs: prefs });
  return { ok: Boolean(result.ok), error: result.error };
}
