"use client";

import { FilterChip, type FilterOption } from "@/components/shared/filter-chip";
import ROUTES from "@/lib/routes";
import { saveSheetPreferencesAction } from "@/lib/sheets/actions";
import type { GroupBy } from "@/lib/sheets/group-items";

interface GroupToggleProps {
  activeSlug: string;
  groupBy: GroupBy;
  /** Other active query params (e.g. `done=1`) to carry over when switching groups. */
  extraParams?: Record<string, string | undefined>;
}

const OPTIONS: { value: GroupBy; label: string }[] = [
  { value: "none", label: "None" },
  { value: "topic", label: "Topic" },
  { value: "difficulty", label: "Difficulty" },
];

export function GroupToggle({ activeSlug, groupBy, extraParams }: GroupToggleProps) {
  const options: FilterOption[] = OPTIONS.map((option) => {
    const qs = new URLSearchParams();
    for (const [key, value] of Object.entries(extraParams ?? {})) {
      if (value) qs.set(key, value);
    }
    // always explicit: a bare URL means "however I last left it", so "none" has to be spelled out
    qs.set("group", option.value);
    const query = qs.toString();
    return {
      label: option.label,
      href: `${ROUTES.sheet(activeSlug)}${query ? `?${query}` : ""}`,
      active: option.value === groupBy,
    };
  });
  return (
    <FilterChip
      filtered={groupBy !== "none"}
      label="Group by"
      options={options}
      onSelect={(label) => {
        const picked = OPTIONS.find((o) => o.label === label);
        if (picked) void saveSheetPreferencesAction({ group_by: picked.value });
      }}
    />
  );
}
