"use client"

import type { ComponentProps } from "react"
import { Loader2, ShieldCheck, TimerReset } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { useCountdown } from "@nayanjaiswal1/kit/hooks/use-countdown"

interface DebugCheckBarProps {
  variant?: ComponentProps<typeof Button>["variant"]
  isChecking: boolean
  cooldownUntil: number
  onCheck: () => void
}

export function DebugCheckBar({ variant, isChecking, cooldownUntil, onCheck }: DebugCheckBarProps) {
  const secondsLeft = useCountdown(cooldownUntil)
  const coolingDown = secondsLeft > 0

  return (
    <Button
      className="touch-target-dense gap-1.5"
      disabled={isChecking || coolingDown}
      size="sm"
      variant={variant}
      onClick={onCheck}
    >
      {isChecking ? (
        <>
          <Loader2 aria-hidden className="h-4 w-4 animate-spin" />
          Checking in a clean room…
        </>
      ) : coolingDown ? (
        <>
          <TimerReset aria-hidden className="h-4 w-4" />
          {secondsLeft}s
        </>
      ) : (
        <>
          <ShieldCheck aria-hidden className="h-4 w-4" />
          Check my fix
        </>
      )}
    </Button>
  )
}
