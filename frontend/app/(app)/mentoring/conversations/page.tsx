import { MessageCircle } from "lucide-react";
import { getMyConversations, getMentors } from "@/lib/server/mentoring";
import { getCurrentUser } from "@/lib/server/auth";
import { getMyPermissions } from "@/lib/server/permissions";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { ConversationList } from "./conversation-list";

export const metadata = { title: "Conversations" };

export default async function MentorConversationsPage() {
  const [page, mentors, currentUser, held] = await Promise.all([
    getMyConversations(),
    getMentors(),
    getCurrentUser(),
    getMyPermissions(),
  ]);
  const isMentor = held.includes(PERMISSIONS.MENTORING.CLAIM_TICKETS);

  return (
    <div className="page-container-sm">
      <div className="mb-8 flex flex-col gap-2">
        <h1 className="page-title">Conversations</h1>
        <p className="page-description">
          {isMentor
            ? "Direct messages with your students, independent of any ticket."
            : "Direct messages with mentors, independent of any ticket."}
        </p>
      </div>

      {page.items.length === 0 ? (
        <div className="empty-state py-16">
          <MessageCircle aria-hidden className="h-12 w-12 text-muted-foreground" />
          <p className="mt-3 text-sm text-muted-foreground">
            {isMentor
              ? "No conversations yet. Students who message you from your mentor profile show up here."
              : "No conversations yet — message a mentor from their profile to start one."}
          </p>
        </div>
      ) : (
        <ConversationList
          currentUserId={currentUser?.id}
          page={page}
          parties={Object.fromEntries(mentors.map((m) => [m.user_id, { name: m.name, avatar_url: m.avatar_url ?? null }]))}
        />
      )}
    </div>
  );
}
