"use client";

import { useMemo, useState } from "react";
import { toast } from "sonner";
import { BuddyInviteForm } from "@/components/paths/buddy-invite-form";
import { BuddyProgress } from "@/components/paths/buddy-progress";
import { Button } from "@/components/ui/button";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { BUDDY_COPY } from "@/lib/constants";
import { DebouncedSaver } from "@/lib/debounced-saver";
import { updateBuddyAction } from "@/lib/paths/actions";
import type { BuddyAction, BuddyProgress as BuddyProgressData, PathBuddy } from "@/lib/server/paths";

interface BuddyPanelProps {
  pathId: string;
  /** null: no buddy yet. */
  buddy: PathBuddy | null;
  /** Present once the invite is accepted. */
  progress: BuddyProgressData | null;
}

/** Sidebar box for owners and subscribers: invite one person, then see how they are doing. */
export function BuddyPanel({ pathId, buddy, progress }: BuddyPanelProps) {
  const [shares, setShares] = useState(buddy?.shares_notes ?? false);
  const buddyId = buddy?.id;
  const saver = useMemo(
    () =>
      new DebouncedSaver<{ shares_notes: boolean }>(
        async (change) => {
          if (!buddyId) return { ok: true };
          const result = await updateBuddyAction(pathId, buddyId, { shares_notes: Boolean(change.shares_notes) });
          return { ok: Boolean(result.ok), error: result.error };
        },
        { onError: (message) => toast.error(message || BUDDY_COPY.failed) },
      ),
    [pathId, buddyId],
  );

  function toggle(next: boolean) {
    setShares(next);
    saver.queue({ shares_notes: next }, { shares_notes: buddy?.shares_notes ?? false });
  }
  async function act(action: BuddyAction) {
    if (!buddy) return;
    const result = await updateBuddyAction(pathId, buddy.id, { action });
    if (!result.ok) toast.error(result.error ?? BUDDY_COPY.failed);
  }

  return (
    <section aria-label={BUDDY_COPY.title} className="card-base flex flex-col gap-3 p-4">
      <h2 className="section-title text-base">{BUDDY_COPY.title}</h2>
      {!buddy && <BuddyInviteForm pathId={pathId} />}
      {buddy?.status === "pending" && (
        <>
          <p className="text-sm text-muted-foreground">{BUDDY_COPY.pending}</p>
          <Button type="button" variant="outline" onClick={() => void act("cancel")}>
            {BUDDY_COPY.cancel}
          </Button>
        </>
      )}
      {buddy?.status === "accepted" && (
        <>
          <p className="text-sm font-medium">{buddy.display_name}</p>
          {progress && <BuddyProgress progress={progress} />}
          <div className="flex items-center justify-between gap-3">
            <Label htmlFor={`share-${buddy.id}`}>{BUDDY_COPY.shareNotes}</Label>
            <Switch checked={shares} id={`share-${buddy.id}`} onCheckedChange={toggle} />
          </div>
          <Button type="button" variant="outline" onClick={() => void act("revoke")}>
            {BUDDY_COPY.revoke}
          </Button>
        </>
      )}
    </section>
  );
}
