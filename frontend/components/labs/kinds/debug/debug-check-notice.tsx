import { AlertCircle } from "lucide-react"
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import type { CheckProblem } from "@/hooks/use-debug-check"

interface DebugCheckNoticeProps {
  problem: CheckProblem | null
  message: string | null
  onRetry: () => void
}

export function DebugCheckNotice({ problem, message, onRetry }: DebugCheckNoticeProps) {
  if (!problem) return null

  const retry =
    problem === "auth" ? null : (
      <Button className="ms-2" size="sm" variant="outline" onClick={onRetry}>
        Try again
      </Button>
    )

  return problem === "busy" ? (
    <IconMessage
      icon={AlertCircle}
      variant="strip"
      // eslint-disable-next-line jsx-a11y/prefer-tag-over-role -- aria-live strip is rendered by the shared IconMessage host element, which cannot become <output>
      role="status"
    >
      The grader is busy right now. Try again in a few seconds.
      {retry}
    </IconMessage>
  ) : (
    <IconMessage icon={AlertCircle} role="alert" tone="destructive" variant="strip">
      {message}
      {retry}
    </IconMessage>
  )
}
