import { toast } from "sonner";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { savePathPreferencesAction } from "@/lib/paths/actions";
import type { PathPreferences } from "@/lib/server/paths";

/**
 * Saves the path view and grouping the user picks. One saver for the whole tab, because they belong to the user,
 * not to a path: flipping the view back and forth, or changing the view and the grouping together, becomes a
 * single request after a short pause, and picking what is already saved sends nothing.
 */
export const pathPreferencesSaver = new DebouncedSaver<PathPreferences>(
  async (changes) => {
    const result = await savePathPreferencesAction(changes);
    return { ok: Boolean(result.ok), error: result.error };
  },
  { onError: () => toast.error("Couldn't remember your view. It will still show for this visit.") },
);

// A hidden tab may not get another chance to save what is still waiting.
if (typeof document !== "undefined") {
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") void pathPreferencesSaver.flush();
  });
}
