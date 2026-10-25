"use client";

import { usePathname } from "next/navigation";
import { TopBreadcrumb } from "@/components/layout/top-breadcrumb";
import { TopSearch } from "@/components/layout/top-search";
import { TopNavStrip } from "@/components/layout/top-nav-strip";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { isCourseLearnRoute } from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";

/** Top bar for the "navigation in the top bar" layout: brand, nav menus, search and account, with back and the breadcrumb on a second line. Replaces the sidebar and its breadcrumb bar. */
export function TopNavBar({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname)) return null;

  return (
    <header className="hidden border-b border-border bg-background lg:block">
      <div className="flex items-center gap-3 px-6 py-2 lg:px-8">
        <TopNavStrip user={user} />
        <TopSearch />
        {user && <TopUserMenu user={user} />}
      </div>
      <TopBreadcrumb />
    </header>
  );
}
