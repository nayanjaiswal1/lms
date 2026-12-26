"use client"

import { useFormStatus } from "react-dom"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { useI18n } from "@/lib/i18n/context"

interface Props {
  label: string
  hint?: string
}

export function FormSaveFooter({ label, hint }: Props) {
  const { t } = useI18n()
  const { pending } = useFormStatus()
  return (
    <div className="-mx-5 -mb-5 mt-2 flex flex-col-reverse gap-3 rounded-b-xl border-t border-border bg-muted px-5 py-4 sm:flex-row sm:items-center sm:justify-between lg:sticky lg:bottom-0 lg:z-raised">
      <p className="text-xs text-muted-foreground">{hint}</p>
      <Button aria-busy={pending} className="w-full sm:w-auto" disabled={pending} size="lg" type="submit">
        {pending ? t("Saving…") : label}
      </Button>
    </div>
  )
}
