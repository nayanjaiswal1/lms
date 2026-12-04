"use client";

import dynamic from "next/dynamic";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import type { ChapterHintStat } from "@/lib/server/groups";

const ChapterHintBarChartInner = dynamic(() => import("@/components/groups/chapter-hint-bar-chart-inner"), {
  ssr: false,
  loading: () => <Skeleton className="h-40 w-full" />,
});

interface ChapterHintBarChartProps {
  stats: ChapterHintStat[];
}

export function ChapterHintBarChart({ stats }: ChapterHintBarChartProps) {
  if (stats.length === 0) {
    return (
      <div className="empty-state py-10">
        <p className="text-sm text-muted-foreground">No chapters assigned to this group yet.</p>
      </div>
    );
  }
  return <ChapterHintBarChartInner stats={stats} />;
}
