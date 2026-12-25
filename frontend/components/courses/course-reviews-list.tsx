import { Quote } from "lucide-react";
import { StarRating } from "@nayanjaiswal1/kit/ui/star-rating";
import type { PublicReview } from "@/lib/server/feedback";
import { formatDate } from "@/lib/tickets/format";
import { getI18n } from "@/lib/server/i18n";

interface CourseReviewsListProps {
  reviews: PublicReview[];
  avgRating: number | null;
  reviewCount: number;
}

export async function CourseReviewsList({ reviews, avgRating, reviewCount }: CourseReviewsListProps) {
  const { t, plural, intlLocale } = await getI18n();
  if (reviews.length === 0) {
    return (
      <div className="empty-state py-10">
        <p className="text-sm text-muted-foreground">{t("No written reviews yet.")}</p>
      </div>
    );
  }
  return (
    <section aria-label={t("Course reviews")} className="flex flex-col gap-4">
      {avgRating !== null && (
        <div className="flex items-center gap-3">
          <span className="text-2xl font-semibold tabular-nums">{avgRating.toFixed(1)}</span>
          <StarRating size="md" value={avgRating} />
          <span className="text-sm text-muted-foreground">
            {plural({ one: "{count} rating", other: "{count} ratings" }, reviewCount)}
          </span>
        </div>
      )}
      <ul className="card-base flex flex-col divide-y divide-border p-0">
        {reviews.map((review) => (
          <li className="flex flex-col gap-2 p-5" key={review.id}>
            <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
              <StarRating size="sm" value={review.rating} />
              <span className="sr-only">{t("{rating} out of 5", { rating: review.rating })}</span>
              <time className="text-xs text-muted-foreground" dateTime={review.created_at}>
                {formatDate(review.created_at, intlLocale)}
              </time>
            </div>
            <blockquote className="flex gap-2 text-sm text-foreground">
              <Quote aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-primary/60" />
              <p className="min-w-0 break-words">{review.comment}</p>
            </blockquote>
            <p className="text-sm">
              <span className="font-medium text-foreground">{review.reviewer_name}</span>
              {review.reviewer_role && <span className="text-muted-foreground"> · {review.reviewer_role}</span>}
            </p>
          </li>
        ))}
      </ul>
    </section>
  );
}
