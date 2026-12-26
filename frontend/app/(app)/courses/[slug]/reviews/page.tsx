import { nullIfMissing } from "@/lib/server/api";
import { notFound } from "next/navigation";
import { CourseReviewsList } from "@/components/courses/course-reviews-list";
import { ReviewForm } from "@/components/courses/review-form";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getPublicFeedback } from "@/lib/server/feedback";
import { getI18n } from "@/lib/server/i18n";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { NotEnrolledNotice } from "../not-enrolled-notice";

interface Props {
  params: Promise<{ slug: string }>;
}

const REVIEWS_LIMIT = 50;

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const [{ t }, course] = await Promise.all([getI18n(), getCourseDetailBySlug(slug).catch(() => null)]);
  return { title: `${t("Reviews")} · ${course?.title ?? slug}` };
}

export default async function CourseReviewsPage({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();
  if (!course.is_enrolled) {
    return (
      <CourseTabPage active="reviews" course={course} currency={await getPaymentsCurrency()}>
        <NotEnrolledNotice course={course} feature="reviews" />
      </CourseTabPage>
    );
  }

  const [reviews, currency] = await Promise.all([
    getPublicFeedback("course", course.id, REVIEWS_LIMIT).catch(() => []),
    getPaymentsCurrency(),
  ]);

  return (
    <CourseTabPage active="reviews" course={course} currency={currency}>
      <ReviewForm
        className="mb-6 border-t-0 pt-0"
        courseId={course.id}
        initialComment={course.my_comment}
        initialRating={course.my_rating}
      />
      <CourseReviewsList avgRating={course.avg_rating} reviewCount={course.review_count} reviews={reviews} />
    </CourseTabPage>
  );
}
