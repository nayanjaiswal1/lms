"use client";

import Link from "next/link";
import {
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
} from "@nayanjaiswal1/kit/ui/dropdown-menu";
import type { NavGroup } from "@/lib/nav";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

type Item = NavGroup["items"][number];

const WIDE_FROM = 12;

interface TopNavMenuContentProps {
  label: string;
  sections: NavGroup[];
  onPath: (item: Item) => boolean;
}

export function TopNavMenuContent({ label, sections, onPath }: TopNavMenuContentProps) {
  const { t, text } = useI18n();
  const wide = sections.reduce((n, s) => n + s.items.length, 0) > WIDE_FROM;
  return (
    <DropdownMenuContent
      align="start"
      className={cn("max-h-(--radix-dropdown-menu-content-available-height) w-72 overflow-y-auto p-1 sm:w-80", wide && "sm:w-xl sm:columns-2 sm:gap-1")}
    >
      {sections.map((section, i) => (
        <div className="break-inside-avoid" key={section.label ?? i}>
          {i > 0 && !wide && <DropdownMenuSeparator />}
          {section.label && section.label !== label && (
            <DropdownMenuLabel className="px-2 pb-1 pt-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground">
              {text(section.label)}
            </DropdownMenuLabel>
          )}
          {section.items.map((item) => (
            <DropdownMenuItem
              asChild
              className={cn("gap-3", "text-foreground no-underline", onPath(item) && "bg-primary/10 text-primary focus:bg-primary/15 focus:text-primary")}
              key={item.href}
            >
              <Link aria-current={onPath(item) ? "page" : undefined} href={item.href}>
                <item.icon aria-hidden className={cn("h-4 w-4 shrink-0", onPath(item) ? "text-primary" : "text-muted-foreground")} />
                <span className="flex min-w-0 flex-col">
                  <span className="truncate text-sm font-medium">{text(item.label)}</span>
                  {item.description && <span className="line-clamp-2 text-xs text-muted-foreground">{text(item.description)}</span>}
                </span>
              </Link>
            </DropdownMenuItem>
          ))}
        </div>
      ))}
      {sections.every((s) => s.items.length === 0) && <DropdownMenuItem disabled>{t("Nothing else here")}</DropdownMenuItem>}
    </DropdownMenuContent>
  );
}
