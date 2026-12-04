"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select";
import { setGroupMemberRoleAction } from "@/lib/groups/actions";

interface RoleSelectProps {
  groupId: string;
  userId: string;
  userName: string;
  role: "member" | "mentor";
}

export function RoleSelect({ groupId, userId, userName, role }: RoleSelectProps) {
  const [pending, startTransition] = useTransition();

  function change(next: string) {
    if (next === role) return;
    startTransition(async () => {
      const result = await setGroupMemberRoleAction(groupId, userId, next === "mentor" ? "mentor" : "student");
      if (result.error) toast.error(result.error);
      else toast.success(`${userName} is now a ${next}.`);
    });
  }

  return (
    <Select disabled={pending} value={role} onValueChange={change}>
      <SelectTrigger aria-label={`Role of ${userName}`} className="h-8 w-28">
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="member">Member</SelectItem>
        <SelectItem value="mentor">Mentor</SelectItem>
      </SelectContent>
    </Select>
  );
}
