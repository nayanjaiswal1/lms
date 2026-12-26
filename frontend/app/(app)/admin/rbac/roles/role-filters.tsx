"use client";

import { parseAsStringLiteral, useQueryState } from "nuqs";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@nayanjaiswal1/kit/ui/select";

export const ROLE_TYPE_FILTERS = ["all", "system", "custom"] as const;
const ROLE_TYPE_FILTER_LABEL: Record<(typeof ROLE_TYPE_FILTERS)[number], string> = {
  all: "All types",
  system: "System",
  custom: "Custom",
};

export const ROLE_STATUS_FILTERS = ["all", "active", "disabled"] as const;
const ROLE_STATUS_FILTER_LABEL: Record<(typeof ROLE_STATUS_FILTERS)[number], string> = {
  all: "All statuses",
  active: "Active",
  disabled: "Disabled",
};

export function RoleFilters() {
  const [type, setType] = useQueryState("type", parseAsStringLiteral(ROLE_TYPE_FILTERS).withDefault("all"));
  const [status, setStatus] = useQueryState(
    "status",
    parseAsStringLiteral(ROLE_STATUS_FILTERS).withDefault("all"),
  );

  return (
    <>
      <Select value={type} onValueChange={(v) => void setType(v as (typeof ROLE_TYPE_FILTERS)[number])}>
        <SelectTrigger aria-label="Filter by type" className="w-full sm:w-36">
          <SelectValue>{ROLE_TYPE_FILTER_LABEL[type]}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {ROLE_TYPE_FILTERS.map((f) => (
            <SelectItem key={f} value={f}>
              {ROLE_TYPE_FILTER_LABEL[f]}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <Select value={status} onValueChange={(v) => void setStatus(v as (typeof ROLE_STATUS_FILTERS)[number])}>
        <SelectTrigger aria-label="Filter by status" className="w-full sm:w-36">
          <SelectValue>{ROLE_STATUS_FILTER_LABEL[status]}</SelectValue>
        </SelectTrigger>
        <SelectContent>
          {ROLE_STATUS_FILTERS.map((f) => (
            <SelectItem key={f} value={f}>
              {ROLE_STATUS_FILTER_LABEL[f]}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </>
  );
}
