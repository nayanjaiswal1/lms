import { EDITOR_FONT_SIZES, EDITOR_SETTINGS_DEFAULTS, EDITOR_TAB_SIZES } from "@/lib/labs/editor-settings";

export const PRACTICE_TIMER_MINUTES = [10, 15, 20, 25, 30, 45, 60, 90, 120] as const;

type OnOff = "on" | "off";

export interface PracticeSettings {
  practice_layout: "default" | "leet";
  practice_buttons: "toolbar" | "editor";
  practice_font_size: number;
  practice_tab_size: number;
  practice_word_wrap: OnOff;
  practice_minimap: OnOff;
  practice_shortcuts: OnOff;
  practice_vim: OnOff;
  practice_timer: "stopwatch" | "countdown";
  practice_timer_minutes: number;
}

export const PRACTICE_SETTINGS_DEFAULTS: PracticeSettings = {
  practice_layout: "default",
  practice_buttons: "toolbar",
  practice_font_size: 13,
  practice_tab_size: EDITOR_SETTINGS_DEFAULTS.tabSize,
  practice_word_wrap: "on",
  practice_minimap: "off",
  practice_shortcuts: "on",
  practice_vim: "off",
  practice_timer: "stopwatch",
  practice_timer_minutes: 30,
};

const ALLOWED: { [K in keyof PracticeSettings]: readonly PracticeSettings[K][] } = {
  practice_layout: ["default", "leet"],
  practice_buttons: ["toolbar", "editor"],
  practice_font_size: EDITOR_FONT_SIZES,
  practice_tab_size: EDITOR_TAB_SIZES,
  practice_word_wrap: ["on", "off"],
  practice_minimap: ["on", "off"],
  practice_shortcuts: ["on", "off"],
  practice_vim: ["on", "off"],
  practice_timer: ["stopwatch", "countdown"],
  practice_timer_minutes: PRACTICE_TIMER_MINUTES,
};

export function readPracticeSettings(saved: Record<string, unknown> | null | undefined): PracticeSettings {
  const entries = Object.entries(PRACTICE_SETTINGS_DEFAULTS).map(([key, fallback]) => {
    const value = saved?.[key];
    return [key, (ALLOWED[key as keyof PracticeSettings] as readonly unknown[]).includes(value) ? value : fallback];
  });
  return Object.fromEntries(entries) as PracticeSettings;
}
