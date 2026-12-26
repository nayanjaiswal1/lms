"use client";

import { parseAsString, parseAsStringLiteral, useQueryState } from "nuqs";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { REVENUE_GRANULARITY_OPTIONS, REVENUE_RANGE_OPTIONS } from "@/lib/platform-payments";

const BY = REVENUE_GRANULARITY_OPTIONS.map((o) => o.value);
const REFRESH = { shallow: false } as const;

export function RevenueFilters() {
  const [by, setBy] = useQueryState("by", parseAsStringLiteral(BY).withDefault("day").withOptions(REFRESH));
  const [days, setDays] = useQueryState("days", parseAsString.withDefault("30").withOptions(REFRESH));
  return (
    <div className="flex flex-col gap-3 sm:flex-row">
      <Select onValueChange={(v) => void setBy(v as (typeof BY)[number])} value={by}>
        <SelectTrigger aria-label="Group by" className="w-full sm:w-40">
          <SelectValue>{REVENUE_GRANULARITY_OPTIONS.find((o) => o.value === by)?.label}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {REVENUE_GRANULARITY_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Select onValueChange={(v) => void setDays(v)} value={days}>
        <SelectTrigger aria-label="Range" className="w-full sm:w-48">
          <SelectValue>{REVENUE_RANGE_OPTIONS.find((o) => o.value === days)?.label}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {REVENUE_RANGE_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
