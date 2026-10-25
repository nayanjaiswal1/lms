"use client";

import { usePathname } from "next/navigation";
import { TopBackButton } from "@/components/layout/top-back-button";
import { TopSearch } from "@/components/layout/top-search";
import { TopNavStrip } from "@/components/layout/top-nav-strip";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { isCourseLearnRoute } from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";

/** Top bar for the "navigation in the top bar" layout: brand, nav menus, search and account. Replaces the sidebar and breadcrumb bar. */
export function TopNavBar({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname)) return null;

  return (
    <div className="hidden items-center gap-3 border-b border-border bg-background px-6 py-2 lg:flex lg:px-8">
      <TopBackButton />
      <TopNavStrip user={user} />
      <TopSearch />
      {user && <TopUserMenu user={user} />}
    </div>
  );
}
