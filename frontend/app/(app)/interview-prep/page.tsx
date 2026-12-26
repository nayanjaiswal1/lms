import { formatDate } from "@/lib/tickets/format";
import { Suspense } from "react";
import Link from "next/link";
import { Briefcase } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { listPrepPlans } from "@/lib/server/interview-prep";
import ROUTES from "@/lib/routes";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import { InterviewHubTabs } from "@/components/interview/interview-hub-tabs";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { humanizeKey } from "@/lib/humanize";

export const metadata = { title: "Interview prep" };

const STATUS_BADGE: Record<string, string> = {
  generating:  "border border-border text-muted-foreground",
  ready:       "bg-primary text-primary-foreground",
  in_progress: "bg-primary text-primary-foreground",
  completed:   "bg-muted text-muted-foreground",
  failed:      "border border-destructive text-destructive",
};

const TYPE_LABEL: Record<string, string> = {
  quick:    "Quick",
  targeted: "Job-Targeted",
};

async function PlanList() {
  const plans = await listPrepPlans();

  if (plans.length === 0) {
    return (
      <div className="empty-state py-16">
        <Briefcase aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">
          No mock tests here. Practise with your saved questions, or analyze a job description in JD prep.
        </p>
        <Button asChild className="mt-4">
          <Link href={ROUTES.LEARNING_JD}>Analyze a JD</Link>
        </Button>
      </div>
    );
  }

  return (
    <ol aria-label="Interview prep plans" className="flex flex-col gap-3">
      {plans.map((plan) => {
        const isQuick = plan.plan_type === "quick";
        return (
          <LastOpenedItem as="li" id={plan.id} key={plan.id} scope={LAST_OPENED_SCOPE.INTERVIEW_PREP}>
            <Link
              className="card-interactive flex items-center gap-4 p-4"
              href={ROUTES.interviewPrepPlan(plan.id)}
            >
              <div className="flex flex-1 flex-col gap-1">
                <div className="flex items-center gap-2">
                  <span className="font-medium">{plan.job_title}</span>
                  <Badge variant="secondary">{TYPE_LABEL[plan.plan_type] ?? plan.plan_type}</Badge>
                  <Badge className={STATUS_BADGE[plan.status] ?? ""} variant="outline">
                    {humanizeKey(plan.status)}
                  </Badge>
                </div>
                <div className="flex gap-3 text-xs text-muted-foreground">
                  {isQuick ? (
                    <span className="capitalize">{plan.difficulty}</span>
                  ) : (
                    <>
                      <span className="capitalize">{plan.extracted_seniority}</span>
                      <span>{plan.extracted_skills.slice(0, 4).join(", ")}</span>
                    </>
                  )}
                  <span>{formatDate(plan.created_at)}</span>
                </div>
              </div>
              {plan.report && (
                <div className="flex flex-col items-end">
                  <span className="text-lg font-bold text-primary">{Math.round(plan.report.readiness_score)}</span>
                  <span className="text-xs text-muted-foreground">readiness</span>
                </div>
              )}
            </Link>
          </LastOpenedItem>
        );
      })}
    </ol>
  );
}

export default function InterviewPrepPage() {
  return (
    <div className="page-container">
      <PageHeader title="Interview prep">
        <Button asChild variant="outline">
          <Link href={ROUTES.LEARNING_SUBJECTS}>My questions</Link>
        </Button>
        <Button asChild variant="outline">
          <Link href={ROUTES.INTERVIEW_PROGRESS}>Progress</Link>
        </Button>
        <Button asChild variant="outline">
          <Link href={ROUTES.INTERVIEW_SKILLS}>Skills</Link>
        </Button>
        <Button asChild>
          <Link href={ROUTES.LEARNING_JD}>Analyze a JD</Link>
        </Button>
      </PageHeader>
      <InterviewHubTabs />
      <Suspense fallback={<Skeleton className="h-64 rounded-lg" />}>
        <PlanList />
      </Suspense>
    </div>
  );
}
