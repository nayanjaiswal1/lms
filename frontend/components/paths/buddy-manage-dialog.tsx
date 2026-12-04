"use client";

import { useMemo, useState } from "react";
import { toast } from "sonner";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Person } from "@/components/paths/buddy-person";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Label } from "@nayanjaiswal1/kit/ui/label";
import { Switch } from "@/components/ui/switch";
import { BUDDY_COPY } from "@/lib/constants";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { updateBuddyAction } from "@/lib/paths/actions";
import type { BuddyAction, PathBuddy } from "@/lib/server/paths";

interface BuddyRowProps {
  pathId: string;
  buddy: PathBuddy;
}

async function act(pathId: string, buddyId: string, action: BuddyAction) {
  const result = await updateBuddyAction(pathId, buddyId, { action });
  if (!result.ok) toast.error(result.error ?? BUDDY_COPY.failed);
}

/** A join request: the link owner accepts or declines it; the requester can withdraw it. */
function RequestRow({ pathId, buddy }: BuddyRowProps) {
  const mine = buddy.role === "inviter";
  return (
    <li className="flex flex-wrap items-center justify-between gap-2 py-3">
      <Person name={buddy.display_name} />
      {mine ? (
        <span className="flex gap-2">
          <Button size="sm" type="button" onClick={() => void act(pathId, buddy.id, "accept")}>
            {BUDDY_COPY.accept}
          </Button>
          <Button size="sm" type="button" variant="outline" onClick={() => void act(pathId, buddy.id, "decline")}>
            {BUDDY_COPY.decline}
          </Button>
        </span>
      ) : (
        <span className="flex items-center gap-2">
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.waiting}</span>
          <Button size="sm" type="button" variant="outline" onClick={() => void act(pathId, buddy.id, "cancel")}>
            {BUDDY_COPY.withdraw}
          </Button>
        </span>
      )}
    </li>
  );
}

function BuddyRow({ pathId, buddy }: BuddyRowProps) {
  const [shares, setShares] = useState(buddy.shares_notes);
  const saver = useMemo(
    () =>
      new DebouncedSaver<{ shares_notes: boolean }>(
        async (change) => {
          const result = await updateBuddyAction(pathId, buddy.id, { shares_notes: Boolean(change.shares_notes) });
          return { ok: Boolean(result.ok), error: result.error };
        },
        { onError: (message) => toast.error(message || BUDDY_COPY.failed) },
      ),
    [pathId, buddy.id],
  );
  function toggle(next: boolean) {
    setShares(next);
    saver.queue({ shares_notes: next }, { shares_notes: buddy.shares_notes });
  }
  return (
    <li className="flex flex-wrap items-center justify-between gap-3 py-3">
      <Person name={buddy.display_name} />
      <span className="flex items-center gap-4">
        <span className="flex items-center gap-2">
          <Label htmlFor={`share-${buddy.id}`}>{BUDDY_COPY.shareNotes}</Label>
          <Switch checked={shares} id={`share-${buddy.id}`} onCheckedChange={toggle} />
        </span>
        <AlertDialog>
          <AlertDialogTrigger asChild>
            <Button size="sm" type="button" variant="outline">
              {BUDDY_COPY.remove}
            </Button>
          </AlertDialogTrigger>
          <AlertDialogContent>
            <AlertDialogTitle>{BUDDY_COPY.removeTitle(buddy.display_name ?? BUDDY_COPY.unknownName)}</AlertDialogTitle>
            <AlertDialogDescription>{BUDDY_COPY.removeBody}</AlertDialogDescription>
            <AlertDialogFooter>
              <AlertDialogCancel>{BUDDY_COPY.keep}</AlertDialogCancel>
              <AlertDialogAction onClick={() => void act(pathId, buddy.id, "revoke")}>{BUDDY_COPY.remove}</AlertDialogAction>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </span>
    </li>
  );
}

interface BuddyManageDialogProps {
  pathId: string;
  buddies: PathBuddy[];
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

/** The list of everyone on this path: answer requests, share notes, remove a buddy. Opened from the buddy popover. */
export function BuddyManageDialog({ pathId, buddies, open, onOpenChange }: BuddyManageDialogProps) {
  const requests = buddies.filter((b) => b.status === "pending");
  const accepted = buddies.filter((b) => b.status === "accepted");
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="modal-responsive">
        <DialogHeader>
          <DialogTitle>{BUDDY_COPY.manageTitle}</DialogTitle>
          <DialogDescription>{BUDDY_COPY.manageHint}</DialogDescription>
        </DialogHeader>
        {buddies.length === 0 && <p className="text-sm text-muted-foreground">{BUDDY_COPY.empty}</p>}
        {requests.length > 0 && (
          <section className="flex flex-col">
            <h3 className="text-xs font-medium text-muted-foreground">{BUDDY_COPY.requestsTitle}</h3>
            <ul className="divide-y divide-border">
              {requests.map((b) => (
                <RequestRow key={b.id} buddy={b} pathId={pathId} />
              ))}
            </ul>
          </section>
        )}
        {accepted.length > 0 && (
          <section className="flex flex-col">
            <h3 className="text-xs font-medium text-muted-foreground">{BUDDY_COPY.buddiesTitle}</h3>
            <ul className="divide-y divide-border">
              {accepted.map((b) => (
                <BuddyRow key={b.id} buddy={b} pathId={pathId} />
              ))}
            </ul>
          </section>
        )}
      </DialogContent>
    </Dialog>
  );
}
