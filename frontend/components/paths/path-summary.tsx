"use client";

import { useRef, useState, type PointerEvent } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";

interface PathSummaryProps {
  summary: string;
}

interface TooltipAnchor {
  x: number;
  y: number;
}

// One-line description; hovering it shows the full text at the pointer, only when the line is actually cut off.
// `relative z-10` lifts it above the card's stretched title link so it can receive the hover.
export function PathSummary({ summary }: PathSummaryProps) {
  const lineRef = useRef<HTMLParagraphElement>(null);
  const [anchor, setAnchor] = useState<TooltipAnchor | null>(null);

  // Coordinates are relative to this line (positioned): the card lifts on hover with a transform, which would
  // make `fixed` coordinates relative to the card and put the tooltip in the wrong place.
  function handlePointerEnter(event: PointerEvent) {
    const line = lineRef.current;
    if (!line || (line.scrollHeight <= line.clientHeight && line.scrollWidth <= line.clientWidth)) return;
    const box = line.getBoundingClientRect();
    setAnchor({ x: event.clientX - box.left, y: event.clientY - box.top });
  }

  return (
    <p
      className="relative z-10 line-clamp-1 text-sm text-muted-foreground"
      onPointerEnter={handlePointerEnter}
      onPointerLeave={() => setAnchor(null)}
      ref={lineRef}
    >
      {summary}
      <Tooltip open={anchor !== null}>
        <TooltipTrigger asChild>
          <span aria-hidden className="pointer-events-none absolute size-0" style={{ left: anchor?.x, top: anchor?.y }} />
        </TooltipTrigger>
        <TooltipContent className="max-w-xs" sideOffset={14}>
          {summary}
        </TooltipContent>
      </Tooltip>
    </p>
  );
}
