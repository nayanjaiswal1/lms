"use client";

import { useRef, useState, type ReactNode } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

interface PathTitleTooltipProps {
  summary: string;
  children: ReactNode;
}

// Shows the full description only when the card's one-line `[data-summary]` is actually cut off.
export function PathTitleTooltip({ summary, children }: PathTitleTooltipProps) {
  const triggerRef = useRef<HTMLSpanElement>(null);
  const [open, setOpen] = useState(false);

  function handleOpenChange(next: boolean) {
    const line = triggerRef.current?.closest("li")?.querySelector<HTMLElement>("[data-summary]");
    const clipped = !!line && (line.scrollHeight > line.clientHeight || line.scrollWidth > line.clientWidth);
    setOpen(next && clipped);
  }

  return (
    <Tooltip onOpenChange={handleOpenChange} open={open}>
      <TooltipTrigger asChild>
        <span className="contents" ref={triggerRef}>
          {children}
        </span>
      </TooltipTrigger>
      <TooltipContent className="max-w-xs">{summary}</TooltipContent>
    </Tooltip>
  );
}
