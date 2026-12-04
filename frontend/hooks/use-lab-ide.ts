"use client"

import { useMemo, useSyncExternalStore } from "react"
import { toast } from "sonner"
import { createIdeTokenStore, type IdeTokens } from "@/lib/labs/ide-token-store"
import { LAB_IDE_PATH_MODE, buildLabIdeUrl, buildLabPreviewUrl } from "@/lib/labs/preview-url"

const SERVER_SNAPSHOT: IdeTokens = { first: null, latest: null, failed: false }

interface UseLabIdeReturn {
  ideUrl: string | null
  refreshUrl: string | null
  popOutUrl: string | null
  hasError: boolean
  popOut: () => Promise<void>
  retry: () => Promise<string | null>
}

export function useLabIde(sessionId: string, idePort: number): UseLabIdeReturn {
  const ideUrlFor = (token: string, path = "") =>
    LAB_IDE_PATH_MODE
      ? buildLabIdeUrl(sessionId, idePort, token, path)
      : buildLabPreviewUrl(token, idePort, path)
  const store = useMemo(() => createIdeTokenStore(sessionId), [sessionId])
  const tokens = useSyncExternalStore(store.subscribe, store.getSnapshot, () => SERVER_SNAPSHOT)

  async function popOut() {
    const tab = window.open("about:blank", "_blank")
    if (!tab) {
      toast.error("Your browser blocked the pop-up. Allow pop-ups for this site and try again.")
      return
    }
    tab.opener = null
    const token = await store.mintNow()
    if (!token) {
      tab.close()
      toast.error("Your lab session expired. End the lab and start a fresh one.")
      return
    }
    tab.location.href = ideUrlFor(token)
  }

  return {
    popOut,
    retry: store.mintNow,
    ideUrl: tokens.first ? ideUrlFor(tokens.first) : null,
    refreshUrl:
      tokens.latest && tokens.latest !== tokens.first
        ? ideUrlFor(tokens.latest, "__mf/ok")
        : null,
    popOutUrl: tokens.latest ? ideUrlFor(tokens.latest) : null,
    hasError: tokens.failed,
  }
}
