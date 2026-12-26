"use client";

import { ActionButton } from "@/components/cohort/action-button";
import { restoreGroupAction } from "@/app/(app)/groups/actions";

interface ArchivedGroupListProps {
  groups: { id: string; name: string; member_count: number }[];
}

export function ArchivedGroupList({ groups }: ArchivedGroupListProps) {
  return (
    <ul className="card-base divide-y divide-border p-0">
      {groups.map((g) => (
        <li className="flex items-center justify-between gap-4 px-4 py-3" key={g.id}>
          <span className="min-w-0">
            <span className="block truncate font-medium">{g.name}</span>
            <span className="text-sm text-muted-foreground">{g.member_count} {g.member_count === 1 ? "student" : "students"}</span>
          </span>
          <ActionButton run={() => restoreGroupAction(g.id)} size="sm" success={`${g.name} restored.`} variant="outline">Restore</ActionButton>
        </li>
      ))}
    </ul>
  );
}
