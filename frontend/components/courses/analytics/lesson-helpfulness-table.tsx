import { LoadMoreButton } from "@/components/shared/load-more-button";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { ANALYTICS_MAX_LIMIT, ANALYTICS_PAGE_STEP, ANALYTICS_QUESTIONS_DEFAULT_LIMIT } from "@/lib/constants";
import type { LessonHelpfulnessPage } from "@/lib/server/course-analytics";

export function LessonHelpfulnessTable({ data }: { data: LessonHelpfulnessPage }) {
  if (data.lessons.length === 0) {
    return (
      <div className="empty-state py-10">
        <p className="text-sm text-muted-foreground">No learner has rated a lesson yet.</p>
      </div>
    );
  }
  return (
    <>
      <p className="mb-3 text-sm text-muted-foreground">
        Lessons with at least {data.min_votes} votes and under {data.flag_below_pct}% helpful are flagged for review.
      </p>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
              <th className="pb-2 font-medium">Lesson</th>
              <th className="pb-2 font-medium">Helpful</th>
              <th className="pb-2 font-medium">Votes</th>
              <th className="pb-2 font-medium">Recent reasons</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {data.lessons.map((l) => (
              <tr className="whitespace-nowrap" key={l.module_id}>
                <td className="max-w-xs py-3 pe-4">
                  <p className="truncate font-medium">{l.title}</p>
                  {l.flagged && <Badge className="mt-1" variant="destructive">Needs review</Badge>}
                </td>
                <td className="py-3 pe-4 font-medium">{l.helpful_pct === null ? "Too few votes" : `${l.helpful_pct}%`}</td>
                <td className="py-3 pe-4">{l.helpful} up · {l.not_helpful} down</td>
                <td className="max-w-sm whitespace-normal py-3 text-muted-foreground">
                  {l.reasons.length === 0 ? "—" : l.reasons.map((r, i) => <p className="line-clamp-2" key={i}>{r}</p>)}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <LoadMoreButton
        defaultLimit={ANALYTICS_QUESTIONS_DEFAULT_LIMIT}
        hasMore={data.lessons.length < data.total}
        max={ANALYTICS_MAX_LIMIT}
        param="h_limit"
        step={ANALYTICS_PAGE_STEP}
      />
    </>
  );
}
