/** Session date/time formatting shared by the session list card and detail page. */
export function formatSessionRange(
  startsAt: string,
  endsAt: string,
  dateStyle: "medium" | "full" = "medium",
): string {
  const start = new Date(startsAt);
  const end = new Date(endsAt);
  const date = new Intl.DateTimeFormat(undefined, { dateStyle }).format(start);
  const startTime = new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(start);
  const endTime = new Intl.DateTimeFormat(undefined, { timeStyle: "short" }).format(end);
  return `${date} · ${startTime}–${endTime}`;
}

/** Month/day/weekday pieces for the date tile on session cards. */
export function formatSessionDateTile(startsAt: string): { month: string; day: string; weekday: string } {
  const start = new Date(startsAt);
  return {
    month: new Intl.DateTimeFormat(undefined, { month: "short" }).format(start),
    day: new Intl.DateTimeFormat(undefined, { day: "numeric" }).format(start),
    weekday: new Intl.DateTimeFormat(undefined, { weekday: "short" }).format(start),
  };
}

/** "10:00 AM – 10:45 AM · 45 min" */
export function formatSessionTimeSpan(startsAt: string, endsAt: string): string {
  const start = new Date(startsAt);
  const end = new Date(endsAt);
  const time = new Intl.DateTimeFormat(undefined, { timeStyle: "short" });
  const minutes = Math.max(0, Math.round((end.getTime() - start.getTime()) / 60000));
  return `${time.format(start)} – ${time.format(end)} · ${minutes} min`;
}
