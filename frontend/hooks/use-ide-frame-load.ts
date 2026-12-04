"use client"

import { useEffect, useState } from "react"

const IDE_LOAD_TIMEOUT_MS = 12_000
const IDE_PROBE_RETRY_MS = 3_000
const IDE_MAX_AUTO_RETRIES = 3

interface FrameLoadState {
  isReachable: boolean
  isLoaded: boolean
  reloadKey: number
  autoRetries: number
}

export function useIdeFrameLoad(url: string | null) {
  const [state, setState] = useState<FrameLoadState>({
    isReachable: false,
    isLoaded: false,
    reloadKey: 0,
    autoRetries: 0,
  })
  const enabled = !!url
  const gaveUp = !state.isLoaded && state.autoRetries >= IDE_MAX_AUTO_RETRIES

  useEffect(() => {
    if (!url || state.isReachable || gaveUp) return
    let cancelled = false
    let retry: ReturnType<typeof setTimeout> | undefined
    fetch(url, { mode: "no-cors", cache: "no-store" })
      .then(() => {
        if (!cancelled) setState((s) => ({ ...s, isReachable: true }))
      })
      .catch(() => {
        retry = setTimeout(
          () => setState((s) => ({ ...s, autoRetries: s.autoRetries + 1 })),
          IDE_PROBE_RETRY_MS * 2 ** state.autoRetries,
        )
      })
    return () => {
      cancelled = true
      clearTimeout(retry)
    }
  }, [url, state.isReachable, state.autoRetries, gaveUp])

  useEffect(() => {
    if (!enabled || !state.isReachable || state.isLoaded || gaveUp) return
    const timer = setTimeout(
      () =>
        setState((s) => ({ ...s, reloadKey: s.reloadKey + 1, autoRetries: s.autoRetries + 1 })),
      IDE_LOAD_TIMEOUT_MS * 2 ** state.autoRetries,
    )
    return () => clearTimeout(timer)
  }, [enabled, state.isReachable, state.isLoaded, state.autoRetries, gaveUp])

  return {
    isReachable: state.isReachable,
    isLoaded: state.isLoaded,
    reloadKey: state.reloadKey,
    gaveUp,
    onLoad: () => setState((s) => ({ ...s, isLoaded: true })),
    reload: () =>
      setState((s) => ({
        isReachable: false,
        isLoaded: false,
        reloadKey: s.reloadKey + 1,
        autoRetries: 0,
      })),
  }
}
