"use client";

import { useSyncExternalStore } from "react";

const noSubscription = () => () => {};

let cached: { key: string; date: Date } | null = null;
function clientToday(): Date {
  const now = new Date();
  const key = `${now.getFullYear()}-${now.getMonth()}-${now.getDate()}`;
  if (cached?.key !== key) cached = { key, date: now };
  return cached.date;
}

export function useToday(): Date | null {
  return useSyncExternalStore(noSubscription, clientToday, () => null);
}
