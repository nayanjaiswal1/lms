"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { WavingBuddy } from "@/components/paths/waving-buddy";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { BUDDY_COPY } from "@/lib/constants";
import ROUTES from "@/lib/routes";

interface BuddyGuestInviteProps {
  invite: { inviter_name: string; path_title: string };
  /** Login URL that returns to the same join link. */
  loginHref: string;
}

/** A join link opened while signed out: show who invited you and to what, then offer to log in. */
export function BuddyGuestInvite({ invite, loginHref }: BuddyGuestInviteProps) {
  const router = useRouter();
  return (
    <Dialog open onOpenChange={(open) => !open && router.replace(ROUTES.PATHS)}>
      <DialogContent className="modal-responsive">
        <DialogHeader className="items-center text-center">
          <WavingBuddy className="h-28 w-28" />
          <DialogTitle>{BUDDY_COPY.joinTitle(invite.inviter_name)}</DialogTitle>
          <DialogDescription>{BUDDY_COPY.joinSignInHint}</DialogDescription>
        </DialogHeader>
        <div className="flex flex-col gap-1 rounded-lg border border-border bg-muted/40 p-4">
          <span className="text-xs text-muted-foreground">{BUDDY_COPY.joinPathLabel}</span>
          <span className="font-medium">{invite.path_title}</span>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => router.replace(ROUTES.PATHS)}>
            {BUDDY_COPY.joinLater}
          </Button>
          <Button asChild>
            <Link href={loginHref}>{BUDDY_COPY.joinSignIn}</Link>
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
