"use client"

import { use, useState, useTransition } from "react"
import { toast } from "sonner"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { PrefRow } from "@/components/preferences/pref-row"
import type { MessageKey } from "@/lib/i18n/messages/en"
import { pushStatus, turnOffPush, turnOnPush, type PushStatus } from "@/lib/notifications/push-client"
import { useI18n } from "@/lib/i18n/context"

interface PushDeviceRowProps {
  publicKey: string
}

const DESCRIPTIONS: Record<PushStatus, MessageKey> = {
  on: "This browser shows push alerts for the categories turned on below.",
  off: "Turn on to get alerts on this browser, even when MindForge is closed.",
  denied: "This browser blocks notifications from MindForge. Allow them in the site settings, then reload.",
  unsupported: "This browser cannot show push notifications.",
}

export function PushDeviceRow({ publicKey }: PushDeviceRowProps) {
  const { t, text } = useI18n()
  const initial = use(pushStatus())
  const [status, setStatus] = useState<PushStatus>(initial)
  const [pending, startTransition] = useTransition()

  function toggle() {
    startTransition(async () => {
      try {
        const result = status === "on" ? await turnOffPush() : await turnOnPush(publicKey)
        setStatus(result.status)
        if (result.error) toast.error(text(result.error))
      } catch {
        toast.error(t("Couldn't change push notifications on this browser."))
      }
    })
  }

  return (
    <PrefRow description={t(DESCRIPTIONS[status])} label={t("Push on this browser")} labelId="pref-push-device">
      {(status === "on" || status === "off") && (
        <Button aria-describedby="pref-push-device" disabled={pending} size="sm" type="button" variant="outline" onClick={toggle}>
          {status === "on" ? t("Turn off") : t("Turn on")}
        </Button>
      )}
    </PrefRow>
  )
}
