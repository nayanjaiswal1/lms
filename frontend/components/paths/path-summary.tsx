"use client";

import { useRef, useState, type PointerEvent } from "react";
import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";

interface PathSummaryProps {
  summary: string;
}

interface TooltipAnchor {
  x: number;
  y: number;
}

export function PathSummary({ summary }: PathSummaryProps) {
  const lineRef = useRef<HTMLParagraphElement>(null);
  const [anchor, setAnchor] = useState<TooltipAnchor | null>(null);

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
