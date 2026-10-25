"use client"

import { useState, useSyncExternalStore } from "react"
import { Button } from "@/components/ui/button"
import { useTheme } from "next-themes"
import { applyUiPreferences } from "@/lib/ui-prefs-client"
import { UI_ACCENT_OPTIONS, UI_DENSITY_OPTIONS, UI_NAV_OPTIONS, type UiPreferences } from "@/lib/constants"
import { SettingsSection } from "@/components/profile/settings-section"

const THEME_OPTIONS = [
  { value: "light",  label: "Light" },
  { value: "dark",   label: "Dark" },
  { value: "system", label: "System" },
] as const

// Equal-width items so the sliding pill (translateX(i * 100%)) lines up with the active one.
const ITEM_WIDTH = { width: "5.5rem" } as const

const noopSubscribe = () => () => {}

interface OptionRowProps {
  label: string
  options: readonly { label: string; value: string }[]
  /** Active value; undefined while it is not known yet (theme before mount). */
  value: string | undefined
  onChange: (value: string) => void
}

function OptionRow({ label, options, value, onChange }: OptionRowProps) {
  const activeIndex = Math.max(options.findIndex((o) => o.value === value), 0)
  return (
    <div className="flex items-center justify-between gap-4">
      <span className="text-sm font-medium" id={`appearance-${label}`}>{label}</span>
      <div aria-labelledby={`appearance-${label}`} className="segmented" role="group">
        <span
          aria-hidden
          className="segmented-pill"
          style={{ "--i": activeIndex, ...ITEM_WIDTH, display: value === undefined ? "none" : undefined } as React.CSSProperties}
        />
        {options.map((o) => (
          <Button
            aria-pressed={o.value === value}
            className="segmented-item text-sm"
            key={o.value}
            style={ITEM_WIDTH}
            type="button"
            variant="unstyled"
            onClick={() => onChange(o.value)}
          >
            {o.label}
          </Button>
        ))}
      </div>
    </div>
  )
}

interface AppearanceSectionProps {
  /** Density, accent and navigation saved on the account. */
  saved: UiPreferences
}

export function AppearanceSection({ saved }: AppearanceSectionProps) {
  const [prefs, setPrefs] = useState(saved)

  // Applies at once, saves debounced to the account.
  function choose(changes: Partial<UiPreferences>) {
    setPrefs((prev) => ({ ...prev, ...changes }))
    applyUiPreferences(changes, saved)
  }

  const { theme, setTheme } = useTheme()
  // theme is undefined on the server and on the client's first render, so
  // deriving the active item from it before mount causes a hydration mismatch that
  // makes React discard this subtree (and its click handlers) on mount.
  const mounted = useSyncExternalStore(noopSubscribe, () => true, () => false)

  return (
    <SettingsSection
      description="Theme applies on this device; the rest is saved to your account."
      id="appearance"
      title="Appearance"
    >
      <div className="space-y-3">
        <OptionRow label="Theme" options={THEME_OPTIONS} value={mounted ? theme : undefined} onChange={setTheme} />
        <OptionRow label="Density" options={UI_DENSITY_OPTIONS} value={prefs.density} onChange={(density) => choose({ density: density as UiPreferences["density"] })} />
        <OptionRow label="Accent" options={UI_ACCENT_OPTIONS} value={prefs.accent} onChange={(accent) => choose({ accent: accent as UiPreferences["accent"] })} />
        <OptionRow label="Navigation" options={UI_NAV_OPTIONS} value={prefs.nav} onChange={(nav) => choose({ nav: nav as UiPreferences["nav"] })} />
      </div>
    </SettingsSection>
  )
}
