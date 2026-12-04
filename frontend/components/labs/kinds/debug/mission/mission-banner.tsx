import { TriangleAlert } from "lucide-react"
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message"
import type { MissionPhase } from "@/hooks/use-mission-clock"

interface MissionBannerProps {
  phase: MissionPhase
}

export function MissionBanner({ phase }: MissionBannerProps) {
  if (phase !== "ending" && phase !== "expired") return null
  return (
    <IconMessage
      icon={TriangleAlert}
      size="xs"
      variant="strip"
      // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- aria-live strip is rendered by the shared IconMessage host element, which cannot become <output>
      role="status"
    >
      {phase === "expired"
        ? "Mission time expired — auto-submitting your patch…"
        : "Time is almost up — your patch is auto-submitted in a moment."}
    </IconMessage>
  )
}
