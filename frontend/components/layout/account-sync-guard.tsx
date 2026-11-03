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
import { staleAccountSnapshot, subscribeAccountSync } from "@/lib/client/account-sync";
import { ACCOUNT_COPY } from "@/lib/accounts";

/**
 * Declares which account this page was rendered for (read by apiFetch to send
 * X-Account-Id) and blocks the page once another tab switched accounts.
 */
export function AccountSyncGuard({ userId }: { userId: string }) {
  const stale = useSyncExternalStore(subscribeAccountSync, staleAccountSnapshot, () => null);

  return (
    <>
      <meta content={userId} name="account-id" />
      <AlertDialog open={stale !== null}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{ACCOUNT_COPY.staleTitle}</AlertDialogTitle>
            <AlertDialogDescription>
              {stale?.name ? `This browser is now signed in as ${stale.name}. Reload to continue.` : ACCOUNT_COPY.staleBody}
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
