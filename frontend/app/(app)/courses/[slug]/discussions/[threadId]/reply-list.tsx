"use client";

import { CheckCircle2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import { ReportContentButton } from "@/components/shared/report-content-button";
import { cn } from "@/lib/utils";
import { formatDateTime } from "@/lib/tickets/format";
import { acceptAction, deleteReplyAction, loadMoreRepliesAction } from "@/lib/discussions/actions";
import type { DiscussionReply } from "@/lib/discussions/types";
import type { ActionResult } from "@/lib/server/api";
import { useInfinitePage } from "@/lib/use-infinite-page";
import { VoteButtons } from "./vote-buttons";

interface ReplyListProps {
  slug: string;
  threadId: string;
  page: Page<DiscussionReply>;
  acceptedId: string | null;
  canAccept: boolean;
  canModerate: boolean;
  userId?: string;
}

async function report(work: Promise<ActionResult>) {
  const result = await work;
  if (result.error) toast.error(result.error);
}

export function ReplyList({ slug, threadId, page, acceptedId, canAccept, canModerate, userId }: ReplyListProps) {
  const { items, hasMore, loading, fetchNext } = useInfinitePage(page, (cursor) => loadMoreRepliesAction(threadId, cursor));
  return (
    <section className="flex flex-col gap-3">
      <h2 className="section-title">Replies</h2>
      {items.length === 0 && <p className="text-sm text-muted-foreground">No replies yet.</p>}
      <ol className="flex flex-col gap-3">
        {items.map((r) => {
          const accepted = r.id === acceptedId;
          return (
            <li className={cn("card-base flex gap-4 p-4", accepted && "border-primary")} key={r.id}>
              <VoteButtons initialScore={r.score} initialVote={r.my_vote} targetId={r.id} threadId={threadId} />
              <div className="flex min-w-0 flex-1 flex-col gap-2">
                <p className="text-sm text-muted-foreground">{r.author_name} · {formatDateTime(r.created_at)}</p>
                {accepted && (
                  <p className="flex items-center gap-1.5 text-sm font-medium text-primary">
                    <CheckCircle2 aria-hidden className="h-4 w-4" />Accepted answer
                  </p>
                )}
                <p className="whitespace-pre-wrap break-words text-sm leading-relaxed">{r.body}</p>
                <div className="flex flex-wrap gap-1">
                  {canAccept && (
                    <Button size="sm" variant="ghost" onClick={() => void report(acceptAction(slug, threadId, accepted ? null : r.id))}>
                      {accepted ? "Remove accepted mark" : "Accept answer"}
                    </Button>
                  )}
                  {(canModerate || r.author_id === userId) && (
                    <Button size="sm" variant="ghost" onClick={() => void report(deleteReplyAction(slug, threadId, r.id))}>Delete</Button>
                  )}
                  <ReportContentButton contentId={r.id} contentType="discussion_reply" />
                </div>
              </div>
            </li>
          );
        })}
      </ol>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </section>
  );
}
