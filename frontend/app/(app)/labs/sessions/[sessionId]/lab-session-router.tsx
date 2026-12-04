"use client"

import { useRouter } from "next/navigation"
import { LabReadinessWait } from "@/components/labs/lab-readiness-wait"

interface LabSessionRouterProps {
  sessionId: string
  missionTitle?: string
}

export function LabSessionRouter({ sessionId, missionTitle }: LabSessionRouterProps) {
  const router = useRouter()

  return (
    <LabReadinessWait
      missionTitle={missionTitle}
      sessionId={sessionId}
      onFailed={() => router.refresh()}
      onReady={() => router.refresh()}
    />
  )
}
