"use client";

import { useSearchParams } from "next/navigation";
import { FilterChip, type FilterOption } from "@nayanjaiswal1/kit/ui/filter-chip";
import { SolvedFilter } from "@/components/paths/solved-filter";
import type { SolvedRange } from "@/lib/paths/solved-filter";
import type { GroupBy, GroupOption } from "@/lib/paths/group-items";

export const STATUS_VALUES = ["all", "todo", "done", "revisit", "starred"] as const;
export type StatusChoice = (typeof STATUS_VALUES)[number];

const STATUS_LABEL: Record<StatusChoice, string> = {
  all: "All",
  todo: "To do",
  done: "Done",
  revisit: "Revisit",
  starred: "Starred",
};
const UNTRACKED_STATUSES: readonly StatusChoice[] = ["all", "todo", "done"];

interface PathControlsProps {
  groupBy: GroupBy;
  groupOptions: GroupOption[];
  status: StatusChoice;
  tracked: boolean;
  solved: SolvedRange | null;
  grouped?: boolean;
  onGroupPick: (groupBy: GroupBy) => void;
}

export function PathControls({ groupBy, groupOptions, status, tracked, solved, grouped = true, onGroupPick }: PathControlsProps) {
  const current = useSearchParams();
  const hrefFor = (key: string, value: string) => {
    const qs = new URLSearchParams(current.toString());
    qs.set(key, value);
    return `?${qs.toString()}`;
  };
  const groupChoices: FilterOption[] = groupOptions.map((o) => ({
    label: o.label,
    href: hrefFor("group", o.value),
    active: o.value === groupBy,
  }));
  const statusOptions: FilterOption[] = STATUS_VALUES.filter((v) => tracked || UNTRACKED_STATUSES.includes(v)).map((v) => ({
    label: STATUS_LABEL[v],
    href: hrefFor("status", v),
    active: v === status,
  }));
  return (
    <>
      <FilterChip filtered={status !== "all"} label="Status" options={statusOptions} />
      <SolvedFilter range={solved} />
      {grouped && (
      <FilterChip
        filtered={groupBy !== "topic"}
        label="Group by"
        showValue
        options={groupChoices}
        onSelect={(label) => {
          const picked = groupOptions.find((o) => o.label === label);
          if (picked) onGroupPick(picked.value);
        }}
      />
      )}
    </>
  );
}
