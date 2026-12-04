import { InterfacePreview } from "@/components/preferences/interface-preview"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import type { UiPreferences } from "@/lib/constants"

interface AppearanceSampleProps {
  nav: UiPreferences["nav"]
  roomy: boolean
}

/**
 * What the choices look like. The card is real text and real buttons, so it
 * follows the live text size, font, line spacing, corners and accent exactly
 * as the rest of the app does; only the navigation needs a drawing.
 */
export function AppearanceSample({ nav, roomy }: AppearanceSampleProps) {
  return (
    <div aria-hidden className="space-y-3">
      <InterfacePreview nav={nav} roomy={roomy} />
      <div className="card-base space-y-3 p-4">
        <div className="flex items-center justify-between gap-3">
          <h3 className="text-sm font-semibold">Binary search, step by step</h3>
          <span className="rounded-sm bg-muted px-2 py-0.5 text-xs text-muted-foreground">12 min</span>
        </div>
        <p className="text-sm text-muted-foreground">
          Halve the range each time you compare, so a sorted list of a million items needs about twenty looks.
        </p>
        <div className="progress-track">
          <div className="progress-fill w-2/3" />
        </div>
        <Button className="pointer-events-none" size="sm" tabIndex={-1} type="button">Continue lesson</Button>
      </div>
    </div>
  )
}
