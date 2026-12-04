import { toast } from "sonner";
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver";
import { savePathPreferencesAction } from "@/lib/paths/actions";
import type { PathPreferences } from "@/lib/server/paths";

export const pathPreferencesSaver = new DebouncedSaver<PathPreferences>(
  async (changes) => {
    const result = await savePathPreferencesAction(changes);
    return { ok: Boolean(result.ok), error: result.error };
  },
  { onError: () => toast.error("Couldn't remember your view. It will still show for this visit.") },
);

if (typeof document !== "undefined") pathPreferencesSaver.flushWhenHidden();
