"use client";

import { parseAsString, useQueryState } from "nuqs";

import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { EMAIL_CATEGORY_OPTIONS, EMAIL_SEARCH_MAX, EMAIL_STATUS_OPTIONS } from "@/lib/platform-email";

const ANY = "any";
const REFRESH = { shallow: false } as const;

export function LogFilters() {
  const [search, setSearch] = useQueryState("search", parseAsString.withDefault("").withOptions({ ...REFRESH, throttleMs: 400 }));
  const [status, setStatus] = useQueryState("status", parseAsString.withDefault("").withOptions(REFRESH));
  const [category, setCategory] = useQueryState("category", parseAsString.withDefault("").withOptions(REFRESH));

  return (
    <div className="flex flex-col gap-3 sm:flex-row">
      <Input
        aria-label="Search emails"
        className="w-full sm:w-96"
        maxLength={EMAIL_SEARCH_MAX}
        onChange={(e) => void setSearch(e.target.value || null)}
        placeholder="Recipient address or log id"
        type="search"
        value={search}
      />
      <Select onValueChange={(v) => void setStatus(v === ANY ? null : v)} value={status || ANY}>
        <SelectTrigger aria-label="Status" className="w-full sm:w-44">
          <SelectValue>{EMAIL_STATUS_OPTIONS.find((o) => o.value === status)?.label ?? "Any status"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any status</SelectItem>
          {EMAIL_STATUS_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Select onValueChange={(v) => void setCategory(v === ANY ? null : v)} value={category || ANY}>
        <SelectTrigger aria-label="Category" className="w-full sm:w-44">
          <SelectValue>{EMAIL_CATEGORY_OPTIONS.find((o) => o.value === category)?.label ?? "Any category"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any category</SelectItem>
          {EMAIL_CATEGORY_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
