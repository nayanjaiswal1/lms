"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { logoutAction } from "@/app/actions/logout-action";
import { removeAccountAction, signOutAllAccountsAction, switchAccountAction } from "@/app/actions/account-actions";
import { announceAccountSwitch, beginAccountSwitch, endAccountSwitch } from "@/lib/client/account-sync";
import { ACCOUNT_COPY, type DeviceAccount } from "@/lib/accounts";

/** Every account operation, shared by the user menus and the manage-accounts dialog. */
export function useAccountActions(onChanged: () => void) {
  const [pending, startTransition] = useTransition();

  const switchTo = (account: DeviceAccount) => {
    // The overlay (AccountSyncGuard) stays up until the hard navigation replaces the page: no flash of the old account.
    beginAccountSwitch(account.name);
    startTransition(async () => {
      const result = await switchAccountAction(account.id);
      if (!result.ok || !result.data) {
        endAccountSwitch();
        toast.error(result.error ?? ACCOUNT_COPY.switchFailed);
        onChanged(); // a dead session drops out of the list
        return;
      }
      announceAccountSwitch(account.id, result.data.name);
      // Full navigation: every cached server render belongs to the old account.
      window.location.assign(result.data.redirectTo);
    });
  };

  const remove = (id: string) =>
    startTransition(async () => {
      const result = await removeAccountAction(id);
      if (result.error) toast.error(result.error);
      else onChanged();
    });

  const signOutCurrent = () => startTransition(() => logoutAction());

  const signOutAll = () =>
    startTransition(async () => {
      const result = await signOutAllAccountsAction();
      if (result?.error) toast.error(result.error);
    });

  return { pending, switchTo, remove, signOutCurrent, signOutAll };
}
