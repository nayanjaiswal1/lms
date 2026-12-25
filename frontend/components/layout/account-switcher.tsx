"use client";

import { useState, useTransition } from "react";
import { useIsOrgFeatureEnabled } from "@/lib/feature-context";
import { LogOut, Plus, Settings2 } from "lucide-react";
import {
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton";
import { AccessGate } from "@/components/shared/access-gate";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import { listAccountsAction } from "@/app/actions/account-actions";
import { useAccountActions } from "@/components/layout/use-account-actions";
import { setManageAccountsOpen } from "@/lib/client/account-sync";
import {
  ACCOUNT_COPY,
  ADD_ACCOUNT_PARAM,
  MAX_DEVICE_ACCOUNTS,
  type DeviceAccount,
  type DeviceAccountList,
} from "@/lib/accounts";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { useI18n } from "@/lib/i18n/context";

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

export function AccountIdentity({ account }: { account: DeviceAccount }) {
  return (
    <>
      <ProfileAvatar avatarUrl={account.avatar_url} name={account.name} size="xs" />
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

export function AccountSwitcher({ list, onChanged }: AccountSwitcherProps) {
  const { t } = useI18n();
  const { pending, switchTo } = useAccountActions(onChanged);

  const others = list?.accounts.filter((a) => !a.current) ?? [];
  if (list && others.length === 0) return null;

  return (
    <AccessGate feature={FEATURES.MULTI_ACCOUNT} mode="hide">
      <DropdownMenuSeparator />
      <div className="flex items-center justify-between pe-1">
        <DropdownMenuLabel className="text-xs font-normal text-muted-foreground">{t(ACCOUNT_COPY.menuLabel)}</DropdownMenuLabel>
        <DropdownMenuItem className="w-auto gap-1 px-2 py-1 text-xs text-primary focus:text-primary" onSelect={() => setManageAccountsOpen(true)}>
          <Settings2 aria-hidden className="h-3.5 w-3.5" />
          {t(ACCOUNT_COPY.manage)}
        </DropdownMenuItem>
      </div>
      {list === null && (
        <div aria-hidden className="flex items-center gap-2 px-2 py-2">
          <Skeleton className="h-8 w-8 rounded-full" />
          <Skeleton className="h-8 flex-1" />
        </div>
      )}
      {others.map((account) => (
        <DropdownMenuItem
          key={account.id}
          className="touch-target gap-2"
          disabled={pending}
          onSelect={() => switchTo(account)}
        >
          <AccountIdentity account={account} />
        </DropdownMenuItem>
      ))}
    </AccessGate>
  );
}

export function AccountActionsRow({ list, onNavigate }: { list: DeviceAccountList | null; onNavigate?: () => void }) {
  const { t } = useI18n();
  const { pending, signOutCurrent, signOutAll } = useAccountActions(() => {});
  const multiAccount = useIsOrgFeatureEnabled(FEATURES.MULTI_ACCOUNT);
  const accountCount = list?.accounts.length ?? 0;

  return (
    <div className="flex gap-1">
      {multiAccount &&
        list &&
        (list.can_add ? (
          <DropdownMenuItem asChild className="flex-1">
            <a className="touch-target flex items-center justify-center gap-2" href={`${ROUTES.LOGIN}?${ADD_ACCOUNT_PARAM}=1`} onClick={onNavigate}>
              <Plus aria-hidden className="h-4 w-4" />
              {t(ACCOUNT_COPY.add)}
            </a>
          </DropdownMenuItem>
        ) : (
          <DropdownMenuItem className="touch-target flex-1 justify-center gap-2" disabled>
            <Plus aria-hidden className="h-4 w-4" />
            {t(ACCOUNT_COPY.limit, { max: MAX_DEVICE_ACCOUNTS })}
          </DropdownMenuItem>
        ))}
      {multiAccount && accountCount > 1 ? (
        <DropdownMenuSub>
          <DropdownMenuSubTrigger className="touch-target flex-1 justify-center gap-2 text-destructive focus:text-destructive" disabled={pending}>
            <LogOut aria-hidden className="h-4 w-4" />
            {t(ACCOUNT_COPY.signOut)}
          </DropdownMenuSubTrigger>
          <DropdownMenuSubContent>
            <DropdownMenuItem className="touch-target text-destructive focus:text-destructive" onSelect={signOutCurrent}>
              {t(ACCOUNT_COPY.signOutOne)}
            </DropdownMenuItem>
            <DropdownMenuItem className="touch-target text-destructive focus:text-destructive" onSelect={signOutAll}>
              {t(ACCOUNT_COPY.signOutAll)}
            </DropdownMenuItem>
          </DropdownMenuSubContent>
        </DropdownMenuSub>
      ) : (
        <DropdownMenuItem
          className="touch-target flex-1 justify-center gap-2 text-destructive focus:text-destructive"
          disabled={pending}
          onSelect={signOutCurrent}
        >
          <LogOut aria-hidden className="h-4 w-4" />
          {pending ? t(ACCOUNT_COPY.signingOut) : t(ACCOUNT_COPY.signOut)}
        </DropdownMenuItem>
      )}
    </div>
  );
}
