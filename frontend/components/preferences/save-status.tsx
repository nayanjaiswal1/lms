"use client"

import { Check, Loader2, TriangleAlert } from "lucide-react"
import { useSaveState } from "@/lib/preferences/save-status"
import { useI18n } from "@/lib/i18n/context"

export function SaveStatus() {
  const { t } = useI18n()
  const state = useSaveState()
  return (
    <output aria-live="polite" className="flex min-h-5 items-center gap-1.5 text-xs text-muted-foreground">
      {state === "saving" && (<><Loader2 aria-hidden className="size-3.5 animate-spin motion-reduce:animate-none" />{t("Saving…")}</>)}
      {state === "saved" && (<><Check aria-hidden className="size-3.5 text-success" />{t("Saved")}</>)}
      {state === "error" && (<><TriangleAlert aria-hidden className="size-3.5 text-destructive" />{t("Not saved. Changes were undone.")}</>)}
      {state === "idle" && t("Changes save automatically.")}
    </output>
  )
}
