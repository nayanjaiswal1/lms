"use client"

import { useState, useSyncExternalStore } from "react"
import { createLiveResource } from "@/lib/labs/live-resource"

export function useLiveResource<T>(path: string, sessionId: string, initial: T | null = null) {
  const [resource] = useState(() => createLiveResource<T>(path, sessionId, initial))
  const state = useSyncExternalStore(resource.subscribe, resource.getSnapshot, resource.getSnapshot)
  return { ...state, refresh: resource.refresh }
}
