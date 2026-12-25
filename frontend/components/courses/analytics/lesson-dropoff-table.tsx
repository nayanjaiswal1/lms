import { LoadMoreButton } from "@/components/shared/load-more-button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { ANALYTICS_LESSONS_DEFAULT_LIMIT, ANALYTICS_LESSONS_PAGE_STEP, ANALYTICS_MAX_LIMIT } from "@/lib/constants";
import type { LessonStat } from "@/lib/server/course-analytics";

interface LessonDropoffTableProps {
  lessons: LessonStat[];
  total: number;
}

export function LessonDropoffTable({ lessons, total }: LessonDropoffTableProps) {
  if (lessons.length === 0) {
    return (
      <div className="empty-state py-10">
        <p className="text-sm text-muted-foreground">This course has no lessons yet.</p>
      </div>
    );
  }
  return (
    <>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-start text-xs text-muted-foreground">
              <th className="pb-2 font-medium">Lesson</th>
              <th className="pb-2 font-medium">Started</th>
              <th className="pb-2 font-medium">Completed</th>
              <th className="pb-2 font-medium">Completion</th>
              <th className="pb-2 font-medium">Drop-off</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {lessons.map((l) => (
              <tr className="whitespace-nowrap" key={l.module_id}>
                <td className="max-w-xs py-3 pe-4">
                  <p className="truncate font-medium">{l.title}</p>
                  <p className="truncate text-xs text-muted-foreground">{l.section_title}</p>
                </td>
                <td className="py-3 pe-4">{l.started}</td>
                <td className="py-3 pe-4">{l.completed}</td>
                <td className="py-3 pe-4">{Math.round(l.completion_rate)}%</td>
                <td className="py-3 text-muted-foreground">{l.drop_off}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <LoadMoreButton
        defaultLimit={ANALYTICS_LESSONS_DEFAULT_LIMIT}
        hasMore={lessons.length < total}
        max={ANALYTICS_MAX_LIMIT}
        param="l_limit"
        step={ANALYTICS_LESSONS_PAGE_STEP}
      />
    </>
  );
}
