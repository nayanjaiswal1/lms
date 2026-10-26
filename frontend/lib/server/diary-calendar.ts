import "server-only";

import { getDiaryHistory } from "@/lib/server/diary";
import { monthRange, parseCalendarMonth } from "@/lib/diary/calendar-month";

/** Days a month can have — one page of history covers any calendar month. */
const MAX_DAYS_IN_MONTH = 31;

/**
 * The diary calendar's month (?month=, else the month of `shownDate`, capped at the month of `todayDate`)
 * and that month's entries, ready for DiaryPageShell's `calendar` prop.
 */
export async function loadDiaryCalendar(monthParam: string | string[] | undefined, shownDate: string, todayDate: string, basePath: string) {
  const latest = { year: Number(todayDate.slice(0, 4)), month: Number(todayDate.slice(5, 7)) };
  const month = parseCalendarMonth(monthParam, shownDate, latest);
  const page = await getDiaryHistory({ ...monthRange(month), limit: MAX_DAYS_IN_MONTH });
  return { entries: page.entries, month, latest, basePath };
}
