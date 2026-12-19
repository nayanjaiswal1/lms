import { nullIfMissing } from "@/lib/server/api";
import { notFound, redirect } from "next/navigation";
import Link from "next/link";
import { Download, ListChecks } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { OutputQuestionsBoard } from "@/components/output-questions/output-questions-board";
import { RevisionContent } from "@/components/revision-content/revision-content";
import { RevisionPlanCard } from "@/components/revision-plan/revision-plan-card";
import { computeCompletion } from "@/lib/courses/progress";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getOutputQuestions } from "@/lib/server/output-questions";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getRevisionContent } from "@/lib/server/revision-content";
import { getRevisionPlan } from "@/lib/server/revision-plan";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  return { title: `Revision · ${slug}` };
}

export default async function CourseRevisionPage({ params }: Props) {
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();
  if (!course.is_enrolled) redirect(ROUTES.course(slug));

  const ids = course.sections.flatMap((s) => s.modules.map((m) => m.id));
  const { completed, total } = computeCompletion(ids, course.progress?.modules ?? []);
  const complete = total > 0 && completed === total;
  const [content, plan, currency, outputQuestions] = await Promise.all([
    getRevisionContent(course.id),
    complete ? getRevisionPlan(course.id).catch(() => null) : Promise.resolve(null),
    getPaymentsCurrency(),
    getOutputQuestions(course.id),
  ]);

  return (
    <CourseTabPage active="revision" course={course} currency={currency}>
      {content && (
        <div className="card-base mb-4 p-5">
          <RevisionContent courseId={course.id} editable={false} initialContent={content} />
        </div>
      )}
      <div className="card-base mb-4 flex flex-wrap items-center justify-between gap-3 p-5">
        <div className="space-y-1">
          <h2 className="section-title">Study with your AI</h2>
          <p className="text-sm text-muted-foreground">
            Download a tutor skill (.zip) with this course, your completion dates, quiz results, notes, mistakes and weak topics. Upload it in Claude under Settings, Capabilities, Skills, then ask it to teach, revise or test you.
          </p>
        </div>
        <Button asChild size="sm" variant="outline">
          <a download href={`/api/courses/${course.id}/revision-skill`}>
            <Download aria-hidden className="h-4 w-4" />
            Download skill
          </a>
        </Button>
      </div>
      {outputQuestions.length > 0 && (
        <section aria-labelledby="predict-output" className="mb-4 space-y-1">
          <h2 className="section-title" id="predict-output">Predict the output</h2>
          <p className="text-sm text-muted-foreground">Read each snippet, type exactly what it prints, then check them all at once.</p>
          <OutputQuestionsBoard courseSlug={course.slug} courseTitle={course.title} questions={outputQuestions} />
        </section>
      )}
      {complete ? (
        <RevisionPlanCard courseId={course.id} plan={plan} />
      ) : (
        <div className="card-base flex flex-col items-start gap-3 p-6">
          <ListChecks aria-hidden className="h-5 w-5 text-muted-foreground" />
          <h2 className="section-title">Your revision plan unlocks at the end</h2>
          <p className="text-sm text-muted-foreground">
            Finish every lesson and we build a plan from your knowledge checks and notes: the topics to revisit first.
            You have done {completed} of {total} so far.
          </p>
          <Button asChild size="sm">
            <Link href={ROUTES.course(slug)}>Back to the lessons</Link>
          </Button>
        </div>
      )}
    </CourseTabPage>
  );
}
