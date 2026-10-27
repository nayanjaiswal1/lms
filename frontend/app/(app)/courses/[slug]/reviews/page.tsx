import { notFound, redirect } from "next/navigation";
import { CourseReviewsList } from "@/components/courses/course-reviews-list";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getPublicFeedback } from "@/lib/server/feedback";
import { getPaymentsCurrency } from "@/lib/server/payments";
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
  const course = await getCourseDetailBySlug(slug).catch(() => null);
  if (!course) notFound();
  if (!course.is_enrolled) redirect(ROUTES.course(slug));

  const [reviews, currency] = await Promise.all([
    getPublicFeedback("course", course.id, REVIEWS_LIMIT).catch(() => []),
    getPaymentsCurrency(),
  ]);

  return (
    <CourseTabPage active="reviews" course={course} currency={currency}>
      <CourseReviewsList avgRating={course.avg_rating} reviewCount={course.review_count} reviews={reviews} />
    </CourseTabPage>
  );
}
