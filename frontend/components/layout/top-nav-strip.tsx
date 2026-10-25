"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { WhatsNewDialog } from "@/components/shared/whats-new-dialog";
import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { useAllVisibleNavItems } from "@/lib/nav";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";

/** Brand + horizontal nav items for the "navigation in the top bar" layout; the sidebar is hidden then. */
export function TopNavStrip({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  const items = useAllVisibleNavItems();

  return (
    <div className="nav-top-only flex min-w-0 flex-1 items-center gap-3">
      <Link aria-label="Go to your home page" className="shrink-0" href={user?.default_landing_page || ROUTES.DASHBOARD}>
        <BrandMark showName={false} />
      </Link>
      <nav aria-label="Main navigation" className="min-w-0 flex-1 overflow-x-auto">
        <ul className="flex items-center gap-1">
          {items.map((item) => {
            const active = item.exact ? pathname === item.href : pathname.startsWith(item.href);
            return (
              <li key={item.href}>
                <HoverPrefetchLink
                  aria-current={active ? "page" : undefined}
                  className={cn(
                    "flex items-center gap-2 whitespace-nowrap rounded-md px-3 py-1.5 text-sm transition-colors",
                    active
                      ? "bg-accent font-medium text-accent-foreground"
                      : "text-sidebar-foreground hover:bg-accent/60 hover:text-accent-foreground",
                  )}
                  href={item.href}
                >
                  <item.icon aria-hidden className="h-4 w-4 scale-90" />
                  {item.label}
                </HoverPrefetchLink>
              </li>
            );
          })}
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
