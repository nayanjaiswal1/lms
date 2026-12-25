"use client"

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select"
import { PrefRow } from "@/components/preferences/pref-row"
import { QUIET_HOUR_OPTIONS } from "@/lib/constants"
import { useI18n } from "@/lib/i18n/context"

interface QuietHoursRowProps {
  start: unknown
  end: unknown
  onChange: (start: number | null, end: number | null) => void
}

const OFF = "off"
const DEFAULT_START = 22
const DEFAULT_END = 7

function hour(v: unknown): number | null {
  return typeof v === "number" && Number.isInteger(v) && v >= 0 && v <= 23 ? v : null
}

export function QuietHoursRow({ start, end, onChange }: QuietHoursRowProps) {
  const { t } = useI18n()
  const from = hour(start)
  const to = hour(end)
  const on = from !== null && to !== null && from !== to

  function pick(which: "start" | "end", value: string) {
    if (value === OFF) return onChange(null, null)
    const h = Number(value)
    if (which === "start") onChange(h, to ?? (h === DEFAULT_END ? DEFAULT_START : DEFAULT_END))
    else onChange(from ?? (h === DEFAULT_START ? DEFAULT_END : DEFAULT_START), h)
  }

  return (
    <PrefRow
      description={t("Push alerts wait until quiet hours end, in your time zone. They still appear in your inbox.")}
      label={t("Quiet hours")}
      labelId="pref-quiet-hours"
    >
      <div className="flex items-center gap-2">
        {(["start", "end"] as const).map((which, i) => (
          <div className="flex items-center gap-2" key={which}>
            {i === 1 && <span className="text-sm text-muted-foreground">{t("to")}</span>}
            <Select value={on ? String(which === "start" ? from : to) : OFF} onValueChange={(v) => pick(which, v)}>
              <SelectTrigger aria-label={which === "start" ? t("Quiet hours start") : t("Quiet hours end")} className="w-28">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value={OFF}>{t("Off")}</SelectItem>
                {QUIET_HOUR_OPTIONS.map((o) => (
                  <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>
        ))}
      </div>
    </PrefRow>
  )
}
