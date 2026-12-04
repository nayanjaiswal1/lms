import { useSyncExternalStore } from "react"

export type SaveState = "idle" | "saving" | "saved" | "error"

let state: SaveState = "idle"
const listeners = new Set<() => void>()

function setSaveState(next: SaveState): void {
  state = next
  for (const listener of listeners) listener()
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useSaveState(): SaveState {
  return useSyncExternalStore(subscribe, () => state, () => "idle")
}

export function trackSave<A extends unknown[]>(
  send: (...args: A) => Promise<{ ok: boolean; error?: string }>,
): (...args: A) => Promise<{ ok: boolean; error?: string }> {
  return async (...args) => {
    setSaveState("saving")
    const result = await send(...args).catch(() => ({ ok: false, error: "Couldn't reach the server." }))
    setSaveState(result.ok ? "saved" : "error")
    return result
  }
}
