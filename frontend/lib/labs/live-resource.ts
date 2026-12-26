import { apiFetch } from "@/lib/client/api"
import { subscribeLiveEvents } from "@/lib/client/live-events"

const REFRESH_MS = 15_000

interface LiveResourceState<T> {
  data: T | null
  failed: boolean
}

export interface LiveResource<T> {
  getSnapshot: () => LiveResourceState<T>
  subscribe: (listener: () => void) => () => void
  refresh: () => Promise<void>
}

export function createLiveResource<T>(path: string, sessionId: string, initial: T | null): LiveResource<T> {
  let state: LiveResourceState<T> = { data: initial, failed: false }
  let latest = 0
  const listeners = new Set<() => void>()

  async function refresh() {
    const request = ++latest
    const data = await apiFetch<T>(path)
    if (request !== latest) return
    state = data ? { data, failed: false } : { ...state, failed: true }
    listeners.forEach((listener) => listener())
  }

  return {
    getSnapshot: () => state,
    refresh,
    subscribe: (listener) => {
      listeners.add(listener)
      void refresh()
      const stop = subscribeLiveEvents((event) => {
        if (event.kind === "sync" || (event.kind === "lab_share" && event.thread === sessionId)) void refresh()
      })
      const timer = setInterval(() => void refresh(), REFRESH_MS)
      return () => {
        listeners.delete(listener)
        clearInterval(timer)
        stop()
      }
    },
  }
}
