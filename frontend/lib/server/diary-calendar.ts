import "server-only";

import { getDiaryHistory } from "@/lib/server/entries";
import { monthRange, parseCalendarMonth } from "@/lib/diary/calendar-month";

const MAX_DAYS_IN_MONTH = 31;

type TodayHint = { today: string } | { newestEntry: string | undefined };

function todayFrom(hint: TodayHint): string {
  if ("today" in hint) return hint.today;
  const serverToday = new Date().toISOString().slice(0, 10);
  return hint.newestEntry && hint.newestEntry > serverToday ? hint.newestEntry : serverToday;
}

export async function loadDiaryCalendar(monthParam: string | string[] | undefined, shownDate: string, hint: TodayHint, basePath: string) {
  const todayDate = todayFrom(hint);
  const latest = { year: Number(todayDate.slice(0, 4)), month: Number(todayDate.slice(5, 7)) };
  const month = parseCalendarMonth(monthParam, shownDate, latest);
  const page = await getDiaryHistory({ ...monthRange(month), limit: MAX_DAYS_IN_MONTH });
  return { entries: page.entries, month, latest, basePath };
}
