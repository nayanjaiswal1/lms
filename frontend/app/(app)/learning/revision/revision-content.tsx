import Link from "next/link";
import { Suspense } from "react";
import { Brain, NotebookPen, X } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DialogClose, DialogDescription, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { ReviewSession } from "@/components/review/review-session";
import { ProblemsDue } from "@/components/review/problems-due";
import { StrugglingList } from "@/components/review/struggling-list";
import { getDueCards, getStrugglingCards, type SRSCard } from "@/lib/server/srs";
import { loadTracks } from "@/app/(app)/dashboard/_components/learner/learner-data";
import ROUTES from "@/lib/routes";
import { fetchMyProfile } from "@/lib/profile/server";
import { RevisionSettings } from "./revision-settings";

const DEFAULT_REVIEW_CAP = 20;

/** Cards per revision round: the user's setting, else 20. */
export function reviewCapOf(profile: unknown): number {
  return (profile as { learning?: { daily_review_cap?: number } } | null)?.learning?.daily_review_cap || DEFAULT_REVIEW_CAP;
}

// Revision lives only in the modal (@modal/(.)learning/revision).
export async function RevisionContent() {
  const [due, profile] = await Promise.all([getDueCards().catch(() => ({ cards: [] as SRSCard[], total: 0 })), fetchMyProfile()]);
  const cap = reviewCapOf(profile);
  const count = due.total;
  // Lead with today's doable round, not the whole backlog.
  const round = Math.min(cap, count);
  const description =
    count === 0 ? "Nothing due right now." : `Today's round: ${round} ${round === 1 ? "card" : "cards"}${count > round ? ` · ${count - round} more can wait` : ""}`;

  const body = (
    <>
      {count > 0 ? (
        <ReviewSession cards={due.cards} roundSize={cap} />
      ) : (
        <div className="empty-state">
          <Brain aria-hidden className="size-10 text-muted-foreground" />
          <p className="font-medium">You&apos;re all caught up</p>
          <p className="text-sm text-muted-foreground">New cards arrive as you save questions, mistakes and highlights.</p>
          <Button asChild size="sm" variant="outline">
            <Link href={ROUTES.LEARNING_SUBJECTS}>
              <NotebookPen aria-hidden className="size-4" />
              Open notebook
            </Link>
          </Button>
        </div>
      )}

      {/* Path items are slow to load; stream these in after the cards. */}
      <Suspense>
        <RevisionLists />
      </Suspense>
    </>
  );

  // Modal: the header stays put (title, settings and close on one row); only the cards scroll.
  return (
    <>
      <header className="flex items-center gap-3 border-b px-4 py-3 sm:px-6 sm:py-4">
        <Brain aria-hidden className="size-5 shrink-0 text-primary" />
        <div className="min-w-0 flex-1">
          <DialogTitle className="text-lg font-semibold leading-tight">Revision</DialogTitle>
          <DialogDescription className="truncate text-sm text-muted-foreground">{description}</DialogDescription>
        </div>
        <RevisionSettings cap={cap} />
        <DialogClose asChild>
          <Button aria-label="Close revision" className="shrink-0" size="icon" variant="ghost">
            <X aria-hidden className="size-4" />
          </Button>
        </DialogClose>
      </header>
      <div className="flex min-h-0 flex-1 flex-col gap-6 overflow-y-auto overscroll-contain px-4 py-5 sm:px-6">{body}</div>
    </>
  );
}

async function RevisionLists() {
  const [struggling, tracks] = await Promise.all([getStrugglingCards(), loadTracks().catch(() => null)]);
  const problems = tracks?.revisions ?? [];
  if (problems.length === 0 && struggling.cards.length === 0) return null;
  return (
    <div className="grid gap-6 border-t pt-5 sm:grid-cols-2">
      <ProblemsDue revisions={problems} />
      <StrugglingList cards={struggling.cards} />
    </div>
  );
}
