"use client";

import { useState, useTransition } from "react";
import { LogOut, Plus, X } from "lucide-react";
import { toast } from "sonner";
import {
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import { Button } from "@/components/ui/button";
import { AccessGate } from "@/components/shared/access-gate";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import {
  listAccountsAction,
  removeAccountAction,
  signOutAllAccountsAction,
  switchAccountAction,
} from "@/app/actions/account-actions";
import { announceAccountSwitch } from "@/lib/client/account-sync";
import { ACCOUNT_COPY, ADD_ACCOUNT_PARAM, type DeviceAccountList } from "@/lib/accounts";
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

interface AccountSwitcherProps {
  list: DeviceAccountList | null;
  onChanged: () => void;
  onNavigate?: () => void;
}

/** Account list + add/remove/sign-out-all items for the user dropdowns. Hidden when the org turned multi-account off. */
export function AccountSwitcher({ list, onChanged, onNavigate }: AccountSwitcherProps) {
  const [pending, startTransition] = useTransition();

  const others = list?.accounts.filter((a) => !a.current) ?? [];

  function switchTo(id: string) {
    startTransition(async () => {
      const result = await switchAccountAction(id);
      if (!result.ok || !result.data) {
        toast.error(result.error ?? ACCOUNT_COPY.switchFailed);
        return;
      }
      announceAccountSwitch(id, result.data.name);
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

  return (
    <AccessGate feature={FEATURES.MULTI_ACCOUNT} mode="hide">
      {others.length > 0 && (
        <>
          <DropdownMenuSeparator />
          <DropdownMenuLabel className="text-xs font-normal text-muted-foreground">Switch account</DropdownMenuLabel>
          {others.map((account) => (
            <DropdownMenuItem
              key={account.id}
              className="gap-2"
              disabled={pending}
              onSelect={(e) => {
                e.preventDefault();
                switchTo(account.id);
              }}
            >
              <ProfileAvatar avatarUrl={account.avatar_url} name={account.name} size="sm" />
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-sm font-medium text-foreground">{account.name}</span>
                <span className="truncate text-xs text-muted-foreground">{account.email}</span>
              </span>
              <Button
                aria-label={`Remove ${account.email}`}
                className="h-8 w-8 shrink-0"
                disabled={pending}
                size="icon"
                variant="ghost"
                onClick={(e) => {
                  e.stopPropagation();
                  remove(account.id);
                }}
              >
                <X aria-hidden className="h-4 w-4" />
              </Button>
            </DropdownMenuItem>
          ))}
        </>
      )}
      {list?.can_add && (
        <DropdownMenuItem asChild>
          <a className="flex items-center gap-2" href={`${ROUTES.LOGIN}?${ADD_ACCOUNT_PARAM}=1`} onClick={onNavigate}>
            <Plus aria-hidden className="h-4 w-4" />
            Add another account
          </a>
        </DropdownMenuItem>
      )}
      {others.length > 0 && (
        <DropdownMenuItem
          disabled={pending}
          onSelect={() =>
            startTransition(async () => {
              const result = await signOutAllAccountsAction();
              if (result?.error) toast.error(result.error);
            })
          }
        >
          <LogOut aria-hidden className="h-4 w-4" />
          Sign out of all accounts
        </DropdownMenuItem>
      )}
    </AccessGate>
  );
}
