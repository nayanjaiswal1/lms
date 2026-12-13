"use client";

import { formatDate } from "@/lib/tickets/format";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ApplyInterestPanel } from "@/components/workspace/apply-interest-panel";
import { loadMoreDiscoverWorkspacesAction } from "@/lib/workspace/discover-actions";
import type { DiscoverWorkspace } from "@/lib/workspace/discover-types";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { useInfinitePage } from "@/lib/use-infinite-page";

interface DiscoverListProps {
  page: Page<DiscoverWorkspace>;
}

export function DiscoverList({ page }: DiscoverListProps) {
  const {
    items: workspaces,
    hasMore,
    loading,
    fetchNext,
  } = useInfinitePage(page, loadMoreDiscoverWorkspacesAction);

  return (
    <>
      <div className="card-grid">
        {workspaces.map((w) => (
          <article className="card-base flex flex-col gap-3 p-6" key={w.id}>
            <h2 className="text-base font-semibold">{w.title}</h2>
            <p className="line-clamp-3 text-sm text-muted-foreground">
              {w.summary}
            </p>
            {w.skills.length > 0 && (
              <div className="flex flex-wrap gap-1.5">
                {w.skills.map((skill) => (
                  <Badge key={skill} variant="outline">
                    {skill}
                  </Badge>
                ))}
              </div>
            )}
            <span className="text-xs text-muted-foreground">
              Team of {w.team_size_min}–{w.team_size_max}
              {w.interest_deadline &&
                ` · closes ${formatDate(w.interest_deadline)}`}
            </span>
            <ApplyInterestPanel hasApplied={w.has_applied} workspaceId={w.id} />
          </article>
        ))}
      </div>
      <InfiniteSentinel
        hasMore={hasMore}
        loading={loading}
        onVisible={fetchNext}
      />
    </>
  );
}
