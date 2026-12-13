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
import { pauseOrgJobsAction } from "@/app/platform/jobs/actions";

export function PauseOrgJobsButton({ orgId, orgName, queued }: { orgId: string; orgName: string; queued: number }) {
  const [pending, startTransition] = useTransition();

  function confirm() {
    startTransition(async () => {
      try {
        await pauseOrgJobsAction(orgId);
        toast.success(`Waiting jobs for ${orgName} cancelled.`);
      } catch {
        toast.error("Couldn't cancel the waiting jobs. Please try again.");
      }
    });
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button className="text-destructive hover:text-destructive h-7 px-2" disabled={pending} size="sm" variant="ghost">
          Pause All
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>Cancel waiting jobs for {orgName}?</AlertDialogTitle>
          <AlertDialogDescription>
            {queued === 1 ? "1 waiting job" : `${queued} waiting jobs`} will be cancelled. Running jobs keep going. This can&apos;t be
            undone; cancelled jobs have to be started again.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>Keep them</AlertDialogCancel>
          <AlertDialogAction onClick={confirm}>Cancel jobs</AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
