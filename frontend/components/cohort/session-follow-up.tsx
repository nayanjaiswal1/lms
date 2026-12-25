import { ActionItemForm } from "@/components/cohort/action-item-form";
import { ActionItems } from "@/components/cohort/action-items";
import { SessionAttendance } from "@/components/cohort/session-attendance";
import { getAttendance, getSessionActionItems } from "@/lib/cohort/server";
import { getGroupRoster } from "@/lib/server/groups";
import type { MentorSession } from "@/lib/server/sessions";

const JOIN_EARLY_MS = 15 * 60_000;

interface SessionFollowUpProps {
  session: MentorSession;
  viewerId: string | undefined;
}

export async function SessionFollowUp({ session, viewerId }: SessionFollowUpProps) {
  const groupId = session.group_id;
  const [items, attendance, members] = await Promise.all([
    getSessionActionItems(session.id).catch(() => []),
    groupId ? getAttendance(groupId, session.id).catch(() => null) : null,
    groupId ? getGroupRoster(groupId).then((r) => [...r.members, ...r.mentors]).catch(() => []) : [],
  ]);
  const people = new Map<string, string>();
  if (session.student_id) people.set(session.student_id, session.student_name ?? "Student");
  for (const m of members) people.set(m.user_id, m.name);
  people.set(session.mentor_id, session.mentor_name ?? "Mentor");

  const now = new Date();
  const running = session.status === "scheduled" && now.getTime() >= new Date(session.starts_at).getTime() - JOIN_EARLY_MS && now <= new Date(session.ends_at);
  const cancelled = session.status === "cancelled";

  return (
    <>
      {attendance && groupId && !cancelled && (
        <SessionAttendance canMark={attendance.can_mark} groupId={groupId} rows={attendance.items} running={running} sessionId={session.id} />
      )}
      {(!cancelled || items.length > 0) && (
        <section className="flex flex-col gap-3">
          <h2 className="section-title">Action items</h2>
          {items.length > 0 && <ActionItems items={items} viewerId={viewerId} viewerIsMentor={viewerId === session.mentor_id} />}
          {!cancelled && <ActionItemForm people={[...people].map(([value, label]) => ({ value, label }))} sessionId={session.id} />}
        </section>
      )}
    </>
  );
}
