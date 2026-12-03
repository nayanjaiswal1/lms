"use client";

import Link from "next/link";
import { ChevronsUpDown, LifeBuoy, Settings } from "lucide-react";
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
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

import { Button } from "@nayanjaiswal1/kit/ui/button";
interface Props {
  user: AuthUser;
  /** Called after "Profile settings" is clicked — used to close the mobile drawer. */
  onNavigate?: () => void;
  /** Icon-only rail mode — hides name/email, centers the avatar. */
  collapsed?: boolean;
}

export function SidebarUserMenu({ user, onNavigate, collapsed = false }: Props) {
  const { list, load } = useDeviceAccounts();

  return (
    <div className="border-t border-sidebar-border p-3">
      <DropdownMenu onOpenChange={(open) => open && load()}>
        <DropdownMenuTrigger asChild>
          <Button aria-label="User menu"
            className={cn(
              "flex w-full items-center gap-3 rounded-md px-2 py-2 text-sm hover:bg-accent/60 transition-colors duration-fast touch-target",
              collapsed && "justify-center px-0",
            )}
            variant="unstyled"
          >
            <ProfileAvatar avatarUrl={user.avatar_url} name={user.name} size="sm" />
            {!collapsed && (
              <>
                <div className="flex min-w-0 flex-1 flex-col items-start">
                  <span className="w-full truncate text-sm font-medium text-foreground">
                    {user.name}
                  </span>
                  <span className="w-full truncate text-xs text-muted-foreground">
                    {user.email}
                  </span>
                </div>
                <ChevronsUpDown aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
              </>
            )}
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-72" side="top" sideOffset={8}>
          <DropdownMenuLabel className="font-normal">
            <div className="flex flex-col gap-0.5">
              <span className="text-sm font-medium text-foreground">{user.name}</span>
              <span className="text-xs text-muted-foreground">{user.email}</span>
            </div>
          </DropdownMenuLabel>
          <AccountSwitcher list={list} onChanged={load} />
          <DropdownMenuSeparator />
          <DropdownMenuItem asChild>
            <Link className="flex items-center gap-2" href={ROUTES.SETTINGS_PROFILE} onClick={onNavigate}>
              <Settings aria-hidden className="h-4 w-4" />
              Profile settings
            </Link>
          </DropdownMenuItem>
          <DropdownMenuItem asChild>
            <Link className="flex items-center gap-2" href={ROUTES.SUPPORT} onClick={onNavigate}>
              <LifeBuoy aria-hidden className="h-4 w-4" />
              Support
            </Link>
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <AccountActionsRow list={list} onNavigate={onNavigate} />
        </DropdownMenuContent>
      </DropdownMenu>
    </div>
  );
}
