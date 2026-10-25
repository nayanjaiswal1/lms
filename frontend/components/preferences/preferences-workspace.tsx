"use client"

import { useState } from "react"
import { AppearancePanel } from "@/components/preferences/appearance-panel"
import { LearningPanel } from "@/components/preferences/learning-panel"
import { NotificationsPanel } from "@/components/preferences/notifications-panel"
import { SaveStatus } from "@/components/preferences/save-status"
import { SchedulePanel } from "@/components/preferences/schedule-panel"
import { confirmedPreferences, queuePreferences } from "@/lib/preferences/saver"
import { useSaveState } from "@/lib/preferences/save-status"
import type { UiPreferences } from "@/lib/constants"
import type { PreferenceValues } from "@/lib/preferences/types"

interface PreferencesWorkspaceProps {
  saved: PreferenceValues
  ui: UiPreferences
  timezones: readonly string[]
}

/** Holds the editable copy of the account preferences; every change shows at once and saves in the background. */
export function PreferencesWorkspace({ saved, ui, timezones }: PreferencesWorkspaceProps) {
  const [edited, setEdited] = useState(saved)
  const failed = useSaveState() === "error"
  // After a failed save the screen goes back to what the server holds.
  const values = failed ? { ...saved, ...confirmedPreferences() } : edited

  function change(changes: Partial<PreferenceValues>) {
    setEdited({ ...values, ...changes })
    queuePreferences(changes, saved)
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-end">
        <SaveStatus />
      </div>
      <AppearancePanel saved={ui} />
      <LearningPanel values={values} onChange={change} />
      <SchedulePanel timezones={timezones} values={values} onChange={change} />
      <NotificationsPanel notifications={values.notifications} onChange={change} />
    </div>
  )
}
