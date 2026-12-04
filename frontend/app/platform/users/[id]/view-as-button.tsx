"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { startViewAsAction } from "@/app/actions/view-as-actions";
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
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Input } from "@nayanjaiswal1/kit/ui/input";
import { VIEW_AS_REASON_MAX } from "@/lib/view-as";

interface ViewAsButtonProps {
  userId: string;
  name: string;
}

/** Opens a read-only, 30-minute view of the account; a reason is required and kept in the audit log. */
export function ViewAsButton({ userId, name }: ViewAsButtonProps) {
  const [open, setOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [isPending, startTransition] = useTransition();

  const confirm = () =>
    startTransition(async () => {
      const result = await startViewAsAction(userId, reason);
      if (result?.error) toast.error(result.fieldErrors?.reason ?? result.error);
    });

  return (
    <>
      <Button onClick={() => setOpen(true)} size="sm" variant="outline">
        View as user
      </Button>
      <AlertDialog open={open} onOpenChange={setOpen}>
        <AlertDialogContent className="modal-responsive">
          <AlertDialogHeader>
            <AlertDialogTitle>View the app as {name}?</AlertDialogTitle>
            <AlertDialogDescription>
              You see exactly what they see for 30 minutes, read-only: nothing you do changes their account. The start
              and end are written to the audit log and shown to {name} in their security settings.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <Input
            aria-label="Reason"
            maxLength={VIEW_AS_REASON_MAX}
            onChange={(e) => setReason(e.target.value)}
            placeholder="Reason, e.g. ticket number and what to check"
            value={reason}
          />
          <AlertDialogFooter>
            <AlertDialogCancel disabled={isPending}>Cancel</AlertDialogCancel>
            <AlertDialogAction
              disabled={isPending || reason.trim() === ""}
              onClick={(e) => {
                e.preventDefault();
                confirm();
              }}
            >
              Start viewing
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
