"use client";

import { AnimatePresence, motion } from "framer-motion";
import { ArrowLeft } from "lucide-react";
import type { Step } from "@/lib/algo-visualizer/core/types";
import { cn } from "@/lib/utils";

// Matches globals.css --duration-normal / --ease-smooth.
const EASE_SMOOTH = [0.22, 1, 0.36, 1] as const;
const MAX_FRAMES = 40;
const MAX_ARGS = 4;

interface CallStackViewProps {
  frames: Step[];
}

function frameArgs(locals: Record<string, unknown>): string {
  return Object.entries(locals)
    .filter(([, v]) => typeof v === "number" || typeof v === "string" || typeof v === "boolean")
    .slice(0, MAX_ARGS)
    .map(([k, v]) => `${k}=${String(v)}`)
    .join(", ");
}

export function CallStackView({ frames }: CallStackViewProps) {
  const shown = frames.slice(-MAX_FRAMES);
  return (
    <div className="flex flex-col gap-2">
      <div className="flex-between">
        <p className="font-mono text-xs font-semibold text-foreground">call stack</p>
        <span className="text-xs text-muted-foreground">depth {frames.length}</span>
      </div>
      <div className="flex flex-col-reverse gap-1">
        <AnimatePresence initial={false}>
          {shown.map((frame, i) => {
            const active = i === shown.length - 1;
            return (
              <motion.div
                animate={{ opacity: 1, y: 0 }}
                className={cn(
                  "flex items-center gap-2 rounded-md border-2 px-3 py-1.5 font-mono text-xs transition-colors duration-normal ease-smooth",
                  active ? "border-primary bg-primary/10 text-primary" : "border-border bg-card text-muted-foreground",
                )}
                exit={{ opacity: 0, y: -8 }}
                initial={{ opacity: 0, y: -8 }}
                key={frame.depth}
                transition={{ duration: 0.2, ease: EASE_SMOOTH }}
              >
                <span className="min-w-0 flex-1 truncate font-semibold">
                  {frame.func}({frameArgs(frame.locals)})
                </span>
                {active && (
                  <span className="flex shrink-0 items-center gap-1 font-sans font-semibold">
                    <ArrowLeft aria-hidden className="h-3 w-3" /> running
                  </span>
                )}
              </motion.div>
            );
          })}
        </AnimatePresence>
      </div>
    </div>
  );
}
