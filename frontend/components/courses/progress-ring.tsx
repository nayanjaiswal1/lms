"use client";

import { Tooltip, TooltipContent, TooltipTrigger } from "@nayanjaiswal1/kit/ui/tooltip";
import { useI18n } from "@/lib/i18n/context";

interface ProgressRingProps {
  pct: number;
  completed?: number;
  total?: number;
}

export function ProgressRing({ pct, completed, total }: ProgressRingProps) {
  const { t, plural } = useI18n();
  const value = Math.min(Math.max(Math.round(pct), 0), 100);
  const r = 15;
  const c = 2 * Math.PI * r;
  const detail =
    completed !== undefined && total !== undefined
      ? plural({ one: "{done} of {count} lesson completed", other: "{done} of {count} lessons completed" }, total, { done: completed })
      : t("{pct}% complete", { pct: value });

  return (
    <Tooltip>
      <TooltipTrigger asChild>
        <button
          aria-label={detail}
          className="relative z-raised ms-auto h-9 w-9 shrink-0 rounded-full text-primary"
          type="button"
        >
          <svg aria-hidden className="h-full w-full" viewBox="0 0 36 36">
            <g className="origin-center -rotate-90">
              <circle className="stroke-muted" cx="18" cy="18" fill="none" r={r} strokeWidth="3" />
              <circle
                cx="18"
                cy="18"
                fill="none"
                r={r}
                stroke="currentColor"
                strokeDasharray={c}
                strokeDashoffset={c * (1 - value / 100)}
                strokeLinecap="round"
                strokeWidth="3"
              />
            </g>
            <text
              className="fill-foreground font-semibold"
              dominantBaseline="central"
              fontSize="9"
              textAnchor="middle"
              x="18"
              y="18"
            >
              {value}%
            </text>
          </svg>
        </button>
      </TooltipTrigger>
      <TooltipContent>{detail}</TooltipContent>
    </Tooltip>
  );
}
