"use client";

import Link from "next/link";
import { usePathname, useSearchParams } from "next/navigation";
import { AlertTriangle, Brain, CalendarCheck, Files, GitBranch, GitCommitVertical, Highlighter, LayoutDashboard } from "lucide-react";

import { cn } from "@/lib/utils";
import { Tip } from "@/components/explorer/explorer";
import { useMediaQuery } from "@nayanjaiswal1/kit/hooks/use-media-query";
import ROUTES from "@/lib/routes";
import { FEATURES } from "@/lib/features";
import { useIsEntitled } from "@/lib/feature-context";
import { TopUserMenu } from "@/components/layout/top-user-menu";
import type { AuthUser } from "@/lib/server/auth";

type Item = { label: string; href: string; icon: typeof Files; modal?: boolean; view?: string };

/** VS Code-style activity bar: one icon per learning view, left of the topic explorer. */
export function ActivityBar({ canRevise, user }: { canRevise: boolean; user: AuthUser | null }) {
  const path = usePathname();
  const current = useSearchParams().get("view") ?? "";
  const timelineOn = useIsEntitled(FEATURES.NOTEBOOK_TIMELINE);
  // The bar is vertical from lg up: tips go to the right there, below on small screens.
  const wide = useMediaQuery("(min-width: 1024px)");
  const items: Item[] = [
    { label: "Notebook", href: ROUTES.LEARNING_SUBJECTS, icon: Files, view: "" },
    // Notebook history, git-log style: what you studied day by day.
    { label: "By day", href: `${ROUTES.LEARNING_SUBJECTS}?view=days`, icon: GitCommitVertical, view: "days" },
    ...(timelineOn ? [{ label: "Timeline", href: `${ROUTES.LEARNING_SUBJECTS}?view=timeline`, icon: GitBranch, view: "timeline" }] : []),
    { label: "Overview", href: ROUTES.LEARNING_OVERVIEW, icon: LayoutDashboard, modal: true },
    ...(canRevise ? [{ label: "Start revision", href: ROUTES.REVIEW, icon: Brain, modal: true }] : []),
    { label: "Mistakes", href: ROUTES.LEARNING_MISTAKES, icon: AlertTriangle },
    { label: "Highlights", href: ROUTES.HIGHLIGHTS, icon: Highlighter },
    ...(canRevise ? [{ label: "Weekly recap", href: ROUTES.WEEKLY_RECAP, icon: CalendarCheck }] : []),
  ];
  return (
    <nav aria-label="Learning views" className="flex shrink-0 gap-1 overflow-x-auto border-b p-1 lg:flex-col lg:overflow-visible lg:border-b-0 lg:border-e lg:py-2">
      {items.map(({ label, href, icon: Icon, modal, view }) => {
        const base = href.split("?")[0];
        const active = !modal && (view !== undefined ? path === base && current === view : path === base || path.startsWith(`${base}/`));
        return (
          <Tip key={href} label={label} side={wide ? "right" : "bottom"}>
          <Link
            aria-current={active ? "page" : undefined}
            className={cn(
              "relative flex h-11 shrink-0 items-center gap-2 rounded-md px-3 text-sm lg:w-11 lg:justify-center lg:px-0 text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring",
              active && "text-foreground before:absolute before:inset-y-2 before:start-0 before:w-0.5 before:rounded-full before:bg-primary",
            )}
            href={href}
          >
            <Icon aria-hidden className="size-5" />
            <span className="whitespace-nowrap lg:sr-only">{label}</span>
          </Link>
          </Tip>
        );
      })}
      {user && wide && (
        <div className="mt-auto flex justify-center pb-1">
          <TopUserMenu dock user={user} />
        </div>
      )}
    </nav>
  );
}
