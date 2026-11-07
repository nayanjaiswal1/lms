"use client";

import { motion } from "framer-motion";
import { formatValue } from "@/lib/algo-visualizer/core/format";
import type { Step } from "@/lib/algo-visualizer/core/types";
import { cn } from "@/lib/utils";

// Matches globals.css --duration-normal / --ease-smooth.
const EASE_SMOOTH = [0.22, 1, 0.36, 1] as const;
const MAX_FRAMES = 40;

interface CallStackViewProps {
  frames: Step[];
}

interface FrameNodeProps {
  frames: Step[];
  index: number;
}

// Each callee renders inside its caller, so nesting depth is visible as indentation.
function FrameNode({ frames, index }: FrameNodeProps) {
  const frame = frames[index];
  const active = index === frames.length - 1;
  const vars = Object.entries(frame.locals);
  return (
    <motion.div
      animate={{ opacity: 1, y: 0 }}
      className="flex min-w-0 flex-col gap-1.5"
      initial={{ opacity: 0, y: -6 }}
      transition={{ duration: 0.2, ease: EASE_SMOOTH }}
    >
      <div
        className={cn(
          "min-w-0 rounded-md border-2 p-2 transition-colors duration-normal ease-smooth",
          active ? "border-primary bg-primary/10" : "border-border bg-card",
        )}
      >
        <div className="flex items-center gap-2 font-mono text-xs">
          <span className={cn("min-w-0 flex-1 truncate font-semibold", active ? "text-primary" : "text-foreground")}>{frame.func}()</span>
          <span className="shrink-0 rounded-pill bg-muted px-1.5 py-0.5 text-muted-foreground">line {frame.line}</span>
          <span className={cn("shrink-0 rounded-pill px-1.5 py-0.5 font-sans font-semibold", active ? "bg-primary text-primary-foreground" : "bg-muted text-muted-foreground")}>
            {active ? "running" : "waiting"}
          </span>
        </div>
        {vars.length > 0 && (
          <ul aria-label={`${frame.func} variables`} className="mt-1.5 flex flex-wrap gap-1">
            {vars.map(([name, value]) => (
              <li className="max-w-full truncate rounded-sm border border-border bg-background px-1.5 py-0.5 font-mono text-xs" key={name} title={`${name} = ${formatValue(value)}`}>
                <span className="text-muted-foreground">{name} = </span>
                <span className="font-semibold text-foreground">{formatValue(value)}</span>
              </li>
            ))}
          </ul>
        )}
      </div>
      {index + 1 < frames.length && (
        <div className="ml-3 min-w-0 border-l-2 border-border pl-2">
          <FrameNode frames={frames} index={index + 1} />
        </div>
      )}
    </motion.div>
  );
}

export function CallStackView({ frames }: CallStackViewProps) {
  const shown = frames.slice(-MAX_FRAMES);
  return (
    <div className="flex flex-col gap-2">
      <div className="flex-between">
        <p className="font-mono text-xs font-semibold text-foreground">call stack</p>
        <span className="text-xs text-muted-foreground">{frames.length} {frames.length === 1 ? "frame" : "frames"} deep</span>
      </div>
      <div className="overflow-x-auto">
        <FrameNode frames={shown} index={0} />
      </div>
    </div>
  );
}
