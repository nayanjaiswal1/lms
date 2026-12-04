"use client";

import { parseAsString, useQueryStates } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { auditActionLabel } from "@/components/shared/audit-log-entry";

const ALL = "all";

const FILTER_PARSERS = {
  actor: parseAsString,
  action: parseAsString,
  target_type: parseAsString,
  target_id: parseAsString,
  from: parseAsString,
  to: parseAsString,
  cursor: parseAsString,
};

interface AuditFiltersProps {
  /** Action names that exist in the log, fetched server-side. */
  actions: string[];
}

/** Filters live in the URL (shallow: false re-runs the server page); any change returns to the newest page. */
export function AuditFilters({ actions }: AuditFiltersProps) {
  const [filters, setFilters] = useQueryStates(FILTER_PARSERS, { shallow: false, throttleMs: 400 });
  const set = (patch: Partial<Record<keyof typeof FILTER_PARSERS, string | null>>) =>
    void setFilters({ ...patch, cursor: null });
  const active = Object.entries(filters).some(([key, value]) => key !== "cursor" && value);

  return (
    <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5">
      <Select onValueChange={(v) => set({ action: v === ALL ? null : v })} value={filters.action ?? ALL}>
        <SelectTrigger aria-label="Action" className="w-full">
          <SelectValue placeholder="Action" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ALL}>All actions</SelectItem>
          {actions.map((a) => (
            <SelectItem key={a} value={a}>
              {auditActionLabel(a)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Input
        aria-label="Target type"
        className="w-full"
        onChange={(e) => set({ target_type: e.target.value.trim() || null })}
        placeholder="Target type (e.g. user)"
        value={filters.target_type ?? ""}
      />
      <Input
        aria-label="Target id"
        className="w-full"
        onChange={(e) => set({ target_id: e.target.value.trim() || null })}
        placeholder="Target id"
        value={filters.target_id ?? ""}
      />
      <Input
        aria-label="From date"
        className="w-full"
        max={filters.to ?? undefined}
        onChange={(e) => set({ from: e.target.value || null })}
        type="date"
        value={filters.from ?? ""}
      />
      <Input
        aria-label="To date"
        className="w-full"
        min={filters.from ?? undefined}
        onChange={(e) => set({ to: e.target.value || null })}
        type="date"
        value={filters.to ?? ""}
      />
      {active && (
        <Button
          className="w-full sm:col-span-2 lg:col-span-5 sm:w-fit"
          onClick={() => void setFilters({ actor: null, action: null, target_type: null, target_id: null, from: null, to: null, cursor: null })}
          variant="ghost"
        >
          Clear filters
        </Button>
      )}
    </div>
  );
}
