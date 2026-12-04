"use client";

import { useSyncExternalStore } from "react";

const MINUTE_MS = 60_000;

let cached: Date | null = null;

function subscribe(listener: () => void): () => void {
  const id = setInterval(listener, MINUTE_MS / 2);
  return () => clearInterval(id);
}

function getSnapshot(): Date {
  const minute = Math.floor(Date.now() / MINUTE_MS);
  if (!cached || Math.floor(cached.getTime() / MINUTE_MS) !== minute) cached = new Date(minute * MINUTE_MS);
  return cached;
}

export function useNow(): Date | null {
  return useSyncExternalStore(subscribe, getSnapshot, () => null);
}
