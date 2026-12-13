"use client";

import { useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import type { AccessRequest } from "@/lib/access-requests";
import { reviewAccessRequestAction } from "./actions";
import { EmailText } from "@/components/shared/email-text";

function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString(undefined, { day: "numeric", month: "short", year: "numeric" });
}

interface RequestRowProps {
  request: AccessRequest;
  canApprove: boolean;
}

export function RequestRow({ request, canApprove }: RequestRowProps) {
  const [isPending, startTransition] = useTransition();

  function review(decision: "approve" | "decline") {
    startTransition(async () => {
      const result = await reviewAccessRequestAction(request.id, decision);
      if (!result.ok) {
        toast.error(result.error ?? "Couldn't update this request.");
        return;
      }
      toast.success(decision === "approve" ? `Invite on its way to ${request.email}.` : "Request declined.");
    });
  }

  return (
    <div className="card-base flex flex-col gap-4 p-4 sm:flex-row sm:items-start sm:justify-between">
      <div className="min-w-0">
        <p className="font-medium text-foreground">{request.name}</p>
        <p className="break-all text-sm text-muted-foreground"><EmailText email={request.email} /></p>
        {request.reason && <p className="mt-2 whitespace-pre-line text-sm text-foreground">{request.reason}</p>}
        <p className="mt-2 text-xs text-muted-foreground">Requested {formatDate(request.created_at)}</p>
      </div>
      <div className="flex shrink-0 gap-2">
        <Button disabled={isPending} onClick={() => review("decline")} size="sm" variant="ghost">
          Decline
        </Button>
        {canApprove && (
          <Button disabled={isPending} onClick={() => review("approve")} size="sm">
            Approve and invite
          </Button>
        )}
      </div>
    </div>
  );
}
