"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { Check, ChevronDown } from "lucide-react";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { TopBackButton } from "@/components/layout/top-back-button";
import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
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

const LINK = "flex items-center gap-1.5 whitespace-nowrap rounded-md px-3 py-1.5 text-sm transition-colors";
// Selected = primary tint; hover/focus = neutral accent, so the two never look alike.
const SELECTED = "bg-primary/10 font-medium text-primary";
const LINK_IDLE = "text-muted-foreground hover:text-foreground";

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
  if (learn) learn.sections.push({ label: "More", items: everyday });
  else links.unshift(...everyday);

  const onPath = (item: Item) => (item.exact ? pathname === item.href : pathname.startsWith(item.href));
  const menuItems = (menu: Menu) => menu.sections.flatMap((s) => s.items);

  return (
    <div className="flex min-w-0 flex-1 items-center gap-4">
      <Link aria-label="Go to your home page" className="shrink-0" href={user?.default_landing_page || ROUTES.DASHBOARD}>
        <BrandMark showName />
      </Link>
      <div className="flex min-w-0 flex-1 items-center gap-2 pl-6">
      <TopBackButton />
      <nav aria-label="Main navigation" className="min-w-0 flex-1 overflow-x-auto">
        <ul className="flex items-center gap-1">
          {menus.map((menu) => {
            const current = menuItems(menu).some(onPath);
            return (
              <li key={menu.label}>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild>
                    <Button className={cn(LINK, current ? SELECTED : cn(LINK_IDLE, "hover:bg-accent"))} variant="unstyled">
                      {menu.label}
                      <ChevronDown aria-hidden className="h-3.5 w-3.5" />
                    </Button>
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="start" className="max-h-[70vh] w-72 overflow-y-auto p-1">
                    {menu.sections.map((section, i) => (
                      <div key={section.label ?? i}>
                        {(menu.sections.length > 1 || section.label) && (
                          <DropdownMenuLabel className="px-2 pb-1 pt-2 text-xs font-normal text-muted-foreground">
                            {section.label ?? menu.label}
                          </DropdownMenuLabel>
                        )}
                        {section.items.map((item) => (
                          <DropdownMenuItem
                            asChild
                            className={cn("gap-3", onPath(item) && "bg-primary/10 text-primary focus:bg-primary/15 focus:text-primary")}
                            key={item.href}
                          >
                            <Link aria-current={onPath(item) ? "page" : undefined} href={item.href}>
                              <item.icon aria-hidden className={cn("h-4 w-4 shrink-0", onPath(item) ? "text-primary" : "text-muted-foreground")} />
                              <span className="flex min-w-0 flex-col">
                                <span className="truncate text-sm font-medium">{item.label}</span>
                                {item.description && (
                                  <span className="truncate text-xs text-muted-foreground">{item.description}</span>
                                )}
                              </span>
                              {onPath(item) && <Check aria-hidden className="ml-auto h-4 w-4 shrink-0" />}
                            </Link>
                          </DropdownMenuItem>
                        ))}
                      </div>
                    ))}
                  </DropdownMenuContent>
                </DropdownMenu>
              </li>
            );
          })}
          {links.map((item) => (
            <li key={item.href}>
              <HoverPrefetchLink
                aria-current={onPath(item) ? "page" : undefined}
                className={cn(LINK, onPath(item) ? SELECTED : cn(LINK_IDLE, "hover:bg-accent"))}
                href={item.href}
              >
                {item.label}
              </HoverPrefetchLink>
            </li>
          ))}
        </ul>
      </nav>
      </div>
      {user && (
        <NotificationBell />
      )}
    </div>
  );
}
