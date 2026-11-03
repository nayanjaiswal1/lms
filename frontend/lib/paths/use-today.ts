"use client";

import { useSyncExternalStore } from "react";

const noSubscription = () => () => {};

// One Date per calendar day, so the snapshot is stable between renders.
let cached: { key: string; date: Date } | null = null;
function clientToday(): Date {
  const now = new Date();
  const key = `${now.getFullYear()}-${now.getMonth()}-${now.getDate()}`;
  if (cached?.key !== key) cached = { key, date: now };
  return cached.date;
}

/**
 * The visitor's current day, or null on the server and during hydration. Anything shown as "due in 2d" depends on
 * the visitor's timezone, which the server does not know, so it renders after hydration instead of mismatching.
 */
export function useToday(): Date | null {
  return useSyncExternalStore(noSubscription, clientToday, () => null);
}
