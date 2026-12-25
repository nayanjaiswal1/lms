"use client"

import { Loader2 } from "lucide-react"
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton"
import { MissionBuildScreen } from "@/components/labs/mission-build-screen"
import { useLabReadiness } from "@/lib/labs/use-lab-readiness"

interface LabReadinessWaitProps {
  sessionId: string
  missionTitle?: string
  onReady: () => void
  onFailed: (message?: string) => void
}

export function LabReadinessWait({
  sessionId,
  missionTitle,
  onReady,
  onFailed,
}: LabReadinessWaitProps) {
  useLabReadiness(sessionId, { onReady, onFailed })

  if (missionTitle !== undefined) {
    return (
      <div className="fixed inset-0 bg-background z-modal safe-inset">
        <MissionBuildScreen title={missionTitle} />
      </div>
    )
  }

  return (
    <div className="fixed inset-0 bg-background z-modal flex flex-col safe-inset">
      <div aria-hidden className="absolute inset-0 flex flex-col opacity-20 blur-sm pointer-events-none">
        <div className="h-14 shrink-0 border-b border-border bg-card" />
        <div className="flex flex-1 overflow-hidden">
          <div className="w-80 shrink-0 border-e border-border p-4 flex flex-col gap-3">
            <Skeleton className="h-6 w-32" />
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-10 w-full" />
            <Skeleton className="h-10 w-3/4" />
          </div>
          <div className="flex-1 p-4 flex flex-col gap-3">
            <Skeleton className="h-full w-full" />
          </div>
        </div>
      </div>

      <div className="relative z-raised flex flex-col items-center justify-center h-full gap-4 px-6 text-center">
        <Loader2
          aria-hidden
          className="h-10 w-10 animate-spin text-primary"
        />
        <div className="flex flex-col gap-1">
          <p className="font-semibold text-foreground">Starting your lab environment…</p>
          <p className="text-sm text-muted-foreground max-w-xs">
            Provisioning your sandbox. This usually takes 10–30 seconds.
          </p>
        </div>
      </div>
    </div>
  )
}
