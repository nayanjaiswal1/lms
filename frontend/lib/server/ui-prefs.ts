import "server-only";
import { cache } from "react";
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

interface SavedUiPrefs {
  density?: string;
  font_size?: number;
  font?: string;
  leading?: string;
  radius?: string;
  motion?: string;
  accent?: string;
  nav?: string;
  knowledge_checks?: string;
  locale?: string;
  leaderboard_name?: string;
}

interface ProfileResponse {
  profile: { ui_prefs: SavedUiPrefs | null };
}

const fetchSavedUiPrefs = cache(async (): Promise<SavedUiPrefs | null> => {
  if (!(await cookies()).get("access_token")?.value) return null;
  try {
    const { profile } = await apiGet<ProfileResponse>("/api/user/onboarding");
    return profile.ui_prefs ?? {};
  } catch {
    return null;
  }
});

export async function getAccountLocale(): Promise<string | null> {
  return (await fetchSavedUiPrefs())?.locale ?? null;
}

export async function getKnowledgeChecksHidden(): Promise<boolean> {
  return (await fetchSavedUiPrefs())?.knowledge_checks === "off";
}

export async function getLeaderboardNameShown(): Promise<boolean> {
  return (await fetchSavedUiPrefs())?.leaderboard_name === "on";
}

const pick = <T extends { value: string }>(options: readonly T[], value: string | undefined, fallback: T["value"]): T["value"] =>
  options.find((o) => o.value === value)?.value ?? fallback;

export async function getUiPreferences(): Promise<UiPreferences> {
  const p = await fetchSavedUiPrefs();
  const d = DEFAULT_UI_PREFERENCES;
  if (!p) return d;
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
}
