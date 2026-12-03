"use client";

import { useState, useTransition } from "react";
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
} from "@/components/ui/alert-dialog";
import { Button, buttonVariants } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { STATUS_REASON_MAX } from "@/lib/platform-users";
import { cn } from "@/lib/utils";
import { setUserStatusAction } from "./actions";

interface StatusControlProps {
  userId: string;
  name: string;
  suspended: boolean;
}

/** Suspends the account in every org (with an optional reason), or restores it. */
export function StatusControl({ userId, name, suspended }: StatusControlProps) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [isPending, startTransition] = useTransition();

  const confirm = () =>
    startTransition(async () => {
      const result = await setUserStatusAction(userId, suspended ? "active" : "suspended", reason);
      if (result.error) toast.error(result.error);
      else toast.success(suspended ? `${name} restored.` : `${name} suspended and signed out.`);
      setOpen(false);
      setReason("");
    });

  return (
    <>
      <Button onClick={() => setOpen(true)} size="sm" variant={suspended ? "outline" : "destructive"}>
        {suspended ? "Restore account" : "Suspend account"}
      </Button>
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>{suspended ? "Restore this account?" : "Suspend this account?"}</AlertDialogTitle>
            <AlertDialogDescription>
              {suspended
                ? `${name} will be able to sign in to every organization again.`
                : `${name} is signed out everywhere and cannot sign in to any organization until restored.`}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {!suspended && (
            <Input
              aria-label="Reason (optional)"
              maxLength={STATUS_REASON_MAX}
              onChange={(e) => setReason(e.target.value)}
              placeholder="Reason (optional, kept in the audit log)"
              value={reason}
            />
          )}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancel</AlertDialogCancel>
            <AlertDialogAction
              className={cn(!suspended && buttonVariants({ variant: "destructive" }))}
              disabled={isPending}
              onClick={(e) => {
                e.preventDefault();
                confirm();
              }}
            >
              {suspended ? "Restore" : "Suspend"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
