"use client"

import { Switch } from "@nayanjaiswal1/kit/ui/switch"
import { NOTIFICATION_CATEGORY_OPTIONS, NOTIFICATION_CHANNEL_OPTIONS } from "@/lib/constants"
import { useI18n } from "@/lib/i18n/context"

interface NotificationChannelMatrixProps {
  notifications: Record<string, unknown>
  showPush: boolean
  onToggle: (key: string, enabled: boolean) => void
}

export function NotificationChannelMatrix({ notifications, showPush, onToggle }: NotificationChannelMatrixProps) {
  const { t } = useI18n()
  const channels = NOTIFICATION_CHANNEL_OPTIONS.filter((c) => showPush || c.value !== "push")

  return (
    <div className="table-responsive">
      <table className="w-full text-sm">
        <caption className="sr-only">{t("Which notifications reach you by each channel")}</caption>
        <thead>
          <tr className="whitespace-nowrap text-start text-xs text-muted-foreground">
            <th className="py-2 pe-4 font-medium" scope="col">{t("Category")}</th>
            {channels.map((c) => (
              <th className="w-20 py-2 text-center font-medium" key={c.value} scope="col">{t(c.label)}</th>
            ))}
          </tr>
        </thead>
        <tbody className="divide-y divide-border">
          {NOTIFICATION_CATEGORY_OPTIONS.map((cat) => (
            <tr className="whitespace-nowrap" key={cat.value}>
              <th className="whitespace-normal py-3 pe-4 text-start font-normal" scope="row">
                <span className="block font-medium text-foreground">{t(cat.label)}</span>
                <span className="block text-xs text-muted-foreground">{t(cat.description)}</span>
              </th>
              {channels.map((c) => {
                const key = `${c.value}.${cat.value}`
                return (
                  <td className="py-3 text-center" key={c.value}>
                    <Switch
                      aria-label={`${t(c.label)}: ${t(cat.label)}`}
                      checked={notifications[key] !== false}
                      onCheckedChange={(on) => onToggle(key, on)}
                    />
                  </td>
                )
              })}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
