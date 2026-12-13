"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { cn } from "@/lib/utils";

interface RouteTab {
  label: string;
  href: string;
  exact?: boolean;
  also?: string[];
}

export function RouteTabs({ tabs, trailing }: { tabs: RouteTab[]; trailing?: React.ReactNode }) {
  const pathname = usePathname();
  return (
    <nav aria-label="Sections" className="mb-4 flex flex-wrap gap-1 border-b">
      {tabs.map((t) => {
        const active = (t.exact ? pathname === t.href : pathname.startsWith(t.href)) || Boolean(t.also?.some((p) => pathname.startsWith(p)));
        return (
          <Link
            aria-current={active ? "page" : undefined}
            key={t.href}
            href={t.href}
            className={cn(
              "-mb-px whitespace-nowrap border-b-2 px-2 py-2 text-sm",
              active ? "border-foreground font-medium" : "border-transparent text-muted-foreground hover:text-foreground",
            )}
          >
            {t.label}
          </Link>
        );
      })}
      {trailing && <div className="ml-auto flex items-center pb-1">{trailing}</div>}
    </nav>
  );
}
