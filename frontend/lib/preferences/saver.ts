import { toast } from "sonner"
import { DebouncedSaver } from "@nayanjaiswal1/kit/lib/debounced-saver"
import { savePreferencesAction } from "@/app/(app)/settings/preferences/actions"
import { trackSave } from "@/lib/preferences/save-status"
import type { PreferenceValues } from "@/lib/preferences/types"

let confirmed: Partial<PreferenceValues> = {}

const saver = new DebouncedSaver<PreferenceValues>(
  trackSave(async (changes) => {
    const result = await savePreferencesAction(changes)
    if (result.ok) confirmed = { ...confirmed, ...changes }
    return result
  }),
  { onError: (message) => toast.error(message) },
)

export function queuePreferences(changes: Partial<PreferenceValues>, saved: Partial<PreferenceValues>): void {
  saver.queue(changes, saved)
}

export function confirmedPreferences(): Partial<PreferenceValues> {
  return confirmed
}

if (typeof document !== "undefined") saver.flushWhenHidden()
