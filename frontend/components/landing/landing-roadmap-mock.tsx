"use client";

import { motion, useReducedMotion } from "framer-motion";

// Illustrative AI roadmap: a path that draws itself across four phases, nodes lighting up in turn.
const NODES = [
  { x: 60, y: 150, label: "Foundations" },
  { x: 240, y: 70, label: "Build" },
  { x: 400, y: 140, label: "Ship" },
  { x: 580, y: 60, label: "Interview" },
] as const;

const PATH = "M60 150 C150 150 150 70 240 70 S310 140 400 140 S490 60 580 60";
const MODULES = ["Course · Databases", "Lab · Fix the checkout bug", "Practice · Rate limiter"] as const;

export function RoadmapMock() {
  const reduce = useReducedMotion();
  return (
    <div aria-hidden className="mx-auto w-full max-w-3xl rounded-xl border border-border bg-card p-5 text-left shadow-lg sm:p-6">
      <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">
        Roadmap · job-ready backend engineer · 12 weeks
      </p>
      <svg className="mt-6 h-auto w-full" fill="none" viewBox="0 0 640 200">
        <path className="stroke-border" d={PATH} strokeDasharray="4 8" strokeLinecap="round" strokeWidth="3" />
        <motion.path
          className="stroke-foreground"
          d={PATH}
          initial={{ pathLength: reduce ? 1 : 0 }}
          strokeLinecap="round"
          strokeWidth="3"
          transition={{ duration: 1.8, ease: "easeInOut" }}
          viewport={{ once: true }}
          whileInView={{ pathLength: 1 }}
        />
        {NODES.map(({ x, y, label }, index) => (
          <motion.g
            initial={{ opacity: reduce ? 1 : 0 }}
            key={label}
            transition={{ delay: 0.3 + index * 0.45, duration: 0.4 }}
            viewport={{ once: true }}
            whileInView={{ opacity: 1 }}
          >
            <circle className="fill-card stroke-foreground" cx={x} cy={y} r="11" strokeWidth="3" />
            <circle className="fill-fanout-sun" cx={x} cy={y} r="5" />
            <text className="fill-foreground text-xs font-medium" textAnchor="middle" x={x} y={y + 34}>
              {label}
            </text>
          </motion.g>
        ))}
      </svg>
      <ul className="mt-2 grid gap-2 sm:grid-cols-3">
        {MODULES.map((item) => (
          <li className="rounded-md bg-muted px-3 py-2.5 text-sm font-medium" key={item}>
            {item}
          </li>
        ))}
      </ul>
    </div>
  );
}
