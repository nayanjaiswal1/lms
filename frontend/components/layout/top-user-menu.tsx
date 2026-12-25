"use client";

import Link from "next/link";
import { LifeBuoy, Settings } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import { RoleSwitcher, useMyRoles } from "@/components/layout/role-switcher";
import { ActingAsChip } from "@/components/layout/acting-as-chip";
import { AccountActionsRow, AccountSwitcher, useDeviceAccounts } from "@/components/layout/account-switcher";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import ROUTES from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";
import { useI18n } from "@/lib/i18n/context";

export function TopUserMenu({ user, dock = false }: { user: AuthUser; dock?: boolean }) {
  const { t } = useI18n();
  const { list, load } = useDeviceAccounts();
  const myRoles = useMyRoles();

  return (
    <div className="flex min-w-0 items-center gap-2">
    {!dock && <ActingAsChip state={myRoles} />}
    <DropdownMenu onOpenChange={(open) => open && load()}>
      <DropdownMenuTrigger asChild>
        <Button
          className="relative flex size-8 shrink-0 items-center justify-center rounded-full p-0 transition-opacity duration-fast before:absolute before:-inset-1.5 before:content-[''] hover:opacity-80"
          variant="unstyled"
        >
          <ProfileAvatar avatarUrl={user.avatar_url} name={user.name} size="xs" />
          <span className="sr-only">{t("User menu")}</span>
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-72" side={dock ? "right" : "bottom"} sideOffset={8}>
        <DropdownMenuLabel className="font-normal">
          <div className="flex flex-col gap-0.5">
            <span className="text-sm font-medium text-foreground">{user.name}</span>
            <span className="text-xs text-muted-foreground">{user.email}</span>
          </div>
        </DropdownMenuLabel>
        <AccountSwitcher list={list} onChanged={load} />
        <RoleSwitcher state={myRoles} />
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link className="flex items-center gap-2" href={ROUTES.SETTINGS_PROFILE}>
            <Settings aria-hidden className="h-4 w-4" />
            {t("Profile settings")}
          </Link>
        </DropdownMenuItem>
        <DropdownMenuItem asChild>
          <Link className="flex items-center gap-2" href={ROUTES.SUPPORT}>
            <LifeBuoy aria-hidden className="h-4 w-4" />
            {t("Support")}
          </Link>
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <AccountActionsRow list={list} />
      </DropdownMenuContent>
    </DropdownMenu>
    </div>
  );
}
