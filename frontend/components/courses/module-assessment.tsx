import { Suspense } from "react";
import Link from "next/link";
import { ClipboardCheck } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { getMyAssessmentAttempts } from "@/lib/assessments/server";
import ROUTES from "@/lib/routes";

interface ModuleAssessmentProps {
  moduleId: string;
  assessmentId: string;
}

export function ModuleAssessment({ assessmentId }: ModuleAssessmentProps) {
  return (
    <div className="flex flex-col gap-6">
      <div className="empty-state flex-col gap-4 py-12">
        <ClipboardCheck aria-hidden className="h-12 w-12 text-muted-foreground" />
        <p className="text-center text-sm text-muted-foreground">Complete this assessment to mark the lesson finished.</p>
        <Button asChild>
          <Link href={ROUTES.assessmentTake(assessmentId)}>Start assessment</Link>
        </Button>
      </div>
      <Suspense fallback={<Skeleton className="h-24 rounded-lg" />}>
        <AttemptHistory assessmentId={assessmentId} />
      </Suspense>
    </div>
  );
}

async function AttemptHistory({ assessmentId }: { assessmentId: string }) {
  const attempts = (await getMyAssessmentAttempts(assessmentId)).items;
  if (attempts.length === 0) return null;
  return (
    <section aria-labelledby="attempt-history" className="card-base p-5">
      <h2 className="section-title mb-3" id="attempt-history">Your attempts</h2>
      <ul className="divide-y divide-border">
        {attempts.map((a) => (
          <li className="flex items-center justify-between gap-3 py-2.5 text-sm" key={a.id}>
            <span>Attempt {a.attempt_number}</span>
            <span className="flex items-center gap-3">
              <span className="tabular-nums">{a.percentage === null ? "—" : `${Math.round(a.percentage)}%`}</span>
              {a.passed !== null && <Badge variant={a.passed ? "secondary" : "outline"}>{a.passed ? "Passed" : "Not passed"}</Badge>}
              <Link className="text-primary hover:underline" href={ROUTES.assessmentResult(a.id)}>
                Review
              </Link>
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
