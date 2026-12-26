"use client";

import { parseAsString, useQueryState } from "nuqs";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { AI_USAGE_DEFAULT_DAYS, AI_USAGE_RANGE_OPTIONS } from "@/lib/platform-ai-usage";

export function RangeFilter() {
  const [days, setDays] = useQueryState("days", parseAsString.withDefault(AI_USAGE_DEFAULT_DAYS).withOptions({ shallow: false }));
  return (
    <Select onValueChange={(v) => void setDays(v)} value={days}>
      <SelectTrigger aria-label="Range" className="w-full sm:w-48">
        <SelectValue>{AI_USAGE_RANGE_OPTIONS.find((o) => o.value === days)?.label}</SelectValue>
      </SelectTrigger>
      <SelectContent>
        {AI_USAGE_RANGE_OPTIONS.map((o) => (
          <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
