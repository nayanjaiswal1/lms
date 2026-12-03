"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { toast } from "sonner";
import { WavingBuddy } from "@/components/paths/waving-buddy";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { BUDDY_COPY } from "@/lib/constants";
import { joinBuddyLinkAction } from "@/lib/paths/actions";
import ROUTES from "@/lib/routes";
import type { BuddyInvitePreview } from "@/lib/server/paths";

/** Opens from a shared join link: who invited you and to what, then join (sends the request) and go to the path. */
export function BuddyJoinDialog({ token, preview }: { token: string; preview: BuddyInvitePreview }) {
  const router = useRouter();
  const [busy, setBusy] = useState(false);

  async function join() {
    setBusy(true);
    const result = await joinBuddyLinkAction(token);
    if (!result.ok) {
      setBusy(false);
      return void toast.error(result.error ?? BUDDY_COPY.tokenInvalid);
    }
    toast.success(BUDDY_COPY.requestSent);
    router.replace(ROUTES.learningPath(preview.path_slug));
  }

  return (
    <Dialog open onOpenChange={(open) => !open && router.replace(ROUTES.PATHS)}>
      <DialogContent className="modal-responsive">
        <DialogHeader className="items-center text-center">
          <WavingBuddy className="h-28 w-28" />
          <DialogTitle>{BUDDY_COPY.joinTitle(preview.inviter_name)}</DialogTitle>
          <DialogDescription>{BUDDY_COPY.joinBody}</DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/40 p-4">
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.joinPathLabel}</span>
          <span className="font-medium">{preview.path_title}</span>
          {preview.description && <p className="text-sm text-muted-foreground">{preview.description}</p>}
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.joinItems(preview.items)}</span>
        </div>
        <DialogFooter>
          <Button disabled={busy} type="button" variant="outline" onClick={() => router.replace(ROUTES.PATHS)}>
            {BUDDY_COPY.joinLater}
          </Button>
          <Button disabled={busy} type="button" onClick={() => void join()}>
            {BUDDY_COPY.joinAction}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
