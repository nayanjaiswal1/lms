"use client";

import { motion, useReducedMotion } from "framer-motion";

// Illustrative learning loop: a track draws once, lighting each step as the stroke passes it.
// Node order follows the stroke direction (clockwise from the top-left).
const NODES = [
  { x: 130, y: 40, labelY: 22, delay: 0.25 },
  { x: 510, y: 40, labelY: 22, delay: 0.95 },
  { x: 510, y: 220, labelY: 252, delay: 1.45 },
  { x: 130, y: 220, labelY: 252, delay: 2.15 },
] as const;

const TRACK = { x: 40, y: 40, width: 560, height: 180, rx: 90 } as const;

interface LoopMockProps {
  labels: readonly string[];
}

export function LoopMock({ labels }: LoopMockProps) {
  const reduce = useReducedMotion();

  return (
    <svg aria-hidden className="mx-auto hidden h-auto w-4/5 sm:col-span-2 sm:row-start-2 sm:block" fill="none" viewBox="0 0 640 260">
      <rect {...TRACK} className="stroke-border" strokeDasharray="4 8" strokeWidth="3" />
      <motion.rect
        {...TRACK}
        className="stroke-foreground"
        initial={{ pathLength: reduce ? 1 : 0 }}
        strokeWidth="3"
        transition={{ duration: 2.4, ease: "easeInOut" }}
        viewport={{ once: true }}
        whileInView={{ pathLength: 1 }}
      />
      <text className="fill-muted-foreground font-mono text-xs uppercase" textAnchor="middle" x="320" y="136">
        one account
      </text>
      {NODES.map(({ x, y, labelY, delay }, index) => (
        <g key={labels[index]}>
          <circle className="fill-card stroke-foreground" cx={x} cy={y} r="14" strokeWidth="3" />
          <circle className="fill-border" cx={x} cy={y} r="6" />
          <motion.circle
            className="fill-fanout-sun"
            cx={x}
            cy={y}
            initial={{ opacity: reduce ? 1 : 0 }}
            r="6"
            transition={{ delay, duration: 0.3 }}
            viewport={{ once: true }}
            whileInView={{ opacity: 1 }}
          />
          <text className="fill-foreground text-sm font-medium" textAnchor="middle" x={x} y={labelY}>
            {labels[index]}
          </text>
        </g>
      ))}
    </svg>
  );
}
