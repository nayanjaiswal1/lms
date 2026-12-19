import { nullIfMissing } from "@/lib/server/api";
import { notFound } from "next/navigation";
import Link from "next/link";
import { Lock, Terminal } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { OutputQuestionsBoard } from "@/components/output-questions/output-questions-board";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getOutputQuestions } from "@/lib/server/output-questions";
import { getPaymentsCurrency } from "@/lib/server/payments";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: `Output questions · ${slug}` };
}

export default async function CourseOutputPage({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();

  const [questions, currency] = await Promise.all([course.is_enrolled ? getOutputQuestions(course.id) : Promise.resolve(null), getPaymentsCurrency()]);

  return (
    <CourseTabPage active="output" course={course} currency={currency} wide>
      {!questions ? (
        <div className="card-base flex flex-col items-start gap-3 p-6">
          <Lock aria-hidden className="h-5 w-5 text-muted-foreground" />
          <h2 className="section-title">Output questions unlock when you enroll</h2>
          <p className="text-sm text-muted-foreground">
            Read a snippet, predict exactly what it prints, then check every answer at once. Run the code to see why, and export your results for your own AI.
          </p>
          <Button asChild size="sm">
            <Link href={ROUTES.course(slug)}>Enroll from the course page</Link>
          </Button>
        </div>
      ) : questions.length === 0 ? (
        <div className="empty-state">
          <Terminal aria-hidden className="h-5 w-5 text-muted-foreground" />
          <p className="text-sm text-muted-foreground">This course has no output questions yet.</p>
        </div>
      ) : (
        <OutputQuestionsBoard courseSlug={course.slug} courseTitle={course.title} questions={questions} />
      )}
    </CourseTabPage>
  );
}
