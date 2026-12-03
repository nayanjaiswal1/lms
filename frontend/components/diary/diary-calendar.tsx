import Link from "next/link";
import { ChevronLeft, ChevronRight } from "lucide-react";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { DiaryEntryPreview } from "@/lib/server/entries";
import { compareMonths, formatMonthParam, shiftMonth, type CalendarMonth } from "@/lib/diary/calendar-month";
import ROUTES from "@/lib/routes";

interface DiaryCalendarProps {
  /** Entries within `month` (the page fetches exactly that range). */
  entries: DiaryEntryPreview[];
  month: CalendarMonth;
  /** The newest month navigation may reach (the month of today's entry). */
  latest: CalendarMonth;
  /** The page the ?month= links stay on (/diary or /diary/<date>). */
  basePath: string;
}

interface Cell {
  day: number;
  date: string;
  hasEntry: boolean;
}

function buildMonthCells({ year, month }: CalendarMonth, entryDates: Set<string>): Cell[] {
  const daysInMonth = new Date(year, month, 0).getDate();
  const leadingBlanks = new Date(year, month - 1, 1).getDay();

  const cells: Cell[] = Array.from({ length: leadingBlanks }, () => ({ day: 0, date: "", hasEntry: false }));
  for (let day = 1; day <= daysInMonth; day++) {
    const iso = `${formatMonthParam({ year, month })}-${String(day).padStart(2, "0")}`;
    cells.push({ day, date: iso, hasEntry: entryDates.has(iso) });
  }
  return cells;
}

// Month calendar with entry-dot indicators — sits above the To-Do/Buy List
// in the diary sidebar (see components/diary/diary-page-shell.tsx). A day
// with an entry links straight to that day's editable entry; the arrows
// step through months via ?month=.
export function DiaryCalendar({ entries, month, latest, basePath }: DiaryCalendarProps) {
  const entryDates = new Set(entries.map((e) => e.entry_date));
  const cells = buildMonthCells(month, entryDates);
  const monthLabel = new Date(month.year, month.month - 1, 1).toLocaleDateString(undefined, { month: "long", year: "numeric" });
  const prev = shiftMonth(month, -1);
  const next = shiftMonth(month, 1);
  const hasNext = compareMonths(next, latest) <= 0;

  return (
    <div className="card-base p-4">
      <div className="mb-3 flex items-center justify-between gap-2">
        <Button asChild aria-label="Previous month" className="touch-target" size="icon" variant="ghost">
          <Link href={`${basePath}?month=${formatMonthParam(prev)}`} scroll={false}>
            <ChevronLeft aria-hidden />
          </Link>
        </Button>
        <h2 className="diary-paper-headline text-base font-semibold text-foreground">{monthLabel}</h2>
        {hasNext ? (
          <Button asChild aria-label="Next month" className="touch-target" size="icon" variant="ghost">
            <Link href={`${basePath}?month=${formatMonthParam(next)}`} scroll={false}>
              <ChevronRight aria-hidden />
            </Link>
          </Button>
        ) : (
          <Button aria-label="Next month" className="touch-target" disabled size="icon" variant="ghost">
            <ChevronRight aria-hidden />
          </Button>
        )}
      </div>
      <div className="grid grid-cols-7 gap-1 text-center">
        {["S", "M", "T", "W", "T", "F", "S"].map((label, i) => (
          <span className="text-xs text-muted-foreground" key={i}>
            {label}
          </span>
        ))}
        {cells.map((cell, i) =>
          cell.hasEntry ? (
            <Link
              className="relative mx-auto flex size-7 items-center justify-center rounded-full text-sm text-foreground transition-colors duration-fast ease-smooth hover:bg-accent focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              href={ROUTES.diaryEntry(cell.date)}
              key={i}
            >
              {cell.day}
              <span className="absolute bottom-0.5 size-1 rounded-full bg-primary" />
            </Link>
          ) : (
            <span
              className="relative mx-auto flex size-7 items-center justify-center rounded-full text-sm text-foreground"
              key={i}
            >
              {cell.day > 0 && cell.day}
            </span>
          ),
        )}
      </div>
    </div>
  );
}
