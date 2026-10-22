import { Check } from "lucide-react";

// Illustrative product panels for the landing scenes. Static markup only: they
// show what a review session, a mentor booking and interview prep look
// like, not live data, so they stay aria-hidden and non-interactive.

const FLASHCARD_RATINGS = [
  { label: "Again", next: "10m" },
  { label: "Hard", next: "1d" },
  { label: "Good", next: "3d" },
  { label: "Easy", next: "6d" },
] as const;

const MENTOR_SLOTS = ["Tue, 6:00 pm", "Wed, 7:30 pm", "Fri, 5:00 pm"] as const;

const INTERVIEW_FEEDBACK = [
  "Names the token bucket and why it fits bursty traffic",
  "Missing: where the counters live when you run two servers",
  "Next question: how would you test the limiter?",
] as const;

export function FlashcardMock() {
  return (
    <div aria-hidden className="mx-auto w-full max-w-md rounded-xl border border-border bg-card p-8 text-left shadow-lg">
      <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Card 14 of 32 · due today</p>
      <p className="mt-6 text-2xl font-semibold leading-tight">What does a database index trade away to make reads faster?</p>
      <div className="mt-8 grid grid-cols-4 gap-2">
        {FLASHCARD_RATINGS.map(({ label, next }) => (
          <div className="rounded-md bg-muted px-2 py-3 text-center" key={label}>
            <p className="text-sm font-medium">{label}</p>
            <p className="mt-0.5 text-xs text-muted-foreground">{next}</p>
          </div>
        ))}
      </div>
    </div>
  );
}

export function SessionMock() {
  return (
    <div aria-hidden className="mx-auto w-full max-w-md rounded-xl border border-border bg-card p-8 text-left shadow-lg">
      <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Mentor session · 45 min</p>
      <p className="mt-6 text-2xl font-semibold leading-tight">Review my system design answer</p>
      <ul className="mt-6 flex flex-col gap-2">
        {MENTOR_SLOTS.map((slot, index) => (
          <li
            className={
              index === 1
                ? "flex items-center justify-between rounded-md bg-foreground px-4 py-3 text-sm font-medium text-background"
                : "flex items-center justify-between rounded-md bg-muted px-4 py-3 text-sm font-medium"
            }
            key={slot}
          >
            {slot}
            {index === 1 && <Check className="h-4 w-4" />}
          </li>
        ))}
      </ul>
      <p className="mt-4 text-sm text-muted-foreground">Uses 1 session credit · free cancel up to 12h before</p>
    </div>
  );
}

export function InterviewMock() {
  return (
    <div aria-hidden className="mx-auto w-full max-w-lg rounded-xl border border-border bg-card p-8 text-left shadow-lg">
      <div className="flex items-center justify-between gap-3">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Practice question · Backend</p>
        <span className="ai-badge">AI</span>
      </div>
      <p className="mt-4 text-2xl font-semibold leading-tight">Design a rate limiter for a public API.</p>
      <ul className="mt-6 flex flex-col gap-3">
        {INTERVIEW_FEEDBACK.map((line) => (
          <li className="flex gap-3 text-sm" key={line}>
            <span className="mt-2 h-1.5 w-1.5 shrink-0 rounded-full bg-foreground" />
            {line}
          </li>
        ))}
      </ul>
    </div>
  );
}
