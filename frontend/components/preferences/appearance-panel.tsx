"use client"

import { useState } from "react"
import { AppearanceDialog } from "@/components/preferences/appearance-dialog"
import { InterfacePreview } from "@/components/preferences/interface-preview"
import type { MessageKey } from "@/lib/i18n/messages/en"
import { isCustomAccent } from "@/lib/ui-accent"
import { SettingsSection } from "@/components/profile/settings-section"
import {
  UI_ACCENT_OPTIONS,
  UI_FONT_OPTIONS,
  UI_FONT_SIZE_PRESETS,
  UI_LEADING_OPTIONS,
  UI_MOTION_OPTIONS,
  UI_NAV_OPTIONS,
  UI_RADIUS_OPTIONS,
  type UiPreferences,
} from "@/lib/constants"
import { useI18n } from "@/lib/i18n/context"

interface AppearancePanelProps {
  saved: UiPreferences
}

const label = (options: readonly { label: string; value: string }[], value: string) =>
  options.find((o) => o.value === value)?.label ?? value

export function AppearancePanel({ saved }: AppearancePanelProps) {
  const { t, text } = useI18n()
  const [prefs, setPrefs] = useState(saved)
  const summary: [MessageKey, string][] = [
    ["Text size", `${prefs.fontSize} px`],
    ["Font", label(UI_FONT_OPTIONS, prefs.font)],
    ["Line spacing", label(UI_LEADING_OPTIONS, prefs.leading)],
    ["Corners", label(UI_RADIUS_OPTIONS, prefs.radius)],
    ["Accent", isCustomAccent(prefs.accent) ? (UI_ACCENT_OPTIONS.find((o) => o.value === prefs.accent)?.label ?? prefs.accent) : label(UI_ACCENT_OPTIONS, prefs.accent)],
    ["Navigation", label(UI_NAV_OPTIONS, prefs.nav)],
    ["Motion", label(UI_MOTION_OPTIONS, prefs.motion)],
  ]

  return (
    <SettingsSection
      action={<AppearanceDialog saved={prefs} onSaved={setPrefs} />}
      description={t("Theme, text size, font, corners, accent, navigation and motion.")}
      id="appearance"
      title={t("Appearance")}
    >
      <div className="grid gap-6 lg:grid-cols-[minmax(0,18rem)_minmax(0,1fr)] lg:gap-10">
        <InterfacePreview nav={prefs.nav} roomy={prefs.fontSize >= UI_FONT_SIZE_PRESETS[1].value} />
        <dl className="grid grid-cols-2 gap-x-6 gap-y-3 text-sm sm:grid-cols-3">
          {summary.map(([name, value]) => (
            <div key={name}>
              <dt className="text-xs text-muted-foreground">{t(name)}</dt>
              <dd className="font-medium">{text(value)}</dd>
            </div>
          ))}
        </dl>
      </div>
    </SettingsSection>
  )
}
