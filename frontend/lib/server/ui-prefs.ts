import "server-only";
import { cookies } from "next/headers";
import { apiGet } from "@/lib/server/api";
import { ACCENT_HEX } from "@/lib/ui-accent";
import {
  DEFAULT_UI_PREFERENCES,
  UI_FONT_OPTIONS,
  UI_FONT_SIZE_MAX,
  UI_FONT_SIZE_MIN,
  UI_LEADING_OPTIONS,
  UI_MOTION_OPTIONS,
  UI_NAV_OPTIONS,
  UI_RADIUS_OPTIONS,
  type UiPreferences,
} from "@/lib/constants";

interface ProfileResponse {
  profile: {
    ui_prefs: {
      density?: string;
      font_size?: number;
      font?: string;
      leading?: string;
      radius?: string;
      motion?: string;
      accent?: string;
      nav?: string;
    } | null;
  };
}

const pick = <T extends { value: string }>(options: readonly T[], value: string | undefined, fallback: T["value"]): T["value"] =>
  options.find((o) => o.value === value)?.value ?? fallback;

/** The signed-in user's saved appearance; defaults when signed out, never saved, or the backend is down. Every value is checked against a fixed allow-list (it is written into an inline script). */
export async function getUiPreferences(): Promise<UiPreferences> {
  if (!(await cookies()).get("access_token")?.value) return DEFAULT_UI_PREFERENCES;
  try {
    const { profile } = await apiGet<ProfileResponse>("/api/user/onboarding");
    const p = profile.ui_prefs ?? {};
    const d = DEFAULT_UI_PREFERENCES;
    // Accounts saved before text size existed only have the density.
    const legacySize = p.density === "comfortable" ? 16 : d.fontSize;
    const size = p.font_size ?? legacySize;
    return {
      fontSize: Number.isInteger(size) && size >= UI_FONT_SIZE_MIN && size <= UI_FONT_SIZE_MAX ? size : d.fontSize,
      font: pick(UI_FONT_OPTIONS, p.font, d.font),
      leading: pick(UI_LEADING_OPTIONS, p.leading, d.leading),
      radius: pick(UI_RADIUS_OPTIONS, p.radius, d.radius),
      motion: pick(UI_MOTION_OPTIONS, p.motion, d.motion),
      accent: p.accent === "ink" || p.accent === "amber" || (p.accent !== undefined && ACCENT_HEX.test(p.accent)) ? p.accent : d.accent,
      nav: pick(UI_NAV_OPTIONS, p.nav, d.nav),
    };
  } catch {
    return DEFAULT_UI_PREFERENCES;
  }
}
