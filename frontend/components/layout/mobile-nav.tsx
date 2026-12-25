"use client";

import { useState } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Menu, X } from "lucide-react";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { WhatsNewDialog } from "@/components/shared/whats-new-dialog";
import { NavLinkHint } from "@/components/layout/nav-link-hint";
import { SidebarNavContent } from "@/components/layout/sidebar-nav-content";
import { SidebarUserMenu } from "@/components/layout/sidebar-user-menu";
import { TopNavFinder } from "@/components/layout/top-nav-finder";
import { LEARN_HUB_GROUPS, useSearchablePages, useVisibleNavGroups } from "@/lib/nav";
import { primaryNavItems } from "@/lib/nav-strip";
import { useFeatureFlags } from "@/lib/feature-context";
import ROUTES from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";
import type { Feature } from "@/lib/features";

import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useI18n } from "@/lib/i18n/context";
interface Props {
  user: AuthUser | null;
}

const BOTTOM_NAV_MAX_ITEMS = 4;

export function MobileNav({ user }: Props) {
  const { t, text } = useI18n();
  const [open, setOpen] = useState(false);
  const pathname = usePathname();
  const learnHub = useVisibleNavGroups(LEARN_HUB_GROUPS);
  const primary = primaryNavItems(useVisibleNavGroups(), learnHub);
  // Phones: the Learn tab opens My learning directly when the user has it.
  const myLearning = learnHub.flatMap((g) => g.items).find((i) => i.href === ROUTES.LEARNING);
  const { orgFeatures, entitlements } = useFeatureFlags();
  const searchable = useSearchablePages(user);

  const isReady = (feature?: Feature) =>
    !feature || (orgFeatures.has(feature) && entitlements.has(feature));

  const ready = primary.filter((item) => isReady(item.feature));
  // Courses and Paths share one tab on phones; a switch at the top of either page moves between them.
  const merged = ready.some((i) => i.href === ROUTES.COURSES) && ready.some((i) => i.href === ROUTES.PATHS);
  const bottomNavItems = ready
    // The logo opens the dashboard, so it needs no tab.
    .filter((item) => item.href !== ROUTES.DASHBOARD && !(merged && item.href === ROUTES.PATHS))
    .map((item) => (item.href === ROUTES.LEARN && myLearning ? myLearning : item))
    .slice(0, BOTTOM_NAV_MAX_ITEMS);
  const onPaths = pathname === ROUTES.PATHS || pathname.startsWith(`${ROUTES.PATHS}/`);
  const showSwitch = merged && (pathname === ROUTES.COURSES || pathname === ROUTES.PATHS);

  return (
    <>
      <header className="app-header lg:hidden">
        <Link aria-label={t("Go to dashboard")} className="shrink-0" href={ROUTES.DASHBOARD}>
          <BrandMark showName={false} />
        </Link>
        {user && (
          <div className="mx-2 min-w-0 flex-1">
            <TopNavFinder
              allItems={searchable}
              crumbs={false}
              onPath={(item) => (item.exact ? pathname === item.href : pathname.startsWith(item.href))}
              sections={[{ items: searchable }]}
            />
          </div>
        )}
        {user && (
          <div className="ms-auto flex shrink-0 items-center">
            <WhatsNewDialog />
            <NotificationBell />
          </div>
        )}
      </header>

      {showSwitch && (
        <nav aria-label={t("Courses or paths")} className="mx-4 mt-3 flex rounded-lg border bg-muted/40 p-1 lg:hidden">
          {[
            { href: ROUTES.COURSES, label: t("Courses") },
            { href: ROUTES.PATHS, label: t("Paths") },
          ].map((t) => (
            <Link
              aria-current={pathname === t.href ? "page" : undefined}
              className={cn(
                "flex min-h-11 flex-1 items-center justify-center rounded-md text-sm font-medium text-muted-foreground transition-colors hover:text-foreground",
                pathname === t.href && "bg-background text-foreground shadow-sm",
              )}
              href={t.href}
              key={t.href}
            >
              {t.label}
            </Link>
          ))}
        </nav>
      )}

      {open && (
        <Button aria-label={t("Close navigation")}
          className="sidebar-drawer-backdrop"
          type="button"
          variant="unstyled"
          onClick={() => setOpen(false)}
        />
      )}

      <aside
        aria-hidden={!open}
        aria-label={t("Main navigation")}
        className={cn(
          "sidebar-drawer transition-transform",
          open ? "translate-x-0" : "-translate-x-full rtl:translate-x-full",
        )}
        inert={!open}
      >
        <div className="flex-between px-5 py-5 border-b border-sidebar-border">
          <Link
            href={ROUTES.DASHBOARD}
            onClick={() => setOpen(false)}
          >
            <BrandMark />
            <span className="sr-only">{t("Go to dashboard")}</span>
          </Link>
          <Button aria-label={t("Close menu")}
            className="touch-target flex items-center justify-center rounded-md hover:bg-accent/60 transition-colors duration-fast"
            variant="unstyled"
            onClick={() => setOpen(false)}
          >
            <X aria-hidden className="h-5 w-5" />
          </Button>
        </div>
        <SidebarNavContent drawer user={user} onNavigate={() => setOpen(false)} />
        {user && <SidebarUserMenu user={user} onNavigate={() => setOpen(false)} />}
      </aside>

      <nav aria-label={t("Primary")} className="bottom-nav">
        {bottomNavItems.map((item) => {
          const isActive =
            (item.exact ? pathname === item.href : pathname.startsWith(item.href)) || (merged && item.href === ROUTES.COURSES && onPaths);

          return (
            <Link
              prefetch
              aria-current={isActive ? "page" : undefined}
              className="bottom-nav-item"
              href={item.href}
              key={item.href}
            >
              <span className="relative inline-flex">
                <item.icon aria-hidden className="h-5 w-5" />
                <NavLinkHint className="absolute -end-0.5 -top-0.5" />
              </span>
              <span className="bottom-nav-item-label">{text(item.label)}</span>
            </Link>
          );
        })}
        <Button aria-label={t("Open menu")}
          className="bottom-nav-item"
          variant="unstyled"
          onClick={() => setOpen(true)}
        >
          <Menu aria-hidden className="h-5 w-5" />
          <span className="bottom-nav-item-label">{t("Menu")}</span>
        </Button>
      </nav>
    </>
  );
}
