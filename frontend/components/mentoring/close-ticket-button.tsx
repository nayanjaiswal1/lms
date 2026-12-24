"use client";

import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { ConfirmDialog } from "@nayanjaiswal1/kit/ui/confirm-dialog";
import { closeTicketAction } from "@/lib/mentoring/actions";

interface CloseTicketButtonProps {
  ticketId: string;
}

export function CloseTicketButton({ ticketId }: CloseTicketButtonProps) {
  const [state, setState] = useState<"idle" | "confirm" | "pending">("idle");

  async function handleClose() {
    setState("pending");
    const result = await closeTicketAction(ticketId);
    setState("idle");
    if (result.error) {
      toast.error(result.error);
      return;
    }
    toast.success("Ticket closed.");
  }

  return (
    <>
      <Button className="text-destructive hover:text-destructive" disabled={state === "pending"} size="sm" variant="ghost" onClick={() => setState("confirm")}>
        {state === "pending" ? "Closing…" : "Close ticket"}
      </Button>
      <ConfirmDialog
        destructive
        confirmLabel="Close ticket"
        description="The learner can no longer reply in this chat. You can't reopen it from here."
        open={state !== "idle"}
        pending={state === "pending"}
        title="Close this ticket?"
        onConfirm={() => void handleClose()}
        onOpenChange={(open) => !open && state !== "pending" && setState("idle")}
      />
    </>
  );
}
