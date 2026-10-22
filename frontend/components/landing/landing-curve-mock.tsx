"use client";

import { motion, useReducedMotion } from "framer-motion";

// Illustrative SM-2 schedule (ease 2.5): reviews on day 1, 7 and 22, each one flattening the forgetting curve.
const dayToX = (day: number) => 40 + (day * 580) / 30;
const TOP = 30;
const SEGMENT_SECONDS = 0.6;
const SEGMENT_STEP = 0.7;
const START_DELAY = 0.3;

const SEGMENTS = [
  { from: 0, to: 1, endY: 150 },
  { from: 1, to: 7, endY: 140 },
  { from: 7, to: 22, endY: 120 },
  { from: 22, to: 30, endY: 70 },
].map(({ from, to, endY }, index) => {
  const x0 = dayToX(from);
  const x1 = dayToX(to);
  const k = (x1 - x0) * 0.25;
  return {
    d: `M${x0} ${TOP} C${x0 + k} ${TOP}, ${x1 - k * 2} ${endY}, ${x1} ${endY}`,
    x1,
    endY,
    delay: START_DELAY + index * SEGMENT_STEP,
    review: index < 3,
  };
});

const TICKS = [
  { day: 0, anchor: "end" },
  { day: 1, anchor: "middle" },
  { day: 7, anchor: "middle" },
  { day: 22, anchor: "middle" },
] as const;

export function CurveMock() {
  const reduce = useReducedMotion();
  const fade = (delay: number) => ({
    initial: { opacity: reduce ? 1 : 0 },
    transition: { delay, duration: 0.3 },
    viewport: { once: true },
    whileInView: { opacity: 1 },
  });

  return (
    <div aria-hidden className="mx-auto w-full max-w-3xl rounded-xl border border-border bg-card p-6 text-left shadow-lg">
      <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Memory over 30 days · illustrative</p>
      <svg className="mt-4 h-auto w-full" fill="none" viewBox="0 0 640 220">
        <line className="stroke-border" x1="40" x2="620" y1="190" y2="190" />
        <line className="stroke-border" x1="40" x2="40" y1="20" y2="190" />
        <text className="fill-muted-foreground text-xs" textAnchor="middle" transform="rotate(-90 16 105)" x="16" y="105">
          Recall
        </text>
        {TICKS.map(({ day, anchor }) => (
          <text className="fill-muted-foreground text-xs" key={day} textAnchor={anchor} x={dayToX(day)} y="208">
            Day {day}
          </text>
        ))}
        <motion.g {...fade(START_DELAY)}>
          <path className="stroke-border" d={`M40 ${TOP} C200 ${TOP}, 400 185, 620 185`} strokeDasharray="4 6" strokeWidth="2" />
          <text className="fill-muted-foreground text-xs" textAnchor="end" x="620" y="176">
            no review
          </text>
        </motion.g>
        {SEGMENTS.map(({ d, x1, endY, delay, review }) => (
          <g key={d}>
            <motion.path
              className="stroke-foreground"
              d={d}
              initial={{ pathLength: reduce ? 1 : 0 }}
              strokeLinecap="round"
              strokeWidth="3"
              transition={{ delay, duration: SEGMENT_SECONDS, ease: "easeInOut" }}
              viewport={{ once: true }}
              whileInView={{ pathLength: 1 }}
            />
            {review && (
              <motion.g {...fade(delay + SEGMENT_SECONDS)}>
                <line className="stroke-foreground" strokeWidth="2" x1={x1} x2={x1} y1={endY} y2={TOP} />
                <circle className="fill-fanout-sun" cx={x1} cy={TOP} r="6" />
                <text className="fill-foreground text-xs" textAnchor="middle" x={x1} y={TOP - 12}>
                  review
                </text>
              </motion.g>
            )}
          </g>
        ))}
      </svg>
      <p className="sr-only">Each review resets recall; intervals grow from 1 to 6 to 15 days.</p>
    </div>
  );
}
