"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ChevronRight } from "lucide-react";
import { TopBackButton } from "@/components/layout/top-back-button";
import { useBreadcrumbTrail } from "@/lib/use-breadcrumb-trail";

/** Second line of the top bar: back button and where you are (Home / Section / Page). Nothing on the dashboard. */
export function TopBreadcrumb() {
  const pathname = usePathname();
  const trail = useBreadcrumbTrail(pathname);
  if (trail.length === 0) return null;

  return (
    <div className="flex items-center gap-2 border-t border-border/60 px-6 py-1 lg:px-8">
      <TopBackButton />
      <nav aria-label="Breadcrumb" className="min-w-0 flex-1">
        <ol className="flex items-center gap-1 text-sm text-muted-foreground">
          <li>
            <Link className="hover:text-foreground" href="/">
              Home
            </Link>
          </li>
          {trail.map((c) => (
            <li className="flex min-w-0 items-center gap-1" key={c.href}>
              <ChevronRight aria-hidden className="h-3.5 w-3.5 shrink-0" />
              {c.current ? (
                <span aria-current="page" className="truncate text-foreground">
                  {c.label}
                </span>
              ) : (
                <Link className="truncate hover:text-foreground" href={c.href}>
                  {c.label}
                </Link>
              )}
            </li>
          ))}
        </ol>
      </nav>
    </div>
  );
}
