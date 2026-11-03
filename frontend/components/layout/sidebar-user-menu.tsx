"use client";

import Link from "next/link";
import { useTransition } from "react";
import { ChevronsUpDown, LifeBuoy, LogOut, Settings } from "lucide-react";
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
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";
import ROUTES from "@/lib/routes";

import { Button } from "@/components/ui/button";
interface Props {
  user: AuthUser;
  /** Called after "Profile settings" is clicked — used to close the mobile drawer. */
  onNavigate?: () => void;
  /** Icon-only rail mode — hides name/email, centers the avatar. */
  collapsed?: boolean;
}

export function SidebarUserMenu({ user, onNavigate, collapsed = false }: Props) {
  const [pending, startTransition] = useTransition();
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
        <DropdownMenuContent align="end" className="w-56" side="top" sideOffset={8}>
          <DropdownMenuLabel className="font-normal">
            <div className="flex flex-col gap-0.5">
              <span className="text-sm font-medium text-foreground">{user.name}</span>
              <span className="text-xs text-muted-foreground">{user.email}</span>
            </div>
          </DropdownMenuLabel>
          <AccountSwitcher list={list} onChanged={load} onNavigate={onNavigate} />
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
    </div>
  );
}
