import { toast } from "sonner";
import { DebouncedSaver } from "@/lib/debounced-saver";
import type { UiPreferences } from "@/lib/constants";
import { saveUiPreferencesAction } from "@/lib/ui-prefs-actions";
import { setAccent } from "@/lib/ui-accent";
import { trackSave } from "@/lib/preferences/save-status";

const saver = new DebouncedSaver<UiPreferences>(trackSave(saveUiPreferencesAction), { onError: (message) => toast.error(message) });

/** Puts appearance choices on `<html>` (the attributes and size the root layout sets) without saving. Browser only. */
export function showUiPreferences(changes: Partial<UiPreferences>): void {
  const root = document.documentElement;
  if (changes.fontSize) root.style.fontSize = `${(changes.fontSize / 16) * 100}%`;
  if (changes.font) root.dataset.font = changes.font;
  if (changes.leading) root.dataset.leading = changes.leading;
  if (changes.radius) root.dataset.radius = changes.radius;
  if (changes.motion) root.dataset.motion = changes.motion;
  if (changes.accent) setAccent(root, changes.accent);
  if (changes.nav) root.dataset.nav = changes.nav;
}

/** Shows the changes at once and saves them to the account, debounced (quick toggles such as the nav switch). Browser only. */
export function applyUiPreferences(changes: Partial<UiPreferences>, saved: Partial<UiPreferences> = {}): void {
  showUiPreferences(changes);
  saver.queue(changes, saved);
}

/** The navigation layout now on `<html>`. */
export function currentNav(): UiPreferences["nav"] {
  return document.documentElement.dataset.nav === "top" ? "top" : "sidebar";
}
