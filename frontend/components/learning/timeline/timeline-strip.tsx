import Link from "next/link";
import { CalendarClock } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { EventStatus } from "@/components/learning/timeline/event-status";
import { isEventStatus, KIND_LABEL, STATUS_BADGE, STATUS_LABEL, statusChoices } from "@/lib/learning/timeline";
import { fetchMyProfile } from "@/lib/profile/server";
import ROUTES from "@/lib/routes";
import { getTimelineEvents } from "@/lib/server/timeline";

const DATE_OPTIONS: Intl.DateTimeFormatOptions = { weekday: "short", month: "short", day: "numeric", hour: "numeric", minute: "2-digit" };

/** Formats in the learner's saved timezone, so server and browser agree; a bad zone falls back to the default. */
function dateFormat(timeZone: string | null | undefined) {
  try {
    return new Intl.DateTimeFormat("en", { ...DATE_OPTIONS, timeZone: timeZone ?? undefined });
  } catch {
    return new Intl.DateTimeFormat("en", DATE_OPTIONS);
  }
}

/** Interviews, deadlines and study blocks from the last week and the next two, with the outcome of each. */
export async function TimelineStrip() {
  const [{ events, error }, profile] = await Promise.all([getTimelineEvents(), fetchMyProfile()]);
  const format = dateFormat(profile?.timezone);
  return (
    <section aria-labelledby="timeline-title" className="mb-6 flex flex-col gap-3">
      <h2 className="section-title" id="timeline-title">
        Coming up
      </h2>
      {error ? (
        <p className="text-sm text-muted-foreground" role="alert">
          {error}
        </p>
      ) : events.length === 0 ? (
        <p className="card-base flex items-center gap-3 p-4 text-sm text-muted-foreground">
          <CalendarClock aria-hidden className="size-5 shrink-0" />
          <span>
            Nothing scheduled in the last week or the next two. Add an interview or deadline in the{" "}
            <Link className="underline" href={ROUTES.CALENDAR}>
              calendar
            </Link>
            .
          </span>
        </p>
      ) : (
        <ul className="flex flex-col gap-2">
          {events.map((e) => {
            const status = isEventStatus(e.status) ? e.status : "scheduled";
            const detail = [e.company, e.round].filter(Boolean).join(" · ");
            return (
              <li className="card-base flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between" key={`${e.id}:${e.at}`}>
                <div className="min-w-0">
                  <p className="truncate font-medium">{e.title}</p>
                  <p className="truncate text-sm text-muted-foreground">
                    {KIND_LABEL[e.kind ?? ""] ?? "Event"}
                    {detail ? ` · ${detail}` : ""} · <time dateTime={e.at}>{format.format(new Date(e.at))}</time>
                  </p>
                </div>
                {statusChoices(e.kind).length > 0 ? (
                  <EventStatus at={e.at} id={e.id} kind={e.kind} status={status} />
                ) : (
                  <Badge className={STATUS_BADGE[status]} variant="outline">
                    {STATUS_LABEL[status]}
                  </Badge>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
