"use client";

import { parseAsString, useQueryState } from "nuqs";

import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { PAYMENT_PROVIDER_OPTIONS, PAYMENT_SEARCH_MAX, PURCHASE_STATUS_OPTIONS } from "@/lib/platform-payments";

const ANY = "any";
const REFRESH = { shallow: false } as const;

export function PurchaseFilters() {
  const [search, setSearch] = useQueryState("search", parseAsString.withDefault("").withOptions({ ...REFRESH, throttleMs: 400 }));
  const [status, setStatus] = useQueryState("status", parseAsString.withDefault("").withOptions(REFRESH));
  const [provider, setProvider] = useQueryState("provider", parseAsString.withDefault("").withOptions(REFRESH));

  return (
    <div className="flex flex-col gap-3 sm:flex-row">
      <Input
        aria-label="Search purchases"
        className="w-full sm:w-96"
        maxLength={PAYMENT_SEARCH_MAX}
        onChange={(e) => void setSearch(e.target.value || null)}
        placeholder="User email, purchase id, order id or payment id"
        type="search"
        value={search}
      />
      <Select onValueChange={(v) => void setStatus(v === ANY ? null : v)} value={status || ANY}>
        <SelectTrigger aria-label="Status" className="w-full sm:w-44">
          <SelectValue>{PURCHASE_STATUS_OPTIONS.find((o) => o.value === status)?.label ?? "Any status"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any status</SelectItem>
          {PURCHASE_STATUS_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Select onValueChange={(v) => void setProvider(v === ANY ? null : v)} value={provider || ANY}>
        <SelectTrigger aria-label="Provider" className="w-full sm:w-44">
          <SelectValue>{PAYMENT_PROVIDER_OPTIONS.find((o) => o.value === provider)?.label ?? "Any provider"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ANY}>Any provider</SelectItem>
          {PAYMENT_PROVIDER_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
    </div>
  );
}
