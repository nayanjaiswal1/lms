"use client"

import { Switch } from "@/components/ui/switch"
import { AccessGate } from "@/components/shared/access-gate"
import { SettingsSection } from "@/components/profile/settings-section"
import { PrefRow } from "@/components/preferences/pref-row"
import { useHideKnowledgeChecks, setHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings"
import { FEATURES } from "@/lib/features"
import { NOTIFICATION_LABELS } from "@/lib/constants"
import type { PreferenceValues } from "@/lib/preferences/types"

interface NotificationsPanelProps {
  notifications: PreferenceValues["notifications"]
  onChange: (changes: Partial<PreferenceValues>) => void
}

interface ToggleProps {
  id: string
  label: string
  description: string
  checked: boolean
  onCheckedChange: (checked: boolean) => void
}

function Toggle({ id, label, description, checked, onCheckedChange }: ToggleProps) {
  return (
    <PrefRow description={description} label={label} labelId={`${id}-label`}>
      <Switch aria-labelledby={`${id}-label`} checked={checked} id={id} onCheckedChange={onCheckedChange} />
    </PrefRow>
  )
}

export function NotificationsPanel({ notifications, onChange }: NotificationsPanelProps) {
  // Always sends the whole map: the backend replaces it, and keys the page never shows must survive.
  const set = (key: string) => (value: boolean) => onChange({ notifications: { ...notifications, [key]: value } })
  const hideChecks = useHideKnowledgeChecks()

  return (
    <>
      <SettingsSection description="Choose what reaches you, and where." id="notifications" title="Notifications">
        <div className="divide-y divide-border">
          <Toggle
            checked={notifications.email === true}
            description="Course updates, reminders and account notices."
            id="pref-email"
            label="Email"
            onCheckedChange={set("email")}
          />
          <Toggle
            checked={notifications.push === true}
            description="Alerts on this browser or installed app."
            id="pref-push"
            label="Push"
            onCheckedChange={set("push")}
          />
          <Toggle
            checked={notifications.weekly_recap !== false}
            description="A Monday summary of last week and what is due."
            id="pref-recap"
            label={NOTIFICATION_LABELS.weeklyRecap}
            onCheckedChange={set("weekly_recap")}
          />
          {/* Beta feature: only entitled students see this toggle (mode="hide" renders nothing for anyone else). */}
          <AccessGate feature={FEATURES.REVISION_DIGEST} mode="hide">
            <Toggle
              checked={notifications.revision_digest !== false}
              description="Each night, the cards and problems due for revision."
              id="pref-digest"
              label="Nightly revision digest"
              onCheckedChange={set("revision_digest")}
            />
          </AccessGate>
        </div>
      </SettingsSection>

      <SettingsSection description="How lessons behave in every course." id="courses" title="Courses">
        <Toggle
          checked={!hideChecks}
          description="Show a short check at the end of each lesson. Turn off to complete lessons without answering. Saved on this device."
          id="pref-knowledge-checks"
          label="Knowledge checks"
          onCheckedChange={(show) => setHideKnowledgeChecks(!show)}
        />
      </SettingsSection>
    </>
  )
}
