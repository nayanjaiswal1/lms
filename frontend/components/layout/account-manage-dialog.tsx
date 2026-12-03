"use client";

import { useSyncExternalStore } from "react";
import { Check, LogOut, Plus } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { AccountIdentity, useDeviceAccounts } from "@/components/layout/account-switcher";
import { useAccountActions } from "@/components/layout/use-account-actions";
import { manageAccountsOpenSnapshot, setManageAccountsOpen, subscribeAccountSync } from "@/lib/client/account-sync";
import { ACCOUNT_COPY, ADD_ACCOUNT_PARAM, MAX_DEVICE_ACCOUNTS } from "@/lib/accounts";
import ROUTES from "@/lib/routes";

/** Every account operation in one place: switch, sign out of one or all, add. Opened from the user menus' "Manage". */
export function AccountManageDialog() {
  const open = useSyncExternalStore(subscribeAccountSync, manageAccountsOpenSnapshot, () => false);
  const { list, load } = useDeviceAccounts();
  const { pending, switchTo, remove, signOutCurrent, signOutAll } = useAccountActions(load);

  return (
    <Dialog open={open} onOpenChange={setManageAccountsOpen}>
      <DialogContent onOpenAutoFocus={load}>
        <DialogHeader>
          <DialogTitle>{ACCOUNT_COPY.manageTitle}</DialogTitle>
          <DialogDescription>{ACCOUNT_COPY.manageDescription}</DialogDescription>
        </DialogHeader>
        <ul className="flex flex-col gap-1">
          {list === null && (
            <li aria-hidden>
              <Skeleton className="h-12 w-full" />
            </li>
          )}
          {list?.accounts.map((account) => (
            <li key={account.id} className="flex items-center gap-2 rounded-md border border-border p-2">
              <AccountIdentity account={account} />
              {account.current ? (
                <>
                  <Check aria-label={ACCOUNT_COPY.current} className="h-4 w-4 shrink-0 text-primary" />
                  <Button disabled={pending} size="sm" variant="ghost" onClick={signOutCurrent}>
                    {ACCOUNT_COPY.signOut}
                  </Button>
                </>
              ) : (
                <>
                  <Button disabled={pending} size="sm" variant="secondary" onClick={() => switchTo(account)}>
                    {ACCOUNT_COPY.switchAction}
                  </Button>
                  <Button disabled={pending} size="sm" variant="ghost" onClick={() => remove(account.id)}>
                    {ACCOUNT_COPY.remove}
                  </Button>
                </>
              )}
            </li>
          ))}
        </ul>
        <div className="flex flex-wrap justify-between gap-2">
          {list?.can_add === false ? (
            <Button disabled variant="outline">
              <Plus aria-hidden />
              {ACCOUNT_COPY.limit(MAX_DEVICE_ACCOUNTS)}
            </Button>
          ) : (
            <Button asChild variant="outline">
              <a href={`${ROUTES.LOGIN}?${ADD_ACCOUNT_PARAM}=1`}>
                <Plus aria-hidden />
                {ACCOUNT_COPY.add}
              </a>
            </Button>
          )}
          {(list?.accounts.length ?? 0) > 1 && (
            <Button disabled={pending} variant="destructive" onClick={signOutAll}>
              <LogOut aria-hidden />
              {ACCOUNT_COPY.signOutAll}
            </Button>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
