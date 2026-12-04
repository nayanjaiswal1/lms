"use client"

import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select"
import { Slider } from "@/components/ui/slider"
import { SettingsSection } from "@/components/profile/settings-section"
import { PrefRow } from "@/components/preferences/pref-row"
import { DEFAULT_LANDING_PAGE_OPTIONS, LANGUAGE_OPTIONS } from "@/lib/constants"
import type { PreferenceValues } from "@/lib/preferences/types"

const GOAL_SLIDER_MAX = 40

interface SchedulePanelProps {
  values: PreferenceValues
  /** IANA names, built on the server. */
  timezones: readonly string[]
  onChange: (changes: Partial<PreferenceValues>) => void
}

export function SchedulePanel({ values, timezones, onChange }: SchedulePanelProps) {
  const goal = values.weekly_goal_hrs
  // A goal saved above the slider range stays editable instead of being clamped silently.
  const sliderMax = Math.max(GOAL_SLIDER_MAX, goal ?? 0)
  const device = Intl.DateTimeFormat().resolvedOptions().timeZone
  const zones = values.timezone && !timezones.includes(values.timezone) ? [values.timezone, ...timezones] : timezones
  const languages: readonly { label: string; value: string }[] =
    values.language && !LANGUAGE_OPTIONS.some((o) => o.value === values.language)
      ? [{ label: values.language, value: values.language }, ...LANGUAGE_OPTIONS]
      : LANGUAGE_OPTIONS

  return (
    <SettingsSection description="Your weekly target, time zone, language and starting page." id="schedule" title="Schedule & region">
      <div className="divide-y divide-border">
        <PrefRow description="Hours of learning you aim for each week." label="Weekly goal" labelId="pref-goal-hrs">
          <div className="flex items-center gap-4 sm:w-72">
            <Slider
              max={sliderMax}
              min={1}
              step={1}
              thumbLabel="Weekly goal in hours"
              value={[goal ?? 5]}
              onValueChange={([hrs]) => onChange({ weekly_goal_hrs: hrs })}
            />
            <output aria-live="off" className="w-14 shrink-0 text-right text-sm font-medium tabular-nums" htmlFor="pref-goal-hrs">
              {goal ?? "–"} h
            </output>
          </div>
        </PrefRow>

        <PrefRow description="Where the logo takes you." label="Start page" labelId="pref-landing">
          <Select
            value={values.default_landing_page ?? undefined}
            onValueChange={(default_landing_page) => onChange({ default_landing_page })}
          >
            <SelectTrigger aria-labelledby="pref-landing" className="w-full sm:w-64">
              <SelectValue placeholder="Dashboard" />
            </SelectTrigger>
            <SelectContent>
              {DEFAULT_LANDING_PAGE_OPTIONS.map((o) => (
                <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </PrefRow>

        <PrefRow description="Used for reminders, streaks and your calendar." label="Time zone" labelId="pref-timezone">
          <div className="flex flex-col gap-1.5 sm:w-64">
            <Select value={values.timezone ?? undefined} onValueChange={(timezone) => onChange({ timezone })}>
              <SelectTrigger aria-labelledby="pref-timezone" className="w-full">
                <SelectValue placeholder="Choose a time zone" />
              </SelectTrigger>
              <SelectContent>
                {zones.map((z) => (
                  <SelectItem key={z} value={z}>{z.replaceAll("_", " ")}</SelectItem>
                ))}
              </SelectContent>
            </Select>
            {device && device !== values.timezone && (
              <Button className="self-start px-0" size="sm" type="button" variant="link" onClick={() => onChange({ timezone: device })}>
                Use this device: {device.replaceAll("_", " ")}
              </Button>
            )}
          </div>
        </PrefRow>

        <PrefRow label="Language" labelId="pref-language">
          <Select value={values.language ?? undefined} onValueChange={(language) => onChange({ language })}>
            <SelectTrigger aria-labelledby="pref-language" className="w-full sm:w-64">
              <SelectValue placeholder="Choose a language" />
            </SelectTrigger>
            <SelectContent>
              {languages.map((o) => (
                <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </PrefRow>
      </div>
    </SettingsSection>
  )
}
