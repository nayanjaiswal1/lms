import { nullIfMissing } from "@/lib/server/api";
import { notFound } from "next/navigation";
import Link from "next/link";
import { Lock, Terminal } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { OutputQuestionsBoard } from "@/components/output-questions/output-questions-board";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getOutputQuestions } from "@/lib/server/output-questions";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: `Predict the output · ${slug}` };
}

export default async function CourseOutputPage({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();

  const questions = course.is_enrolled ? await getOutputQuestions(course.id) : null;

  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Courses", href: ROUTES.COURSES }, { label: course.title, href: ROUTES.course(course.slug) }, { label: "Predict the output" }]} />
      <PageHeader title="Predict the output" description={`${course.title}: read each snippet, type exactly what it prints, then check.`} />
      {!questions ? (
        <div className="card-base flex max-w-xl items-start gap-3 p-5">
          <Lock aria-hidden className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />
          <div className="flex flex-col items-start gap-3">
            <p className="text-sm">Enroll in this course to unlock its output practice.</p>
            <Button asChild size="sm">
              <Link href={ROUTES.course(course.slug)}>Go to the course</Link>
            </Button>
          </div>
        </div>
      ) : questions.length === 0 ? (
        <div className="empty-state">
          <Terminal aria-hidden className="h-5 w-5 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">This course has no output questions yet.</p>
        </div>
      ) : (
        <OutputQuestionsBoard courseSlug={course.slug} courseTitle={course.title} questions={questions} />
      )}
    </div>
  );
}
