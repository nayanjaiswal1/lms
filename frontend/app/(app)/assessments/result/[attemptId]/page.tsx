import type { Metadata } from "next";
import Link from "next/link";
import { CheckCircle2, XCircle, Clock, Hourglass } from "lucide-react";

import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { BrandLoader } from "@/components/shared/brand-loader";
import { EvaluationCard } from "@/components/assessments/evaluation-card";
import { RefreshPoller } from "@nayanjaiswal1/kit/ui/refresh-poller";
import { RewardResultNotifier } from "@/components/rewards/reward-result-notifier";
import { getAttemptResult, getEvaluation } from "@/lib/assessments/server";
import { getMyFeedback } from "@/lib/server/feedback";
import ROUTES from "@/lib/routes";
import { PostAttemptPrompts } from "./_components/post-attempt-prompts";
import type { ReviewItem } from "@/lib/assessments/types";

export const metadata: Metadata = {
  title: "Assessment Result",
  robots: { index: false, follow: false },
};

interface PageProps {
  params: Promise<{ attemptId: string }>;
}

export default async function ResultPage({ params }: PageProps) {
  const { attemptId } = await params;
  const data = await getAttemptResult(attemptId);
  const { attempt, course } = data;
  const back = course
    ? { href: ROUTES.course(course.slug), label: `Back to ${course.title}` }
    : { href: ROUTES.ASSESSMENTS, label: "Back to assessments" };

  const evaluating = attempt.status === "evaluating";
  const evalFailed = attempt.status === "eval_failed";
  const pending = attempt.status === "submitted" || evaluating;
  const passed = attempt.passed === true;
  const pct = attempt.percentage !== null ? Math.round(attempt.percentage) : 0;

  let evaluation = null;
  if (attempt.status === "evaluated") {
    evaluation = await getEvaluation(attemptId).catch(() => null);
  }
  const hasSubjectiveEval = evaluation !== null && evaluation.per_question.length > 0;

  const showPostAttemptPrompts = !pending && !evalFailed && !evaluating;
  const [myFeedback, myExperienceReport] = showPostAttemptPrompts
    ? await Promise.all([
        getMyFeedback("assessment", attempt.assessment_id).catch(() => null),
        getMyFeedback("assessment", attemptId, "experience").catch(() => null),
      ])
    : [null, null];

  return (
    <main className="page-container-sm">
      <Breadcrumb
        items={[
          course ? { label: course.title, href: ROUTES.course(course.slug) } : { label: "Assessments", href: ROUTES.ASSESSMENTS },
          { label: data.assessment_title ? `${data.assessment_title} result` : "Result" },
        ]}
      />
      <RefreshPoller active={attempt.status === "evaluating" || attempt.status === "submitted"} intervalMs={15_000} />
      <RewardResultNotifier result={attempt.reward_result ?? null} />
      {showPostAttemptPrompts && (
        <PostAttemptPrompts
          alreadyRatedFeedback={myFeedback !== null}
          alreadyReportedExperience={myExperienceReport !== null}
          assessmentId={attempt.assessment_id}
          attemptId={attemptId}
        />
      )}
      <div className="card-raised flex flex-col items-center gap-4 p-8 text-center">
        {evaluating ? (
          <BrandLoader size="md" className="py-0" />
        ) : pending ? (
          <Hourglass aria-hidden className="h-12 w-12 text-muted-foreground" />
        ) : evalFailed ? (
          <XCircle aria-hidden className="h-12 w-12 text-destructive" />
        ) : passed ? (
          <CheckCircle2 aria-hidden className="h-12 w-12 text-ai" />
        ) : (
          <XCircle aria-hidden className="h-12 w-12 text-destructive" />
        )}

        <div className="flex flex-col gap-1">
          <h1 className="page-title tabular-nums">
            {evaluating
              ? "Evaluating…"
              : pending
                ? "Submitted"
                : evalFailed
                  ? "Evaluation failed"
                  : `${pct}%`}
          </h1>
          <p className="text-muted-foreground">
            {evaluating
              ? "Your answers are being evaluated by AI. This takes about 1–2 minutes. Refresh to check."
              : pending
                ? "Your answers are awaiting evaluation. Check back shortly."
                : evalFailed
                  ? "AI evaluation could not complete. Your instructor has been notified."
                  : passed
                    ? "You passed this assessment."
                    : "You did not reach the pass mark."}
          </p>
        </div>

        {!pending && !evalFailed && !evaluating && (
          <div className="flex flex-wrap items-center justify-center gap-3 text-sm">
            <Badge variant={passed ? "default" : "destructive"}>{passed ? "Passed" : "Not passed"}</Badge>
            {attempt.score !== null && attempt.max_score !== null && (
              <span className="text-muted-foreground">
                {attempt.score} / {attempt.max_score} points
              </span>
            )}
            <span className="inline-flex items-center gap-1 text-muted-foreground">
              <Clock className="h-4 w-4" /> {Math.round(attempt.duration_seconds / 60)} min
            </span>
            {attempt.auto_submitted && <Badge variant="secondary">Auto-submitted</Badge>}
          </div>
        )}

        <div className="flex flex-wrap items-center justify-center gap-3">
          <Button asChild variant="outline">
            <Link href={back.href}>{back.label}</Link>
          </Button>
          {(evaluating || pending) && (
            <Button asChild>
              <Link href={ROUTES.assessmentResult(attemptId)}>Refresh</Link>
            </Button>
          )}
        </div>
      </div>

      {data.show_review && data.review && data.review.length > 0 && (
        <section className="mt-8 flex flex-col gap-3">
          <h2 className="section-title">Review</h2>
          {data.review.map((item) => (
            <ReviewRow item={item} key={item.question_id} />
          ))}
        </section>
      )}

      {hasSubjectiveEval && evaluation && (
        <EvaluationCard evaluation={evaluation} />
      )}
    </main>
  );
}

function ReviewRow({ item }: { item: ReviewItem }) {
  const correct = item.is_correct === true;
  const ungraded = item.is_correct === null;
  return (
    <article className="card-base flex flex-col gap-2 p-5">
      <div className="flex items-start justify-between gap-3">
        <div className="flex items-center gap-2">
          {ungraded ? (
            <Hourglass aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
          ) : correct ? (
            <CheckCircle2 aria-hidden className="h-4 w-4 shrink-0 text-ai" />
          ) : (
            <XCircle aria-hidden className="h-4 w-4 shrink-0 text-destructive" />
          )}
          <h3 className="text-sm font-semibold">
            {item.position + 1}. {item.title}
          </h3>
        </div>
        <Badge variant="outline">
          {item.points_awarded}/{item.max_points}
        </Badge>
      </div>

      {item.type === "coding" && item.coding_result && (
        <p className="pl-6 text-xs text-muted-foreground">
          Tests passed {item.coding_result.tests_passed}/{item.coding_result.tests_total} · {item.coding_result.status}
        </p>
      )}

      {item.explanation && <p className="pl-6 text-sm text-muted-foreground">{item.explanation}</p>}
    </article>
  );
}
