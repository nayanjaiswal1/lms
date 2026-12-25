"use client";

import Link from "next/link";
import { CheckCircle2, Lock, MessagesSquare, Pin } from "lucide-react";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { formatDateTime } from "@/lib/tickets/format";
import { loadMoreDiscussionsAction } from "@/lib/discussions/actions";
import type { DiscussionFilter, DiscussionThread } from "@/lib/discussions/types";
import { useInfinitePage } from "@/lib/use-infinite-page";
import ROUTES from "@/lib/routes";

interface DiscussionListProps {
  slug: string;
  courseId: string;
  filter: DiscussionFilter;
  pinned: DiscussionThread[];
  page: Page<DiscussionThread>;
}

export function DiscussionList({ slug, courseId, filter, pinned, page }: DiscussionListProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) =>
    loadMoreDiscussionsAction(courseId, filter, cursor),
  );
  const threads = [...pinned, ...items];
  if (threads.length === 0) {
    return (
      <div className="empty-state py-12">
        <MessagesSquare aria-hidden className="h-10 w-10 text-muted-foreground" />
        <p className="mt-3 text-sm text-muted-foreground">No discussions here yet. Ask the first question.</p>
      </div>
    );
  }
  return (
    <>
      <ol aria-label="Discussions" className="flex flex-col gap-3">
        {threads.map((t) => (
          <li className="card-base flex flex-col gap-2 p-4" key={t.id}>
            <div className="flex items-center gap-2">
              {t.is_pinned && <Pin aria-label="Pinned" className="h-4 w-4 shrink-0 text-primary" />}
              {t.is_locked && <Lock aria-label="Locked" className="h-4 w-4 shrink-0 text-muted-foreground" />}
              {t.accepted_reply_id && <CheckCircle2 aria-label="Answered" className="h-4 w-4 shrink-0 text-primary" />}
              <Link className="min-w-0 break-words font-medium text-foreground hover:underline" href={ROUTES.courseDiscussion(slug, t.id)}>
                {t.title}
              </Link>
            </div>
            <p className="text-sm text-muted-foreground">
              {t.author_name} · {formatDateTime(t.last_activity_at)} · {t.replies} {t.replies === 1 ? "reply" : "replies"} · {t.score} {Math.abs(t.score) === 1 ? "vote" : "votes"}
              {t.module_title ? ` · ${t.module_title}` : ""}
            </p>
            {t.tags.length > 0 && (
              <ul aria-label="Tags" className="flex flex-wrap gap-2">
                {t.tags.map((tag) => (
                  <li key={tag}>
                    <Link className="rounded-full bg-muted px-2 py-0.5 text-xs text-muted-foreground hover:text-foreground" href={`${ROUTES.courseDiscussions(slug)}?tag=${encodeURIComponent(tag)}`}>
                      {tag}
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </li>
        ))}
      </ol>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
