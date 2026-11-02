"use client";

import { useRouter, usePathname } from "next/navigation";

import { GroupTree } from "@/components/groups/group-tree";
import type { Group, GroupNode } from "@/lib/server/groups";

interface LeaderboardGroupPickerProps {
  roots: GroupNode[];
  allGroups: Group[];
  selectedId?: string;
}

// Thin client wrapper around GroupTree. GroupTree itself has no
// "use client" directive, so the router.push callback lives here, keeping
// the client boundary as deep (leaf) as possible. Mirrors ScopeTabs'
// pathname + URLSearchParams push exactly, so both controls agree on the URL
// contract the leaderboard page reads from.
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
