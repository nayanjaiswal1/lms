"use client";

import type { ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { TopBackButton } from "@/components/layout/top-back-button";
import { NAV_PILL, NAV_PILL_IDLE, NAV_PILL_SELECTED } from "@/components/layout/nav-pill";
import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { TopNavDropdown } from "@/components/layout/top-nav-dropdown";
import { TopNavFinder } from "@/components/layout/top-nav-finder";
import { ALL_NAV_ITEMS, LEARN_HUB_GROUPS, TEACHING_HUB_GROUPS, useAllVisibleNavItems, useVisibleNavGroups, withPlatformGroups, type NavGroup } from "@/lib/nav";
import ROUTES, { homeHref } from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";

type Item = NavGroup["items"][number];
interface Menu {
  label: string;
  sections: NavGroup[];
}

// The Learn hub entry's label in the nav (the menu inherits it).
const ALL_LEARN_LABEL = ALL_NAV_ITEMS.learn_hub.label;

// Reachable from the sidebar and the page finder; kept off the strip to leave room for the finder.
const OFF_STRIP = new Set<string>([ROUTES.GROUPS, ROUTES.USERS]);

/**
 * Brand, dropdown menus and flat links for the "navigation in the top bar" layout. Everything the sidebar lists is
 * reachable here: the Learn and Instructor hubs open into their sections, other labelled groups become menus,
 * single items stay links. Dashboard is the brand mark.
 */
export function TopNavStrip({ user, children }: { user: AuthUser | null; children?: ReactNode }) {
  const pathname = usePathname();
  const mainGroups = withPlatformGroups(useVisibleNavGroups(), user);
  const learnSections = useVisibleNavGroups(LEARN_HUB_GROUPS);
  const teachSections = useVisibleNavGroups(TEACHING_HUB_GROUPS);
  const allItems = useAllVisibleNavItems();

  const onPath = (item: Item) => (item.exact ? pathname === item.href : pathname.startsWith(item.href));
  const menuItems = (menu: Menu) => menu.sections.flatMap((s) => s.items);

  const menus: Menu[] = [];
  const links: Item[] = [];
  // Everyday pages (Calendar, Tickets, Mentors) go in the Learn menu's last section.
  const everyday: Item[] = [];
  for (const group of mainGroups) {
    const rest: Item[] = [];
    for (const item of group.items) {
      if (item.href === ROUTES.DASHBOARD || OFF_STRIP.has(item.href)) continue;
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
  if (user && homeHref(user.default_landing_page) !== ROUTES.DASHBOARD) {
    const dashboard = ALL_NAV_ITEMS.dashboard;
    if (learn) learn.sections.unshift({ label: "Overview", items: [dashboard] });
    else links.unshift(dashboard);
  }

  return (
    <div className="grid min-w-0 flex-1 grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-4">
      {/* Equal side columns keep the finder in the bar's true centre. */}
      <div className="flex min-w-0 items-center gap-4">
      <Link aria-label="Go to your home page" className="shrink-0" href={homeHref(user?.default_landing_page)}>
        <BrandMark showName />
      </Link>
      <nav aria-label="Main navigation" className="shrink-0">
        <ul className="flex items-center gap-1">
          {menus.filter((menu) => menu !== learn).map((menu) => (
            <li key={menu.label}>
              <TopNavDropdown current={menuItems(menu).some(onPath)} label={menu.label} onPath={onPath} sections={menu.sections} />
            </li>
          ))}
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
      <TopBackButton />
      </div>
      <TopNavFinder allItems={allItems} onPath={onPath} sections={learn?.sections ?? [{ items: allItems }]} />
      <div className="flex min-w-0 items-center justify-end gap-3">
        {user && <NotificationBell />}
        {children}
      </div>
    </div>
  );
}
