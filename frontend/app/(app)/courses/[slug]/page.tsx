import { notFound } from "next/navigation";
import { CourseCover } from "@/components/courses/course-cover";
import { CourseDetails } from "@/components/courses/course-details";
import { CourseExtras } from "@/components/courses/course-extras";
import { ReviewForm } from "@/components/courses/review-form";
import { CourseHeader } from "@/components/courses/course-header";
import { CourseTabs } from "@/components/courses/course-tabs";
import { CourseTracker } from "@/components/courses/course-tracker";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getCourseDetailBySlug, getFinalTest, getMyCertificateForCourse, checkThresholdCertificate } from "@/lib/server/courses";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getWikiSpaces } from "@/lib/server/wiki";
import { getCourseFAQs } from "@/lib/server/messaging";
import { computeCompletion } from "@/lib/courses/progress";
import ROUTES from "@/lib/routes";
import { PublicOverview } from "./public-overview";

interface Props {
  params: Promise<{ slug: string }>;
  searchParams: Promise<{ batchId?: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: slug };
}

export default async function CourseDetailPage({ params, searchParams }: Props) {
  const { slug } = await params;
  const { batchId } = await searchParams;

  const course = await getCourseDetailBySlug(slug).catch(() => null);
  if (!course) notFound();

  const courseId = course.id;
  const isEnrolled = course.is_enrolled;

  // Best-effort auto-issue check, run before the certificate read below — it
  // must land before that read so a certificate issued just now shows up in
  // this same render.
  if (isEnrolled) {
    await checkThresholdCertificate(courseId);
  }

  const [faqs, wikiSpaces, finalTest, myCertificate, currency] = await Promise.all([
    // visitors read the FAQ on this page; enrolled learners have it as a tab
    isEnrolled ? Promise.resolve([]) : getCourseFAQs(courseId).catch(() => []),
    isEnrolled ? getWikiSpaces().catch(() => []) : Promise.resolve([]),
    isEnrolled ? getFinalTest(courseId) : Promise.resolve(null),
    isEnrolled ? getMyCertificateForCourse(courseId) : Promise.resolve(null),
    getPaymentsCurrency(),
  ]);

  const breadcrumb = <Breadcrumb items={[{ label: "Courses", href: ROUTES.COURSES }, { label: course.title }]} />;

  if (!isEnrolled) {
    return (
      <main className="page-container">
        {breadcrumb}
        <PublicOverview course={course} currency={currency} faqs={faqs} />
      </main>
    );
  }

  const sections = course.sections ?? [];
  const progress = course.progress?.modules ?? [];
  const { completed, total } = computeCompletion(sections.flatMap((s) => s.modules.map((m) => m.id)), progress);
  const courseComplete = total > 0 && completed === total;
  const docsSpace = wikiSpaces.find((s) => s.course_id === courseId) ?? null;

  return (
    <main className="page-container">
      {breadcrumb}
      <CourseTracker
        courseId={courseId}
        enforceSequential={course.enforce_sequential ?? false}
        cover={<CourseCover className="rounded-none border-0" title={course.title} url={course.cover_url} />}
        details={<CourseDetails course={course} />}
        feedback={<ReviewForm className="border-t-0 pt-0" courseComplete={courseComplete} courseId={courseId} initialComment={course.my_comment} initialRating={course.my_rating} />}
        header={<CourseHeader course={course} currency={currency} />}
        progress={progress}
        sections={sections}
        slug={course.slug}
        tabs={<CourseTabs active="content" batchId={batchId} slug={course.slug} />}
      />
      <CourseExtras
        certificateUuid={myCertificate?.cert_uuid ?? null}
        docsSlug={docsSpace?.slug ?? null}
        hasFinalTest={Boolean(finalTest)}
        slug={course.slug}
      />
    </main>
  );
}
