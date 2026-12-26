"use client";

import { parseAsString, useQueryState } from "nuqs";

import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { ORG_SEARCH_MAX, ORG_STATUS_OPTIONS } from "@/lib/platform-orgs";

const ANY = "any";
const REFRESH = { shallow: false } as const;

interface OrgFiltersProps {
  tiers: { value: string; label: string }[];
}

export function OrgFilters({ tiers }: OrgFiltersProps) {
  const [search, setSearch] = useQueryState("search", parseAsString.withDefault("").withOptions({ ...REFRESH, throttleMs: 400 }));
  const [status, setStatus] = useQueryState("status", parseAsString.withDefault("").withOptions(REFRESH));
  const [tier, setTier] = useQueryState("tier", parseAsString.withDefault("").withOptions(REFRESH));

  return (
    <div className="flex flex-col gap-3 sm:flex-row">
      <Input
        aria-label="Search organizations"
        className="w-full sm:w-80"
        maxLength={ORG_SEARCH_MAX}
        onChange={(e) => void setSearch(e.target.value || null)}
        placeholder="Search by name, slug or id"
        type="search"
        value={search}
      />
      <Select onValueChange={(v) => void setStatus(v === ANY ? null : v)} value={status || ANY}>
        <SelectTrigger aria-label="Status" className="w-full sm:w-52">
          <SelectValue>{ORG_STATUS_OPTIONS.find((o) => o.value === status)?.label ?? "Any status"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any status</SelectItem>
          {ORG_STATUS_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Select onValueChange={(v) => void setTier(v === ANY ? null : v)} value={tier || ANY}>
        <SelectTrigger aria-label="Plan" className="w-full sm:w-52">
          <SelectValue>{tiers.find((o) => o.value === tier)?.label ?? "Any plan"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any plan</SelectItem>
          {tiers.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
