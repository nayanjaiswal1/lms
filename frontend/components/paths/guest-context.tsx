"use client";

import { createContext, useContext, useSyncExternalStore } from "react";
import type { GuestState, GuestStore } from "@/lib/paths/guest-progress";

interface GuestContextValue {
  store: GuestStore;
  /** 1-based position of each item (by `topic_tag`) in path order. */
  positions: ReadonlyMap<string, number>;
}

export const GuestContext = createContext<GuestContextValue | null>(null);

/** The signed-out visitor's progress on this path; only valid inside <GuestRoadmap>. */
export function useGuest(): GuestContextValue & { state: GuestState } {
  const ctx = useContext(GuestContext);
  if (!ctx) throw new Error("useGuest must be used inside <GuestRoadmap>");
  const state = useSyncExternalStore(ctx.store.subscribe, ctx.store.getSnapshot, ctx.store.getServerSnapshot);
  return { ...ctx, state };
}
