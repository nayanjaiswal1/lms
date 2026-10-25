"use client"

import { Check, Loader2, TriangleAlert } from "lucide-react"
import { useSaveState } from "@/lib/preferences/save-status"

/** Single place that says whether changes are on the account yet. */
export function SaveStatus() {
  const state = useSaveState()
  return (
    <output aria-live="polite" className="flex min-h-5 items-center gap-1.5 text-xs text-muted-foreground">
      {state === "saving" && (<><Loader2 aria-hidden className="size-3.5 animate-spin motion-reduce:animate-none" />Saving…</>)}
      {state === "saved" && (<><Check aria-hidden className="size-3.5 text-success" />Saved</>)}
      {state === "error" && (<><TriangleAlert aria-hidden className="size-3.5 text-destructive" />Not saved. Changes were undone.</>)}
      {state === "idle" && "Changes save automatically."}
    </output>
  )
}
