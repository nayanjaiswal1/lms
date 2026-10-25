import "server-only";
import { cookies } from "next/headers";
import { apiGet } from "@/lib/server/api";
import { DEFAULT_UI_PREFERENCES, UI_ACCENT_OPTIONS, UI_DENSITY_OPTIONS, UI_NAV_OPTIONS, type UiPreferences } from "@/lib/constants";

interface ProfileResponse {
  profile: { ui_density: string | null; ui_accent: string | null; ui_nav: string | null };
}

/** The signed-in user's saved density and accent; defaults when signed out, never saved, or the backend is down. */
export async function getUiPreferences(): Promise<UiPreferences> {
  if (!(await cookies()).get("access_token")?.value) return DEFAULT_UI_PREFERENCES;
  try {
    const { profile } = await apiGet<ProfileResponse>("/api/user/onboarding");
    return {
      density: UI_DENSITY_OPTIONS.find((o) => o.value === profile.ui_density)?.value ?? DEFAULT_UI_PREFERENCES.density,
      accent: UI_ACCENT_OPTIONS.find((o) => o.value === profile.ui_accent)?.value ?? DEFAULT_UI_PREFERENCES.accent,
      nav: UI_NAV_OPTIONS.find((o) => o.value === profile.ui_nav)?.value ?? DEFAULT_UI_PREFERENCES.nav,
    };
  } catch {
    return DEFAULT_UI_PREFERENCES;
  }
}
