import { DashboardReviewWidget } from "@/components/review/dashboard-review-widget";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";
import { loadDueCards, loadStrugglingCards, loadTracks } from "./learner-data";

// One launcher into /review: flashcards due plus solved problems whose spaced revision is due today.
export async function LearnerReviews() {
  const [cards, struggling, tracks] = await Promise.all([loadDueCards(), loadStrugglingCards(), loadTracks()]);
  const problemsCount = (tracks?.revisions ?? []).reduce((n, r) => n + r.count, 0);
  if (cards === null && problemsCount === 0) return null;

  return (
    <section aria-labelledby="learner-reviews" className="flex flex-col gap-3">
      <DashboardSectionHeader id="learner-reviews" link={{ href: ROUTES.REVIEW, label: "All reviews" }} title="Review" />
      <DashboardReviewWidget
        dueCount={cards?.cards.length ?? 0}
        problemsCount={problemsCount}
        strugglingCount={struggling.cards.length}
      />
    </section>
  );
}
