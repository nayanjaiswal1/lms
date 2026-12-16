import Link from "next/link";
import { Brain, NotebookPen, X } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DialogClose, DialogDescription, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { ReviewSession } from "@/components/review/review-session";
import { ProblemsDue } from "@/components/review/problems-due";
import { StrugglingList } from "@/components/review/struggling-list";
import { getDueCards, getStrugglingCards, type SRSCard } from "@/lib/server/srs";
import { loadTracks } from "@/app/(app)/dashboard/_components/learner/learner-data";
import ROUTES from "@/lib/routes";
import { fetchMyProfile } from "@/lib/profile/server";
import { RevisionSettings } from "./revision-settings";

const DEFAULT_REVIEW_CAP = 20;

// Shared by the /learning/revision page and the modal that intercepts in-app links to it.
export async function RevisionContent({ variant = "page" }: { variant?: "page" | "modal" }) {
  const [due, struggling, tracks, profile] = await Promise.all([
    getDueCards().catch(() => ({ cards: [] as SRSCard[] })),
    getStrugglingCards(),
    loadTracks().catch(() => null),
    fetchMyProfile(),
  ]);
  const cap = (profile as { learning?: { daily_review_cap?: number } } | null)?.learning?.daily_review_cap || DEFAULT_REVIEW_CAP;
  const problems = tracks?.revisions ?? [];
  const count = due.cards.length;
  const description = count > 0 ? `${count} ${count === 1 ? "card" : "cards"} due today, ${Math.min(cap, count)} per round.` : "Nothing due right now.";

  const body = (
    <>
      {count > 0 ? (
        <ReviewSession cards={due.cards} flat={variant === "modal"} roundSize={cap} />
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

      {problems.length > 0 || struggling.cards.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2">
          <ProblemsDue revisions={problems} />
          <StrugglingList cards={struggling.cards} />
        </div>
      ) : null}
    </>
  );

  if (variant === "page") {
    return (
      <>
        <PageHeader description={description} icon={<Brain aria-hidden className="size-6 text-primary" />} title="Revision">
          <RevisionSettings cap={cap} />
        </PageHeader>
        {body}
      </>
    );
  }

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
