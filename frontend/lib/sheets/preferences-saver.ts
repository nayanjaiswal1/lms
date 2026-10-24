import { toast } from "sonner";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { saveSheetPreferencesAction } from "@/lib/sheets/actions";
import type { SheetPreferences } from "@/lib/server/sheets";

/**
 * Saves the sheet view and grouping the user picks. One saver for the whole tab, because they belong to the user,
 * not to a sheet: flipping the view back and forth, or changing the view and the grouping together, becomes a
 * single request after a short pause, and picking what is already saved sends nothing.
 */
export const sheetPreferencesSaver = new DebouncedSaver<SheetPreferences>(
  async (changes) => {
    const result = await saveSheetPreferencesAction(changes);
    return { ok: Boolean(result.ok), error: result.error };
  },
  { onError: () => toast.error("Couldn't remember your view. It will still show for this visit.") },
);

// A hidden tab may not get another chance to save what is still waiting.
if (typeof document !== "undefined") {
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") void sheetPreferencesSaver.flush();
  });
}
