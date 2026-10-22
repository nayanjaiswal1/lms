"use client";

import { motion, useReducedMotion } from "framer-motion";
import { FileText, Image as ImageIcon, Link as LinkIcon } from "lucide-react";

const INPUTS = [
  { icon: ImageIcon, text: "screenshot-reel.png" },
  { icon: FileText, text: "dbms-notes.pdf" },
  { icon: LinkIcon, text: "a link to a blog post on indexes" },
] as const;

const CARD = "rounded-xl border border-border bg-card p-4";
const CHIP = "mt-3 inline-block rounded-full bg-muted px-2.5 py-0.5 font-mono text-xs text-muted-foreground";

// Illustrative capture flow: three inputs, a connector that draws once, then a note and a flashcard.
export function CaptureMock() {
  const reduce = useReducedMotion();
  const enter = (delay: number) => ({
    initial: { opacity: reduce ? 1 : 0, y: reduce ? 0 : 12 },
    transition: { delay, duration: 0.5, ease: [0.16, 1, 0.3, 1] as const },
    viewport: { once: true },
    whileInView: { opacity: 1, y: 0 },
  });
  const draw = {
    initial: { pathLength: reduce ? 1 : 0 },
    transition: { delay: 0.3, duration: 0.6, ease: "easeInOut" as const },
    viewport: { once: true },
    whileInView: { pathLength: 1 },
  };

  return (
    <div aria-hidden className="mx-auto grid max-w-4xl items-center gap-4 text-left md:grid-cols-3">
      <ul className="flex flex-col gap-2">
        {INPUTS.map(({ icon: Icon, text }, index) => (
          <motion.li
            className="flex items-center gap-2 rounded-md bg-muted px-3 py-2.5 text-sm"
            key={text}
            {...enter(index * 0.06)}
          >
            <Icon aria-hidden className="h-4 w-4 shrink-0" />
            <span className="truncate">{text}</span>
          </motion.li>
        ))}
      </ul>

      <div className="flex flex-col items-center gap-2">
        <svg className="hidden h-10 w-30 md:block" fill="none" viewBox="0 0 120 40">
          <line className="stroke-border" x1="4" x2="112" y1="20" y2="20" strokeWidth="3" />
          <motion.path className="stroke-foreground" d="M4 20 H112 M102 10 L114 20 L102 30" strokeLinecap="round" strokeLinejoin="round" strokeWidth="3" {...draw} />
        </svg>
        <svg className="h-15 w-10 md:hidden" fill="none" viewBox="0 0 40 60">
          <line className="stroke-border" x1="20" x2="20" y1="4" y2="52" strokeWidth="3" />
          <motion.path className="stroke-foreground" d="M20 4 V52 M10 42 L20 54 L30 42" strokeLinecap="round" strokeLinejoin="round" strokeWidth="3" {...draw} />
        </svg>
        <p className="font-mono text-xs uppercase text-muted-foreground">checked against your notes</p>
      </div>

      <div className="flex flex-col gap-3">
        <motion.div className={CARD} {...enter(0.9)}>
          <p className="text-sm font-semibold">Indexes trade write speed for read speed</p>
          <p className="mt-1 text-sm text-muted-foreground">Every write also updates the index.</p>
          <span className={CHIP}>Journal · Databases</span>
        </motion.div>
        <motion.div className={CARD} {...enter(1.05)}>
          <p className="text-sm font-semibold">What does an index cost on writes?</p>
          <span className={CHIP}>Flashcard · due tomorrow</span>
        </motion.div>
      </div>
    </div>
  );
}
