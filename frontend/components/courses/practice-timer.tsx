"use client";

import { useSyncExternalStore } from "react";
import { Pause, Play, RotateCcw, Timer } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { cn } from "@/lib/utils";
import type { PracticeSettings } from "@/lib/courses/practice-settings";
import type { PracticeClock } from "@/lib/courses/use-practice-timer";

interface PracticeTimerProps {
  clock: PracticeClock;
  mode: PracticeSettings["practice_timer"];
  minutes: number;
  onToggle: () => void;
  onReset: () => void;
  onToggleOpen: () => void;
}

function everyTick(listener: () => void) {
  const id = setInterval(listener, 250);
  return () => clearInterval(id);
}

const pad = (n: number) => String(n).padStart(2, "0");
const formatClock = (s: number) => `${s >= 3600 ? `${Math.floor(s / 3600)}:` : ""}${pad(Math.floor(s / 60) % 60)}:${pad(s % 60)}`;

export function PracticeTimer({ clock, mode, minutes, onToggle, onReset, onToggleOpen }: PracticeTimerProps) {
  // Only this component re-renders as the clock ticks.
  const elapsed = useSyncExternalStore(
    everyTick,
    () => Math.floor((clock.bankedMs + (clock.startedAt === null ? 0 : Date.now() - clock.startedAt)) / 1000),
    () => 0,
  );
  const remaining = Math.max(0, minutes * 60 - elapsed);
  const over = mode === "countdown" && remaining === 0;
  const running = clock.startedAt !== null;
  return (
    <div className={cn("flex items-center rounded-md", clock.open && "bg-muted")}>
      {clock.open && (
        <>
          <Button aria-label={running ? "Pause timer" : "Start timer"} size="sm" type="button" variant="ghost" onClick={onToggle}>
            {running ? <Pause aria-hidden className="h-4 w-4" /> : <Play aria-hidden className="h-4 w-4" />}
          </Button>
          <span className={cn("font-mono text-sm tabular-nums", over ? "text-destructive" : "text-primary")} role="timer">
            {formatClock(mode === "countdown" ? remaining : elapsed)}
          </span>
          {over && <output className="sr-only">Time is up</output>}
          <Button aria-label="Reset timer" size="sm" type="button" variant="ghost" onClick={onReset}>
            <RotateCcw aria-hidden className="h-3.5 w-3.5" />
          </Button>
        </>
      )}
      <Button aria-label={clock.open ? "Close timer" : "Open timer"} aria-pressed={clock.open} size="sm" title="Timer" type="button" variant="ghost" onClick={onToggleOpen}>
        <Timer aria-hidden className={cn("h-4 w-4", clock.open && "text-primary")} />
      </Button>
    </div>
  );
}
