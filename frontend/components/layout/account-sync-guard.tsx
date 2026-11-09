"use client";

import { useSyncExternalStore } from "react";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { AccountManageDialog } from "@/components/layout/account-manage-dialog";
import RouteLoading from "@/app/loading";
import { staleAccountSnapshot, subscribeAccountSync, switchingSnapshot } from "@/lib/client/account-sync";
import { ACCOUNT_COPY } from "@/lib/accounts";

/**
 * Declares which account this page was rendered for (read by apiFetch to send
 * X-Account-Id) and blocks the page once another tab switched accounts.
 */
export function AccountSyncGuard({ userId }: { userId: string }) {
  const stale = useSyncExternalStore(subscribeAccountSync, staleAccountSnapshot, () => null);

  const switchingTo = useSyncExternalStore(subscribeAccountSync, switchingSnapshot, () => null);

  return (
    <>
      <meta content={userId} name="account-id" />
      {/* Covers the page from the click until the hard navigation replaces it, so the old account never flashes. */}
      {switchingTo !== null && (
        // Same skeleton the next page streams in, so the handoff reads as one loading state, not a spinner then a skeleton.
        <output aria-live="polite" className="fixed inset-0 z-modal overflow-hidden bg-background">
          <span className="sr-only">{ACCOUNT_COPY.switching(switchingTo)}</span>
          <RouteLoading />
        </output>
      )}
      <AccountManageDialog />
      <AlertDialog open={stale !== null}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{ACCOUNT_COPY.staleTitle}</AlertDialogTitle>
            <AlertDialogDescription>
              {stale?.name ? ACCOUNT_COPY.staleNamed(stale.name) : ACCOUNT_COPY.staleBody}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogAction onClick={() => window.location.reload()}>{ACCOUNT_COPY.staleAction}</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
