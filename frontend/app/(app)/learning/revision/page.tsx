import type { Metadata } from "next";
import Link from "next/link";
import { ArrowLeft, Brain, NotebookPen } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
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

export const metadata: Metadata = { title: "Revision" };

export default async function ReviewPage() {
  const [due, struggling, tracks, profile] = await Promise.all([
    getDueCards().catch(() => ({ cards: [] as SRSCard[] })),
    getStrugglingCards(),
    loadTracks().catch(() => null),
    fetchMyProfile(),
  ]);
  const cap = (profile as { learning?: { daily_review_cap?: number } } | null)?.learning?.daily_review_cap || DEFAULT_REVIEW_CAP;
  const problems = tracks?.revisions ?? [];
  const count = due.cards.length;

  return (
    <div className="page-container-sm flex flex-col gap-6">
      <Button asChild className="-ml-3 self-start" size="sm" variant="ghost">
        <Link href={ROUTES.LEARNING}>
          <ArrowLeft aria-hidden className="size-4" />
          My learning
        </Link>
      </Button>
      <PageHeader
        description={count > 0 ? `${count} ${count === 1 ? "card" : "cards"} due today, ${Math.min(cap, count)} per round.` : "Nothing due right now."}
        icon={<Brain aria-hidden className="size-6 text-primary" />}
        title="Revision"
      >
        <RevisionSettings cap={cap} />
      </PageHeader>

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

      {problems.length > 0 || struggling.cards.length > 0 ? (
        <div className="grid gap-4 sm:grid-cols-2">
          <ProblemsDue revisions={problems} />
          <StrugglingList cards={struggling.cards} />
        </div>
      ) : null}
    </div>
  );
}
