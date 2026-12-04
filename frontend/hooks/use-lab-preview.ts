"use client"

import { useCallback, useEffect, useState } from "react"
import { mintWSTokenAction } from "@/app/(app)/labs/[labId]/actions"
import { buildLabPreviewUrl } from "@/lib/labs/preview-url"

interface UseLabPreviewReturn {
  previewUrl: string | null
  refresh: () => void
  hasError: boolean
}

export function useLabPreview(sessionId: string, port?: number): UseLabPreviewReturn {
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const [hasError, setHasError] = useState(false)

  const mint = useCallback(() => {
    void mintWSTokenAction(sessionId).then((res) => {
      if (!res.ok || !res.data) {
        setHasError(true)
        return
      }
      setPreviewUrl(buildLabPreviewUrl(res.data.session_token, port))
    })
  }, [sessionId, port])

  const refresh = useCallback(() => {
    setHasError(false)
    mint()
  }, [mint])

  useEffect(() => {
    mint()
  }, [mint])

  return { previewUrl, refresh, hasError }
}
