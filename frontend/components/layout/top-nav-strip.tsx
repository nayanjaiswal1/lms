"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronDown } from "lucide-react";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { TopBreadcrumb } from "@/components/layout/top-breadcrumb";
import { NAV_PILL, NAV_PILL_IDLE, NAV_PILL_SELECTED } from "@/components/layout/nav-pill";
import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { Button } from "@/components/ui/button";
import { TopNavMenuContent } from "@/components/layout/top-nav-menu";
import { DropdownMenu, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { ALL_NAV_ITEMS, LEARN_HUB_GROUPS, TEACHING_HUB_GROUPS, useVisibleNavGroups, withPlatformGroups, type NavGroup } from "@/lib/nav";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";

type Item = NavGroup["items"][number];
interface Menu {
  label: string;
  sections: NavGroup[];
}

// The Learn hub entry's label in the nav (the menu inherits it).
const ALL_LEARN_LABEL = ALL_NAV_ITEMS.learn_hub.label;

/**
 * Brand, dropdown menus and flat links for the "navigation in the top bar" layout. Everything the sidebar lists is
 * reachable here: the Learn and Instructor hubs open into their sections, other labelled groups become menus,
 * single items stay links. Dashboard is the brand mark.
 */
export function TopNavStrip({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  const mainGroups = withPlatformGroups(useVisibleNavGroups(), user);
  const learnSections = useVisibleNavGroups(LEARN_HUB_GROUPS);
  const teachSections = useVisibleNavGroups(TEACHING_HUB_GROUPS);

  const onPath = (item: Item) => (item.exact ? pathname === item.href : pathname.startsWith(item.href));
  const menuItems = (menu: Menu) => menu.sections.flatMap((s) => s.items);

  const menus: Menu[] = [];
  const links: Item[] = [];
  // Everyday pages (Calendar, Tickets, Mentors) go in the Learn menu's last section.
  const everyday: Item[] = [];
  for (const group of mainGroups) {
    const rest: Item[] = [];
    for (const item of group.items) {
      if (item.href === ROUTES.DASHBOARD) continue;
      if (item.href === ROUTES.LEARN && learnSections.length > 0) {
        menus.push({ label: item.label, sections: learnSections });
      } else if (item.href === ROUTES.TEACH && teachSections.length > 0) {
        menus.push({ label: item.label, sections: teachSections });
      } else {
        rest.push(item);
      }
    }
    if (!group.label || group.label === "Learn") everyday.push(...rest);
    else if (rest.length > 1) menus.push({ label: group.label, sections: [{ ...group, items: rest }] });
    else links.push(...rest);
  }
  const learn = menus.find((m) => m.label === ALL_LEARN_LABEL);
  if (learn) {
    // Paths and others can sit in both the hub and the main groups; list each page once.
    const listed = new Set(menuItems(learn).map((i) => i.href));
    const more = everyday.filter((i) => !listed.has(i.href));
    if (more.length > 0) learn.sections.push({ label: "More", items: more });
  } else links.unshift(...everyday);

  // The brand mark goes to the saved landing page, so Dashboard needs its own entry unless that is the landing page.
  if (user && user.default_landing_page && user.default_landing_page !== ROUTES.DASHBOARD) {
    const dashboard = ALL_NAV_ITEMS.dashboard;
    if (learn) learn.sections.unshift({ label: "Overview", items: [dashboard] });
    else links.unshift(dashboard);
  }

  return (
    <div className="flex min-w-0 flex-1 items-center gap-4">
      <Link aria-label="Go to your home page" className="shrink-0" href={user?.default_landing_page || ROUTES.DASHBOARD}>
        <BrandMark showName />
      </Link>
      <nav aria-label="Main navigation" className="shrink-0">
        <ul className="flex items-center gap-1">
          {menus.map((menu) => {
            const current = menuItems(menu).some(onPath);
            return (
              <li key={menu.label}>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button className={cn(NAV_PILL, current ? NAV_PILL_SELECTED : NAV_PILL_IDLE)} variant="unstyled">
                      {menu.label}
                      <ChevronDown aria-hidden className="h-3.5 w-3.5" />
                    </Button>
                  </DropdownMenuTrigger>
                  <TopNavMenuContent label={menu.label} onPath={onPath} sections={menu.sections} />
                </DropdownMenu>
              </li>
            );
          })}
          {links.map((item) => (
            <li key={item.href}>
              <HoverPrefetchLink
                aria-current={onPath(item) ? "page" : undefined}
                className={cn(NAV_PILL, onPath(item) ? NAV_PILL_SELECTED : NAV_PILL_IDLE)}
                href={item.href}
              >
                {item.label}
              </HoverPrefetchLink>
            </li>
          ))}
        </ul>
      </nav>
      <TopBreadcrumb />
      {user && (
        <NotificationBell />
      )}
    </div>
  );
}
