"use client";

import { useQueryState, parseAsString } from "nuqs";
import { CalendarDays, ChevronDown } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { filterChipClass } from "@/components/shared/filter-chip-class";
import { formatSolvedRange, lastDays, parseSolvedRange, type SolvedRange } from "@/lib/paths/solved-filter";

const QUICK_PICKS = [
  { label: "Today", days: 1 },
  { label: "Last 7 days", days: 7 },
  { label: "Last 30 days", days: 30 },
] as const;

/** "Solved on" chip: one day or a from-to range, kept in the URL (`?solved=`) so a refresh or shared link keeps it. */
export function SolvedFilter({ range }: { range: SolvedRange | null }) {
  const [, setSolved] = useQueryState("solved", parseAsString);
  const apply = (next: SolvedRange | null) => void setSolved(next ? formatSolvedRange(next) : null, { history: "replace", scroll: false });
  const from = range?.from ?? "";
  const to = range?.to ?? "";
  // one date picked fills the other, so the range is never half-open
  const edit = (next: Partial<SolvedRange>) => {
    const merged = parseSolvedRange(`${next.from ?? from}..${next.to ?? to}`) ?? parseSolvedRange(next.from ?? next.to ?? null);
    apply(merged);
  };
  return (
    <Popover>
      <PopoverTrigger className={filterChipClass(range !== null)}>
        <CalendarDays aria-hidden className="h-4 w-4" />
        {range ? `Solved: ${formatSolvedRange(range).replace("..", " → ")}` : "Solved on"}
        <ChevronDown aria-hidden className="h-4 w-4 opacity-70" />
      </PopoverTrigger>
      <PopoverContent align="start" className="flex w-72 max-w-[calc(100vw-2rem)] flex-col gap-3">
        <div className="flex flex-wrap gap-2">
          {QUICK_PICKS.map((q) => (
            <Button key={q.label} size="sm" type="button" variant="outline" onClick={() => apply(lastDays(q.days))}>
              {q.label}
            </Button>
          ))}
        </div>
        <div className="flex flex-col gap-2">
          <span className="text-xs font-medium text-muted-foreground">Custom range</span>
          <div className="grid grid-cols-2 gap-2">
            <Input aria-label="Solved from" type="date" value={from} onChange={(e) => edit({ from: e.target.value, to: to && e.target.value > to ? e.target.value : undefined })} />
            <Input aria-label="Solved to" min={from || undefined} type="date" value={to} onChange={(e) => edit({ to: e.target.value })} />
          </div>
          <span className="text-xs text-muted-foreground">Pick one date for a single day, or two for a range.</span>
        </div>
        {range && (
          <Button size="sm" type="button" variant="ghost" onClick={() => apply(null)}>
            Clear
          </Button>
        )}
      </PopoverContent>
    </Popover>
  );
}
