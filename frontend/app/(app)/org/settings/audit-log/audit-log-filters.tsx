"use client";

import { X } from "lucide-react";
import { parseAsString, useQueryStates } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { humanizeKey } from "@/lib/humanize";

const ALL = "all";

const FILTER_PARSERS = {
  action: parseAsString,
  actor: parseAsString,
  offset: parseAsString,
};

interface AuditLogFiltersProps {
  actions: string[];
  actorName: string | null;
}

export function AuditLogFilters({ actions, actorName }: AuditLogFiltersProps) {
  const [filters, setFilters] = useQueryStates(FILTER_PARSERS, { shallow: false });

  return (
    <div className="flex flex-wrap items-center gap-2">
      <Select onValueChange={(v) => void setFilters({ action: v === ALL ? null : v, offset: null })} value={filters.action ?? ALL}>
        <SelectTrigger aria-label="Filter by action" className="h-11 w-full sm:w-56">
          <SelectValue>{filters.action ? humanizeKey(filters.action) : "All actions"}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value={ALL}>All actions</SelectItem>
          {actions.map((a) => (
            <SelectItem key={a} value={a}>
              {humanizeKey(a)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {filters.actor && (
        <Button className="gap-1" size="sm" variant="outline" onClick={() => void setFilters({ actor: null, offset: null })}>
          By {actorName ?? "selected person"}
          <X aria-label="Remove person filter" className="h-3.5 w-3.5" />
        </Button>
      )}
      {(filters.action || filters.actor) && (
        <Button size="sm" variant="ghost" onClick={() => void setFilters({ action: null, actor: null, offset: null })}>
          Clear filters
        </Button>
      )}
    </div>
  );
}
