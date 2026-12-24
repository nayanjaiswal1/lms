"use client";

import Link from "next/link";
import { ClipboardCheck, GraduationCap, Route, Users } from "lucide-react";
import type { LucideIcon } from "lucide-react";

import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreResultsAction } from "@/app/(app)/assessments/actions";
import { AttemptTrail } from "@/app/(app)/assessments/attempt-trail";
import { groupResultsBySource, type ResultSection } from "@/lib/assessments/student-view";
import type { AssessmentResult, ResultSourceType } from "@/lib/assessments/types";
import { formatLastActive } from "@/lib/mentoring/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import ROUTES from "@/lib/routes";

const SOURCE_ICON: Record<ResultSourceType, LucideIcon> = {
  course: GraduationCap,
  group: Users,
  direct: ClipboardCheck,
};

const SOURCE_LABEL: Record<ResultSourceType, string> = {
  course: "Course",
  group: "Group",
  direct: "Not part of a course or group",
};

function sourceHref(source: AssessmentResult["source"]): string | null {
  if (source.type === "course" && source.slug) return ROUTES.course(source.slug);
  if (source.type === "group" && source.id) return ROUTES.group(source.id);
  return null;
}

export function ResultsBySource({ page }: { page: Page<AssessmentResult> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreResultsAction);
  return (
    <>
      <div className="mt-4 flex flex-col gap-5">
        {groupResultsBySource(items).map((section) => (
          <SourceSection key={section.key} section={section} />
        ))}
      </div>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}

function SourceSection({ section }: { section: ResultSection }) {
  const { source, results, passed } = section;
  const Icon = SOURCE_ICON[source.type];
  const href = sourceHref(source);
  const title = source.title ?? "Other tests";
  const headingId = `results-${section.key}`;

  return (
    <section aria-labelledby={headingId} className="overflow-hidden rounded-xl border border-border bg-card">
      <header className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-border bg-muted/50 px-5 py-3">
        <span className="flex h-9 w-9 shrink-0 items-center justify-center rounded-md bg-card text-primary">
          <Icon aria-hidden className="h-5 w-5" />
        </span>
        <div className="min-w-0 flex-1">
          <h3 className="break-words text-base font-semibold" id={headingId}>
            {href ? <Link className="text-foreground hover:underline" href={href}>{title}</Link> : title}
          </h3>
          <p className="flex flex-wrap items-center gap-x-1.5 text-xs text-muted-foreground">
            {SOURCE_LABEL[source.type]}
            {source.path && (
              <>
                <span>in path</span>
                <Link className="inline-flex min-w-0 items-center gap-1 font-medium text-foreground hover:underline" href={ROUTES.learningPath(source.path.slug)}>
                  <Route aria-hidden className="h-3.5 w-3.5 shrink-0" />
                  {source.path.name}
                </Link>
              </>
            )}
          </p>
        </div>
        <p className="shrink-0 text-sm tabular-nums text-muted-foreground">
          <span className="font-semibold text-foreground">{passed}</span> of {results.length} passed
        </p>
      </header>
      <ul className="divide-y divide-border">
        {results.map((result) => (
          <ResultRow key={result.assessment_id} result={result} />
        ))}
      </ul>
    </section>
  );
}

function ResultRow({ result }: { result: AssessmentResult }) {
  const latest = result.attempts.at(-1);
  return (
    <li className="flex flex-col gap-3 px-5 py-4 sm:flex-row sm:items-center sm:justify-between sm:gap-6">
      <div className="min-w-0">
        <h4 className="break-words text-sm font-medium">
          {latest ? (
            <Link className="text-foreground hover:underline" href={ROUTES.assessmentResult(latest.id)}>{result.title}</Link>
          ) : (
            result.title
          )}
        </h4>
        <p className="mt-1 flex flex-wrap gap-x-3 gap-y-1 text-xs tabular-nums text-muted-foreground">
          <span className={result.passed ? "font-medium text-success" : "font-medium text-destructive"}>
            {result.passed ? "Passed" : "Not passed"}
          </span>
          <span>Best {Math.round(result.best_percentage)}%, pass mark {Math.round(result.pass_percentage)}%</span>
          <span>{result.attempt_count === 1 ? "1 attempt" : `${result.attempt_count} attempts`}</span>
          <time suppressHydrationWarning dateTime={result.last_at}>{formatLastActive(result.last_at)}</time>
        </p>
      </div>
      <AttemptTrail result={result} />
    </li>
  );
}
