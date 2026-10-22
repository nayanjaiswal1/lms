"use client";

import type { ReactNode } from "react";
import { motion, useReducedMotion } from "framer-motion";

const PROMPT = <span className="text-terminal-muted-foreground">$ </span>;

const LINES: readonly { key: string; content: ReactNode }[] = [
  { key: "test-1", content: <>{PROMPT}pytest tests/test_checkout.py</> },
  {
    key: "fail",
    content: (
      <>
        <span className="text-fanout-clay">FAILED</span> test_discount_applies_once  assert 1999 == 1799
      </>
    ),
  },
  { key: "diff", content: <>{PROMPT}git diff</> },
  { key: "minus", content: <span className="text-fanout-clay">- total = price * qty - discount</span> },
  { key: "plus", content: <span className="text-fanout-olive">+ total = price * qty - min(discount, price * qty)</span> },
  { key: "test-2", content: <>{PROMPT}pytest -q</> },
  {
    key: "pass",
    content: (
      <>
        <span className="text-fanout-olive">16 passed</span> in 1.2s
      </>
    ),
  },
];

const GROUP = { hidden: {}, show: { transition: { delayChildren: 0.2, staggerChildren: 0.35 } } } as const;
const LINE = { hidden: { opacity: 0 }, show: { opacity: 1, transition: { duration: 0.2 } } } as const;

interface TerminalMockProps {
  // Reveal the lines one by one when scrolled into view (once). Off for the hero so LCP stays calm.
  animated?: boolean;
}

export function TerminalMock({ animated = false }: TerminalMockProps) {
  const reduce = useReducedMotion();
  const sequence = animated && !reduce;

  return (
    <div
      aria-hidden
      className="overflow-hidden rounded-xl border border-terminal-border bg-terminal text-left font-mono text-sm shadow-lg"
    >
      <div className="flex items-center gap-2 border-b border-terminal-border bg-terminal-chrome px-4 py-3">
        <span className="h-3 w-3 rounded-full bg-fanout-clay" />
        <span className="h-3 w-3 rounded-full bg-fanout-sun" />
        <span className="h-3 w-3 rounded-full bg-fanout-olive" />
        <span className="ml-3 text-xs text-terminal-muted-foreground">lab 03 · checkout bug · sandbox IDE</span>
      </div>
      <motion.pre
        className="m-0 overflow-x-auto rounded-none border-0 bg-transparent p-5 leading-7 text-terminal-foreground"
        initial={sequence ? "hidden" : false}
        variants={GROUP}
        viewport={{ once: true, margin: "-60px" }}
        whileInView="show"
      >
        {LINES.map(({ key, content }) => (
          <motion.span className="block" key={key} variants={LINE}>
            {content}
          </motion.span>
        ))}
      </motion.pre>
    </div>
  );
}
