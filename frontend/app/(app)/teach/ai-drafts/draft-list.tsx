"use client";

import Link from "next/link";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { loadMoreDraftsAction } from "@/lib/ai-drafts/actions";
import { KIND_LABELS, type AIDraft } from "@/lib/ai-drafts/types";
import ROUTES from "@/lib/routes";
import { formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";

export function DraftList({ page }: { page: Page<AIDraft> }) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreDraftsAction);
  if (items.length === 0) return <p className="text-sm text-muted-foreground">Your drafts will show up here.</p>;
  return (
    <section aria-label="Your drafts" className="flex flex-col gap-3">
      <h2 className="subsection-title">Your drafts</h2>
      <ul className="flex flex-col gap-3">
        {items.map((d) => (
          <li className="card-base flex-between gap-4 p-4" key={d.id}>
            <div className="min-w-0">
              <Link className="line-clamp-1 font-medium hover:underline" href={ROUTES.aiDraft(d.id)}>{d.request.topic}</Link>
              <p className="text-sm text-muted-foreground">{KIND_LABELS[d.kind]} · {formatDateTime(d.updated_at)}</p>
            </div>
            <Badge variant={d.status === "published" ? "secondary" : "outline"}>{d.status === "published" ? "Published" : "To review"}</Badge>
          </li>
        ))}
      </ul>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </section>
  );
}
