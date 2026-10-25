"use server";

import { apiAction } from "@/lib/server/api";
import { UI_FONT_SIZE_PRESETS, type UiPreferences } from "@/lib/constants";

/** Saves appearance fields in one request (one statement on the backend). Omitted fields stay as they are. */
export async function saveUiPreferencesAction(changes: Partial<UiPreferences>): Promise<{ ok: boolean; error?: string }> {
  const comfortable = UI_FONT_SIZE_PRESETS[1].value;
  const result = await apiAction("POST", "/api/user/onboarding", {
    ui_font_size: changes.fontSize,
    // Older clients and exports still read the density: keep it in step with the text size.
    ui_density: changes.fontSize === undefined ? undefined : changes.fontSize >= comfortable ? "comfortable" : "compact",
    ui_font: changes.font,
    ui_leading: changes.leading,
    ui_radius: changes.radius,
    ui_motion: changes.motion,
    ui_accent: changes.accent,
    ui_nav: changes.nav,
  });
  return { ok: Boolean(result.ok), error: result.error };
}
