"use client";

import { Fragment, useRef, useState, type KeyboardEvent } from "react";
import Link from "next/link";
import { Check, Search } from "lucide-react";
import { Input } from "@/components/ui/input";
import {
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import type { NavGroup } from "@/lib/nav";
import { cn } from "@/lib/utils";

type Item = NavGroup["items"][number];

interface TopNavMenuContentProps {
  label: string;
  sections: NavGroup[];
  onPath: (item: Item) => boolean;
}

const SEARCH_LABEL = "Search menu";
const NO_MATCH = "Nothing matches";

const matches = (item: Item, q: string) =>
  item.label.toLowerCase().includes(q) || (item.description?.toLowerCase().includes(q) ?? false);

// Radix menus run typeahead on every printable key; the search box must keep them.
const keepTyping = (e: KeyboardEvent) => {
  if (e.key.length === 1 || e.key === "Backspace") e.stopPropagation();
};

/**
 * Body of a top-bar dropdown: a pinned search box above a scrollable list whose sections are
 * divided by a rule and a label. Mounted only while open, so the query resets on close.
 */
export function TopNavMenuContent({ label, sections, onPath }: TopNavMenuContentProps) {
  const [query, setQuery] = useState("");
  const searchRef = useRef<HTMLInputElement>(null);
  const q = query.trim().toLowerCase();
  const visible = sections
    .map((s) => ({ ...s, items: q ? s.items.filter((i) => matches(i, q)) : s.items }))
    .filter((s) => s.items.length > 0);

  return (
    <DropdownMenuContent
      align="start"
      className="flex max-h-(--radix-dropdown-menu-content-available-height) w-72 flex-col p-0 sm:w-80"
      // Focus the search box on desktop; on touch screens that would open the keyboard over the menu.
      onOpenAutoFocus={(e) => {
        if (window.matchMedia("(pointer: fine)").matches) {
          e.preventDefault();
          searchRef.current?.focus();
        }
      }}
    >
      <div className="relative shrink-0 border-b border-border p-2">
        <Search aria-hidden className="pointer-events-none absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          aria-label={`${SEARCH_LABEL}: ${label}`}
          className="pl-8"
          onChange={(e) => setQuery(e.target.value)}
          onKeyDown={keepTyping}
          placeholder={`${SEARCH_LABEL}…`}
          ref={searchRef}
          type="search"
          value={query}
        />
      </div>
      <div className="min-h-0 flex-1 overflow-y-scroll p-1">
        {visible.length === 0 && <p className="px-3 py-6 text-center text-sm text-muted-foreground">{NO_MATCH}</p>}
        {visible.map((section, i) => (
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
                className={cn("gap-3", onPath(item) && "bg-primary/10 text-primary focus:bg-primary/15 focus:text-primary")}
                key={item.href}
              >
                <Link aria-current={onPath(item) ? "page" : undefined} href={item.href}>
                  <item.icon aria-hidden className={cn("h-4 w-4 shrink-0", onPath(item) ? "text-primary" : "text-muted-foreground")} />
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
      </div>
    </DropdownMenuContent>
  );
}
