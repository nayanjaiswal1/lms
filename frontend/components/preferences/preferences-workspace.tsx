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
  pushPublicKey: string | null
}

export function PreferencesWorkspace({ saved, ui, timezones, pushPublicKey }: PreferencesWorkspaceProps) {
  const [edited, setEdited] = useState(saved)
  const failed = useSaveState() === "error"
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
      <NotificationsPanel notifications={values.notifications} pushPublicKey={pushPublicKey} onChange={change} />
    </div>
  )
}
