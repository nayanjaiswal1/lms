"use client";

import { useTransition } from "react";
import { toast } from "sonner";
import { logoutAction } from "@/app/actions/logout-action";
import { removeAccountAction, signOutAllAccountsAction, switchAccountAction } from "@/app/actions/account-actions";
import { announceAccountSwitch, beginAccountSwitch, endAccountSwitch } from "@/lib/client/account-sync";
import { ACCOUNT_COPY, type DeviceAccount } from "@/lib/accounts";
import { useI18n } from "@/lib/i18n/context";

export function useAccountActions(onChanged: () => void) {
  const { text } = useI18n();
  const [pending, startTransition] = useTransition();

  const switchTo = (account: DeviceAccount) => {
    beginAccountSwitch(account.name);
    startTransition(async () => {
      const result = await switchAccountAction(account.id);
      if (!result.ok || !result.data) {
        endAccountSwitch();
        toast.error(text(result.error ?? ACCOUNT_COPY.switchFailed));
        onChanged();
        return;
      }
      announceAccountSwitch(account.id, result.data.name);
      window.location.assign(result.data.redirectTo);
    });
  };

  const remove = (id: string) =>
    startTransition(async () => {
      const result = await removeAccountAction(id);
      if (result.error) toast.error(text(result.error));
      else onChanged();
    });

  const signOutCurrent = () => startTransition(() => logoutAction());

  const signOutAll = () =>
    startTransition(async () => {
      const result = await signOutAllAccountsAction();
      if (result?.error) toast.error(text(result.error));
    });

  return { pending, switchTo, remove, signOutCurrent, signOutAll };
}
