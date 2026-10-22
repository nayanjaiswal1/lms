"use client";

import { useEffect, useState, type ReactNode } from "react";
import { AnimatePresence, motion, useReducedMotion } from "framer-motion";
import { CheckCircle2, Wrench } from "lucide-react";

import { cn } from "@/lib/utils";

// Illustrative chat with the student's own Claude/ChatGPT through the AI Connector (MCP).
// Loops two scenarios: a question, then an action that writes into the account.
interface Scenario {
  app: string;
  question: string;
  tool: string;
  answer: string;
  done?: string;
}

const SCENARIOS: readonly Scenario[] = [
  {
    app: "Claude",
    question: "What should I review before Friday's interview?",
    tool: "get_due_revisions",
    answer: "Six cards are due and caching is your weakest topic. Start with those two decks tonight.",
  },
  {
    app: "ChatGPT",
    question: "Add a flashcard: what does an index trade away to make reads faster?",
    tool: "create_flashcard",
    answer: "Done. Write speed and storage: every insert also has to update the index.",
    done: "Card saved · due tomorrow",
  },
];

const STEP_MS = 1300;
const HOLD_MS = 3200;
const LAST_STEP = 3;

export function ConnectorMock() {
  const reduce = useReducedMotion();
  const [scenario, setScenario] = useState(0);
  const [step, setStep] = useState(reduce ? LAST_STEP : 0);

  useEffect(() => {
    if (reduce) return;
    const timer = setTimeout(
      () => {
        if (step < LAST_STEP) return setStep(step + 1);
        setScenario((scenario + 1) % SCENARIOS.length);
        setStep(0);
      },
      step === LAST_STEP ? HOLD_MS : STEP_MS,
    );
    return () => clearTimeout(timer);
  }, [step, scenario, reduce]);

  const { app, question, tool, answer, done } = SCENARIOS[scenario];

  return (
    <div
      aria-hidden
      className="mx-auto w-full max-w-xl overflow-hidden rounded-xl border border-terminal-border bg-terminal text-left shadow-lg"
    >
      <div className="flex items-center justify-between border-b border-terminal-border bg-terminal-chrome px-4 py-2.5 text-xs text-terminal-muted-foreground">
        <span className="font-semibold text-terminal-foreground">{app}</span>
        <span className="inline-flex items-center gap-1.5">
          <span className="h-1.5 w-1.5 rounded-full bg-fanout-olive" />
          Mindforge connected
        </span>
      </div>
      <div className="min-h-64 p-4 text-sm">
        <AnimatePresence mode="wait">
          <motion.div
            animate={{ opacity: 1 }}
            className="flex flex-col gap-3"
            exit={{ opacity: 0 }}
            initial={{ opacity: 0 }}
            key={scenario}
          >
            <Bubble className="self-end bg-card text-card-foreground" show>
              {question}
            </Bubble>
            <Bubble className="self-start" show={step >= 1}>
              <span className="inline-flex items-center gap-1.5 rounded-full border border-terminal-border px-3 py-1 font-mono text-xs text-terminal-muted-foreground">
                <Wrench aria-hidden className="h-3 w-3" />
                {tool}
              </span>
            </Bubble>
            <Bubble className="max-w-sm self-start border border-terminal-border" show={step >= 2}>
              {answer}
            </Bubble>
            {done && (
              <Bubble className="self-start" show={step >= 3}>
                <span className="inline-flex items-center gap-1.5 rounded-full bg-ai/10 px-3 py-1 text-xs font-medium text-ai">
                  <CheckCircle2 aria-hidden className="h-3.5 w-3.5" />
                  {done}
                </span>
              </Bubble>
            )}
          </motion.div>
        </AnimatePresence>
      </div>
    </div>
  );
}

function Bubble({ show, className, children }: { show: boolean; className?: string; children: ReactNode }) {
  return (
    <motion.div
      animate={show ? { opacity: 1, y: 0 } : { opacity: 0, y: 8 }}
      className={cn("rounded-xl px-4 py-2.5 text-terminal-foreground", className)}
      initial={false}
      transition={{ duration: 0.25 }}
    >
      {children}
    </motion.div>
  );
}
