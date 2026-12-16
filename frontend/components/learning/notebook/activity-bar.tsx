"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { AlertTriangle, Brain, CalendarCheck, Files, Highlighter, LayoutDashboard } from "lucide-react";

import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

type Item = { label: string; href: string; icon: typeof Files; modal?: boolean };

/** VS Code-style activity bar: one icon per learning view, left of the topic explorer. */
export function ActivityBar({ canRevise }: { canRevise: boolean }) {
  const path = usePathname();
  const items: Item[] = [
    { label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, icon: Files },
    { label: "Overview", href: ROUTES.LEARNING_OVERVIEW, icon: LayoutDashboard, modal: true },
    ...(canRevise ? [{ label: "Start revision", href: ROUTES.REVIEW, icon: Brain, modal: true }] : []),
    { label: "Mistakes", href: ROUTES.LEARNING_MISTAKES, icon: AlertTriangle },
    { label: "Highlights", href: ROUTES.HIGHLIGHTS, icon: Highlighter },
    ...(canRevise ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP, icon: CalendarCheck }] : []),
  ];
  return (
    <nav aria-label="Learning views" className="flex shrink-0 gap-1 border-b p-1 lg:flex-col lg:border-b-0 lg:border-r lg:py-2">
      {items.map(({ label, href, icon: Icon, modal }) => {
        const active = !modal && (path === href || path.startsWith(`${href}/`));
        return (
          <Link
            aria-current={active ? "page" : undefined}
            aria-label={label}
            className={cn(
              "relative flex size-11 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
              active && "text-foreground before:absolute before:inset-y-2 before:left-0 before:w-0.5 before:rounded-full before:bg-primary",
            )}
            href={href}
            key={href}
            title={label}
          >
            <Icon aria-hidden className="size-5" />
          </Link>
        );
      })}
    </nav>
  );
}
