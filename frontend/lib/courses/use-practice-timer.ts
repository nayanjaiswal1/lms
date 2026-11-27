"use client";

import { useState } from "react";

export interface PracticeClock {
  open: boolean;
  /** When the running stretch began; null while paused. */
  startedAt: number | null;
  /** Time from earlier stretches. */
  bankedMs: number;
}

const CLOSED: PracticeClock = { open: false, startedAt: null, bankedMs: 0 };

const pause = (c: PracticeClock): PracticeClock =>
  c.startedAt === null ? c : { ...c, startedAt: null, bankedMs: c.bankedMs + Date.now() - c.startedAt };

/** An optional practice stopwatch or countdown. Nothing is enforced when it runs out. */
export function usePracticeTimer() {
  const [clock, setClock] = useState(CLOSED);
  /** Starts (opening the timer if needed) or pauses. */
  const toggle = () => setClock((c) => (c.startedAt === null ? { ...c, open: true, startedAt: Date.now() } : pause(c)));
  const reset = () => setClock((c) => ({ ...c, startedAt: null, bankedMs: 0 }));
  /** Showing the timer starts it; hiding it clears it. */
  const toggleOpen = () => (clock.open ? setClock(CLOSED) : toggle());
  return { clock, toggle, reset, toggleOpen };
}
