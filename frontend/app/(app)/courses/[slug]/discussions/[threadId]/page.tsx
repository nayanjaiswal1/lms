import { notFound } from "next/navigation";
import { CheckCircle2 } from "lucide-react";
import { Breadcrumb } from "@/components/shared/breadcrumb";
import { nullIfMissing } from "@/lib/server/api";
import { getCurrentUser } from "@/lib/server/auth";
import { getDiscussion, getDiscussionReplies } from "@/lib/discussions/server";
import { formatDateTime } from "@/lib/tickets/format";
import ROUTES from "@/lib/routes";
import { ReplyForm } from "./reply-form";
import { ReplyList } from "./reply-list";
import { ThreadActions } from "./thread-actions";
import { VoteButtons } from "./vote-buttons";

interface Props {
  params: Promise<{ slug: string; threadId: string }>;
}

export const metadata = { title: "Discussion" };

export default async function DiscussionPage({ params }: Props) {
  const { slug, threadId } = await params;
  const detail = await getDiscussion(threadId).catch(nullIfMissing);
  if (!detail) notFound();
  const [replies, user] = await Promise.all([getDiscussionReplies(threadId), getCurrentUser()]);
  const { thread, can_moderate: canModerate } = detail;

  return (
    <div className="page-container-sm flex flex-col gap-6">
      <Breadcrumb items={[{ label: "Discussions", href: ROUTES.courseDiscussions(slug) }, { label: thread.title }]} />
      <article className="card-base flex gap-4 p-5">
        <VoteButtons initialScore={thread.score} initialVote={thread.my_vote} targetId={thread.id} threadId={thread.id} />
        <div className="flex min-w-0 flex-1 flex-col gap-3">
          <h1 className="break-words text-xl font-bold">{thread.title}</h1>
          <p className="text-sm text-muted-foreground">
            {thread.author_name} · {formatDateTime(thread.created_at)}
            {thread.module_title ? ` · ${thread.module_title}` : ""}
          </p>
          <p className="whitespace-pre-wrap break-words text-sm leading-relaxed">{thread.body}</p>
          {thread.accepted_reply_id && (
            <p className="flex items-center gap-1.5 text-sm font-medium text-primary">
              <CheckCircle2 aria-hidden className="h-4 w-4" />This question has an accepted answer
            </p>
          )}
          <ThreadActions canDelete={canModerate || thread.author_id === user?.id} canModerate={canModerate} slug={slug} thread={thread} />
        </div>
      </article>
      {thread.is_locked
        ? <p className="text-sm text-muted-foreground">This discussion is locked, so it takes no more replies.</p>
        : <ReplyForm slug={slug} threadId={thread.id} />}
      <ReplyList
        acceptedId={thread.accepted_reply_id}
        canAccept={canModerate || thread.author_id === user?.id}
        canModerate={canModerate}
        page={replies}
        slug={slug}
        threadId={thread.id}
        userId={user?.id}
      />
    </div>
  );
}
