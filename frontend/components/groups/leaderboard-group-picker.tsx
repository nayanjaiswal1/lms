"use client";

import { useRouter, usePathname } from "next/navigation";

import { GroupTree } from "@/components/groups/group-tree";
import type { Group, GroupNode } from "@/lib/server/groups";

interface LeaderboardGroupPickerProps {
  roots: GroupNode[];
  allGroups: Group[];
  selectedId?: string;
}

export function LeaderboardGroupPicker({ roots, allGroups, selectedId }: LeaderboardGroupPickerProps) {
  const router = useRouter();
  const pathname = usePathname();

  return (
    <GroupTree
      allGroups={allGroups}
      mode="picker"
      roots={roots}
      selectedId={selectedId}
      onSelect={(id) => router.push(`${pathname}?${new URLSearchParams({ scope: "group", scope_id: id })}`)}
    />
  );
}
