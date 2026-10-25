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

  // Coordinates are relative to the card (`li`, positioned): it lifts on hover with a transform, which would
  // make `fixed` coordinates relative to the card as well and put the tooltip in the wrong place.
  function anchorAt(clientX: number, clientY: number) {
    const card = wrapperRef.current?.closest("li");
    const line = card?.querySelector<HTMLElement>("[data-summary]");
    if (!card || !line) return;
    const clipped = line.scrollHeight > line.clientHeight || line.scrollWidth > line.clientWidth;
    if (!clipped) return;
    const box = card.getBoundingClientRect();
    setAnchor({ x: clientX - box.left, y: clientY - box.top });
  }

  function handlePointerEnter(event: PointerEvent) {
    anchorAt(event.clientX, event.clientY);
  }

  function handleFocus() {
    const rect = wrapperRef.current?.getBoundingClientRect();
    if (rect) anchorAt(rect.left, rect.bottom);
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
          <span aria-hidden className="pointer-events-none absolute size-0" style={{ left: anchor?.x, top: anchor?.y }} />
        </TooltipTrigger>
        <TooltipContent className="max-w-xs" sideOffset={14}>
          {summary}
        </TooltipContent>
      </Tooltip>
    </span>
  );
}
