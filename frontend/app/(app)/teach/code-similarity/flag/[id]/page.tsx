import Link from "next/link";
import { notFound } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { FlagReviewButtons } from "@/components/integrity/flag-review-buttons";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FLAG_SOURCE_LABEL, formatScore, type SimilarAnswer } from "@/lib/integrity/types";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getSimilarityFlag } from "@/lib/server/similarity-flags";
import { formatDateTime } from "@/lib/tickets/format";
import ROUTES from "@/lib/routes";

interface FlagPageProps {
  params: Promise<{ id: string }>;
}

export async function generateMetadata({ params }: FlagPageProps) {
  const { id } = await params;
  const flag = await getSimilarityFlag(id).catch(() => null);
  return { title: flag ? `${flag.user_name} · ${flag.question_title || "Deleted question"}` : "Similarity flag" };
}

function AnswerPanel({ answer, heading }: { answer: SimilarAnswer; heading: string }) {
  return (
    <section className="card-base space-y-3 min-w-0 p-4">
      <h2 className="text-sm font-semibold">{heading}</h2>
      <p className="text-xs text-muted-foreground">{answer.language} · submitted {formatDateTime(answer.submitted_at)}</p>
      <pre className="max-h-96 overflow-auto rounded-md bg-muted p-3 font-mono text-xs"><code>{answer.code}</code></pre>
    </section>
  );
}

export default async function SimilarityFlagPage({ params }: FlagPageProps) {
  await requireAnyPermission([PERMISSIONS.INTEGRITY.REVIEW]);
  const { id } = await params;
  const flag = await getSimilarityFlag(id).catch(() => null);
  if (!flag) notFound();

  return (
    <div className="page-container space-y-6">
      <Button asChild className="self-start" size="sm" variant="ghost">
        <Link href={ROUTES.codeSimilarity(flag.status)}>
          <ArrowLeft aria-hidden className="size-4" />
          Code similarity
        </Link>
      </Button>
      <PageHeader
        description={`${FLAG_SOURCE_LABEL[flag.source]}${flag.context_title ? ` · ${flag.context_title}` : ""} · ${formatScore(flag.score)} similar to the closest answer${flag.reviewed_by ? ` · reviewed by ${flag.reviewed_by}` : ""}`}
        title={`${flag.user_name} · ${flag.question_title || "Deleted question"}`}
      >
        <FlagReviewButtons id={flag.id} status={flag.status} />
      </PageHeader>
      {flag.matched.length === 0 && <p className="text-sm text-muted-foreground">The matching answers have since been deleted.</p>}
      {flag.matched.map((m, i) => (
        <div className="grid-responsive-2" key={`${m.user_id}-${i}`}>
          <AnswerPanel answer={flag.subject} heading={`${flag.subject.user_name} (flagged)`} />
          <AnswerPanel answer={m} heading={`${m.user_name} · ${formatScore(m.score)} similar`} />
        </div>
      ))}
    </div>
  );
}
