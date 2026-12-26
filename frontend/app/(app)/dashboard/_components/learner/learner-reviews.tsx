import { DashboardReviewWidget } from "@/components/review/dashboard-review-widget";
import ROUTES from "@/lib/routes";
import { DashboardSectionHeader } from "../section-header";
import { loadDueCards, loadStrugglingCards, loadTracks } from "./learner-data";
import { getI18n } from "@/lib/server/i18n";

export async function LearnerReviews() {
  const { t } = await getI18n();
  const [cards, struggling, tracks] = await Promise.all([loadDueCards(), loadStrugglingCards(), loadTracks()]);
  const problems = tracks?.revisions ?? [];
  if (cards === null && problems.length === 0) return null;

  return (
    <section aria-labelledby="learner-reviews" className="flex flex-col gap-3">
      <DashboardSectionHeader id="learner-reviews" link={{ href: ROUTES.REVIEW, label: t("All reviews") }} title={t("Review")} />
      <DashboardReviewWidget
        dueCount={cards?.total ?? 0}
        problems={problems}
        strugglingCount={struggling.cards.length}
      />
    </section>
  );
}
