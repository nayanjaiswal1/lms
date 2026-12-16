"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { mergeDuplicatesAction, undoNotebookAction } from "@/app/(app)/learning/(hub)/subjects/actions";

export function MergeDuplicatesButton({ extra }: { extra: number }) {
  const [open, setOpen] = useState(false);
  const [pending, start] = useTransition();

  function merge() {
    start(async () => {
      const result = await mergeDuplicatesAction();
      setOpen(false);
      if (!result.ok) {
        toast.error(result.error);
        return;
      }
      toast.success(`Merged ${result.removed} duplicate ${result.removed === 1 ? "question" : "questions"}`, {
        action: {
          label: "Undo",
          onClick: () => void undoNotebookAction().then((r) => (r.ok ? toast.success("Undone") : toast.error(r.error))),
        },
      });
    });
  }

  return (
    <>
      <Button onClick={() => setOpen(true)} size="sm" variant="outline">
        Merge {extra} {extra === 1 ? "duplicate" : "duplicates"}
      </Button>
      <ConfirmDialog
        confirmLabel="Merge duplicates"
        description="Near-identical questions are folded into the one with the most history. Attempts, notes and review schedules move across. You can undo this for 15 minutes."
        onConfirm={merge}
        onOpenChange={setOpen}
        open={open}
        pending={pending}
        title={`Merge ${extra} duplicate questions?`}
      />
    </>
  );
}
