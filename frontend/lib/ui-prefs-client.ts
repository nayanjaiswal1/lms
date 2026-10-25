import { toast } from "sonner";
import { DebouncedSaver } from "@/lib/debounced-saver";
import type { UiPreferences } from "@/lib/constants";
import { saveUiPreferencesAction } from "@/lib/ui-prefs-actions";

const saver = new DebouncedSaver<UiPreferences>(saveUiPreferencesAction, { onError: (message) => toast.error(message) });

/** Applies preference changes to `<html>` at once (the attributes the root layout sets) and saves them to the account, debounced. Browser only. */
export function applyUiPreferences(changes: Partial<UiPreferences>, saved: Partial<UiPreferences> = {}): void {
  const root = document.documentElement.dataset;
  if (changes.density) root.density = changes.density;
  if (changes.accent) root.accent = changes.accent;
  if (changes.nav) root.nav = changes.nav;
  saver.queue(changes, saved);
}

/** The navigation layout now on `<html>`. */
export function currentNav(): UiPreferences["nav"] {
  return document.documentElement.dataset.nav === "top" ? "top" : "sidebar";
}
