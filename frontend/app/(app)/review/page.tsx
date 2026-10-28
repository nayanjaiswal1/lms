import type { Metadata } from "next";
import Link from "next/link";
import { Brain } from "lucide-react";

import { Button } from "@/components/ui/button";
import { ReviewSession } from "@/components/review/review-session";
import { StrugglingList } from "@/components/review/struggling-list";
import { getDueCards, getStrugglingCards, type SRSCard } from "@/lib/server/srs";
import ROUTES from "@/lib/routes";

export const metadata: Metadata = { title: "Review Cards" };

export default async function ReviewPage() {
  const [due, struggling] = await Promise.all([
    // Render the empty state on error; the session can only show fetched cards.
    getDueCards().catch(() => ({ cards: [] as SRSCard[] })),
    getStrugglingCards(),
  ]);

  if (due.cards.length === 0) {
    return (
      <main className="page-container">
        <div className="mx-auto flex max-w-2xl flex-col gap-6">
          <div className="empty-state">
            <Brain aria-hidden className="h-10 w-10 text-muted-foreground" />
            <p className="text-muted-foreground font-medium">You&apos;re all caught up!</p>
            <Button asChild size="sm" variant="outline">
              <Link href={ROUTES.DASHBOARD}>Back to Dashboard</Link>
            </Button>
          </div>
          <StrugglingList cards={struggling.cards} />
        </div>
      </main>
    );
  }

  return <ReviewSession cards={due.cards} struggling={struggling.cards} />;
}
