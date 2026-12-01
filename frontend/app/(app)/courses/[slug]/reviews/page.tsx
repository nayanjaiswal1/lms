import { nullIfMissing } from "@/lib/server/api";
import { notFound, redirect } from "next/navigation";
import { CourseReviewsList } from "@/components/courses/course-reviews-list";
import { ReviewForm } from "@/components/courses/review-form";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getPublicFeedback } from "@/lib/server/feedback";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { computeCompletion } from "@/lib/courses/progress";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string }>;
}

// the backend clamps this (feedback maxReviewLimit)
const REVIEWS_LIMIT = 50;

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: `Reviews · ${slug}` };
}

export default async function CourseReviewsPage({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();
  if (!course.is_enrolled) redirect(ROUTES.course(slug));

  const [reviews, currency] = await Promise.all([
    getPublicFeedback("course", course.id, REVIEWS_LIMIT).catch(() => []),
    getPaymentsCurrency(),
  ]);

  const { completed, total } = computeCompletion(
    (course.sections ?? []).flatMap((s) => s.modules.map((m) => m.id)),
    course.progress?.modules ?? [],
  );

  return (
    <CourseTabPage active="reviews" course={course} currency={currency}>
      <ReviewForm
        className="mb-6 border-t-0 pt-0"
        courseComplete={total > 0 && completed === total}
        courseId={course.id}
        initialComment={course.my_comment}
        initialRating={course.my_rating}
      />
      <CourseReviewsList avgRating={course.avg_rating} reviewCount={course.review_count} reviews={reviews} />
    </CourseTabPage>
  );
}
