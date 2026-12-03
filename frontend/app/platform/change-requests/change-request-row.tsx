"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { summarizeChangeRequest, type ChangeRequest } from "@/lib/change-requests";
import { formatLastActive } from "@/lib/mentoring/format";
import { approveChangeRequestAction } from "./actions";
import { RejectChangeRequestDialog } from "./reject-change-request-dialog";

interface ChangeRequestRowProps {
  request: ChangeRequest;
}

export function ChangeRequestRow({ request }: ChangeRequestRowProps) {
  const [isPending, startTransition] = useTransition();
  // Optimistic: the card leaves the queue the moment a decision is made and comes back if the server refuses it.
  const [decided, setDecided] = useState(false);

  function approve() {
    setDecided(true);
    startTransition(async () => {
      const result = await approveChangeRequestAction(request.id);
      if (result.ok) {
        toast.success(`Approved for ${request.org_name}.`);
        return;
      }
      setDecided(false);
      toast.error(result.error ?? "Couldn't approve this request.");
    });
  }

  if (decided) return null;

  return (
    <div className="card-base flex flex-col gap-4 p-4 sm:flex-row sm:items-start sm:justify-between">
      <div className="min-w-0">
        <p className="font-medium text-foreground">{summarizeChangeRequest(request)}</p>
        <p className="text-sm text-muted-foreground">
          <span className="break-words">{request.org_name}</span> · requested by {request.requested_by.name}
        </p>
        <p className="mt-1 text-xs text-muted-foreground">{formatLastActive(request.created_at)}</p>
      </div>
      <div className="flex shrink-0 gap-2">
        <RejectChangeRequestDialog disabled={isPending} request={request} onRejected={() => setDecided(true)} />
        <Button disabled={isPending} size="sm" onClick={approve}>
          Approve
        </Button>
      </div>
    </div>
  );
}
