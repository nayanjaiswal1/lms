"use client"

import dynamic from "next/dynamic"
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton"
import { useLabTerminal } from "@/hooks/use-lab-terminal"

const LabTerminal = dynamic(
  () => import("@/components/labs/lab-terminal").then((m) => m.LabTerminal),
  { ssr: false, loading: () => <Skeleton className="h-full w-full rounded-none" /> },
)

interface SandboxTerminalTabProps {
  sessionId: string
}

export function SandboxTerminalTab({ sessionId }: SandboxTerminalTabProps) {
  const { containerRef, isConnected, hasGivenUp, giveUpReason, reconnectManually, sendText } = useLabTerminal({ sessionId })
  return (
    <LabTerminal
      containerRef={containerRef}
      hasGivenUp={hasGivenUp}
      giveUpReason={giveUpReason}
      isConnected={isConnected}
      reconnectManually={reconnectManually}
      sendText={sendText}
    />
  )
}
