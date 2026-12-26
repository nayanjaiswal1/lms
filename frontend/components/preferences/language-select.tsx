"use client"

import { useTransition } from "react"
import { Languages } from "lucide-react"
import { toast } from "sonner"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select"
import { LANGUAGE_OPTIONS } from "@/lib/constants"
import { setLocaleAction } from "@/lib/i18n/actions"
import { useI18n } from "@/lib/i18n/context"
import { cn } from "@/lib/utils"

interface LanguageSelectProps {
  className?: string
  labelledBy?: string
}

export function LanguageSelect({ className, labelledBy }: LanguageSelectProps) {
  const { locale, t, text } = useI18n()
  const [pending, startTransition] = useTransition()

  const change = (value: string) =>
    startTransition(async () => {
      const result = await setLocaleAction(value)
      if (!result.ok) toast.error(text(result.error ?? "Couldn't save your language."))
    })

  return (
    <Select disabled={pending} value={locale} onValueChange={change}>
      <SelectTrigger aria-label={labelledBy ? undefined : t("Language")} aria-labelledby={labelledBy} className={cn("w-auto gap-2", className)}>
        <span className="flex items-center gap-2">
          <Languages aria-hidden className="size-4 shrink-0" />
          <SelectValue>{LANGUAGE_OPTIONS.find((o) => o.value === locale)?.label}</SelectValue>
        </span>
      </SelectTrigger>
      <SelectContent>
        {LANGUAGE_OPTIONS.map((o) => (
          <SelectItem key={o.value} lang={o.value} value={o.value}>
            {o.label}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  )
}
