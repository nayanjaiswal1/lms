import type { Metadata } from "next";
import { notFound } from "next/navigation";
import { Clock, User, Video } from "lucide-react";

import { Breadcrumb } from "@/components/shared/breadcrumb";
import { SessionFollowUp } from "@/components/cohort/session-follow-up";
import { MeetingLinkStatus } from "@/components/sessions/meeting-link-status";
import { SessionStatusBadge } from "@/components/sessions/session-status-badge";
import { CancelSessionDialog } from "@/components/sessions/cancel-session-dialog";
import { RescheduleSessionDialog } from "@/components/sessions/reschedule-session-dialog";
import { SessionOutcomeControl } from "@/components/sessions/session-outcome-control";
import { SessionFeedbackForm } from "@/components/sessions/session-feedback-form";
import { SessionFeedbackList } from "@/components/sessions/session-feedback-list";
import { MentorSessionNotes } from "@/components/sessions/mentor-session-notes";
import { getBookingConfig, getSessionDetail, type SessionDetail } from "@/lib/server/sessions";
import { getCurrentUser } from "@/lib/server/auth";
import { getCurrentOrgType } from "@/lib/orgs/server";
import { resolveTerminology } from "@/lib/terminology";
import { formatSessionDateTile, formatSessionRange, formatSessionTimeSpan } from "@/lib/sessions/format";
import ROUTES from "@/lib/routes";

interface Props {
  params: Promise<{ sessionId: string }>;
}

export const metadata: Metadata = { title: "Session details" };

export default async function SessionDetailPage({ params }: Props) {
  const { sessionId } = await params;

  let detail: SessionDetail;
  try {
    detail = await getSessionDetail(sessionId);
  } catch {
    notFound();
  }

  const [currentUser, { config }, orgType] = await Promise.all([getCurrentUser(), getBookingConfig(), getCurrentOrgType()]);
  const terms = resolveTerminology(orgType);
  const { session, feedback, notes, my_feedback } = detail;
  const viewerIsMentor = session.mentor_id === currentUser?.id;
  const counterpart = viewerIsMentor
    ? (session.student_name ?? session.group_name ?? terms.student)
    : (session.mentor_name ?? terms.teacher);

  const timeZone = currentUser?.timezone || undefined;
  const tile = formatSessionDateTile(session.starts_at, timeZone);
  const canJoin = session.status === "scheduled" && session.meeting_url;

  return (
    <div className="page-container">
      <Breadcrumb items={[{ label: "Calendar", href: ROUTES.CALENDAR }, { label: session.title }]} />

      <header className="mb-6 flex items-start gap-4">
        <div aria-hidden className="flex h-20 w-16 shrink-0 flex-col items-center justify-center rounded-xl bg-muted">
          <span className="text-xs font-medium uppercase text-primary">{tile.month}</span>
          <span className="text-3xl font-semibold leading-none text-foreground">{tile.day}</span>
          <span className="text-xs text-muted-foreground">{tile.weekday}</span>
        </div>
        <div className="flex min-w-0 flex-1 flex-col gap-2">
          <div className="flex flex-wrap items-center gap-3">
            <h1 className="page-title min-w-0 break-words">{session.title}</h1>
            <SessionStatusBadge status={session.status} />
          </div>
          <p className="text-sm text-muted-foreground">{formatSessionRange(session.starts_at, session.ends_at, "full", timeZone)}</p>
        </div>
      </header>

      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_20rem]">
        <div className="flex min-w-0 flex-col gap-6">
          {session.agenda && (
            <section className="card-raised">
              <h2 className="section-title">Agenda</h2>
              <p className="prose-content mt-2 whitespace-pre-line">{session.agenda}</p>
            </section>
          )}

          {session.status === "cancelled" && session.cancel_reason && (
            <section className="card-raised">
              <h2 className="section-title">Cancellation reason</h2>
              <p className="mt-2 text-sm text-muted-foreground">{session.cancel_reason}</p>
            </section>
          )}

          <SessionFollowUp session={session} viewerId={currentUser?.id} />

          <div className="card-raised">
            <SessionFeedbackForm
              endsAt={session.ends_at}
              myFeedback={my_feedback}
              sessionId={session.id}
              status={session.status}
            />
          </div>

          <SessionFeedbackList feedback={feedback} terms={terms} />

          <MentorSessionNotes notes={notes} readOnly={!viewerIsMentor} sessionId={session.id} />
        </div>

        <aside className="flex flex-col gap-4 lg:sticky lg:top-6 lg:self-start">
          <section className="card-raised flex flex-col gap-4">
            <dl className="flex flex-col gap-3 text-sm">
              <div className="flex items-center gap-3">
                <User aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
                <div className="min-w-0">
                  <dt className="text-xs text-muted-foreground">{viewerIsMentor ? "Student" : "Mentor"}</dt>
                  <dd className="truncate font-medium text-foreground">{counterpart}</dd>
                </div>
              </div>
              <div className="flex items-center gap-3">
                <Clock aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
                <div className="min-w-0">
                  <dt className="text-xs text-muted-foreground">Time</dt>
                  <dd className="font-medium text-foreground">{formatSessionTimeSpan(session.starts_at, session.ends_at, timeZone)}</dd>
                </div>
              </div>
            </dl>

            {canJoin && (
              <a
                className="touch-target flex items-center justify-center gap-2 rounded-md bg-primary px-5 text-sm font-medium text-primary-foreground transition-colors duration-fast hover:bg-primary/90"
                href={session.meeting_url ?? undefined}
                rel="noopener noreferrer"
                target="_blank"
              >
                <Video aria-hidden className="h-4 w-4" />
                Join meeting
              </a>
            )}
            <MeetingLinkStatus canRetry={viewerIsMentor} session={session} />

            {(session.status === "scheduled" || viewerIsMentor) && (
              <div className="flex flex-wrap items-center gap-2 border-t border-border pt-4">
                {session.status === "scheduled" && (
                  <>
                    <RescheduleSessionDialog
                      mentorId={session.mentor_id}
                      minNoticeHours={config.min_notice_hours}
                      sessionId={session.id}
                    />
                    <CancelSessionDialog
                      alwaysRefunds={viewerIsMentor}
                      cancelCutoffHours={config.cancel_cutoff_hours}
                      sessionId={session.id}
                      startsAt={session.starts_at}
                    />
                  </>
                )}
                {viewerIsMentor && (
                  <SessionOutcomeControl sessionId={session.id} startsAt={session.starts_at} status={session.status} />
                )}
              </div>
            )}
          </section>
        </aside>
      </div>
    </div>
  );
}
