"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Textarea } from "@nayanjaiswal1/kit/ui/textarea";
import { APPROVAL_COMMENT_MAX } from "@/lib/content-approval";
import { rejectReleaseAction } from "@/app/(app)/org/settings/content-approval/actions";

interface RejectReleaseDialogProps {
  releaseId: string;
  /** Short description of the release, shown in the dialog. */
  summary: string;
  disabled: boolean;
  /** Called once the server accepted the rejection, so the row can leave the list. */
  onRejected: () => void;
}

export function RejectReleaseDialog({ releaseId, summary, disabled, onRejected }: RejectReleaseDialogProps) {
  const [open, setOpen] = useState(false);
  const [comment, setComment] = useState("");
  const [isPending, startTransition] = useTransition();

  function reject() {
    startTransition(async () => {
      const result = await rejectReleaseAction(releaseId, comment.trim());
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't reject this release.");
        return;
      }
      toast.success("Release rejected.");
      setOpen(false);
      onRejected();
    });
  }

  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger asChild>
        <Button disabled={disabled} size="sm" variant="ghost">
          Reject
        </Button>
      </DialogTrigger>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>Reject release</DialogTitle>
          <DialogDescription>{summary}. The submitter sees your comment.</DialogDescription>
        </DialogHeader>
        <div className="space-y-1.5">
          <Label htmlFor={`reject-comment-${releaseId}`}>Reason</Label>
          <Textarea
            id={`reject-comment-${releaseId}`}
            maxLength={APPROVAL_COMMENT_MAX}
            placeholder="Explain what needs to change…"
            value={comment}
            onChange={(e) => setComment(e.target.value)}
          />
          <p className="text-xs text-muted-foreground">
            {comment.length}/{APPROVAL_COMMENT_MAX}
          </p>
        </div>
        <DialogFooter>
          <Button disabled={isPending} variant="ghost" onClick={() => setOpen(false)}>
            Keep pending
          </Button>
          <Button disabled={isPending || !comment.trim()} variant="destructive" onClick={reject}>
            {isPending ? "Rejecting…" : "Reject release"}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
