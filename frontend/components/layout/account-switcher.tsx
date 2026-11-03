"use client";

import { useState, useTransition } from "react";
import { logoutAction } from "@/app/actions/logout-action";
import { useIsOrgFeatureEnabled } from "@/lib/feature-context";
import { Check, LogOut, Plus } from "lucide-react";
import { toast } from "sonner";
import {
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
} from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { AccessGate } from "@/components/shared/access-gate";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import {
  listAccountsAction,
  removeAccountAction,
  signOutAllAccountsAction,
  switchAccountAction,
} from "@/app/actions/account-actions";
import { announceAccountSwitch, beginAccountSwitch, endAccountSwitch } from "@/lib/client/account-sync";
import {
  ACCOUNT_COPY,
  ADD_ACCOUNT_PARAM,
  MAX_DEVICE_ACCOUNTS,
  type DeviceAccount,
  type DeviceAccountList,
} from "@/lib/accounts";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";

/** Loads the browser's linked accounts when a user menu opens (no request on pages that never open it). */
export function useDeviceAccounts() {
  const [list, setList] = useState<DeviceAccountList | null>(null);
  const [, startLoad] = useTransition();
  const load = () =>
    startLoad(async () => {
      const result = await listAccountsAction();
      if (result.ok && result.data) setList(result.data);
    });
  return { list, load };
}

function AccountIdentity({ account }: { account: DeviceAccount }) {
  return (
    <>
      <ProfileAvatar avatarUrl={account.avatar_url} name={account.name} size="sm" />
      <span className="flex min-w-0 flex-1 flex-col">
        <span className="truncate text-sm font-medium text-foreground">{account.name}</span>
        <span className="truncate text-xs text-muted-foreground">{account.email}</span>
      </span>
    </>
  );
}

interface AccountSwitcherProps {
  list: DeviceAccountList | null;
  onChanged: () => void;
}

/** Account list + add/remove/sign-out-all items for the user dropdowns. Hidden when the org turned multi-account off. */
export function AccountSwitcher({ list, onChanged }: AccountSwitcherProps) {
  const [pending, startTransition] = useTransition();

  const current = list?.accounts.find((a) => a.current);
  const others = list?.accounts.filter((a) => !a.current) ?? [];

  function switchTo(account: DeviceAccount) {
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
  }

  function remove(id: string) {
    startTransition(async () => {
      const result = await removeAccountAction(id);
      if (result.error) toast.error(result.error);
      else onChanged();
    });
  }

  function signOutAll() {
    startTransition(async () => {
      const result = await signOutAllAccountsAction();
      if (result?.error) toast.error(result.error);
    });
  }

  return (
    <AccessGate feature={FEATURES.MULTI_ACCOUNT} mode="hide">
      <DropdownMenuSeparator />
      <DropdownMenuLabel className="text-xs font-normal text-muted-foreground">{ACCOUNT_COPY.menuLabel}</DropdownMenuLabel>
      {list === null && (
        <div aria-hidden className="flex items-center gap-2 px-2 py-2">
          <Skeleton className="h-8 w-8 rounded-full" />
          <Skeleton className="h-8 flex-1" />
        </div>
      )}
      {current && others.length > 0 && (
        <DropdownMenuSub>
          <DropdownMenuSubTrigger className="touch-target gap-2" disabled={pending}>
            <AccountIdentity account={current} />
            <Check aria-label={ACCOUNT_COPY.current} className="h-4 w-4 shrink-0 text-primary" />
          </DropdownMenuSubTrigger>
          <DropdownMenuSubContent>
            <DropdownMenuItem
              className="touch-target text-destructive focus:text-destructive"
              disabled={pending}
              onSelect={() => startTransition(() => logoutAction())}
            >
              {ACCOUNT_COPY.signOutOne}
            </DropdownMenuItem>
          </DropdownMenuSubContent>
        </DropdownMenuSub>
      )}
      {others.map((account) => (
        <DropdownMenuSub key={account.id}>
          <DropdownMenuSubTrigger className="touch-target gap-2" disabled={pending}>
            <AccountIdentity account={account} />
          </DropdownMenuSubTrigger>
          <DropdownMenuSubContent>
            <DropdownMenuItem className="touch-target" disabled={pending} onSelect={() => switchTo(account)}>
              {ACCOUNT_COPY.switchTo}
            </DropdownMenuItem>
            <DropdownMenuItem
              className="touch-target text-destructive focus:text-destructive"
              disabled={pending}
              onSelect={() => remove(account.id)}
            >
              {ACCOUNT_COPY.signOutOne}
            </DropdownMenuItem>
          </DropdownMenuSubContent>
        </DropdownMenuSub>
      ))}
      {others.length > 0 && (
        <DropdownMenuSub>
          <DropdownMenuSubTrigger className="touch-target gap-2 text-destructive focus:text-destructive" disabled={pending}>
            <LogOut aria-hidden className="h-4 w-4" />
            {ACCOUNT_COPY.signOutAll}
          </DropdownMenuSubTrigger>
          <DropdownMenuSubContent>
            <DropdownMenuItem className="touch-target text-destructive focus:text-destructive" disabled={pending} onSelect={signOutAll}>
              {ACCOUNT_COPY.signOutAllConfirm(others.length + 1)}
            </DropdownMenuItem>
          </DropdownMenuSubContent>
        </DropdownMenuSub>
      )}
    </AccessGate>
  );
}

/** Bottom row of both user menus: add an account (when multi-account is on) next to sign out of the current one. */
export function AccountActionsRow({ list, onNavigate }: { list: DeviceAccountList | null; onNavigate?: () => void }) {
  const [pending, startTransition] = useTransition();
  const multiAccount = useIsOrgFeatureEnabled(FEATURES.MULTI_ACCOUNT);

  return (
    <div className="flex gap-1">
      {multiAccount &&
        list &&
        (list.can_add ? (
          <DropdownMenuItem asChild className="flex-1">
            <a className="touch-target flex items-center justify-center gap-2" href={`${ROUTES.LOGIN}?${ADD_ACCOUNT_PARAM}=1`} onClick={onNavigate}>
              <Plus aria-hidden className="h-4 w-4" />
              {ACCOUNT_COPY.add}
            </a>
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem className="touch-target flex-1 justify-center gap-2" disabled>
            <Plus aria-hidden className="h-4 w-4" />
            {ACCOUNT_COPY.limit(MAX_DEVICE_ACCOUNTS)}
          </DropdownMenuItem>
        ))}
      <DropdownMenuItem
        className="touch-target flex-1 justify-center gap-2 text-destructive focus:text-destructive"
        disabled={pending}
        onSelect={() => startTransition(() => logoutAction())}
      >
        <LogOut aria-hidden className="h-4 w-4" />
        {pending ? ACCOUNT_COPY.signingOut : ACCOUNT_COPY.signOut}
      </DropdownMenuItem>
    </div>
  );
}
