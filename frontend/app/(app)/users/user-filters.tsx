"use client";

import { X } from "lucide-react";
import { parseAsStringLiteral, useQueryState } from "nuqs";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";
import { ORG_MEMBER_STATUS_OPTIONS } from "@/lib/constants";
import type { RoleOption } from "@/app/(app)/users/user-table";
import { humanizeKey } from "@/lib/humanize";

export const STATUS_FILTERS = ["all", ...ORG_MEMBER_STATUS_OPTIONS.map((o) => o.value)] as const;
const STATUS_FILTER_LABEL: Record<(typeof STATUS_FILTERS)[number], string> = {
  all: "All statuses",
  ...Object.fromEntries(ORG_MEMBER_STATUS_OPTIONS.map((o) => [o.value, o.label])),
} as Record<(typeof STATUS_FILTERS)[number], string>;

interface Props {
  roleOptions: RoleOption[];
}

export function UserFilters({ roleOptions }: Props) {
  const [status, setStatus] = useQueryState(
    "status",
    parseAsStringLiteral(STATUS_FILTERS).withDefault("all"),
  );
  const [roleName, setRoleName] = useQueryState("role", { defaultValue: "all" });
  const hasActiveFilters = status !== "all" || roleName !== "all";

  function clearFilters() {
    void setStatus("all");
    void setRoleName("all");
  }

  return (
    <>
      <Select value={status} onValueChange={(v) => void setStatus(v as (typeof STATUS_FILTERS)[number])}>
        <SelectTrigger aria-label="Filter by status" className="h-11 w-full sm:w-40">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {STATUS_FILTERS.map((f) => (
            <SelectItem key={f} value={f}>
              {STATUS_FILTER_LABEL[f]}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <Select value={roleName} onValueChange={(v) => void setRoleName(v)}>
        <SelectTrigger aria-label="Filter by role" className="h-11 w-full sm:w-40">
          <SelectValue />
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

      {hasActiveFilters && (
        <Button aria-label="Clear filters" className="gap-1" size="sm" variant="ghost" onClick={clearFilters}>
          <X aria-hidden className="h-3.5 w-3.5" />
          Clear
        </Button>
      )}
    </>
  );
}
