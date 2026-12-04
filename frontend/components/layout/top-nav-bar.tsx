"use client";

import { usePathname } from "next/navigation";
import { TopNavStrip } from "@/components/layout/top-nav-strip";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import { isCourseLearnRoute } from "@/lib/routes";
import type { AuthUser } from "@/lib/server/auth";

export function TopNavBar({ user }: { user: AuthUser | null }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname)) return null;

  return (
    <header className="sticky top-0 z-sticky hidden border-b border-border bg-background lg:block lg:h-(--header-height)">
      <div className="flex h-full items-center gap-3 px-6 lg:px-8">
        <TopNavStrip user={user}>{user && <TopUserMenu user={user} />}</TopNavStrip>
      </div>
    </header>
  );
}
