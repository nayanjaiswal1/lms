"use client";

import { useState, useTransition } from "react";
import { toast } from "sonner";

import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { transferOrgOwnershipAction } from "./actions";

interface TransferOwnershipProps {
  orgId: string;
  orgName: string;
  /** Active members who are not already an owner. */
  candidates: { value: string; label: string }[];
}

/** Picks a member and makes them the org's owner; the previous owners become admins. */
export function TransferOwnership({ orgId, orgName, candidates }: TransferOwnershipProps) {
  const [userId, setUserId] = useState("");
  const [open, setOpen] = useState(false);
  const [isPending, startTransition] = useTransition();
  const chosen = candidates.find((c) => c.value === userId);

  const confirm = () =>
    startTransition(async () => {
      const result = await transferOrgOwnershipAction(orgId, userId);
      if (result.error) toast.error(result.error);
      else {
        toast.success("Ownership transferred.");
        setUserId("");
      }
      setOpen(false);
    });

  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center">
      <Select onValueChange={setUserId} value={userId}>
        <SelectTrigger aria-label="New owner" className="w-full sm:w-72">
          <SelectValue placeholder="Choose a member" />
        </SelectTrigger>
        <SelectContent>
          {candidates.map((c) => (
            <SelectItem key={c.value} value={c.value}>{c.label}</SelectItem>
          ))}
        </SelectContent>
      </Select>
      <Button disabled={!chosen} onClick={() => setOpen(true)} size="sm" variant="outline">
        Transfer ownership
      </Button>
      <ConfirmDialog
        confirmLabel="Transfer"
        description={`${chosen?.label ?? "This member"} becomes the owner of ${orgName}. The current owners become admins.`}
        onConfirm={confirm}
        onOpenChange={setOpen}
        open={open}
        pending={isPending}
        title="Transfer ownership?"
      />
    </div>
  );
}
