import { useSyncExternalStore } from "react"

const STORAGE_KEY = "mindforge:hide-knowledge-checks"

function load(): boolean {
  if (typeof window === "undefined") return false
  try {
    return window.localStorage.getItem(STORAGE_KEY) === "true"
  } catch {
    return false
  }
}

let current = load()
const listeners = new Set<() => void>()

export function setHideKnowledgeChecks(value: boolean): void {
  current = value
  try {
    window.localStorage.setItem(STORAGE_KEY, String(value))
  } catch {
  }
  for (const listener of listeners) listener()
}

function subscribe(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useHideKnowledgeChecks(): boolean {
  return useSyncExternalStore(subscribe, () => current, () => false)
}
