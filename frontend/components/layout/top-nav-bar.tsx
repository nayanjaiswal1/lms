"use client";

import { usePathname } from "next/navigation";
import { TopSearch } from "@/components/layout/top-search";
import { TopNavStrip } from "@/components/layout/top-nav-strip";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { isCourseLearnRoute } from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";

/** Top bar for the "navigation in the top bar" layout: brand, nav menus, search and account, with back and the breadcrumb right after the brand. Replaces the sidebar and its breadcrumb bar. */
export function TopNavBar({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname)) return null;

  return (
    <header className="hidden border-b border-border bg-background lg:block lg:h-(--header-height)">
      <div className="flex h-full items-center gap-3 px-6 lg:px-8">
        <TopNavStrip user={user} />
        <TopSearch />
        {user && <TopUserMenu user={user} />}
      </div>
    </header>
  );
}
