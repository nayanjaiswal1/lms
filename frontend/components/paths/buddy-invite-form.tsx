"use client";

import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { BUDDY_COPY } from "@/lib/constants";
import { inviteBuddyAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";

/** Invite one person by sharing a single-use link; no address is ever typed, so nobody can be messaged from here. */
export function BuddyInviteForm({ pathId, label, showIntro }: { pathId: string; label: string; showIntro: boolean }) {
  async function copyLink() {
    const result = await inviteBuddyAction(pathId);
    const token = result.data?.token;
    if (!result.ok || !token) return void toast.error(result.error ?? BUDDY_COPY.failed);
    const url = `${window.location.origin}${ROUTES.PATHS}?buddyToken=${encodeURIComponent(token)}`;
    try {
      await navigator.clipboard.writeText(url);
      toast.success(BUDDY_COPY.linkCopied);
    } catch {
      toast.message(url);
    }
  }

  return (
    <div className="flex flex-col gap-3">
      {showIntro && <p className="text-sm text-muted-foreground">{BUDDY_COPY.inviteIntro}</p>}
      <Button type="button" variant="outline" onClick={() => void copyLink()}>
        {label}
      </Button>
    </div>
  );
}
