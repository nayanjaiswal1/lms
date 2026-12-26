"use client";

import { usePathname } from "next/navigation";
import { TopNavStrip } from "@/components/layout/top-nav-strip";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import ROUTES, { isCourseLearnRoute } from "@/lib/routes";
import { cn } from "@/lib/utils";
import type { AuthUser } from "@/lib/server/auth";

export function TopNavBar({ user, notebook = false }: { user: AuthUser | null; notebook?: boolean }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname)) return null;
  const vscode = notebook && (pathname === ROUTES.LEARNING || pathname.startsWith(`${ROUTES.LEARNING}/`));

  return (
    <header className="sticky top-0 z-sticky hidden border-b border-border bg-background lg:block lg:h-(--header-height)">
      <div className={cn("flex h-full items-center gap-3", vscode ? "pe-4" : "top-nav-inner px-6 lg:px-8")}>
        <TopNavStrip user={user} vscode={vscode}>{user && !vscode && <TopUserMenu user={user} />}</TopNavStrip>
      </div>
    </header>
  );
}
