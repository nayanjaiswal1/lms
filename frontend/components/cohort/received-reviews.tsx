import { ActionButton } from "@/components/cohort/action-button";
import { markHelpfulAction } from "@/lib/cohort/actions";
import type { ReceivedReview } from "@/lib/cohort/types";

interface ReceivedReviewsProps {
  groupId: string;
  homeworkId: string;
  reviews: ReceivedReview[];
}

export function ReceivedReviews({ groupId, homeworkId, reviews }: ReceivedReviewsProps) {
  return (
    <section className="flex flex-col gap-3">
      <h3 className="subsection-title">Reviews of your work</h3>
      <ul className="flex flex-col gap-3">
        {reviews.map((r) => (
          <li className="card-base flex flex-col gap-2 p-4" key={r.id}>
            <p className="text-sm font-medium">{r.rating} out of 5</p>
            {r.feedback && <p className="whitespace-pre-wrap text-sm">{r.feedback}</p>}
            <ActionButton
              aria-pressed={r.is_helpful === true}
              className="w-fit"
              run={markHelpfulAction.bind(null, groupId, homeworkId, r.id, r.is_helpful !== true)}
              size="sm"
              variant={r.is_helpful ? "secondary" : "ghost"}
            >
              {r.is_helpful ? "Marked helpful" : "Mark as helpful"}
            </ActionButton>
          </li>
        ))}
      </ul>
    </section>
  );
}
