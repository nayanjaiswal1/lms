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
  /** Live (pending or accepted) buddies; empty when none yet. */
  buddies: PathBuddy[];
  /** One entry per accepted buddy. */
  progress: BuddyProgressData[];
}

interface BuddyCardProps {
  pathId: string;
  buddy: PathBuddy;
  progress: BuddyProgressData | undefined;
}

async function act(pathId: string, buddyId: string, action: BuddyAction) {
  const result = await updateBuddyAction(pathId, buddyId, { action });
  if (!result.ok) toast.error(result.error ?? BUDDY_COPY.failed);
}

function PendingInvite({ pathId, buddy }: Pick<BuddyCardProps, "pathId" | "buddy">) {
  return (
    <div className="flex flex-col gap-2 border-t border-border pt-3">
      <p className="text-sm text-muted-foreground">{BUDDY_COPY.pending}</p>
      <Button type="button" variant="outline" onClick={() => void act(pathId, buddy.id, "cancel")}>
        {BUDDY_COPY.cancel}
      </Button>
    </div>
  );
}

function AcceptedBuddy({ pathId, buddy, progress }: BuddyCardProps) {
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
    <div className="flex flex-col gap-3 border-t border-border pt-3">
      <p className="text-sm font-medium">{buddy.display_name}</p>
      {progress && <BuddyProgress progress={progress} />}
      <div className="flex items-center justify-between gap-3">
        <Label htmlFor={`share-${buddy.id}`}>{BUDDY_COPY.shareNotes}</Label>
        <Switch checked={shares} id={`share-${buddy.id}`} onCheckedChange={toggle} />
      </div>
      <Button type="button" variant="outline" onClick={() => void act(pathId, buddy.id, "revoke")}>
        {BUDDY_COPY.revoke}
      </Button>
    </div>
  );
}

/** Sidebar box for owners and subscribers: invite people by link, then see how each of them is doing. */
export function BuddyPanel({ pathId, buddies, progress }: BuddyPanelProps) {
  return (
    <section aria-label={BUDDY_COPY.title} className="card-base flex flex-col gap-3 p-4">
      <h2 className="section-title text-base">{BUDDY_COPY.title}</h2>
      <BuddyInviteForm label={buddies.length > 0 ? BUDDY_COPY.addAnother : BUDDY_COPY.copyLink} pathId={pathId} showIntro={buddies.length === 0} />
      {buddies.map((buddy) =>
        buddy.status === "accepted" ? (
          <AcceptedBuddy key={buddy.id} buddy={buddy} pathId={pathId} progress={progress.find((p) => p.buddy_id === buddy.id)} />
        ) : (
          <PendingInvite key={buddy.id} buddy={buddy} pathId={pathId} />
        ),
      )}
    </section>
  );
}
