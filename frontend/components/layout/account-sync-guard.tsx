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
} from "@nayanjaiswal1/kit/ui/alert-dialog";
import { AccountManageDialog } from "@/components/layout/account-manage-dialog";
import { BrandLoader } from "@/components/shared/brand-loader";
import { staleAccountSnapshot, subscribeAccountSync, switchingSnapshot } from "@/lib/client/account-sync";
import { ACCOUNT_COPY } from "@/lib/accounts";
import { useI18n } from "@/lib/i18n/context";

export function AccountSyncGuard({ userId }: { userId: string }) {
  const { t } = useI18n();
  const stale = useSyncExternalStore(subscribeAccountSync, staleAccountSnapshot, () => null);

  const switchingTo = useSyncExternalStore(subscribeAccountSync, switchingSnapshot, () => null);

  return (
    <>
      <meta content={userId} name="account-id" />
      {switchingTo !== null && (
        <output aria-live="polite" className="fixed inset-0 z-modal overflow-hidden bg-background">
          <span className="sr-only">{t(ACCOUNT_COPY.switching, { name: switchingTo })}</span>
          <BrandLoader size="lg" />
        </output>
      )}
      <AccountManageDialog />
      <AlertDialog open={stale !== null}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t(ACCOUNT_COPY.staleTitle)}</AlertDialogTitle>
            <AlertDialogDescription>
              {stale?.name ? t(ACCOUNT_COPY.staleNamed, { name: stale.name }) : t(ACCOUNT_COPY.staleBody)}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogAction onClick={() => window.location.reload()}>{t(ACCOUNT_COPY.staleAction)}</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
