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
} from "@nayanjaiswal1/kit/ui/alert-dialog";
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

export function ResetProgressDialog({ pathId, slug, items, open, onOpenChange }: ResetProgressDialogProps) {
  const queue = useProgressQueue();
  const [pending, setPending] = useState(false);

  async function reset() {
    setPending(true);
    downloadExport(slug, items);
    await queue.flush();
    const result = await resetPathProgressAction(pathId);
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't reset this sheet.");
      return;
    }
    queue.forget();
    onOpenChange(false);
    const kept = result.data?.kept_shared ?? 0;
    toast.success(
      `Sheet reset. A backup was downloaded; use Import progress to restore it.${
        kept > 0 ? ` ${kept} also on your other sheets stay solved there.` : ""
      }`,
    );
  }

  return (
    <AlertDialog open={open} onOpenChange={onOpenChange}>
      <AlertDialogContent className="modal-responsive">
        <AlertDialogHeader>
          <AlertDialogTitle>Reset this sheet?</AlertDialogTitle>
          <AlertDialogDescription>
            Every problem on this sheet goes back to unsolved. Problems that are also on your other sheets stay solved
            there. Stars and revisions of problems only on this sheet are cleared. Your notes are kept. A backup file
            is downloaded first.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
          <AlertDialogAction
            disabled={pending}
            onClick={(e) => {
              e.preventDefault();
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
