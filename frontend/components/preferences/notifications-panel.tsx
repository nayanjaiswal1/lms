"use client"

import dynamic from "next/dynamic"
import { Suspense } from "react"
import { Switch } from "@nayanjaiswal1/kit/ui/switch"
import { AccessGate } from "@/components/shared/access-gate"
import { SettingsSection } from "@/components/profile/settings-section"
import { NotificationChannelMatrix } from "@/components/preferences/notification-channel-matrix"
import { PrefRow } from "@/components/preferences/pref-row"
import { QuietHoursRow } from "@/components/preferences/quiet-hours-row"
import { useHideKnowledgeChecks, useSetHideKnowledgeChecks } from "@/lib/courses/knowledge-check-settings"
import { usePermissions } from "@/lib/auth/permissions"
import { PERMISSIONS } from "@/lib/auth/permission-codes"
import { FEATURES } from "@/lib/features"
import { NOTIFICATION_LABELS } from "@/lib/constants"
import type { PreferenceValues } from "@/lib/preferences/types"
import { useI18n } from "@/lib/i18n/context"

const PushDeviceRow = dynamic(
  () => import("@/components/preferences/push-device-row").then((m) => m.PushDeviceRow),
  { ssr: false },
)

interface NotificationsPanelProps {
  notifications: PreferenceValues["notifications"]
  pushPublicKey: string | null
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

export function NotificationsPanel({ notifications, pushPublicKey, onChange }: NotificationsPanelProps) {
  const { t } = useI18n()
  const set = (key: string) => (value: boolean) => onChange({ notifications: { ...notifications, [key]: value } })
  const canViewReports = usePermissions().has(PERMISSIONS.ADMIN.VIEW_REPORTS)
  const hideChecks = useHideKnowledgeChecks()
  const setHideKnowledgeChecks = useSetHideKnowledgeChecks()

  return (
    <>
      <SettingsSection description={t("Choose what reaches you, and where. Your inbox always keeps every notice.")} id="notifications" title={t("Notifications")}>
        <div className="divide-y divide-border">
          {pushPublicKey && (
            <Suspense fallback={null}>
              <PushDeviceRow publicKey={pushPublicKey} />
            </Suspense>
          )}
          <div className="py-4 first:pt-0">
            <NotificationChannelMatrix
              notifications={notifications}
              showPush={pushPublicKey !== null}
              onToggle={(key, on) => set(key)(on)}
            />
          </div>
          {pushPublicKey && (
            <QuietHoursRow
              end={notifications.quiet_end}
              start={notifications.quiet_start}
              onChange={(quiet_start, quiet_end) => onChange({ notifications: { ...notifications, quiet_start, quiet_end } })}
            />
          )}
          <Toggle
            checked={notifications.weekly_recap !== false}
            description={t("A Monday summary of last week and what is due.")}
            id="pref-recap"
            label={t(NOTIFICATION_LABELS.weeklyRecap)}
            onCheckedChange={set("weekly_recap")}
          />
          {canViewReports && (
            <Toggle
              checked={notifications.monthly_report !== false}
              description={t("Active learners, completions and revenue for your organization, on the 1st.")}
              id="pref-monthly-report"
              label={t("Monthly organization report")}
              onCheckedChange={set("monthly_report")}
            />
          )}
          <AccessGate feature={FEATURES.REVISION_DIGEST} mode="hide">
            <Toggle
              checked={notifications.revision_digest !== false}
              description={t(NOTIFICATION_LABELS.dailyRecapDescription)}
              id="pref-digest"
              label={t(NOTIFICATION_LABELS.dailyRecap)}
              onCheckedChange={set("revision_digest")}
            />
          </AccessGate>
        </div>
      </SettingsSection>

      <SettingsSection description={t("How lessons behave in every course.")} id="courses" title={t("Courses")}>
        <Toggle
          checked={!hideChecks}
          description={t("Show a short check at the end of each lesson. Turn off to complete lessons without answering.")}
          id="pref-knowledge-checks"
          label={t("Knowledge checks")}
          onCheckedChange={(show) => setHideKnowledgeChecks(!show)}
        />
      </SettingsSection>
    </>
  )
}
