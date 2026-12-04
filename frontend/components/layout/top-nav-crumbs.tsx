"use client";

import { Fragment } from "react";
import Link from "next/link";
import { ChevronRight } from "lucide-react";
import { TopNavMenuContent } from "@/components/layout/top-nav-menu";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DropdownMenu, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { siblingsOf } from "@/lib/finder/groups";
import type { FinderGroup } from "@/lib/finder/scope-actions";
import type { NavGroup } from "@/lib/nav";

type Item = NavGroup["items"][number];

interface Crumb {
  href: string;
  label: string;
  current: boolean;
}

interface TopNavCrumbsProps {
  crumbs: Crumb[];
  allItems: Item[];
  /** Courses, paths and the current object's contents; the › lists them as the choices at its level. */
  scope: FinderGroup[];
  /** A › menu is about to open: load `scope` if it is not loaded yet. */
  onMenuOpen: () => void;
  /** Opens the search; the current (last) step is its button. */
  onSearch: () => void;
}

/**
 * The whole path to where you are (Learn › Paths › Python › Two Sum), drawn inside the finder box. A step is a link.
 * The › after a step opens a menu under it of what else sits at the next level (your other paths, the course's other
 * modules, the other pages of a section) and picking one switches there. The path stays put while a menu is open; the
 * last step (the current page) opens the search.
 */
export function TopNavCrumbs({ crumbs, allItems, scope, onMenuOpen, onSearch }: TopNavCrumbsProps) {
  return (
    <nav aria-label="Breadcrumb" className="pointer-events-none flex min-w-0 flex-1 items-center">
      <ol className="flex min-w-0 items-center text-base">
        {crumbs.map((c, i) => {
          const siblings = i > 0 ? siblingsOf(crumbs[i - 1].href, allItems, scope) : [];
          const last = i === crumbs.length - 1;
          return (
            <Fragment key={c.href}>
              {i > 0 && (
                <li className="shrink-0">
                  <DropdownMenu onOpenChange={(next) => next && onMenuOpen()}>
                    <DropdownMenuTrigger asChild>
                      <Button
                        aria-label={`Switch ${crumbs[i - 1].label}`}
                        className="pointer-events-auto h-8 w-7 px-0 text-muted-foreground"
                        type="button"
                        variant="ghost"
                      >
                        <ChevronRight aria-hidden className="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <TopNavMenuContent
                      label={crumbs[i - 1].label}
                      onPath={(item) => item.href.split("#")[0] === c.href}
                      sections={[{ items: siblings }]}
                    />
                  </DropdownMenu>
                </li>
              )}
              <li className={last ? "min-w-0" : "min-w-0 shrink"}>
                {last ? (
                  <Button
                    aria-current="page"
                    aria-keyshortcuts="Control+K"
                    className="pointer-events-auto h-8 max-w-full px-1.5 text-base font-medium text-foreground"
                    onClick={onSearch}
                    title="Search (Ctrl K)"
                    type="button"
                    variant="ghost"
                  >
                    <span className="truncate">{c.label}</span>
                  </Button>
                ) : (
                  <Link
                    className="pointer-events-auto block truncate rounded-sm px-1.5 py-1 text-muted-foreground hover:text-foreground"
                    href={c.href}
                  >
                    {c.label}
                  </Link>
                )}
              </li>
            </Fragment>
          );
        })}
      </ol>
    </nav>
  );
}
