"use client";

import { useState } from "react";
import { Pencil } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { EditGroupDialog } from "@/components/paths/edit-group-dialog";
import { PATH_PLAN_COPY } from "@/lib/constants";
import type { GroupMeta, PathItem } from "@/lib/server/paths";

interface GroupEditBarProps {
  pathId: string;
  phase: string;
  items: PathItem[];
  groupMeta?: Record<string, GroupMeta>;
}

/** Owner's edit buttons at the top of a phase: one for the phase, one per milestone in it. */
export function GroupEditBar({ pathId, phase, items, groupMeta }: GroupEditBarProps) {
  const [editing, setEditing] = useState<string[] | null>(null);
  const milestones = [...new Set(items.map((i) => i.group_path?.[1]).filter((m): m is string => Boolean(m)))];
  const targets = [[phase], ...milestones.map((m) => [phase, m])];
  const key = (path: string[]) => path.join("/");
  return (
    <div className="flex flex-wrap items-center gap-2 border-b border-border bg-muted/40 px-4 py-2">
      {targets.map((path) => (
        <Button key={key(path)} size="sm" type="button" variant="outline" onClick={() => setEditing(path)}>
          <Pencil aria-hidden className="h-3.5 w-3.5" />
          {path.length === 1 ? PATH_PLAN_COPY.editPhase : `${PATH_PLAN_COPY.editMilestone}: ${path[1]}`}
        </Button>
      ))}
      {editing && <EditGroupDialog groupPath={editing} meta={groupMeta?.[key(editing)]} pathId={pathId} onClose={() => setEditing(null)} />}
    </div>
  );
}
