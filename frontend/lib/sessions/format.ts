export function formatSessionRange(
  startsAt: string,
  endsAt: string,
  dateStyle: "medium" | "full" = "medium",
  timeZone?: string,
): string {
  const start = new Date(startsAt);
  const end = new Date(endsAt);
  const date = new Intl.DateTimeFormat(undefined, { dateStyle, timeZone }).format(start);
  const startTime = new Intl.DateTimeFormat(undefined, { timeStyle: "short", timeZone }).format(start);
  const endTime = new Intl.DateTimeFormat(undefined, { timeStyle: "short", timeZone }).format(end);
  return `${date} · ${startTime}–${endTime}`;
}

export function formatSessionDateTile(startsAt: string, timeZone?: string): { month: string; day: string; weekday: string } {
  const start = new Date(startsAt);
  return {
    month: new Intl.DateTimeFormat(undefined, { month: "short", timeZone }).format(start),
    day: new Intl.DateTimeFormat(undefined, { day: "numeric", timeZone }).format(start),
    weekday: new Intl.DateTimeFormat(undefined, { weekday: "short", timeZone }).format(start),
  };
}

export function formatSessionTimeSpan(startsAt: string, endsAt: string, timeZone?: string): string {
  const start = new Date(startsAt);
  const end = new Date(endsAt);
  const time = new Intl.DateTimeFormat(undefined, { timeStyle: "short", timeZone });
  const minutes = Math.max(0, Math.round((end.getTime() - start.getTime()) / 60000));
  return `${time.format(start)} – ${time.format(end)} · ${minutes} min`;
}

export function formatTime(iso: string, timeZone?: string): string {
  return new Intl.DateTimeFormat(undefined, { timeStyle: "short", timeZone }).format(new Date(iso));
}
