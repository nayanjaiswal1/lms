"use client";

import { useSyncExternalStore } from "react";
import Link from "next/link";
import { InfiniteSentinel } from "@nayanjaiswal1/kit/ui/infinite-sentinel";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import type { Page } from "@nayanjaiswal1/kit/lib/pagination";
import type { MentorConversation } from "@/lib/server/mentoring";
import { truncateId, formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import ROUTES from "@/lib/routes";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import { getServerUnreadThreads, getUnreadThreads, subscribeUnreadThreads } from "@/lib/messaging/live-threads";
import { loadMoreConversationsAction } from "./actions";

interface ConversationParty {
  name: string;
  avatar_url: string | null;
}

interface ConversationListProps {
  page: Page<MentorConversation>;
  currentUserId?: string;
  parties: Record<string, ConversationParty>;
}

export function ConversationList({ page, currentUserId, parties }: ConversationListProps) {
  const { items: conversations, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreConversationsAction);
  const unreadThreads = useSyncExternalStore(subscribeUnreadThreads, getUnreadThreads, getServerUnreadThreads);

  return (
    <>
      <ol aria-label="Conversations" className="flex flex-col gap-3">
        {conversations.map((conv) => {
          const otherPartyId = conv.student_id === currentUserId ? conv.mentor_id : conv.student_id;
          const mentor = parties[otherPartyId];
          const unread = unreadThreads[conv.id] ?? 0;

          return (
            <LastOpenedItem as="li" id={conv.id} key={conv.id} scope={LAST_OPENED_SCOPE.CONVERSATIONS}>
              <Link className="card-interactive flex items-center gap-4 p-5" href={ROUTES.mentorConversation(conv.id)}>
                <ProfileAvatar avatarUrl={mentor?.avatar_url ?? null} name={mentor?.name ?? "User"} size="sm" />
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium text-foreground">{mentor?.name ?? truncateId(otherPartyId)}</p>
                  <p className="text-sm text-muted-foreground">Last activity {formatDateTime(conv.updated_at)}</p>
                </div>
                {unread > 0 && (
                  <span className="rounded-full bg-primary px-2 py-0.5 text-xs font-semibold text-primary-foreground">
                    {unread} new
                  </span>
                )}
              </Link>
            </LastOpenedItem>
          );
        })}
      </ol>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
