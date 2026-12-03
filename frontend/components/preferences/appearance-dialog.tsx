"use client"

import { useState, useTransition } from "react"
import { useTheme } from "next-themes"
import { toast } from "sonner"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog"
import { AppearanceControls, type AppearanceDraft } from "@/components/preferences/appearance-controls"
import { AppearanceSample } from "@/components/preferences/appearance-sample"
import { trackSave } from "@/lib/preferences/save-status"
import { saveUiPreferencesAction } from "@/lib/ui-prefs-actions"
import { showUiPreferences } from "@/lib/ui-prefs-client"
import { DEFAULT_UI_PREFERENCES, UI_FONT_SIZE_PRESETS, type UiPreferences } from "@/lib/constants"

const save = trackSave(saveUiPreferencesAction)
const DEFAULT_THEME = "system"

const sameValues = (a: object, b: object) =>
  (Object.keys(a) as (keyof typeof a)[]).every((k) => a[k] === b[k])

interface AppearanceDialogProps {
  /** The appearance saved on the account. */
  saved: UiPreferences
  onSaved: (saved: UiPreferences) => void
}

/**
 * Customise appearance in a dialog, the way an editor's settings do: every
 * change shows live behind and inside the dialog, Save keeps it, Cancel (or
 * closing) puts the saved look back, Reset returns the choices to the defaults.
 */
export function AppearanceDialog({ saved, onSaved }: AppearanceDialogProps) {
  const { theme, setTheme } = useTheme()
  const [open, setOpen] = useState(false)
  const [draft, setDraft] = useState<AppearanceDraft>({ ...saved, theme: DEFAULT_THEME })
  const [pending, startSaving] = useTransition()
  // The theme as it was when the dialog opened; it is saved on this device, not the account.
  const [openedTheme, setOpenedTheme] = useState(DEFAULT_THEME)

  const savedDraft: AppearanceDraft = { ...saved, theme: openedTheme }
  const defaults: AppearanceDraft = { ...DEFAULT_UI_PREFERENCES, theme: DEFAULT_THEME }

  function show(next: AppearanceDraft, previous: AppearanceDraft) {
    showUiPreferences(next)
    if (next.theme !== previous.theme) setTheme(next.theme)
  }

  function change(changes: Partial<AppearanceDraft>) {
    const next = { ...draft, ...changes }
    show(next, draft)
    setDraft(next)
  }

  function reset() {
    show(defaults, draft)
    setDraft(defaults)
  }

  function handleOpenChange(next: boolean) {
    if (next) {
      const current = { ...saved, theme: theme ?? DEFAULT_THEME }
      setOpenedTheme(current.theme)
      setDraft(current)
    } else if (!pending) {
      show(savedDraft, draft) // closed without saving: put the saved look back
    }
    setOpen(next)
  }

  function submit() {
    startSaving(async () => {
      const { theme: _device, ...account } = draft
      const changes = Object.fromEntries(
        Object.entries(account).filter(([k, v]) => v !== saved[k as keyof UiPreferences]),
      ) as Partial<UiPreferences>
      if (Object.keys(changes).length > 0) {
        const result = await save(changes)
        if (!result.ok) {
          toast.error(result.error ?? "Couldn't save your appearance.")
          return
        }
      }
      onSaved(account)
      setOpen(false)
      toast.success("Appearance saved")
    })
  }

  const unchanged = sameValues(draft, savedDraft)

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogTrigger asChild>
        <Button type="button" variant="outline">Customize appearance</Button>
      </DialogTrigger>
      <DialogContent className="flex max-h-[90dvh] w-full max-w-4xl flex-col gap-0 p-0">
        <DialogHeader className="border-b border-border p-6">
          <DialogTitle>Customize appearance</DialogTitle>
          <DialogDescription>Changes show right away. Save keeps them; cancel puts back what you had.</DialogDescription>
        </DialogHeader>

        <div className="grid min-h-0 flex-1 gap-8 overflow-y-auto p-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
          <AppearanceControls draft={draft} onChange={change} />
          <div className="lg:sticky lg:top-0 lg:self-start">
            <AppearanceSample nav={draft.nav} roomy={draft.fontSize >= UI_FONT_SIZE_PRESETS[1].value} />
          </div>
        </div>

        <DialogFooter className="flex-col-reverse gap-2 border-t border-border bg-muted p-4 sm:flex-row sm:items-center sm:justify-between sm:space-x-0">
          <Button disabled={pending || sameValues(draft, defaults)} type="button" variant="ghost" onClick={reset}>
            Reset to defaults
          </Button>
          <div className="flex flex-col-reverse gap-2 sm:flex-row">
            <Button disabled={pending} type="button" variant="outline" onClick={() => handleOpenChange(false)}>Cancel</Button>
            <Button aria-busy={pending} disabled={pending || unchanged} type="button" onClick={submit}>
              {pending ? "Saving…" : "Save changes"}
            </Button>
          </div>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
