import { toast } from "sonner"
import { DebouncedSaver } from "@/lib/debounced-saver"
import { savePreferencesAction } from "@/app/(app)/settings/preferences/actions"
import { trackSave } from "@/lib/preferences/save-status"
import type { PreferenceValues } from "@/lib/preferences/types"

// What the server is known to hold after this page's own saves; used to roll the screen back when a save fails.
let confirmed: Partial<PreferenceValues> = {}

const saver = new DebouncedSaver<PreferenceValues>(
  trackSave(async (changes) => {
    const result = await savePreferencesAction(changes)
    if (result.ok) confirmed = { ...confirmed, ...changes }
    return result
  }),
  { onError: (message) => toast.error(message) },
)

/** Queues changes: merged with others made within ~400 ms and sent as one request. Browser only. */
export function queuePreferences(changes: Partial<PreferenceValues>, saved: Partial<PreferenceValues>): void {
  saver.queue(changes, saved)
}

export function confirmedPreferences(): Partial<PreferenceValues> {
  return confirmed
}

if (typeof document !== "undefined") {
  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") void saver.flush()
  })
}
