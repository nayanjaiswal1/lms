"use client"

import { Button } from "@/components/ui/button";
import { useState, useSyncExternalStore } from "react"
import { Monitor, Moon, Sun } from "lucide-react"
import { useTheme } from "next-themes"
import { applyUiPreferences } from "@/lib/ui-prefs-client"
import { UI_ACCENT_OPTIONS, UI_DENSITY_OPTIONS, UI_NAV_OPTIONS, type UiPreferences } from "@/lib/constants"
import { SettingsSection } from "@/components/profile/settings-section"
import { cn } from "@/lib/utils"

const THEME_OPTIONS = [
  { value: "light",  label: "Light",  Icon: Sun },
  { value: "dark",   label: "Dark",   Icon: Moon },
  { value: "system", label: "System", Icon: Monitor },
] as const

const OPTION_CLASS =
  "rounded-lg border px-4 py-2 text-sm font-medium transition-colors duration-fast ease-smooth focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
const OPTION_ACTIVE = "border-primary bg-primary/5 text-primary"
const OPTION_IDLE = "border-border text-muted-foreground hover:bg-muted hover:text-foreground"

const noopSubscribe = () => () => {}

interface AppearanceSectionProps {
  /** Density and accent saved on the account. */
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
  // deriving `active` from it before mount causes a hydration mismatch that
  // makes React discard this subtree (and its click handlers) on mount.
  const mounted = useSyncExternalStore(noopSubscribe, () => true, () => false)

  return (
    <SettingsSection
      description="Theme applies on this device; density, accent and navigation layout are saved to your account."
      id="appearance"
      title="Appearance"
    >
      <fieldset className="grid grid-cols-3 gap-2">
        <legend className="sr-only">Theme</legend>
        {THEME_OPTIONS.map(({ value, label, Icon }) => {
          const active = mounted && theme === value
          return (
            <Button
              aria-pressed={active}
              className={cn(
                "flex min-h-16 flex-col items-center justify-center gap-1.5 rounded-lg border p-4 text-sm font-medium",
                "transition-colors duration-fast ease-smooth focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
                active
                  ? "border-primary bg-primary/5 text-primary"
                  : "border-border text-muted-foreground hover:bg-muted hover:text-foreground"
              )}
              key={value}
              type="button"
              variant="unstyled"
              onClick={() => setTheme(value)}
            >
              <Icon aria-hidden className="h-5 w-5 shrink-0" />
              {label}
            </Button>
          )
        })}
      </fieldset>

      <fieldset className="mt-4 grid grid-cols-2 gap-2">
        <legend className="mb-2 text-sm font-medium">Density</legend>
        {UI_DENSITY_OPTIONS.map(({ value, label }) => (
          <Button
            aria-pressed={prefs.density === value}
            className={cn(OPTION_CLASS, prefs.density === value ? OPTION_ACTIVE : OPTION_IDLE)}
            key={value}
            type="button"
            variant="unstyled"
            onClick={() => choose({ density: value })}
          >
            {label}
          </Button>
        ))}
      </fieldset>

      <fieldset className="mt-4 grid grid-cols-2 gap-2">
        <legend className="mb-2 text-sm font-medium">Accent</legend>
        {UI_ACCENT_OPTIONS.map(({ value, label }) => (
          <Button
            aria-pressed={prefs.accent === value}
            className={cn(OPTION_CLASS, prefs.accent === value ? OPTION_ACTIVE : OPTION_IDLE)}
            key={value}
            type="button"
            variant="unstyled"
            onClick={() => choose({ accent: value })}
          >
            {label}
          </Button>
        ))}
      </fieldset>

      <fieldset className="mt-4 grid grid-cols-2 gap-2">
        <legend className="mb-2 text-sm font-medium">Navigation</legend>
        {UI_NAV_OPTIONS.map(({ value, label }) => (
          <Button
            aria-pressed={prefs.nav === value}
            className={cn(OPTION_CLASS, prefs.nav === value ? OPTION_ACTIVE : OPTION_IDLE)}
            key={value}
            type="button"
            variant="unstyled"
            onClick={() => choose({ nav: value })}
          >
            {label}
          </Button>
        ))}
      </fieldset>
    </SettingsSection>
  )
}
