"use client";

import Link from "next/link";
import { LifeBuoy, PanelLeft, Settings } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { AccountActionsRow, AccountSwitcher, useDeviceAccounts } from "@/components/layout/account-switcher";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import { applyUiPreferences } from "@/lib/ui-prefs-client";
import ROUTES from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";

/** Account menu for the top-bar navigation layout: just the avatar; name and email show inside the menu. */
export function TopUserMenu({ user }: { user: AuthUser }) {
  const { list, load } = useDeviceAccounts();

  return (
    <DropdownMenu onOpenChange={(open) => open && load()}>
      <DropdownMenuTrigger asChild>
        <Button
          aria-label="User menu"
          className="relative flex size-8 shrink-0 items-center justify-center rounded-full p-0 transition-opacity duration-fast before:absolute before:-inset-1.5 before:content-[''] hover:opacity-80"
          variant="unstyled"
        >
          <ProfileAvatar avatarUrl={user.avatar_url} name={user.name} size="xs" />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-72" sideOffset={8}>
        <DropdownMenuLabel className="font-normal">
          <div className="flex flex-col gap-0.5">
            <span className="text-sm font-medium text-foreground">{user.name}</span>
            <span className="text-xs text-muted-foreground">{user.email}</span>
          </div>
        </DropdownMenuLabel>
        <AccountSwitcher list={list} onChanged={load} />
        <DropdownMenuSeparator />
        <DropdownMenuItem asChild>
          <Link className="flex items-center gap-2" href={ROUTES.SETTINGS_PROFILE}>
            <Settings aria-hidden className="h-4 w-4" />
            Profile settings
          </Link>
        </DropdownMenuItem>
        <DropdownMenuItem asChild>
          <Link className="flex items-center gap-2" href={ROUTES.SUPPORT}>
            <LifeBuoy aria-hidden className="h-4 w-4" />
            Support
          </Link>
        </DropdownMenuItem>
        <DropdownMenuItem onSelect={() => applyUiPreferences({ nav: "sidebar" })}>
          <PanelLeft aria-hidden className="h-4 w-4" />
          Use sidebar navigation
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <AccountActionsRow list={list} />
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
