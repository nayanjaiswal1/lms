import { nullIfMissing } from "@/lib/server/api";
import { notFound, redirect } from "next/navigation";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { AskQuestion } from "@/components/messaging/ask-question";
import { FAQPanel } from "@/components/shared/faq-panel";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getCourseFAQs } from "@/lib/server/messaging";
import { getPaymentsCurrency } from "@/lib/server/payments";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ groupId?: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: `FAQ · ${slug}` };
}

export default async function CourseFaqPage({ params, searchParams }: Props) {
  const { slug } = await params;
  const { groupId } = await searchParams;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();
  if (!course.is_enrolled) redirect(ROUTES.course(slug));

  const [faqs, currency] = await Promise.all([getCourseFAQs(course.id).catch(() => []), getPaymentsCurrency()]);

  return (
    <CourseTabPage active="faq" groupId={groupId} course={course} currency={currency}>
      {groupId && <AskQuestion groupId={groupId} courseId={course.id} />}
      <FAQPanel faqs={faqs} />
    </CourseTabPage>
  );
}
