import type { UiPreferences } from "@/lib/constants";
import { setAccent } from "@/lib/ui-accent";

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
