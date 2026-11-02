import { CalendarClock } from "lucide-react";
import { getBookingConfig, listSessions } from "@/lib/server/sessions";
import { getMentors } from "@/lib/server/mentoring";
import { BookSessionDialog } from "@/components/sessions/book-session-dialog";
import { SessionCard } from "@/components/sessions/session-card";
import { Badge } from "@/components/ui/badge";

interface Props {
  params: Promise<{ groupId: string }>;
}

// Mentoring tab: the viewer's sessions held for this group, plus the schedule
// flow. Group scheduling is gated server-side (mentoring.manage_session_booking
// + group access), and the tab itself only shows when groupTabs allows it.
export default async function GroupMentoringPage({ params }: Props) {
  const { groupId } = await params;
  // Either read failing must not take the tab down; without a mentor list
  // there is nobody to schedule against.
  const [config, mentors, sessions] = await Promise.all([
    getBookingConfig().catch(() => null),
    getMentors().catch(() => []),
    listSessions("all").catch(() => []),
  ]);
  const groupSessions = sessions.filter((s) => s.group_id === groupId);

  return (
    <section className="flex flex-col gap-6">
      <div className="flex-between flex-wrap gap-4">
        <div className="flex items-center gap-2">
          <CalendarClock aria-hidden className="h-5 w-5 text-muted-foreground" />
          <h2 className="section-title">Mentoring sessions</h2>
          <Badge variant="secondary">{groupSessions.length}</Badge>
        </div>
        {mentors.length > 0 && (
          <BookSessionDialog
            balance={0}
            defaultDurationMinutes={config?.config.default_duration_minutes ?? 30}
            groupId={groupId}
            mentors={mentors.map((m) => ({ value: m.user_id, label: m.name }))}
            requireCredits={false}
            triggerLabel="Schedule session"
          />
        )}
      </div>

      {groupSessions.length === 0 ? (
        <div className="empty-state py-12">
          <CalendarClock aria-hidden className="h-10 w-10 text-muted-foreground" />
          <p className="mt-3 font-medium">No sessions scheduled for this group</p>
          <p className="text-sm text-muted-foreground">Schedule one and every member sees it on their calendar.</p>
        </div>
      ) : (
        <ul className="flex flex-col gap-2">
          {groupSessions.map((s) => (
            <li key={s.id}>
              <SessionCard session={s} viewerIsMentor />
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
