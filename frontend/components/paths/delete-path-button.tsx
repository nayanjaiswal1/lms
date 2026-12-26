"use client";

import { useState } from "react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";
import { Trash2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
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
import { deletePathAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";

export function DeletePathButton({ pathId }: { pathId: string }) {
  const router = useRouter();
  const [pending, setPending] = useState(false);

  async function handleConfirm() {
    setPending(true);
    const result = await deletePathAction(pathId);
    setPending(false);
    if (!result.ok) {
      toast.error(result.error ?? "Couldn't delete this path.");
      return;
    }
    router.push(ROUTES.PATHS);
  }

  return (
    <AlertDialog>
      <AlertDialogTrigger asChild>
        <Button size="sm" variant="outline">
          <Trash2 aria-hidden className="me-2 h-4 w-4" />
          Delete
        </Button>
      </AlertDialogTrigger>
      <AlertDialogContent className="modal-responsive">
        <AlertDialogHeader>
          <AlertDialogTitle>Delete this path?</AlertDialogTitle>
          <AlertDialogDescription>
            This removes it from your list. This can&apos;t be undone.
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel disabled={pending}>Cancel</AlertDialogCancel>
          <AlertDialogAction disabled={pending} onClick={handleConfirm}>
            {pending ? "Deleting…" : "Delete"}
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
