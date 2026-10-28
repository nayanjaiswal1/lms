import Link from "next/link";
import { RotateCcw } from "lucide-react";

import { DashboardReviewWidget } from "@/components/review/dashboard-review-widget";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";
import { loadDueCards, loadStrugglingCards, loadTracks } from "./learner-data";

// Flashcards due (launcher into /review) and solved problems whose spaced revision is due today.
export async function LearnerReviews() {
  const [cards, struggling, tracks] = await Promise.all([loadDueCards(), loadStrugglingCards(), loadTracks()]);
  const revisions = tracks?.revisions ?? [];
  if (cards === null && revisions.length === 0) return null;

  return (
    <section aria-labelledby="learner-reviews" className="flex flex-col gap-3">
      <DashboardSectionHeader id="learner-reviews" link={{ href: ROUTES.REVIEW, label: "All reviews" }} title="Review" />
      {cards !== null && <DashboardReviewWidget dueCount={cards.cards.length} strugglingCount={struggling.cards.length} />}
      {revisions.length > 0 && (
        <div className="card-base flex flex-col gap-2 p-4">
          <p className="flex items-center gap-2 text-sm font-medium">
            <RotateCcw aria-hidden className="h-4 w-4 text-primary" />
            Problems to revise today
          </p>
          <ul className="flex flex-col">
            {revisions.map((r) => (
              <li key={r.slug}>
                <Link
                  className="flex items-center justify-between gap-3 rounded-md px-2 py-2 text-sm transition-colors duration-fast ease-smooth hover:bg-accent"
                  href={ROUTES.learningPath(r.slug)}
                >
                  <span className="truncate">{r.name}</span>
                  <span className="shrink-0 tabular-nums text-muted-foreground">{r.count}</span>
                </Link>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}
