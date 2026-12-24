"use client";

import { useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { Trash2 } from "lucide-react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { deleteQuestionAction } from "@/lib/questions/actions";
import ROUTES from "@/lib/routes";

export function DeleteQuestionButton({ id, title }: { id: string; title: string }) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [pending, start] = useTransition();
  const remove = () =>
    start(async () => {
      const res = await deleteQuestionAction(id);
      if (!res.ok) {
        toast.error(res.error);
        return;
      }
      setOpen(false);
      toast.success("Question deleted.");
      router.push(ROUTES.LEARNING_SUBJECTS);
    });
  return (
    <>
      <Button aria-label="Delete question" onClick={() => setOpen(true)} size="icon" variant="outline">
        <Trash2 aria-hidden className="h-4 w-4" />
      </Button>
      <ConfirmDialog
        confirmLabel="Delete question"
        description="Its answer, notes and practice history are removed."
        destructive
        onConfirm={remove}
        onOpenChange={setOpen}
        open={open}
        pending={pending}
        title={`Delete “${title}”?`}
      />
    </>
  );
}
