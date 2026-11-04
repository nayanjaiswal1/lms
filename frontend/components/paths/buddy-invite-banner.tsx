"use client";

import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { BUDDY_COPY } from "@/lib/constants";
import { updateBuddyAction } from "@/lib/paths/actions";
import type { BuddyAction } from "@/lib/server/paths";

interface BuddyInviteBannerProps {
  pathId: string;
  buddyId: string;
  inviterName: string;
  pathName: string;
}

/** Shown to the person invited: accept or decline. */
export function BuddyInviteBanner({ pathId, buddyId, inviterName, pathName }: BuddyInviteBannerProps) {
  async function answer(action: BuddyAction) {
    const result = await updateBuddyAction(pathId, buddyId, { action });
    if (!result.ok) toast.error(result.error ?? BUDDY_COPY.failed);
  }
  return (
    <aside className="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-border bg-muted/40 p-4">
      <span className="min-w-0 flex-1 text-sm">{BUDDY_COPY.invitedYou(inviterName, pathName)}</span>
      <div className="flex gap-2">
        <Button size="sm" type="button" onClick={() => void answer("accept")}>
          {BUDDY_COPY.accept}
        </Button>
        <Button size="sm" type="button" variant="outline" onClick={() => void answer("decline")}>
          {BUDDY_COPY.decline}
        </Button>
      </div>
    </aside>
  );
}
