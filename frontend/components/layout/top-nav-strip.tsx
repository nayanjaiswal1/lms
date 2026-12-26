"use client";

import type { ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { NAV_PILL, NAV_PILL_IDLE, NAV_PILL_SELECTED } from "@/components/layout/nav-pill";
import { HoverPrefetchLink } from "@/components/layout/hover-prefetch-link";
import { TopNavDropdown } from "@/components/layout/top-nav-dropdown";
import { TopNavFinder } from "@/components/layout/top-nav-finder";
import { usePageVisitTracker } from "@/hooks/use-page-visit-tracker";
import { LEARN_HUB_GROUPS, useSearchablePages, useVisibleNavGroups, type NavGroup } from "@/lib/nav";
import { buildNavStrip, type StripMenu } from "@/lib/nav-strip";
import { platformGroupsFor } from "@/lib/platform-nav";
import { isPlatformStaff } from "@/lib/platform";
import ROUTES, { isCourseEditRoute } from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";
import { useI18n } from "@/lib/i18n/context";

type Item = NavGroup["items"][number];

export function TopNavStrip({ user, children, vscode = false }: { user: AuthUser | null; children?: ReactNode; vscode?: boolean }) {
  const { t, text } = useI18n();
  const pathname = usePathname();
  const main = useVisibleNavGroups();
  const learnSections = useVisibleNavGroups(LEARN_HUB_GROUPS);
  const allItems = useSearchablePages(user);
  const platform = user && isPlatformStaff(user) ? platformGroupsFor(user) : [];
  const { pinned, menus, links, learn } = buildNavStrip({ main, learn: learnSections, platform });
  usePageVisitTracker(pathname, allItems.map((i) => i.href));

  const onPath = (item: Item) => !(item.href === ROUTES.COURSES && isCourseEditRoute(pathname)) && (item.exact ? pathname === item.href : pathname.startsWith(item.href));
  const pinnedHrefs = new Set(pinned.map((i) => i.href));
  const menuCurrent = (menu: StripMenu) => menu.sections.some((s) => s.items.some((i) => !pinnedHrefs.has(i.href) && onPath(i)));
  const pill = (item: Item) => (
    <li key={item.href}>
      <HoverPrefetchLink
        aria-current={onPath(item) ? "page" : undefined}
        className={cn(NAV_PILL, onPath(item) ? NAV_PILL_SELECTED : NAV_PILL_IDLE)}
        href={item.href}
      >
        {text(item.label)}
      </HoverPrefetchLink>
    </li>
  );

  return (
    <div className={cn("grid min-w-0 flex-1 items-center", vscode ? "grid-cols-[3.25rem_minmax(0,1fr)_auto_minmax(0,1fr)]" : "grid-cols-[auto_minmax(10rem,1fr)_auto] gap-4")}>
      <div className={cn("flex min-w-0 items-center gap-4", vscode && "justify-center")}>
      <Link className="shrink-0" href={ROUTES.DASHBOARD}>
        <BrandMark showName={!vscode} />
        <span className="sr-only">{t("Go to dashboard")}</span>
      </Link>
      {!vscode && (
      <nav aria-label={t("Main navigation")} className="shrink-0">
        <ul className="flex items-center gap-1">
          {pinned.filter((i) => i.href !== ROUTES.DASHBOARD).map(pill)}
          {menus.map((menu) => (
            <li key={menu.label}>
              <TopNavDropdown current={menuCurrent(menu)} label={menu.label} onPath={onPath} sections={menu.sections} />
            </li>
          ))}
          {links.filter((i) => i.href !== ROUTES.DASHBOARD).map(pill)}
        </ul>
      </nav>
      )}
      </div>
      {vscode && (
        <nav aria-label={t("Main navigation")} className="flex items-center">
          <TopNavDropdown current={false} label="Menu" onPath={onPath} sections={[{ label: "Go to", items: [...pinned, ...links] }, ...menus.flatMap((m) => m.sections)]} />
        </nav>
      )}
      <div className={cn("flex min-w-0", vscode ? "justify-center" : "justify-end", vscode && "w-[min(40vw,36rem)]")}>
        <TopNavFinder allItems={allItems} onPath={onPath} sections={learn?.sections ?? [{ items: allItems }]} vscode={vscode} />
      </div>
      <div className="flex min-w-0 items-center justify-end gap-3">
        {user && <NotificationBell />}
        {children}
      </div>
    </div>
  );
}
