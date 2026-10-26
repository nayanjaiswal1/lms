// The diary calendar's month, carried in the URL as ?month=YYYY-MM.

const MONTH_RE = /^(\d{4})-(0[1-9]|1[0-2])$/;

export interface CalendarMonth {
  year: number;
  /** 1-12 */
  month: number;
}

/** The ?month= value if valid, else the month of fallbackDate (YYYY-MM-DD), never later than latest. */
export function parseCalendarMonth(param: string | string[] | undefined, fallbackDate: string, latest: CalendarMonth): CalendarMonth {
  const raw = Array.isArray(param) ? param[0] : param;
  const m = raw ? MONTH_RE.exec(raw) : null;
  const picked = m ? { year: Number(m[1]), month: Number(m[2]) } : { year: Number(fallbackDate.slice(0, 4)), month: Number(fallbackDate.slice(5, 7)) };
  return compareMonths(picked, latest) > 0 ? latest : picked;
}

export function compareMonths(a: CalendarMonth, b: CalendarMonth): number {
  return a.year * 12 + a.month - (b.year * 12 + b.month);
}

export function shiftMonth(m: CalendarMonth, by: number): CalendarMonth {
  const index = m.year * 12 + (m.month - 1) + by;
  return { year: Math.floor(index / 12), month: (index % 12) + 1 };
}

export function formatMonthParam(m: CalendarMonth): string {
  return `${m.year}-${String(m.month).padStart(2, "0")}`;
}

/** First and last day of the month as YYYY-MM-DD, the diary history API's from/to. */
export function monthRange(m: CalendarMonth): { from: string; to: string } {
  const lastDay = new Date(Date.UTC(m.year, m.month, 0)).getUTCDate();
  const prefix = formatMonthParam(m);
  return { from: `${prefix}-01`, to: `${prefix}-${String(lastDay).padStart(2, "0")}` };
}
