import { LoadMoreButton } from "@/components/shared/load-more-button";
import { ResponsiveTable } from "@nayanjaiswal1/kit/ui/responsive-table";
import { ANALYTICS_MAX_LIMIT, ANALYTICS_PAGE_STEP, ANALYTICS_QUESTIONS_DEFAULT_LIMIT } from "@/lib/constants";
import { formatMissionClock } from "@/lib/labs/kinds/debug-mission";
import type { VideoDropOffPage } from "@/lib/server/course-analytics";

export function VideoDropoffTable({ data }: { data: VideoDropOffPage }) {
  if (data.videos.length === 0) {
    return (
      <div className="empty-state py-10">
        <p className="text-sm text-muted-foreground">This course has no uploaded videos yet.</p>
      </div>
    );
  }
  return (
    <>
      <p className="mb-3 text-sm text-muted-foreground">Share of viewers who reached each part of the video.</p>
      <ResponsiveTable>
        <table className="w-full text-sm">
          <thead>
            <tr className="whitespace-nowrap border-b border-border text-left text-xs text-muted-foreground">
              <th className="pb-2 font-medium">Lesson</th>
              <th className="pb-2 font-medium">Viewers</th>
              <th className="pb-2 font-medium">Avg. watched</th>
              {data.videos[0].reached.map((_, i) => (
                <th className="pb-2 pr-3 text-right font-medium" key={i}>{i * 10}%</th>
              ))}
            </tr>
          </thead>
          <tbody className="divide-y divide-border">
            {data.videos.map((v) => (
              <tr className="whitespace-nowrap" key={v.module_id}>
                <td className="max-w-xs py-3 pr-4">
                  <p className="truncate font-medium">{v.title}</p>
                  <p className="text-xs text-muted-foreground">{formatMissionClock(v.duration_seconds)}</p>
                </td>
                <td className="py-3 pr-4">{v.viewers}</td>
                <td className="py-3 pr-4">{v.viewers === 0 ? "—" : formatMissionClock(v.avg_watched_seconds)}</td>
                {v.reached.map((n, i) => (
                  <td className="py-3 pr-3 text-right tabular-nums" key={i}>{v.viewers === 0 ? "—" : `${Math.round((n / v.viewers) * 100)}%`}</td>
                ))}
              </tr>
            ))}
          </tbody>
        </table>
      </ResponsiveTable>
      <LoadMoreButton
        defaultLimit={ANALYTICS_QUESTIONS_DEFAULT_LIMIT}
        hasMore={data.videos.length < data.total}
        max={ANALYTICS_MAX_LIMIT}
        param="v_limit"
        step={ANALYTICS_PAGE_STEP}
      />
    </>
  );
}
