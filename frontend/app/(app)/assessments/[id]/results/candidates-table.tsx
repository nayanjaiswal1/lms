"use client";

import { InfiniteSentinel } from "@/components/shared/infinite-sentinel";
import { ResponsiveTable } from "@/components/ui/responsive-table";
import type { Page } from "@/lib/pagination";
import type { PublicCandidate } from "@/lib/server/public";
import { useInfinitePage, type LoadMorePage } from "@/lib/use-infinite-page";

/** Hiring candidates, newest first; further pages load as the reader scrolls. */
export function CandidatesTable({ page, loadMore }: { page: Page<PublicCandidate>; loadMore: LoadMorePage<PublicCandidate> }) {
  const { items: candidates, hasMore, loading, fetchNext } = useInfinitePage(page, loadMore);
  if (candidates.length === 0) {
    return <p className="text-sm text-muted-foreground">No candidates yet. Share the public link to start receiving applications.</p>;
  }

  const fmt = (sec: number | undefined) => {
    if (!sec) return "—";
    const m = Math.floor(sec / 60);
    const s = sec % 60;
    return `${m}m ${s}s`;
  };

  return (
    <ResponsiveTable>
      <table className="w-full text-sm">
        <thead>
          <tr className="whitespace-nowrap border-b border-border text-left text-muted-foreground">
            <th className="py-3 pr-4 font-medium">Candidate</th>
            <th className="py-3 pr-4 font-medium">Email</th>
            <th className="py-3 pr-4 font-medium">Status</th>
            <th className="py-3 pr-4 font-medium">Score</th>
            <th className="py-3 pr-4 font-medium">Result</th>
            <th className="py-3 pr-4 font-medium">Duration</th>
          </tr>
        </thead>
        <tbody>
          {candidates.map((c) => (
            <tr className="whitespace-nowrap border-b border-border/60" key={c.id}>
              <td className="py-3 pr-4 font-medium">{c.name}</td>
              <td className="py-3 pr-4 text-muted-foreground">{c.email}</td>
              <td className="py-3 pr-4 capitalize text-muted-foreground">{c.status}</td>
              <td className="py-3 pr-4 tabular-nums">
                {c.percentage !== undefined ? `${Math.round(c.percentage)}%` : "—"}
              </td>
              <td className="py-3 pr-4">
                {c.passed === undefined ? (
                  <span className="text-muted-foreground">—</span>
                ) : c.passed ? (
                  <span className="font-medium text-primary">Passed</span>
                ) : (
                  <span className="text-destructive">Failed</span>
                )}
              </td>
              <td className="py-3 pr-4 tabular-nums text-muted-foreground">
                {fmt(c.duration_sec)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </ResponsiveTable>
  );
}
