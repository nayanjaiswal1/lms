import { MessageCircle } from "lucide-react";
import { getMyConversations, getMentors } from "@/lib/server/mentoring";
import { getCurrentUser } from "@/lib/server/auth";
import { ConversationList } from "./conversation-list";

export const metadata = { title: "Conversations" };

export default async function MentorConversationsPage() {
  const [page, mentors, currentUser] = await Promise.all([
    getMyConversations(),
    getMentors(),
    getCurrentUser(),
  ]);

  return (
    <main className="page-container-sm">
      <div className="mb-8 flex flex-col gap-2">
        <h1 className="page-title">Conversations</h1>
        <p className="page-description">Direct messages with mentors, independent of any ticket.</p>
      </div>

      {page.items.length === 0 ? (
        <div className="empty-state py-16">
          <MessageCircle aria-hidden className="h-12 w-12 text-muted-foreground" />
          <p className="mt-3 text-sm text-muted-foreground">
            No conversations yet — message a mentor from their profile to start one.
          </p>
        </div>
      ) : (
        <ConversationList
          currentUserId={currentUser?.id}
          page={page}
          parties={Object.fromEntries(mentors.map((m) => [m.user_id, { name: m.name, avatar_url: m.avatar_url ?? null }]))}
        />
      )}
    </main>
  );
}
