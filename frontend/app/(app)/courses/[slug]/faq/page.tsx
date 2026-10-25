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
  searchParams: Promise<{ batchId?: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: `FAQ · ${slug}` };
}

export default async function CourseFaqPage({ params, searchParams }: Props) {
  const { slug } = await params;
  const { batchId } = await searchParams;
  const course = await getCourseDetailBySlug(slug).catch(() => null);
  if (!course) notFound();
  if (!course.is_enrolled) redirect(ROUTES.course(slug));

  const [faqs, currency] = await Promise.all([getCourseFAQs(course.id).catch(() => []), getPaymentsCurrency()]);

  return (
    <CourseTabPage active="faq" batchId={batchId} course={course} currency={currency}>
      {batchId && <AskQuestion batchId={batchId} courseId={course.id} />}
      <FAQPanel faqs={faqs} />
    </CourseTabPage>
  );
}
