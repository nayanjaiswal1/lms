"use client";

import * as React from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Brain, CornerDownLeft, Eye } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { submitReviewAction, type ReviewAttempt } from "@/app/(app)/learning/revision/actions";
import { SRS_MINUTES_PER_CARD, SRS_SOURCE_FALLBACK_LABEL, SRS_SOURCE_LABEL } from "@/lib/constants";
import { buildOptions } from "@/lib/review-options";
import { SRS_QUALITY, type SrsRating } from "@/lib/srs-quality";
import type { SRSCard } from "@/lib/server/srs";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";

const MCQ_PREF_KEY = "review.mcq";

let mcqChoice: boolean | null = null;
const mcqListeners = new Set<() => void>();

function subscribeMcq(listener: () => void) {
  mcqListeners.add(listener);
  return () => mcqListeners.delete(listener);
}

function readMcq(): boolean {
  if (mcqChoice !== null) return mcqChoice;
  try {
    return window.localStorage.getItem(MCQ_PREF_KEY) === "1";
  } catch {
    return false;
  }
}

export function saveMcq(on: boolean) {
  mcqChoice = on;
  try {
    window.localStorage.setItem(MCQ_PREF_KEY, on ? "1" : "0");
  } catch {
  }
  for (const listener of mcqListeners) listener();
}

export function useMcqPreference() {
  return React.useSyncExternalStore(subscribeMcq, readMcq, () => false);
}

const RATINGS: { rating: SrsRating; label: string; hint: string; style: string }[] = [
  { rating: "again", label: "Again", hint: "Forgot", style: "border-destructive/40 text-destructive hover:bg-destructive/10" },
  { rating: "hard", label: "Hard", hint: "Struggled", style: "border-warning/40 text-warning hover:bg-warning/10" },
  { rating: "good", label: "Good", hint: "Recalled", style: "border-primary/40 text-primary hover:bg-primary/10" },
  { rating: "easy", label: "Easy", hint: "Instant", style: "border-ai/40 text-ai hover:bg-ai/10" },
];

type RatingCounts = Record<SrsRating, number>;
const NO_RATINGS: RatingCounts = { again: 0, hard: 0, good: 0, easy: 0 };

const sameSource = (card: SRSCard, cards: SRSCard[]) => cards.filter((c) => c.source_type === card.source_type);

const isTyping = (target: EventTarget | null) =>
  target instanceof HTMLElement && (target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName));

interface ReviewSessionProps {
  cards: SRSCard[];
  roundSize: number;
}

interface SessionState {
  round: number;
  index: number;
  revealed: boolean;
  complete: boolean;
  submitting: boolean;
  picked: string | null;
  ratings: RatingCounts;
}

type SessionAction =
  | { type: "reveal" }
  | { type: "submitting"; on: boolean }
  | { type: "rated"; rating: SrsRating; picked?: string }
  | { type: "advance"; roundLength: number }
  | { type: "nextRound" };

const START: SessionState = { round: 0, index: 0, revealed: false, complete: false, submitting: false, picked: null, ratings: NO_RATINGS };

function reduce(state: SessionState, action: SessionAction): SessionState {
  switch (action.type) {
    case "reveal":
      return { ...state, revealed: true };
    case "submitting":
      return { ...state, submitting: action.on };
    case "rated":
      return {
        ...state,
        submitting: false,
        picked: action.picked ?? state.picked,
        ratings: { ...state.ratings, [action.rating]: state.ratings[action.rating] + 1 },
      };
    case "advance":
      return state.index + 1 >= action.roundLength
        ? { ...state, picked: null, revealed: false, complete: true }
        : { ...state, picked: null, revealed: false, index: state.index + 1 };
    case "nextRound":
      return { ...START, round: state.round + 1 };
  }
}

const focusOnMount = (el: HTMLElement | null) => el?.focus({ preventScroll: true });

export function ReviewSession({ cards, roundSize }: ReviewSessionProps) {
  const [state, dispatch] = React.useReducer(reduce, START);
  const { round, index, revealed, complete, submitting, picked, ratings } = state;
  const wantsMcq = useMcqPreference();

  const size = Math.max(1, roundSize);
  const roundCards = cards.slice(round * size, (round + 1) * size);
  const remaining = cards.length - (round + 1) * size;
  const card = roundCards[index];
  const options = card ? buildOptions(card, sameSource(card, cards)) : null;
  const mcq = wantsMcq && options !== null;

  const advance = () => dispatch({ type: "advance", roundLength: roundCards.length });

  async function save(rating: SrsRating, attempt?: ReviewAttempt) {
    if (submitting || !card) return false;
    dispatch({ type: "submitting", on: true });
    const result = await submitReviewAction(card.id, SRS_QUALITY[rating], attempt);
    if (!result.ok) {
      dispatch({ type: "submitting", on: false });
      toast.error(result.error ?? "Could not save your review. Try again.");
      return false;
    }
    dispatch({ type: "rated", rating, picked: attempt?.answer });
    return true;
  }

  async function rate(rating: SrsRating) {
    if (await save(rating)) advance();
  }

  async function pick(option: string) {
    if (picked !== null || !card) return;
    await save(option === card.back.trim() ? "good" : "again", { mode: "mcq", answer: option });
  }

  function onKey(e: React.KeyboardEvent) {
    if (e.metaKey || e.ctrlKey || e.altKey || isTyping(e.target)) return;
    const onButton = e.target instanceof HTMLButtonElement;
    const n = Number(e.key);
    if (mcq && options) {
      if (picked === null && n >= 1 && n <= options.length) void pick(options[n - 1]);
      else if (picked !== null && e.key === "Enter" && !onButton) advance();
      return;
    }
    if (!revealed && e.key === " " && !onButton) {
      e.preventDefault();
      dispatch({ type: "reveal" });
    } else if (revealed && n >= 1 && n <= RATINGS.length) void rate(RATINGS[n - 1].rating);
  }

  if (complete) {
    const reviewed = ratings.again + ratings.hard + ratings.good + ratings.easy;
    const recalled = ratings.good + ratings.easy;
    return (
      <section aria-labelledby="round-done" className="card-base flex flex-col items-center gap-6 px-6 py-10 text-center">
        <span className="flex size-14 items-center justify-center rounded-full bg-primary/10">
          <Brain aria-hidden className="size-7 text-primary" />
        </span>
        <div className="flex flex-col gap-1">
          <h2 className="page-title" id="round-done">
            Round done
          </h2>
          <p className="page-description">
            You recalled {recalled} of {reviewed} {reviewed === 1 ? "card" : "cards"}.
          </p>
        </div>
        <dl className="grid w-full max-w-md grid-cols-4 gap-2">
          {RATINGS.map((r) => (
            <div className="flex flex-col items-center gap-0.5 rounded-lg border border-border px-2 py-3" key={r.rating}>
              <dd className={cn("text-xl font-semibold tabular-nums", r.style.split(" ")[1])}>{ratings[r.rating]}</dd>
              <dt className="text-xs text-muted-foreground">{r.label}</dt>
            </div>
          ))}
        </dl>
        <div className="flex flex-wrap justify-center gap-2">
          {remaining > 0 ? (
            <Button onClick={() => dispatch({ type: "nextRound" })}>Review the next {Math.min(size, remaining)}</Button>
          ) : null}
          <Button asChild variant={remaining > 0 ? "outline" : "default"}>
            <Link href={ROUTES.LEARNING}>Back to my learning</Link>
          </Button>
        </div>
        {remaining > 0 ? (
          <p className="text-xs text-muted-foreground">{remaining} more due. Stopping here is fine: they wait for tomorrow.</p>
        ) : null}
      </section>
    );
  }

  if (!card) return null;

  const position = index + 1;
  const minutes = Math.max(1, Math.round(roundCards.length * SRS_MINUTES_PER_CARD));

  return (
    <section aria-label="Revision card" className="flex flex-col gap-4">
      <div className="flex flex-col gap-2">
        <div className="flex items-baseline justify-between gap-3 text-sm">
          <p className="font-medium tabular-nums">
            Card {position} <span className="text-muted-foreground">of {roundCards.length}</span>
          </p>
          <p className="text-xs text-muted-foreground tabular-nums">
            ~{minutes} min{cards.length > roundCards.length ? ` · ${cards.length} due in total` : ""}
          </p>
        </div>
        <div aria-hidden className="flex h-1.5 gap-0.5">
          {roundCards.map((c, i) => (
            <span
              aria-hidden
              className={cn("h-full flex-1 rounded-full", i < index ? "bg-primary" : i === index ? "bg-primary/50" : "bg-muted")}
              key={c.id}
            />
          ))}
        </div>
      </div>

      {/* oxlint-disable-next-line jsx-a11y/no-noninteractive-element-interactions */}
      <article
        aria-keyshortcuts="Space 1 2 3 4 Enter"
        className="card-base flex min-h-80 flex-col gap-6 p-6 outline-none sm:p-8"
        key={card.id}
        ref={focusOnMount}
        tabIndex={-1}
        onKeyDown={onKey}
      >
        <Badge className="self-start" variant="secondary">
          {SRS_SOURCE_LABEL[card.source_type] ?? SRS_SOURCE_FALLBACK_LABEL}
        </Badge>
        <p className="text-balance text-center text-lg font-medium leading-relaxed sm:text-xl">{card.front}</p>

        {mcq && options ? (
          <>
            <ol aria-label="Answer options" className="flex flex-col gap-2">
              {options.map((option, i) => (
                <li key={option}>
                  <McqOption
                    correct={option === card.back.trim()}
                    disabled={submitting || picked !== null}
                    keyHint={i + 1}
                    option={option}
                    picked={picked}
                    onPick={(o) => void pick(o)}
                  />
                </li>
              ))}
            </ol>
            {picked !== null ? (
              <Button className="w-full" size="lg" onClick={advance}>
                Next card
                <CornerDownLeft aria-hidden className="size-4 opacity-60" />
              </Button>
            ) : null}
          </>
        ) : !revealed ? (
          <div className="mt-auto flex flex-col items-center gap-2">
            <Button className="w-full" size="lg" onClick={() => dispatch({ type: "reveal" })}>
              <Eye aria-hidden className="size-4" />
              Show answer
            </Button>
            <p className="hidden text-xs text-muted-foreground sm:block">
              Press <kbd className="rounded border border-border px-1 font-sans">Space</kbd>
            </p>
          </div>
        ) : (
          <>
            <div className="rounded-lg bg-muted/50 p-4 text-center text-base leading-relaxed" aria-live="polite">
              {card.back}
            </div>
            <div className="mt-auto flex flex-col gap-2">
              <p className="text-center text-xs text-muted-foreground">How well did you remember it?</p>
              <div className="grid grid-cols-2 gap-2 sm:grid-cols-4">
                {RATINGS.map((r, i) => (
                  <Button
                    className={cn(
                      "flex min-h-14 flex-col items-center justify-center gap-0.5 rounded-lg border px-3 py-2 transition-colors duration-fast ease-smooth disabled:pointer-events-none disabled:opacity-50",
                      r.style,
                    )}
                    disabled={submitting}
                    key={r.rating}
                    type="button"
                    variant="unstyled"
                    onClick={() => void rate(r.rating)}
                  >
                    <span className="text-sm font-semibold">{r.label}</span>
                    <span className="text-xs font-normal text-muted-foreground">
                      {r.hint}
                      <span className="hidden sm:inline"> · {i + 1}</span>
                    </span>
                  </Button>
                ))}
              </div>
            </div>
          </>
        )}
      </article>
    </section>
  );
}

interface McqOptionProps {
  option: string;
  picked: string | null;
  correct: boolean;
  disabled: boolean;
  keyHint: number;
  onPick: (option: string) => void;
}

function McqOption({ option, picked, correct, disabled, keyHint, onPick }: McqOptionProps) {
  const answered = picked !== null;
  const state = !answered
    ? "border-border hover:bg-muted"
    : correct
      ? "border-success bg-success/10 text-success"
      : option === picked
        ? "border-destructive bg-destructive/10 text-destructive"
        : "border-border opacity-60";
  return (
    <Button
      className={cn(
        "flex min-h-11 w-full items-start justify-start gap-3 whitespace-normal rounded-lg border px-4 py-2.5 text-left text-sm leading-relaxed transition-colors duration-fast ease-smooth",
        state,
      )}
      disabled={disabled}
      type="button"
      variant="unstyled"
      onClick={() => onPick(option)}
    >
      <span aria-hidden className="mt-0.5 hidden shrink-0 text-xs tabular-nums text-muted-foreground sm:inline">
        {keyHint}
      </span>
      <span className="min-w-0">{option}</span>
    </Button>
  );
}
