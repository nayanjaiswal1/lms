"use client";

import { parseAsStringLiteral, useQueryState } from "nuqs";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { EVENT_FILTER_OPTIONS } from "@/lib/platform-payments";

const VALUES = EVENT_FILTER_OPTIONS.map((o) => o.value);

export function EventFilter() {
  const [filter, setFilter] = useQueryState(
    "filter",
    parseAsStringLiteral(VALUES).withDefault("failed").withOptions({ shallow: false }),
  );
  return (
    <Select onValueChange={(v) => void setFilter(v as (typeof VALUES)[number])} value={filter}>
      <SelectTrigger aria-label="Events" className="w-full sm:w-52">
        <SelectValue>{EVENT_FILTER_OPTIONS.find((o) => o.value === filter)?.label}</SelectValue>
      </SelectTrigger>
      <SelectContent>
        {EVENT_FILTER_OPTIONS.map((o) => (
          <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
