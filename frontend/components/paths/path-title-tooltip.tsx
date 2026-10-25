"use client";

import { useRef, useState, type PointerEvent, type ReactNode } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

interface PathTitleTooltipProps {
  summary: string;
  children: ReactNode;
}

interface TooltipAnchor {
  x: number;
  y: number;
}

// Shows the full description, at the pointer, only when the card's one-line `[data-summary]` is actually cut off.
export function PathTitleTooltip({ summary, children }: PathTitleTooltipProps) {
  const wrapperRef = useRef<HTMLSpanElement>(null);
  const [anchor, setAnchor] = useState<TooltipAnchor | null>(null);

  function isClipped() {
    const line = wrapperRef.current?.closest("li")?.querySelector<HTMLElement>("[data-summary]");
    return !!line && (line.scrollHeight > line.clientHeight || line.scrollWidth > line.clientWidth);
  }

  function handlePointerEnter(event: PointerEvent) {
    if (isClipped()) setAnchor({ x: event.clientX, y: event.clientY });
  }

  function handleFocus() {
    const rect = wrapperRef.current?.getBoundingClientRect();
    if (rect && isClipped()) setAnchor({ x: rect.left, y: rect.bottom });
  }

  return (
    <span
      className="contents"
      onBlur={() => setAnchor(null)}
      onFocus={handleFocus}
      onPointerEnter={handlePointerEnter}
      onPointerLeave={() => setAnchor(null)}
      ref={wrapperRef}
    >
      {children}
      <Tooltip open={anchor !== null}>
        <TooltipTrigger asChild>
          <span aria-hidden className="pointer-events-none fixed size-0" style={{ left: anchor?.x, top: anchor?.y }} />
        </TooltipTrigger>
        <TooltipContent className="max-w-xs" sideOffset={14}>
          {summary}
        </TooltipContent>
      </Tooltip>
    </span>
  );
}
