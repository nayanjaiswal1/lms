"use client";

import { useSyncExternalStore } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronLeft, ChevronRight } from "lucide-react";
import { BrandMark } from "@/components/shared/brand-mark";
import { NotificationBell } from "@/components/shared/notification-bell";
import { WhatsNewDialog } from "@/components/shared/whats-new-dialog";
import { SidebarNavContent } from "@/components/layout/sidebar-nav-content";
import { SidebarUserMenu } from "@/components/layout/sidebar-user-menu";
import { homeHref, isCourseLearnRoute } from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";

import { Button } from "@nayanjaiswal1/kit/ui/button";
interface Props {
  user: AuthUser | null;
}

const STORAGE_KEY = "mf-sidebar-collapsed";

// Collapsed is a persisted layout preference read from localStorage as an
// external store (useSyncExternalStore) rather than state + a mount effect, so
// SSR and the first client render match (no hydration mismatch), cross-tab
// storage events stay in sync, and the render never carries impure logic.
const collapseListeners = new Set<() => void>();

function notifyCollapseListeners() {
  collapseListeners.forEach((listener) => listener());
}

function onStorageChange(event: StorageEvent) {
  if (event.key === STORAGE_KEY) notifyCollapseListeners();
}

function subscribeCollapseListeners(listener: () => void): () => void {
  collapseListeners.add(listener);
  window.addEventListener("storage", onStorageChange);
  return () => {
    collapseListeners.delete(listener);
    window.removeEventListener("storage", onStorageChange);
  };
}

function getCollapsedSnapshot(): boolean {
  return localStorage.getItem(STORAGE_KEY) === "true";
}

export function Sidebar({ user }: Props) {
  const pathname = usePathname();
  const collapsed = useSyncExternalStore(subscribeCollapseListeners, getCollapsedSnapshot, () => false);

  if (isCourseLearnRoute(pathname)) return null;

  function toggleCollapsed() {
    const next = !collapsed;
    localStorage.setItem(STORAGE_KEY, String(next));
    notifyCollapseListeners();
  }

  return (
    <div className="hidden lg:block group relative shrink-0">
      <aside
        aria-label="Main navigation"
        className={cn("app-sidebar transition-[width] duration-normal ease-smooth", collapsed && "w-16")}
      >
        <div className={cn("flex items-center px-5 py-4 border-b border-sidebar-border overflow-hidden", collapsed && "justify-center px-3")}>
          <Link aria-label="Go to your home page" href={homeHref(user?.default_landing_page)}>
            <BrandMark showName={!collapsed} />
          </Link>
          {user && !collapsed && (
            <div className="ml-auto flex items-center">
              <WhatsNewDialog />
              <NotificationBell />
            </div>
          )}
        </div>

        <SidebarNavContent collapsed={collapsed} user={user} />
        {user && <SidebarUserMenu collapsed={collapsed} user={user} />}
      </aside>

      {/* Edge-mounted toggle — straddles the sidebar/content border, à la Linear/Notion/VS Code */}
      <Button aria-label={collapsed ? "Expand sidebar" : "Collapse sidebar"}
        className={cn(
          "absolute top-9 -right-3 z-raised flex-center h-6 w-6 rounded-full",
          "border border-border bg-background text-muted-foreground shadow-card",
          "opacity-0 group-hover:opacity-100 hover:!opacity-100 hover:text-foreground hover:border-foreground/30",
          "transition-all duration-fast"
        )}
        type="button"
        variant="unstyled"
        onClick={toggleCollapsed}
      >
        {collapsed ? (
          <ChevronRight aria-hidden="true" size={14} />
        ) : (
          <ChevronLeft aria-hidden="true" size={14} />
        )}
      </Button>
    </div>
  );
}
