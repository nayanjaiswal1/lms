"use client";

import { Settings2 } from "lucide-react";
import { Badge } from "@nayanjaiswal1/kit/ui/badge";
import { Can } from "@/components/auth/can";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { RoleSelect } from "@/components/groups/role-select";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle, DialogTrigger } from "@nayanjaiswal1/kit/ui/dialog";
import { RemoveMemberButton } from "@/app/(app)/groups/[groupId]/remove-member-button";
import { RemoveMentorButton } from "@/components/groups/remove-mentor-button";
import type { Person } from "@/app/(app)/groups/[groupId]/people-list";

interface Props {
  groupId: string;
  people: Person[];
}

export function ManagePeopleDialog({ groupId, people }: Props) {
  return (
    <Dialog>
      <DialogTrigger asChild>
        <Button variant="outline">
          <Settings2 aria-hidden className="h-4 w-4" />
          Manage
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>Manage people</DialogTitle>
          <DialogDescription>Change roles or remove people from this group.</DialogDescription>
        </DialogHeader>
        <ul className="flex max-h-96 flex-col divide-y divide-border overflow-y-auto">
          {people.map((p) => (
            <li className="flex items-center gap-3 py-2" key={`${p.role}-${p.user_id}`}>
              <div className="min-w-0 flex-1">
                <p className="truncate text-sm font-medium">{p.name}</p>
                <p className="truncate text-xs text-muted-foreground">{p.email}</p>
              </div>
              <Can
                fallback={<Badge variant={p.role === "mentor" ? "default" : "secondary"}>{p.role === "mentor" ? "Mentor" : "Member"}</Badge>}
                permission={PERMISSIONS.GROUPS.MANAGE}
              >
                <RoleSelect groupId={groupId} role={p.role} userId={p.user_id} userName={p.name} />
              </Can>
              {p.role === "mentor" ? (
                <RemoveMentorButton groupId={groupId} userId={p.user_id} userName={p.name} />
              ) : (
                <RemoveMemberButton groupId={groupId} userId={p.user_id} userName={p.name} />
              )}
            </li>
          ))}
        </ul>
      </DialogContent>
    </Dialog>
  );
}
