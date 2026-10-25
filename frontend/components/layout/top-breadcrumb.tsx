"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronRight } from "lucide-react";
import { NAV_PILL, NAV_PILL_IDLE, NAV_PILL_SELECTED } from "@/components/layout/nav-pill";
import { TopBackButton } from "@/components/layout/top-back-button";
import { useBreadcrumbTrail } from "@/lib/use-breadcrumb-trail";
import { cn } from "@/lib/utils";

/** Right after the brand in the top bar: back button and where you are (Home / Section / Page), drawn with the same pills as the menus beside it. */
export function TopBreadcrumb() {
  const pathname = usePathname();
  const trail = useBreadcrumbTrail(pathname);
  if (trail.length === 0) return null;

  return (
    <nav aria-label="Breadcrumb" className="min-w-0 flex-1">
      <ol className="flex items-center gap-0.5">
        <li className="flex items-center pr-1">
          <TopBackButton />
        </li>
        <li>
          <Link className={cn(NAV_PILL, NAV_PILL_IDLE)} href="/">
            Home
          </Link>
        </li>
        {trail.map((c) => (
          <li className="flex min-w-0 items-center gap-0.5" key={c.href}>
            <ChevronRight aria-hidden className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            {c.current ? (
              <span aria-current="page" className={cn(NAV_PILL, NAV_PILL_SELECTED, "min-w-0")}>
                <span className="truncate">{c.label}</span>
              </span>
            ) : (
              <Link className={cn(NAV_PILL, NAV_PILL_IDLE, "min-w-0")} href={c.href}>
                <span className="truncate">{c.label}</span>
              </Link>
            )}
          </li>
        ))}
      </ol>
    </nav>
  );
}
