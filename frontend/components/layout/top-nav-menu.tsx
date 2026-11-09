"use client";

import { Fragment } from "react";
import Link from "next/link";
import { Check } from "lucide-react";
import {
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import type { NavGroup } from "@/lib/nav";
import { cn } from "@/lib/utils";

type Item = NavGroup["items"][number];

const EMPTY_MENU = "Nothing else here";

interface TopNavMenuContentProps {
  label: string;
  sections: NavGroup[];
  onPath: (item: Item) => boolean;
}

/** A top-bar dropdown panel: sections divided by a rule and a label, scrolling (scrollbar always shown) when taller than the screen. */
export function TopNavMenuContent({ label, sections, onPath }: TopNavMenuContentProps) {
  return (
    <DropdownMenuContent
      align="start"
      className="max-h-(--radix-dropdown-menu-content-available-height) w-72 overflow-y-scroll p-1 sm:w-80"
    >
      {sections.map((section, i) => (
        <Fragment key={section.label ?? i}>
          {i > 0 && <DropdownMenuSeparator />}
          {(sections.length > 1 || section.label) && (
            <DropdownMenuLabel className="px-2 pb-1 pt-2 text-xs font-semibold uppercase tracking-wide text-muted-foreground">
              {section.label ?? label}
            </DropdownMenuLabel>
          )}
          {section.items.map((item) => (
            <DropdownMenuItem
              asChild
              className={cn("gap-3", onPath(item) && "bg-foreground/10 text-foreground focus:bg-foreground/15 focus:text-foreground")}
              key={item.href}
            >
              <Link aria-current={onPath(item) ? "page" : undefined} href={item.href}>
                <item.icon aria-hidden className={cn("h-4 w-4 shrink-0", onPath(item) ? "text-foreground" : "text-muted-foreground")} />
                <span className="flex min-w-0 flex-col">
                  <span className="truncate text-sm font-medium">{item.label}</span>
                  {item.description && <span className="line-clamp-2 text-xs text-muted-foreground">{item.description}</span>}
                </span>
                {onPath(item) && <Check aria-hidden className="ml-auto h-4 w-4 shrink-0" />}
              </Link>
            </DropdownMenuItem>
          ))}
        </Fragment>
      ))}
      {sections.every((s) => s.items.length === 0) && <DropdownMenuItem disabled>{EMPTY_MENU}</DropdownMenuItem>}
    </DropdownMenuContent>
  );
}
