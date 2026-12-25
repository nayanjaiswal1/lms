import { InterfacePreview } from "@/components/preferences/interface-preview"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import type { UiPreferences } from "@/lib/constants"
import { useI18n } from "@/lib/i18n/context"

interface AppearanceSampleProps {
  nav: UiPreferences["nav"]
  roomy: boolean
}

export function AppearanceSample({ nav, roomy }: AppearanceSampleProps) {
  const { t } = useI18n()
  return (
    <div aria-hidden className="space-y-3">
      <InterfacePreview nav={nav} roomy={roomy} />
      <div className="card-base space-y-3 p-4">
        <div className="flex items-center justify-between gap-3">
          <h3 className="text-sm font-semibold">{t("Binary search, step by step")}</h3>
          <span className="rounded-sm bg-muted px-2 py-0.5 text-xs text-muted-foreground">{t("{count} min", { count: 12 })}</span>
        </div>
        <p className="text-sm text-muted-foreground">
          {t("Halve the range each time you compare, so a sorted list of a million items needs about twenty looks.")}
        </p>
        <div className="progress-track">
          <div className="progress-fill w-2/3" />
        </div>
        <Button className="pointer-events-none" size="sm" tabIndex={-1} type="button">{t("Continue lesson")}</Button>
      </div>
    </div>
  )
}
