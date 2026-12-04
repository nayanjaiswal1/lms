"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { setPlatformStaffRoleAction } from "./staff-actions";

interface DemoteStaffButtonProps {
  userId: string;
  name: string;
}

export function DemoteStaffButton({ userId, name }: DemoteStaffButtonProps) {
  const [isPending, startTransition] = useTransition();

  function demote() {
    startTransition(async () => {
      const result = await setPlatformStaffRoleAction(userId, "user");
      if (result.ok) toast.success(`${name} is no longer platform staff.`);
      else toast.error(result.error ?? "Couldn't remove this person from staff.");
    });
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button disabled={isPending} size="sm" variant="ghost">
          Remove
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Remove {name} from platform staff?</AlertDialogTitle>
          <AlertDialogDescription>
            They keep their account and organisation memberships but lose access to the platform console.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep as staff</AlertDialogCancel>
          <AlertDialogAction onClick={demote}>Remove from staff</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
