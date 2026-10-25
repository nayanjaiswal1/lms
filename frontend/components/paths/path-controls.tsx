"use client";

import { useSearchParams } from "next/navigation";
import { FilterChip, type FilterOption } from "@/components/shared/filter-chip";
import type { GroupBy } from "@/lib/paths/group-items";

export const GROUP_VALUES = ["none", "topic", "difficulty"] as const;
export const STATUS_VALUES = ["all", "todo", "done", "revisit", "starred"] as const;
export type StatusChoice = (typeof STATUS_VALUES)[number];

const STATUS_LABEL: Record<StatusChoice, string> = {
  all: "All",
  todo: "To do",
  done: "Done",
  revisit: "Revisit",
  starred: "Starred",
};
/** Progress kept in the browser has no revisit or star. */
const UNTRACKED_STATUSES: readonly StatusChoice[] = ["all", "todo", "done"];

interface PathControlsProps {
  groupBy: GroupBy;
  /** What "topic" grouping is called on this path (a roadmap groups by phase). */
  groupLabel: string;
  status: StatusChoice;
  tracked: boolean;
  /** The user picked a grouping (to remember it on their account). */
  onGroupPick: (groupBy: GroupBy) => void;
}

/** Status and Group by chips; the choice lives in the URL, so a refresh or a shared link keeps it. */
export function PathControls({ groupBy, groupLabel, status, tracked, onGroupPick }: PathControlsProps) {
  const current = useSearchParams();
  // every choice is spelled out, so the chosen value always beats the saved one
  const hrefFor = (key: string, value: string) => {
    const qs = new URLSearchParams(current.toString());
    qs.set(key, value);
    return `?${qs.toString()}`;
  };
  const groupLabelOf = (v: GroupBy) => (v === "topic" ? groupLabel : v === "none" ? "None" : "Difficulty");
  const groupOptions: FilterOption[] = GROUP_VALUES.map((v) => ({
    label: groupLabelOf(v),
    href: hrefFor("group", v),
    active: v === groupBy,
  }));
  const statusOptions: FilterOption[] = STATUS_VALUES.filter((v) => tracked || UNTRACKED_STATUSES.includes(v)).map((v) => ({
    label: STATUS_LABEL[v],
    href: hrefFor("status", v),
    active: v === status,
  }));
  return (
    <>
      <FilterChip filtered={status !== "all"} label="Status" options={statusOptions} />
      <FilterChip
        filtered={groupBy !== "none"}
        label="Group by"
        options={groupOptions}
        onSelect={(label) => {
          const picked = GROUP_VALUES.find((v) => groupLabelOf(v) === label);
          if (picked) onGroupPick(picked);
        }}
      />
    </>
  );
}
