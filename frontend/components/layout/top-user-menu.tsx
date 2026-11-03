"use client";

import Link from "next/link";
import { useTransition } from "react";
import { LifeBuoy, LogOut, PanelLeft, Settings } from "lucide-react";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { AccountSwitcher, useDeviceAccounts } from "@/components/layout/account-switcher";
import { ProfileAvatar } from "@/components/shared/profile-avatar";
import { logoutAction } from "@/app/actions/logout-action";
import { applyUiPreferences } from "@/lib/ui-prefs-client";
import ROUTES from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";

/** Account menu for the top-bar navigation layout: just the avatar; name and email show inside the menu. */
export function TopUserMenu({ user }: { user: AuthUser }) {
  const [pending, startTransition] = useTransition();
  const { list, load } = useDeviceAccounts();

  return (
    <DropdownMenu onOpenChange={(open) => open && load()}>
      <DropdownMenuTrigger asChild>
        <Button
          aria-label="User menu"
          className="touch-target shrink-0 rounded-full transition-opacity duration-fast hover:opacity-80"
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
        <DropdownMenuItem
          className="text-destructive focus:text-destructive"
          disabled={pending}
          onSelect={() => startTransition(() => logoutAction())}
        >
          <LogOut aria-hidden className="h-4 w-4" />
          {pending ? "Signing out…" : "Sign out"}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}
