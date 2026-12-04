"use client";

import { createContext, useContext, useSyncExternalStore } from "react";
import type { GuestState, GuestStore } from "@/lib/paths/guest-progress";

interface GuestContextValue {
  store: GuestStore;
  positions: ReadonlyMap<string, number>;
}

export const GuestContext = createContext<GuestContextValue | null>(null);

export function useGuest(): GuestContextValue & { state: GuestState } {
  const ctx = useContext(GuestContext);
  if (!ctx) throw new Error("useGuest must be used inside <GuestRoadmap>");
  const state = useSyncExternalStore(ctx.store.subscribe, ctx.store.getSnapshot, ctx.store.getServerSnapshot);
  return { ...ctx, state };
}
