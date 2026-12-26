"use client";

import { ChevronDown } from "lucide-react";
import { NAV_PILL, NAV_PILL_IDLE, NAV_PILL_SELECTED } from "@/components/layout/nav-pill";
import { TopNavMenuContent } from "@/components/layout/top-nav-menu";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { DropdownMenu, DropdownMenuTrigger } from "@nayanjaiswal1/kit/ui/dropdown-menu";
import type { NavGroup } from "@/lib/nav";
import { cn } from "@/lib/utils";
import { useI18n } from "@/lib/i18n/context";

type Item = NavGroup["items"][number];

interface TopNavDropdownProps {
  label: string;
  sections: NavGroup[];
  current: boolean;
  onPath: (item: Item) => boolean;
}

export function TopNavDropdown({ label, sections, current, onPath }: TopNavDropdownProps) {
  const { text } = useI18n();
  return (
    <DropdownMenu>
      <DropdownMenuTrigger asChild>
        <Button className={cn(NAV_PILL, current ? NAV_PILL_SELECTED : NAV_PILL_IDLE)} variant="unstyled">
          {text(label)}
          <ChevronDown aria-hidden className="h-3.5 w-3.5" />
        </Button>
      </DropdownMenuTrigger>
      <TopNavMenuContent label={label} onPath={onPath} sections={sections} />
    </DropdownMenu>
  );
}
