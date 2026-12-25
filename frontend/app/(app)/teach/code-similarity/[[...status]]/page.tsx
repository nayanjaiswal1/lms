import Link from "next/link";
import { notFound } from "next/navigation";
import { ShieldCheck } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PageHeader } from "@nayanjaiswal1/kit/ui/page-header";
import { FlagStatusSwitch } from "@/components/integrity/flag-status-switch";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { FLAG_SOURCE_LABEL, formatScore, isFlagStatus } from "@/lib/integrity/types";
import { requireAnyPermission } from "@/lib/server/permissions";
import { getSimilarityFlags } from "@/lib/server/similarity-flags";
import { formatDateTime } from "@/lib/tickets/format";
import ROUTES from "@/lib/routes";

interface CodeSimilarityPageProps {
  params: Promise<{ status?: string[] }>;
  searchParams: Promise<{ cursor?: string }>;
}

export const metadata = { title: "Code similarity" };

export default async function CodeSimilarityPage({ params, searchParams }: CodeSimilarityPageProps) {
  await requireAnyPermission([PERMISSIONS.INTEGRITY.REVIEW]);
  const { status: segments } = await params;
  const status = segments?.[0] ?? "open";
  if ((segments?.length ?? 0) > 1 || !isFlagStatus(status)) notFound();
  const { cursor } = await searchParams;
  const page = await getSimilarityFlags(status, cursor);

  return (
    <div className="page-container space-y-6">
      <PageHeader
        description="Accepted answers that closely match another learner's answer to the same question. Flags never change scores; you decide what happened."
        title="Code similarity"
      />
      <FlagStatusSwitch status={status} />
      {page.items.length === 0 ? (
        <div className="empty-state">
          <ShieldCheck aria-hidden className="empty-state-icon" />
          <p className="text-sm">{status === "open" ? "No open flags." : `No ${status} flags.`}</p>
        </div>
      ) : (
        <ul className="list-stack">
          {page.items.map((f) => (
            <li key={f.id}>
              <Link className="card-interactive flex flex-wrap items-center gap-3 p-4" href={ROUTES.codeSimilarityFlag(f.id)}>
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium">{f.user_name} · {f.question_title || "Deleted question"}</p>
                  <p className="truncate text-xs text-muted-foreground">
                    {FLAG_SOURCE_LABEL[f.source]}{f.context_title && ` · ${f.context_title}`} · {formatDateTime(f.created_at)} · matches {f.matches} other {f.matches === 1 ? "answer" : "answers"}
                  </p>
                </div>
                <Badge variant="outline">{formatScore(f.score)} similar</Badge>
              </Link>
            </li>
          ))}
        </ul>
      )}
      {page.next_cursor && (
        <Button asChild className="self-start" variant="outline">
          <Link href={`${ROUTES.codeSimilarity(status)}?cursor=${encodeURIComponent(page.next_cursor)}`}>Older flags</Link>
        </Button>
      )}
    </div>
  );
}
