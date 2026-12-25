"use client";

import { useState, useTransition } from "react";
import { useRouter } from "next/navigation";
import { Trash2 } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { restructure } from "@/components/learning/notebook/notebook-row-menu";
import { closeTab } from "@/lib/learning/editor-tabs";
import ROUTES from "@/lib/routes";

export function DeletePageButton({ topic, href }: { topic: string; href: string }) {
  const router = useRouter();
  const [open, setOpen] = useState(false);
  const [pending, start] = useTransition();
  const remove = () =>
    start(async () => {
      if (!(await restructure({ op: "delete_topic", topic }))) return;
      closeTab(href);
      router.push(ROUTES.LEARNING_SUBJECTS);
    });
  return (
    <>
      <Button onClick={() => setOpen(true)} size="sm" variant="outline">
        <Trash2 aria-hidden className="me-2 h-4 w-4" />
        Delete page
      </Button>
      <ConfirmDialog
        confirmLabel="Delete page"
        description="Its notes, questions and history are removed. You can undo this for 15 minutes."
        destructive
        onConfirm={remove}
        onOpenChange={setOpen}
        open={open}
        pending={pending}
        title={`Delete ${topic}?`}
      />
    </>
  );
}
