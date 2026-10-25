"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronsUpDown } from "lucide-react";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { WhatsNewDialog } from "@/components/shared/whats-new-dialog";
import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { Button } from "@/components/ui/button";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { useVisibleNavGroups, withPlatformGroups, type NavGroup } from "@/lib/nav";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";

type Item = NavGroup["items"][number];

const LINK = "flex items-center gap-1.5 whitespace-nowrap rounded-md px-3 py-1.5 text-sm transition-colors";
const LINK_ACTIVE = "font-medium text-foreground";
const LINK_IDLE = "text-muted-foreground hover:text-foreground";

/** Brand, then flat links and dropdown menus for the nav groups, for the "navigation in the top bar" layout; the sidebar is hidden then. */
export function TopNavStrip({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  const groups = withPlatformGroups(useVisibleNavGroups(), user);
  const isFlat = (group: NavGroup) => !group.label || group.items.length === 1;
  const menus = groups.filter((g) => !isFlat(g));
  // The ungrouped items (Dashboard, Calendar…) go at the top of the first dropdown; with no dropdown they stay flat.
  // Dashboard is left out: the brand mark already links home.
  const ungrouped = groups.filter((g) => !g.label).flatMap((g) => g.items).filter((item) => item.href !== ROUTES.DASHBOARD);
  const ordered: NavGroup[] =
    menus.length === 0
      ? groups
      : [{ ...menus[0], items: [...ungrouped, ...menus[0].items] }, ...menus.slice(1), ...groups.filter((g) => g.label && isFlat(g))];
  const onPath = (item: Item) => (item.exact ? pathname === item.href : pathname.startsWith(item.href));
  // A hub entry (Learn, Teach) is also active on any page it links to.
  const isActive = (item: Item) => onPath(item) || Boolean(item.hub?.().some((g) => g.items.some(onPath)));

  return (
    <div className="nav-top-only flex min-w-0 flex-1 items-center gap-4">
      <Link aria-label="Go to your home page" className="shrink-0" href={user?.default_landing_page || ROUTES.DASHBOARD}>
        <BrandMark showName />
      </Link>
      <nav aria-label="Main navigation" className="min-w-0 flex-1 overflow-x-auto">
        <ul className="flex items-center gap-1">
          {ordered.map((group, i) =>
            isFlat(group) ? (
              group.items.map((item) => (
                <li key={item.href}>
                  <HoverPrefetchLink
                    aria-current={isActive(item) ? "page" : undefined}
                    className={cn(LINK, isActive(item) ? LINK_ACTIVE : LINK_IDLE)}
                    href={item.href}
                  >
                    {item.label}
                  </HoverPrefetchLink>
                </li>
              ))
            ) : (
              <li key={group.label ?? `group-${i}`}>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button
                      className={cn(LINK, "font-medium", group.items.some(isActive) ? "bg-accent text-foreground" : LINK_IDLE)}
                      variant="unstyled"
                    >
                      {group.items.find(isActive)?.label ?? group.label}
                      <ChevronsUpDown aria-hidden className="h-3.5 w-3.5 text-muted-foreground" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="start" className="w-64 p-1.5">
                    <DropdownMenuLabel className="px-2 py-1.5 text-xs font-normal text-muted-foreground">
                      {group.label}
                    </DropdownMenuLabel>
                    {group.items.map((item) => (
                      <DropdownMenuItem asChild key={item.href}>
                        <Link
                          aria-current={isActive(item) ? "page" : undefined}
                          className={cn("flex items-center gap-3 rounded-md px-2 py-2", isActive(item) && "bg-accent")}
                          href={item.href}
                        >
                          <span className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-border bg-muted">
                            <item.icon aria-hidden className="h-4 w-4 text-muted-foreground" />
                          </span>
                          <span className={cn("text-sm", isActive(item) ? "font-semibold" : "font-medium")}>{item.label}</span>
                        </Link>
                      </DropdownMenuItem>
                    ))}
                  </DropdownMenuContent>
                </DropdownMenu>
              </li>
            ),
          )}
        </ul>
      </nav>
      {user && (
        <div className="flex shrink-0 items-center">
          <WhatsNewDialog />
          <NotificationBell />
        </div>
      )}
    </div>
  );
}
