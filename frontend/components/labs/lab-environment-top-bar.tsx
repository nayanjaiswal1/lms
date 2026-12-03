"use client"

import { LogOut, Trophy, Columns2, Rows2 } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Badge } from "@/components/ui/badge"
import { LabResetButton } from "@/components/labs/lab-reset-button"
import { LabTimer } from "@/components/labs/lab-timer"

interface LabEnvironmentTopBarProps {
  labTitle: string
  labType: string
  maxResets: number
  expiresAt: string
  score: number
  maxScore: number
  resetCount: number
  isPending: boolean
  isResetting: boolean
  layoutOrientation: "horizontal" | "vertical"
  onEnd: () => void
  onExpired: () => void
  onReset: () => void
  onToggleLayout: () => void
}

/** Lab session header. Reset is a quiet icon action; End Lab is the one labelled, bordered action. */
export function LabEnvironmentTopBar({
  labTitle,
  labType,
  maxResets,
  expiresAt,
  score,
  maxScore,
  resetCount,
  isPending,
  isResetting,
  layoutOrientation,
  onEnd,
  onExpired,
  onReset,
  onToggleLayout,
}: LabEnvironmentTopBarProps) {
  const resetsLeft = maxResets - resetCount
  const busy = isPending || isResetting

  return (
    <header className="h-14 shrink-0 flex-between gap-3 px-4 border-b border-border bg-card">
      <div className="flex items-center gap-2 min-w-0">
        <span className="font-semibold text-sm truncate text-foreground">{labTitle}</span>
        <Badge className="capitalize shrink-0 hidden sm:inline-flex text-xs" variant="outline">
          {labType}
        </Badge>
      </div>

      <div className="shrink-0">
        <LabTimer expiresAt={expiresAt} onExpired={onExpired} />
      </div>

      <div className="flex items-center gap-1 shrink-0">
        {maxScore > 0 && (
          <div
            aria-label={`Score: ${score} of ${maxScore} points`}
            className="hidden sm:flex items-center gap-1 mr-2 text-xs tabular-nums text-muted-foreground"
          >
            <Trophy aria-hidden className="h-3.5 w-3.5 text-primary shrink-0" />
            <span>
              {score}/{maxScore}
            </span>
          </div>
        )}

        <Button
          aria-label={
            layoutOrientation === "horizontal"
              ? "Switch to stacked layout"
              : "Switch to side-by-side layout"
          }
          className="min-h-11 min-w-11 text-muted-foreground hover:text-foreground hidden md:inline-flex"
          size="icon"
          variant="ghost"
          onClick={onToggleLayout}
        >
          {layoutOrientation === "horizontal" ? <Rows2 aria-hidden /> : <Columns2 aria-hidden />}
        </Button>

        <LabResetButton
          busy={busy}
          className="min-h-11 min-w-11"
          isResetting={isResetting}
          resetsLeft={resetsLeft}
          onReset={onReset}
        />

        <div className="ml-2 border-l border-border pl-3">
          <Button
            aria-label="End lab session"
            className="min-h-11 border-destructive/60 text-destructive hover:bg-destructive/10 hover:text-destructive"
            disabled={busy}
            variant="outline"
            onClick={onEnd}
          >
            <LogOut aria-hidden />
            <span className="max-sm:sr-only">{isPending ? "Ending…" : "End Lab"}</span>
          </Button>
        </div>
      </div>
    </header>
  )
}
