import Link from "next/link";
import { Clock, User, Video } from "lucide-react";
import { MeetingLinkStatus } from "@/components/sessions/meeting-link-status";
import { SessionStatusBadge } from "@/components/sessions/session-status-badge";
import { viewerTimeZone } from "@/lib/server/auth";
import type { MentorSession } from "@/lib/server/sessions";
import { formatSessionDateTile, formatSessionTimeSpan } from "@/lib/sessions/format";
import ROUTES from "@/lib/routes";

interface SessionCardProps {
  session: MentorSession;
  viewerIsMentor: boolean;
}

export async function SessionCard({ session, viewerIsMentor }: SessionCardProps) {
  const counterpart = viewerIsMentor
    ? (session.student_name ?? session.group_name ?? "Student")
    : (session.mentor_name ?? "Mentor");
  const timeZone = await viewerTimeZone();
  const tile = formatSessionDateTile(session.starts_at, timeZone);
  const canJoin = session.status === "scheduled" && session.meeting_url;

  return (
    <div className="card-interactive relative flex items-center gap-4 p-4">
      <div aria-hidden className="flex h-16 w-14 shrink-0 flex-col items-center justify-center rounded-lg bg-muted">
        <span className="text-xs font-medium uppercase text-primary">{tile.month}</span>
        <span className="text-2xl font-semibold leading-none text-foreground">{tile.day}</span>
        <span className="text-xs text-muted-foreground">{tile.weekday}</span>
      </div>

      <div className="flex min-w-0 flex-1 flex-col gap-1">
        <Link
          className="min-w-0 truncate font-semibold text-foreground after:absolute after:inset-0 after:content-['']"
          href={ROUTES.session(session.id)}
        >
          {session.title}
        </Link>
        <p className="flex min-w-0 items-center gap-1.5 text-sm text-muted-foreground">
          <User aria-hidden className="h-4 w-4 shrink-0" />
          <span className="truncate">{counterpart}</span>
        </p>
        <p className="flex items-center gap-1.5 text-sm text-muted-foreground">
          <Clock aria-hidden className="h-4 w-4 shrink-0" />
          <span>{formatSessionTimeSpan(session.starts_at, session.ends_at, timeZone)}</span>
        </p>
        <MeetingLinkStatus session={session} />
      </div>

      <div className="flex shrink-0 flex-col items-end gap-2">
        <SessionStatusBadge status={session.status} />
        {canJoin && (
          <a
            className="touch-target relative z-raised flex items-center gap-1.5 rounded-md bg-primary px-3 text-sm font-medium text-primary-foreground transition-colors duration-fast hover:bg-primary/90"
            href={session.meeting_url ?? undefined}
            rel="noopener noreferrer"
            target="_blank"
          >
            <Video aria-hidden className="h-4 w-4" />
            Join
          </a>
        )}
      </div>
    </div>
  );
}
