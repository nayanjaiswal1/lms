import { FileText, Folder, Link2 } from "lucide-react";

import { Stagger, StaggerItem } from "@/components/landing/landing-motion";
import { cn } from "@/lib/utils";

// Illustrative product panels for the org scenes. Static markup, aria-hidden.

const CHAT = [
  { who: "Sana · mentor", text: "Pinned: the Week 3 project brief and the review rubric.", mine: false },
  { who: "Kabir · student", text: "Can we use Postgres instead of SQLite for the checkout service?", mine: false },
  { who: "Dev · instructor", text: "Yes. Add the schema to the repo and note why in your README.", mine: true },
] as const;

export function BatchChatMock() {
  return (
    <div aria-hidden className="mx-auto w-full max-w-lg rounded-xl border border-border bg-card p-6 text-left shadow-lg">
      <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Batch · Backend 7 · 24 students</p>
      <Stagger className="mt-5 flex flex-col gap-3">
        {CHAT.map(({ who, text, mine }) => (
          <StaggerItem
            className={cn("rounded-xl px-4 py-3 text-sm", mine ? "self-end bg-foreground text-background" : "max-w-sm bg-muted")}
            key={text}
          >
            <p className={cn("text-xs", mine ? "opacity-70" : "text-muted-foreground")}>{who}</p>
            <p className="mt-1">{text}</p>
          </StaggerItem>
        ))}
      </Stagger>
    </div>
  );
}

const WIKI_TREE = [
  { label: "Onboarding", folder: true },
  { label: "Week 1 checklist", folder: false },
  { label: "Review rubric", folder: false },
  { label: "Handbook", folder: true },
] as const;

export function WikiMock() {
  return (
    <div aria-hidden className="mx-auto grid w-full max-w-2xl overflow-hidden rounded-xl border border-border bg-card text-left shadow-lg sm:grid-cols-[14rem_1fr]">
      <ul className="flex flex-col gap-1 border-b border-border bg-muted p-4 sm:border-b-0 sm:border-r">
        {WIKI_TREE.map(({ label, folder }) => {
          const Icon = folder ? Folder : FileText;
          return (
            <li className={cn("flex items-center gap-2 rounded-md px-2 py-1.5 text-sm", folder ? "font-medium" : "ml-4 text-muted-foreground")} key={label}>
              <Icon className="h-4 w-4 shrink-0" />
              {label}
            </li>
          );
        })}
      </ul>
      <div className="p-6">
        <p className="font-mono text-xs uppercase tracking-widest text-muted-foreground">Acme Institute / Onboarding</p>
        <p className="mt-4 text-2xl font-semibold leading-tight">Week 1 checklist</p>
        <p className="mt-3 text-sm text-muted-foreground">Set up your laptop, join your batch chat and read the review rubric before Monday.</p>
        <p className="mt-6 text-xs text-muted-foreground">3 versions · 2 comments</p>
      </div>
    </div>
  );
}

const ATTEMPTS = [
  { who: "Anonymous", score: "34 / 40" },
  { who: "Anonymous", score: "29 / 40" },
  { who: "Registered · Meera N.", score: "37 / 40" },
] as const;

export function PublicTestMock() {
  return (
    <div aria-hidden className="mx-auto w-full max-w-lg rounded-xl border border-border bg-card p-6 text-left shadow-lg">
      <div className="flex items-center gap-2 rounded-md bg-muted px-3 py-2.5 text-sm">
        <Link2 className="h-4 w-4 shrink-0" />
        <span className="font-medium">Public link on · no account needed</span>
      </div>
      <p className="mt-6 font-mono text-xs uppercase tracking-widest text-muted-foreground">Attempts</p>
      <ul className="mt-3 divide-y divide-border">
        {ATTEMPTS.map(({ who, score }, index) => (
          <li className="flex items-center justify-between gap-3 py-3 text-sm" key={`${who}-${index}`}>
            <span className="font-medium">{who}</span>
            <span className="tabular-nums text-muted-foreground">{score}</span>
          </li>
        ))}
      </ul>
    </div>
  );
}
