import Link from "next/link";
import { Inbox, MessageSquare } from "lucide-react";
import type { ReactNode } from "react";

import { ClaimTicketButton } from "@/components/mentoring/claim-ticket-button";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ESCALATION_LABEL } from "@/lib/tickets/format";
import ROUTES from "@/lib/routes";
import { AgeChip } from "../age-chip";
import { DashboardEmptyState } from "../empty-state";
import { DashboardSectionHeader } from "../section-header";
import { loadGroupPulse, loadMentorGroups, loadMentorTickets } from "./mentor-data";
import type { MentorScope } from "./mentor-data";

const ROW_LIMIT = 6;

interface InboxRowProps {
  title: string;
  detail: ReactNode;
  since?: string;
  action: ReactNode;
}

function InboxRow({ title, detail, since, action }: InboxRowProps) {
  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="flex min-w-0 flex-col gap-1">
        <span className="truncate font-medium">{title}</span>
        <span className="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
          {since && <AgeChip since={since} />}
          {detail}
        </span>
      </div>
      <div className="flex shrink-0 gap-2">{action}</div>
    </li>
  );
}

// Everything a student is waiting on a reply for, oldest first: own tickets, unclaimed tickets, group questions.
export async function MentorInbox({ scope }: { scope: MentorScope }) {
  const [tickets, groups, pulse] = await Promise.all([
    loadMentorTickets(scope.userId, scope.canTickets),
    loadMentorGroups(scope.canListGroups),
    loadGroupPulse(scope.canListGroups, scope.canResults),
  ]);
  if (!tickets && !scope.canListGroups) return null;

  // Tickets carry only requester ids; the group rosters already loaded for the pulse name most of them.
  const names = new Map(pulse.flatMap(({ analytics }) => analytics.roster.map((m) => [m.user_id, m.name] as const)));
  const who = (id: string) => names.get(id) ?? "A student";
  const questions = groups.filter((b) => b.unresolved_count > 0);
  const mine = tickets?.mine ?? [];
  const unclaimed = tickets?.unclaimed ?? [];
  const total = mine.length + unclaimed.length + questions.length;

  return (
    <section aria-labelledby="mentor-inbox" className="scroll-mt-24" id="inbox">
      <DashboardSectionHeader
        id="mentor-inbox"
        link={tickets ? { href: ROUTES.MENTORING_TICKETS, label: "All tickets" } : undefined}
        title="Needs a reply"
      />
      {total === 0 ? (
        <DashboardEmptyState compact icon={Inbox} message="Inbox zero. New student questions and tickets land here." />
      ) : (
        <ul className="card-base divide-y divide-border p-0">
          {mine.slice(0, ROW_LIMIT).map((t) => (
            <InboxRow
              action={
                <Button asChild size="sm">
                  <Link href={ROUTES.mentoringTicketChat(t.id)}>
                    <MessageSquare aria-hidden className="h-4 w-4" />
                    Reply
                  </Link>
                </Button>
              }
              detail={<span>Assigned to you{t.escalation_level > 0 ? ` · ${ESCALATION_LABEL[t.escalation_level]}` : ""}</span>}
              key={t.id}
              since={t.created_at}
              title={`${who(t.requester_id)} asked for help`}
            />
          ))}
          {unclaimed.slice(0, ROW_LIMIT).map((t) => (
            <InboxRow
              action={<ClaimTicketButton ticketId={t.id} />}
              detail={<span>Unclaimed{t.escalation_level > 0 ? ` · ${ESCALATION_LABEL[t.escalation_level]}` : ""}</span>}
              key={t.id}
              since={t.created_at}
              title={`${who(t.requester_id)} is waiting for a mentor`}
            />
          ))}
          {questions.map((b) => (
            <InboxRow
              action={
                <Button asChild size="sm" variant="outline">
                  <Link href={ROUTES.groupTab(b.id, "chat")}>Answer</Link>
                </Button>
              }
              detail={<span>{b.name}</span>}
              key={b.id}
              title={`${b.unresolved_count} unanswered ${b.unresolved_count === 1 ? "question" : "questions"}`}
            />
          ))}
        </ul>
      )}
    </section>
  );
}
