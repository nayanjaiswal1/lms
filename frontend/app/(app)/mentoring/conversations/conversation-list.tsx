"use client";

import Link from "next/link";
import { InfiniteSentinel } from "@/components/shared/infinite-sentinel";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import type { Page } from "@/lib/pagination";
import type { MentorConversation } from "@/lib/server/mentoring";
import { truncateId, formatDateTime } from "@/lib/tickets/format";
import { useInfinitePage } from "@/lib/use-infinite-page";
import ROUTES from "@/lib/routes";
import { LastOpenedItem } from "@/components/shared/last-opened-item";
import { LAST_OPENED_SCOPE } from "@/lib/paths/last-opened-scope";
import { loadMoreConversationsAction } from "./actions";

export interface ConversationParty {
  name: string;
  avatar_url: string | null;
}

interface ConversationListProps {
  page: Page<MentorConversation>;
  currentUserId?: string;
  /** Mentor directory keyed by user id. */
  parties: Record<string, ConversationParty>;
}

export function ConversationList({ page, currentUserId, parties }: ConversationListProps) {
  const { items: conversations, hasMore, loading, fetchNext } = useInfinitePage(page, loadMoreConversationsAction);

  return (
    <>
      <ol aria-label="Conversations" className="flex flex-col gap-3">
        {conversations.map((conv) => {
          const otherPartyId = conv.student_id === currentUserId ? conv.mentor_id : conv.student_id;
          const mentor = parties[otherPartyId];

          return (
            <LastOpenedItem as="li" id={conv.id} key={conv.id} scope={LAST_OPENED_SCOPE.CONVERSATIONS}>
              <Link className="card-interactive flex items-center gap-4 p-5" href={ROUTES.mentorConversation(conv.id)}>
                <ProfileAvatar avatarUrl={mentor?.avatar_url ?? null} name={mentor?.name ?? "User"} size="sm" />
                <div className="min-w-0 flex-1">
                  <p className="truncate font-medium text-foreground">{mentor?.name ?? truncateId(otherPartyId)}</p>
                  <p className="text-sm text-muted-foreground">Last activity {formatDateTime(conv.updated_at)}</p>
                </div>
              </Link>
            </LastOpenedItem>
          );
        })}
      </ol>
      <InfiniteSentinel hasMore={hasMore} loading={loading} onVisible={fetchNext} />
    </>
  );
}
