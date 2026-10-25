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
    ui_density: string | null;
    ui_font_size: number | null;
    ui_font: string | null;
    ui_leading: string | null;
    ui_radius: string | null;
    ui_motion: string | null;
    ui_accent: string | null;
    ui_nav: string | null;
  };
}

const pick = <T extends { value: string }>(options: readonly T[], value: string | null, fallback: T["value"]): T["value"] =>
  options.find((o) => o.value === value)?.value ?? fallback;

/** The signed-in user's saved appearance; defaults when signed out, never saved, or the backend is down. Every value is checked against a fixed allow-list (it is written into an inline script). */
export async function getUiPreferences(): Promise<UiPreferences> {
  if (!(await cookies()).get("access_token")?.value) return DEFAULT_UI_PREFERENCES;
  try {
    const { profile: p } = await apiGet<ProfileResponse>("/api/user/onboarding");
    const d = DEFAULT_UI_PREFERENCES;
    // Accounts saved before text size existed only have the density.
    const legacySize = p.ui_density === "comfortable" ? 16 : d.fontSize;
    const size = p.ui_font_size ?? legacySize;
    return {
      fontSize: Number.isInteger(size) && size >= UI_FONT_SIZE_MIN && size <= UI_FONT_SIZE_MAX ? size : d.fontSize,
      font: pick(UI_FONT_OPTIONS, p.ui_font, d.font),
      leading: pick(UI_LEADING_OPTIONS, p.ui_leading, d.leading),
      radius: pick(UI_RADIUS_OPTIONS, p.ui_radius, d.radius),
      motion: pick(UI_MOTION_OPTIONS, p.ui_motion, d.motion),
      accent: p.ui_accent === "ink" || p.ui_accent === "amber" || (p.ui_accent !== null && ACCENT_HEX.test(p.ui_accent)) ? p.ui_accent : d.accent,
      nav: pick(UI_NAV_OPTIONS, p.ui_nav, d.nav),
    };
  } catch {
    return DEFAULT_UI_PREFERENCES;
  }
}
