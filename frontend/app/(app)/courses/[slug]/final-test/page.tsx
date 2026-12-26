import { nullIfMissing } from "@/lib/server/api";
import type { Metadata } from "next";
import { notFound, redirect } from "next/navigation";
import { getCourseDetailBySlug, getFinalTest } from "@/lib/server/courses";
import { FinalTestClient } from "@/components/courses/final-test-client";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import ROUTES from "@/lib/routes";
import { NotEnrolledNotice } from "../not-enrolled-notice";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props): Promise<Metadata> {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(() => null);
  return { title: `Final Test · ${course?.title ?? slug}` };
}

export default async function FinalTestPage({ params }: Props) {
  const { slug } = await params;

  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();
  if (!course.is_enrolled) {
    return (
      <div className="page-container-sm">
        <Breadcrumb
          items={[
            { label: "Courses", href: ROUTES.COURSES },
            { label: course.title, href: ROUTES.course(slug) },
            { label: "Final Test" },
          ]}
        />
        <NotEnrolledNotice course={course} feature="the final test" />
      </div>
    );
  }

  const finalTest = await getFinalTest(course.id);
  if (!finalTest) redirect(ROUTES.course(slug));

  if (finalTest.already_passed) {
    redirect(finalTest.cert_uuid ? ROUTES.certificate(finalTest.cert_uuid) : ROUTES.course(slug));
  }
  if (finalTest.attempts_used >= finalTest.max_attempts) {
    redirect(ROUTES.course(slug));
  }

  return (
    <div className="page-container-sm">
      <Breadcrumb
        items={[
          { label: "Courses", href: ROUTES.COURSES },
          { label: course.title, href: ROUTES.course(slug) },
          { label: "Final Test" },
        ]}
      />

      <FinalTestClient courseId={course.id} courseSlug={slug} courseTitle={course.title} finalTest={finalTest} />
    </div>
  );
}
