"use client";

import { toast } from "sonner";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { moveGroupAction } from "@/app/(app)/groups/actions";
import { cn } from "@/lib/utils";
import type { GroupOption } from "@/lib/server/groups";

const TOP_LEVEL = "__top__";

interface MoveGroupSelectProps {
  groupId: string;
  groupName: string;
  currentParentId: string | null;
  options: GroupOption[];
  className?: string;
}

// Keyboard/touch equivalent of dragging a group onto another. The group itself
// is not offered as a target; the server rejects moves under its own subtree.
export function MoveGroupSelect({ groupId, groupName, currentParentId, options, className }: MoveGroupSelectProps) {
  async function handleChange(value: string) {
    const res = await moveGroupAction(groupId, value === TOP_LEVEL ? null : value);
    if (res.error) {
      toast.error(res.error);
      return;
    }
    toast.success(`${groupName} moved.`);
  }

  return (
    <Select value={currentParentId ?? TOP_LEVEL} onValueChange={handleChange}>
      <SelectTrigger aria-label={`Parent group for ${groupName}`} className={cn("w-full sm:w-[240px]", className)}>
        <SelectValue placeholder="— Top level —" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value={TOP_LEVEL}>— Top level —</SelectItem>
        {options
          .filter((o) => o.id !== groupId)
          .map((o) => (
            <SelectItem key={o.id} value={o.id}>
              {o.label}
            </SelectItem>
          ))}
      </SelectContent>
    </Select>
  );
}
