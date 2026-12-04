"use client";

import { useState } from "react";

export interface PracticeClock {
  open: boolean;
  startedAt: number | null;
  bankedMs: number;
}

const CLOSED: PracticeClock = { open: false, startedAt: null, bankedMs: 0 };

const pause = (c: PracticeClock): PracticeClock =>
  c.startedAt === null ? c : { ...c, startedAt: null, bankedMs: c.bankedMs + Date.now() - c.startedAt };

export function usePracticeTimer() {
  const [clock, setClock] = useState(CLOSED);
  const toggle = () => setClock((c) => (c.startedAt === null ? { ...c, open: true, startedAt: Date.now() } : pause(c)));
  const reset = () => setClock((c) => ({ ...c, startedAt: null, bankedMs: 0 }));
  const toggleOpen = () => (clock.open ? setClock(CLOSED) : toggle());
  return { clock, toggle, reset, toggleOpen };
}
