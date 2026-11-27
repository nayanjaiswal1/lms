"use client";

import * as React from "react";
import Link from "next/link";
import { toast } from "sonner";
import { Brain, RotateCcw, ArrowLeft } from "lucide-react";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { submitReviewAction, type ReviewAttempt } from "@/app/(app)/review/actions";
import { ProblemsDue } from "@/components/review/problems-due";
import { StrugglingList } from "@/components/review/struggling-list";
import { SRS_MINUTES_PER_CARD, SRS_SOURCE_FALLBACK_LABEL, SRS_SOURCE_LABEL } from "@/lib/constants";
import { buildOptions } from "@/lib/review-options";
import { SRS_QUALITY, type SrsRating } from "@/lib/srs-quality";
import type { SRSCard } from "@/lib/server/srs";
import type { RevisionDue } from "@/app/(app)/dashboard/_components/learner/learner-data";
import ROUTES from "@/lib/routes";

const MCQ_PREF_KEY = "review.mcq";
const MCQ_LABEL = "Multiple choice";
const MCQ_UNAVAILABLE_HINT = "Needs at least 4 cards with different answers";

// The multiple-choice preference, read from storage. The in-memory value keeps the switch
// working when storage is blocked.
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

function saveMcq(on: boolean) {
  mcqChoice = on;
  try {
    window.localStorage.setItem(MCQ_PREF_KEY, on ? "1" : "0");
  } catch {
    // preference just won't persist
  }
  for (const listener of mcqListeners) listener();
}

type SessionState = "idle" | "revealed" | "complete";

type RatingCounts = Record<SrsRating, number>;

interface ReviewSessionProps {
  cards: SRSCard[];
  struggling: SRSCard[];
  problems: RevisionDue[];
}

export function ReviewSession({ cards, struggling, problems }: ReviewSessionProps) {
  const [index, setIndex] = React.useState(0);
  const [sessionState, setSessionState] = React.useState<SessionState>("idle");
  const [submitting, setSubmitting] = React.useState(false);
  const [ratings, setRatings] = React.useState<RatingCounts>({
    again: 0,
    hard: 0,
    good: 0,
    easy: 0,
  });

  const wantsMcq = React.useSyncExternalStore(subscribeMcq, readMcq, () => false);
  const [picked, setPicked] = React.useState<string | null>(null);

  const total = cards.length;
  const card = cards[index];
  const options = React.useMemo(() => (card ? buildOptions(card, cards) : null), [card, cards]);
  const mcqAvailable = cards.some((c) => buildOptions(c, cards) !== null);
  const mcq = wantsMcq && options !== null;

  function handleShowAnswer() {
    setSessionState("revealed");
  }

  function advance() {
    const nextIndex = index + 1;
    setPicked(null);
    if (nextIndex >= total) {
      setSessionState("complete");
    } else {
      setIndex(nextIndex);
      setSessionState("idle");
    }
  }

  /** Saves the review; returns false (after a toast) when it could not be saved. */
  async function save(rating: SrsRating, attempt?: ReviewAttempt) {
    if (submitting || !card) return false;
    setSubmitting(true);
    const result = await submitReviewAction(card.id, SRS_QUALITY[rating], attempt);
    setSubmitting(false);
    if (!result.ok) {
      toast.error(result.error ?? "Could not save your review.");
      return false;
    }
    setRatings((prev) => ({ ...prev, [rating]: prev[rating] + 1 }));
    return true;
  }

  async function handleRate(rating: SrsRating) {
    if (await save(rating)) advance();
  }

  async function handlePick(option: string) {
    if (picked !== null || !card) return;
    const correct = option === card.back.trim();
    if (await save(correct ? "good" : "again", { mode: "mcq", answer: option })) setPicked(option);
  }

  if (sessionState === "complete") {
    const reviewed = ratings.again + ratings.hard + ratings.good + ratings.easy;
    return (
      <main className="page-container">
        <div className="mx-auto max-w-lg">
          <div className="card-base flex flex-col items-center gap-6 p-8 text-center">
            <span className="flex h-14 w-14 items-center justify-center rounded-full bg-primary/10">
              <Brain aria-hidden className="h-7 w-7 text-primary" />
            </span>
            <div className="flex flex-col gap-1">
              <h1 className="page-title">Session complete</h1>
              <p className="page-description">
                You reviewed {reviewed} card{reviewed !== 1 ? "s" : ""}.
              </p>
            </div>

            <div className="w-full grid-responsive-2 gap-3">
              <RatingSummaryItem colorClass="text-destructive" count={ratings.again} label="Again" />
              <RatingSummaryItem colorClass="text-warning" count={ratings.hard} label="Hard" />
              <RatingSummaryItem colorClass="text-primary" count={ratings.good} label="Good" />
              <RatingSummaryItem colorClass="text-ai" count={ratings.easy} label="Easy" />
            </div>

            <Button asChild className="w-full sm:w-auto">
              <Link href={ROUTES.DASHBOARD}>
                <ArrowLeft aria-hidden className="mr-2 h-4 w-4" />
                Back to Dashboard
              </Link>
            </Button>
          </div>
          <div className="mt-6">
            <ProblemsDue revisions={problems} />
<StrugglingList cards={struggling} />
          </div>
        </div>
      </main>
    );
  }

  if (!card) return null;

  const progressPct = total > 0 ? (index / total) * 100 : 0;

  return (
    <main className="page-container">
      <div className="mx-auto max-w-2xl">
        <div className="mb-6 flex flex-col gap-3">
          <div className="flex-between gap-4">
            <Button asChild size="sm" variant="ghost">
              <Link href={ROUTES.DASHBOARD}>
                <ArrowLeft aria-hidden className="mr-1 h-4 w-4" />
                Dashboard
              </Link>
            </Button>
            <p className="text-sm font-medium tabular-nums text-muted-foreground">
              Card {index + 1} of {total}
            </p>
          </div>
          <div className="flex-between gap-4">
            <p className="text-xs text-muted-foreground">
              {total} cards · ~{Math.max(1, Math.round(total * SRS_MINUTES_PER_CARD))} min
            </p>
            <div className="flex items-center gap-2" title={mcqAvailable ? undefined : MCQ_UNAVAILABLE_HINT}>
              <Switch checked={wantsMcq && mcqAvailable} disabled={!mcqAvailable} id="review-mcq" onCheckedChange={saveMcq} />
              <Label className="text-xs" htmlFor="review-mcq">
                {MCQ_LABEL}
              </Label>
            </div>
          </div>
          <div className="progress-track h-1.5">
            { }
            <div
              aria-hidden
              className="progress-fill h-full bg-primary"
              style={{ '--progress': `${progressPct}%` } as React.CSSProperties}
            />
          </div>
        </div>

        <div className="card-base flex min-h-64 flex-col gap-6 p-8">
          <Badge className="self-start" variant="secondary">
            {SRS_SOURCE_LABEL[card.source_type] ?? SRS_SOURCE_FALLBACK_LABEL}
          </Badge>
          {mcq && options ? (
            <>
              <p className="text-center text-lg font-medium leading-relaxed">{card.front}</p>
              <ul aria-label="Answer options" className="flex flex-col gap-2">
                {options.map((option) => (
                  <li key={option}>
                    <McqOption
                      correct={option === card.back.trim()}
                      disabled={submitting || picked !== null}
                      option={option}
                      picked={picked}
                      onPick={handlePick}
                    />
                  </li>
                ))}
              </ul>
              {picked !== null && (
                <Button className="w-full" size="lg" onClick={advance}>
                  Next
                </Button>
              )}
            </>
          ) : sessionState === "idle" ? (
            <>
              <div className="flex flex-1 items-center justify-center">
                <p className="text-center text-lg font-medium leading-relaxed">{card.front}</p>
              </div>
              <Button className="w-full" size="lg" onClick={handleShowAnswer}>
                <RotateCcw aria-hidden className="mr-2 h-4 w-4" />
                Show Answer
              </Button>
            </>
          ) : (
            <>
              <p className="text-center text-sm leading-relaxed text-muted-foreground">{card.front}</p>
              <hr className="border-border" />
              <div className="flex flex-1 items-center justify-center">
                <p className="text-center text-base font-medium leading-relaxed">{card.back}</p>
              </div>
              <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                <RatingButton
                  disabled={submitting}
                  label="Again"
                  variant="again"
                  onClick={() => handleRate("again")}
                />
                <RatingButton
                  disabled={submitting}
                  label="Hard"
                  variant="hard"
                  onClick={() => handleRate("hard")}
                />
                <RatingButton
                  disabled={submitting}
                  label="Good"
                  variant="good"
                  onClick={() => handleRate("good")}
                />
                <RatingButton
                  disabled={submitting}
                  label="Easy"
                  variant="easy"
                  onClick={() => handleRate("easy")}
                />
              </div>
            </>
          )}
        </div>
        <div className="mt-6">
          <ProblemsDue revisions={problems} />
<StrugglingList cards={struggling} />
        </div>
      </div>
    </main>
  );
}

// ─── Sub-components ────────────────────────────────────────────────────────────

interface RatingButtonProps {
  label: string;
  variant: SrsRating;
  disabled: boolean;
  onClick: () => void;
}

const ratingStyles: Record<RatingButtonProps["variant"], string> = {
  again: "border-destructive/50 text-destructive hover:bg-destructive/10",
  hard:  "border-warning/50 text-warning hover:bg-warning/10",
  good:  "border-primary/50 text-primary hover:bg-primary/10",
  easy:  "border-ai/50 text-ai hover:bg-ai/10",
};

function RatingButton({ label, variant, disabled, onClick }: RatingButtonProps) {
  return (
    <Button className={`flex min-h-11 flex-col items-center justify-center gap-0.5 rounded-lg border px-3 py-2.5 text-sm font-semibold transition-colors duration-fast ease-smooth disabled:pointer-events-none disabled:opacity-50 ${ratingStyles[variant]}`}
      disabled={disabled}
      type="button"
      variant="unstyled"
      onClick={onClick}
    >
      {label}
    </Button>
  );
}

interface McqOptionProps {
  option: string;
  picked: string | null;
  correct: boolean;
  disabled: boolean;
  onPick: (option: string) => void;
}

function McqOption({ option, picked, correct, disabled, onPick }: McqOptionProps) {
  const answered = picked !== null;
  const state = !answered
    ? "border-border hover:bg-muted"
    : correct
      ? "border-success text-success"
      : option === picked
        ? "border-destructive text-destructive"
        : "border-border opacity-60";
  return (
    <Button
      className={`min-h-11 w-full justify-start whitespace-normal rounded-lg border px-4 py-2.5 text-left text-sm leading-relaxed transition-colors duration-fast ease-smooth ${state}`}
      disabled={disabled}
      type="button"
      variant="unstyled"
      onClick={() => onPick(option)}
    >
      {option}
    </Button>
  );
}

interface RatingSummaryItemProps {
  label: string;
  count: number;
  colorClass: string;
}

function RatingSummaryItem({ label, count, colorClass }: RatingSummaryItemProps) {
  return (
    <div className="card-base flex flex-col items-center gap-1 p-4 text-center">
      <p className={`text-2xl font-bold tabular-nums ${colorClass}`}>{count}</p>
      <p className="text-xs text-muted-foreground">{label}</p>
    </div>
  );
}
