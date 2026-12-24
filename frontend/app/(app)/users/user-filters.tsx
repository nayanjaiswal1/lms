"use client";

import { X } from "lucide-react";
import { parseAsString, parseAsStringLiteral, useQueryStates } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import { ORG_MEMBER_STATUS_OPTIONS, USER_SORT_OPTIONS } from "@/lib/constants";
import type { RoleOption } from "@/app/(app)/users/user-table";
import { humanizeKey } from "@/lib/humanize";

const STATUS_FILTERS = ["all", ...ORG_MEMBER_STATUS_OPTIONS.map((o) => o.value)] as const;
const STATUS_FILTER_LABEL: Record<(typeof STATUS_FILTERS)[number], string> = {
  all: "All statuses",
  ...Object.fromEntries(ORG_MEMBER_STATUS_OPTIONS.map((o) => [o.value, o.label])),
} as Record<(typeof STATUS_FILTERS)[number], string>;
const SORT_VALUES = USER_SORT_OPTIONS.map((o) => o.value);

const FILTER_PARSERS = {
  status: parseAsStringLiteral(STATUS_FILTERS).withDefault("all"),
  role: parseAsString.withDefault("all"),
  sort: parseAsStringLiteral(SORT_VALUES).withDefault("name"),
  page: parseAsString,
};

interface Props {
  roleOptions: RoleOption[];
}

export function UserFilters({ roleOptions }: Props) {
  const [filters, setFilters] = useQueryStates(FILTER_PARSERS, { shallow: false });
  const hasActiveFilters = filters.status !== "all" || filters.role !== "all";

  return (
    <>
      <Select
        value={filters.status}
        onValueChange={(v) => void setFilters({ status: v as (typeof STATUS_FILTERS)[number], page: null })}
      >
        <SelectTrigger aria-label="Filter by status" className="h-11 w-full sm:w-40">
          <SelectValue>{STATUS_FILTER_LABEL[filters.status]}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {STATUS_FILTERS.map((f) => (
            <SelectItem key={f} value={f}>
              {STATUS_FILTER_LABEL[f]}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <Select value={filters.role} onValueChange={(v) => void setFilters({ role: v, page: null })}>
        <SelectTrigger aria-label="Filter by role" className="h-11 w-full sm:w-40">
          <SelectValue>{filters.role === "all" ? "All roles" : humanizeKey(filters.role)}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">All roles</SelectItem>
          {roleOptions.map((r) => (
            <SelectItem key={r.id} value={r.name}>
              {humanizeKey(r.name)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <Select
        value={filters.sort}
        onValueChange={(v) => void setFilters({ sort: v as (typeof SORT_VALUES)[number], page: null })}
      >
        <SelectTrigger aria-label="Sort users" className="h-11 w-full sm:w-44">
          <SelectValue>{USER_SORT_OPTIONS.find((o) => o.value === filters.sort)?.label}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {USER_SORT_OPTIONS.map((o) => (
            <SelectItem key={o.value} value={o.value}>
              {o.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      {hasActiveFilters && (
        <Button
          aria-label="Clear filters"
          className="gap-1"
          size="sm"
          variant="ghost"
          onClick={() => void setFilters({ status: null, role: null, page: null })}
        >
          <X aria-hidden className="h-3.5 w-3.5" />
          Clear
        </Button>
      )}
    </>
  );
}
