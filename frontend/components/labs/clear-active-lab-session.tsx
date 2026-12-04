"use client"

import { useEffect } from "react"
import { useLabProvisioning } from "@/lib/labs/provisioning-context"

interface ClearActiveLabSessionProps {
  sessionId: string
}

export function ClearActiveLabSession({ sessionId }: ClearActiveLabSessionProps) {
  const { clear } = useLabProvisioning()

  useEffect(() => {
    clear(sessionId)
  }, [sessionId, clear])

  return null
}
