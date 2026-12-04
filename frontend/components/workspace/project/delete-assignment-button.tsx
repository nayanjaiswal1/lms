"use client";

import * as React from "react";
import { Trash2 } from "lucide-react";
import { useRouter } from "next/navigation";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { deleteProjectAction } from "@/lib/workspace/project-actions";
import ROUTES from "@/lib/routes";

interface DeleteAssignmentButtonProps {
  assignmentId: string;
  groupId: string | null;
}

export function DeleteAssignmentButton({ assignmentId, groupId }: DeleteAssignmentButtonProps) {
  const [pending, setPending] = React.useState(false);
  const [confirmOpen, setConfirmOpen] = React.useState(false);
  const router = useRouter();

  async function handleDelete() {
    setPending(true);
    const result = await deleteProjectAction(assignmentId);
    setPending(false);
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Project deleted.");
    router.push(groupId ? ROUTES.groupProjects(groupId) : ROUTES.GROUP_PROJECTS);
  }

  return (
    <>
      <Button disabled={pending} variant="outline" onClick={() => setConfirmOpen(true)}>
        <Trash2 aria-hidden className="mr-1.5 h-4 w-4 text-destructive" />
        Delete
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Delete"
        description="This permanently deletes the project, its checkpoints, and every team's progress on it. This can't be undone."
        open={confirmOpen}
        pending={pending}
        title="Delete project?"
        onConfirm={handleDelete}
        onOpenChange={setConfirmOpen}
      />
    </>
  );
}
