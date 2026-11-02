"use client";

import { useState } from "react";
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
import { useProgressQueue } from "@/components/paths/progress-sync-context";
import { resetPathProgressAction } from "@/lib/paths/actions";
import { downloadExport } from "@/lib/paths/progress-export";
import type { PathItem } from "@/lib/server/paths";

interface ResetProgressDialogProps {
  pathId: string;
  slug: string;
  items: PathItem[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/** Warns what a sheet reset loses, downloads a backup of it, then wipes the whole sheet's progress in one request. */
export function ResetProgressDialog({ pathId, slug, items, open, onOpenChange }: ResetProgressDialogProps) {
  const queue = useProgressQueue();
  const [pending, setPending] = useState(false);

  async function reset() {
    setPending(true);
    // the backup is taken from what is on screen, queued changes included, so it is never a step behind
    downloadExport(slug, items);
    // changes still waiting would be saved after the reset and bring ticks back
    await queue.flush();
    const result = await resetPathProgressAction(pathId);
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't reset this sheet.");
      return;
    }
    queue.forget();
    onOpenChange(false);
    toast.success("Sheet reset. A backup was downloaded; use Import progress to restore it.");
  }

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent className="modal-responsive">
        <AlertDialogHeader>
          <AlertDialogTitle>Reset this sheet?</AlertDialogTitle>
          <AlertDialogDescription>
            Every problem goes back to unsolved: status, revisions and stars are cleared, including on your other sheets
            that share these problems. Your notes are kept. A backup file is downloaded first.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
          <AlertDialogAction
            disabled={pending}
            onClick={(e) => {
              e.preventDefault(); // stay open until the request settles
              void reset();
            }}
          >
            {pending ? "Resetting…" : "Reset sheet"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
