import { nullIfMissing } from "@/lib/server/api";
import { notFound } from "next/navigation";
import Link from "next/link";
import { Download, ListChecks } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { CourseTabPage } from "@/components/courses/course-tab-page";
import { OutputPracticeDialog } from "@/components/output-questions/output-practice-dialog";
import { RevisionContent } from "@/components/revision-content/revision-content";
import { RevisionPlanCard } from "@/components/revision-plan/revision-plan-card";
import { computeCompletion } from "@/lib/courses/progress";
import { getCourseDetailBySlug } from "@/lib/server/courses";
import { getOutputQuestions } from "@/lib/server/output-questions";
import { getI18n } from "@/lib/server/i18n";
import { getPaymentsCurrency } from "@/lib/server/payments";
import { getRevisionContent } from "@/lib/server/revision-content";
import { getRevisionPlan } from "@/lib/server/revision-plan";
import ROUTES from "@/lib/routes";
import { NotEnrolledNotice } from "../not-enrolled-notice";

interface Props {
  params: Promise<{ slug: string }>;
}

export async function generateMetadata({ params }: Props) {
  const { slug } = await params;
  const [{ t }, course] = await Promise.all([getI18n(), getCourseDetailBySlug(slug).catch(() => null)]);
  return { title: `${t("Revision")} · ${course?.title ?? slug}` };
}

export default async function CourseRevisionPage({ params }: Props) {
  const { t } = await getI18n();
  const { slug } = await params;
  const course = await getCourseDetailBySlug(slug).catch(nullIfMissing);
  if (!course) notFound();
  if (!course.is_enrolled) {
    return (
      <CourseTabPage active="revision" course={course} currency={await getPaymentsCurrency()}>
        <NotEnrolledNotice course={course} feature="revision" />
      </CourseTabPage>
    );
  }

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
        <div className="card-base mb-4">
          <RevisionContent courseId={course.id} editable={false} initialContent={content} />
        </div>
      )}
      <div className="card-base mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="space-y-1">
          <h2 className="section-title">{t("Study with your AI")}</h2>
          <p className="text-sm text-muted-foreground">
            {t("Download a tutor skill (.zip) with this course, your completion dates, quiz results, notes, mistakes and weak topics. Upload it in Claude under Settings, Capabilities, Skills, then ask it to teach, revise or test you.")}
          </p>
        </div>
        <Button asChild size="sm" variant="outline">
          <a download href={`/api/courses/${course.id}/revision-skill`}>
            <Download aria-hidden className="h-4 w-4" />
            {t("Download skill")}
          </a>
        </Button>
      </div>
      {outputQuestions.length > 0 && <OutputPracticeDialog courseSlug={course.slug} courseTitle={course.title} questions={outputQuestions} />}
      {complete ? (
        <RevisionPlanCard courseId={course.id} plan={plan} />
      ) : (
        <div className="card-base flex flex-col items-start gap-3">
          <ListChecks aria-hidden className="h-5 w-5 text-muted-foreground" />
          <h2 className="section-title">{t("Your revision plan unlocks at the end")}</h2>
          <p className="text-sm text-muted-foreground">
            {t("Finish every lesson and we build a plan from your knowledge checks and notes: the topics to revisit first. You have done {done} of {total} so far.", { done: completed, total })}
          </p>
          <Button asChild size="sm">
            <Link href={ROUTES.course(slug)}>{t("Back to the lessons")}</Link>
          </Button>
        </div>
      )}
    </CourseTabPage>
  );
}
