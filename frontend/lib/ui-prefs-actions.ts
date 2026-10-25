"use server";

import { apiAction } from "@/lib/server/api";
import { UI_FONT_SIZE_PRESETS, type UiPreferences } from "@/lib/constants";

/** Saves appearance fields in one request (one statement on the backend). Omitted fields stay as they are. */
export async function saveUiPreferencesAction(changes: Partial<UiPreferences>): Promise<{ ok: boolean; error?: string }> {
  const comfortable = UI_FONT_SIZE_PRESETS[1].value;
  // Keys are registered on the backend (onboarding uiPrefSpecs); only the ones being changed are sent.
  const prefs = {
    font_size: changes.fontSize,
    // Older clients and exports still read the density: keep it in step with the text size.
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
