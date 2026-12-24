"use client"

import { useEffect, useRef } from "react"

interface UseLabReadinessOptions {
  onReady: () => void
  onFailed: (message?: string) => void
}

const PROVISION_SAFETY_TIMEOUT_MS = 200_000

export function useLabReadiness(sessionId: string, { onReady, onFailed }: UseLabReadinessOptions) {
  const onReadyRef = useRef(onReady)
  const onFailedRef = useRef(onFailed)
  useEffect(() => {
    onReadyRef.current = onReady
    onFailedRef.current = onFailed
  }, [onReady, onFailed])

  useEffect(() => {
    const es = new EventSource(`/api/labs/sessions/${sessionId}/events`, {
      withCredentials: true,
    })

    const safetyTimer = setTimeout(() => onFailedRef.current(), PROVISION_SAFETY_TIMEOUT_MS)

    es.onmessage = (e: MessageEvent) => {
      const data = JSON.parse(e.data as string) as { type: string; message?: string }
      if (data.type === "ready") {
        clearTimeout(safetyTimer)
        es.close()
        onReadyRef.current()
      } else if (data.type === "failed") {
        clearTimeout(safetyTimer)
        es.close()
        onFailedRef.current(data.message)
      }
    }

    return () => {
      clearTimeout(safetyTimer)
      es.close()
    }
  }, [sessionId])
}
