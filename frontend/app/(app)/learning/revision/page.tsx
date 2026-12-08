import type { Metadata } from "next";
import Link from "next/link";
import { Brain } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ReviewSession } from "@/components/review/review-session";
import { ProblemsDue } from "@/components/review/problems-due";
import { StrugglingList } from "@/components/review/struggling-list";
import { getDueCards, getStrugglingCards, type SRSCard } from "@/lib/server/srs";
import { loadTracks } from "@/app/(app)/dashboard/_components/learner/learner-data";
import ROUTES from "@/lib/routes";
import { fetchMyProfile } from "@/lib/profile/server";
import { ReviewCap } from "./review-cap";

const DEFAULT_REVIEW_CAP = 20;

export const metadata: Metadata = { title: "Review Cards" };

export default async function ReviewPage() {
  const [due, struggling, tracks] = await Promise.all([
    getDueCards().catch(() => ({ cards: [] as SRSCard[] })),
    getStrugglingCards(),
    loadTracks().catch(() => null),
  ]);
  const profile = await fetchMyProfile();
  const capSetting = <ReviewCap saved={(profile as { learning?: { daily_review_cap?: number } } | null)?.learning?.daily_review_cap || DEFAULT_REVIEW_CAP} />;
  const problems = tracks?.revisions ?? [];

  if (due.cards.length === 0) {
    return (
        <div className="flex flex-col gap-6">
          {problems.length === 0 && (
            <div className="empty-state">
              <Brain aria-hidden className="h-10 w-10 text-muted-foreground" />
              <p className="text-muted-foreground font-medium">You&apos;re all caught up!</p>
              <Button asChild size="sm" variant="outline">
                <Link href={ROUTES.DASHBOARD}>Back to Dashboard</Link>
              </Button>
            </div>
          )}
          <ProblemsDue revisions={problems} />
          <StrugglingList cards={struggling.cards} />
          {capSetting}
        </div>
    );
  }

  return (
    <div className="flex flex-col gap-6">
      <ReviewSession cards={due.cards} problems={problems} struggling={struggling.cards} />
      {capSetting}
    </div>
  );
}
