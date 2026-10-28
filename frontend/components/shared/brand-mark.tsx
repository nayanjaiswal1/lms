"use client";

import { cn } from "@/lib/utils";
import { useBranding } from "@/lib/branding-context";

interface BrandMarkProps {
  className?: string;
  showName?: boolean;
  /** Extra classes for the name text, e.g. `sr-only sm:not-sr-only` to show only the glyph on phones. */
  nameClassName?: string;
  /** Override the flame glyph's own size — defaults to h-8 w-8. */
  iconClassName?: string;
}

// The MindForge mark — not a lucide icon: a lab flask tilted 70° left (the labs, where
// ideas are mixed and tested) with bubbles. Same shapes as public/logo-mark.svg. Keep
// the two files in sync if the mark ever changes.
function FlameGlyph({ className }: { className?: string }) {
  return (
    <svg aria-hidden className={className} fill="none" viewBox="0 0 48 48">
      <g transform="translate(24 24) rotate(-70) scale(0.9) translate(-24 -24)">
        <g stroke="currentColor" strokeWidth="3.6" strokeLinecap="round" strokeLinejoin="round">
          <path d="M18.5 5H29.5" />
          <path d="M21 5V19L11 38.5Q9 43 13 43H35Q39 43 37 38.5L27 19V5" />
          <path d="M14.5 31Q19 28.5 24 31T33.5 31" />
        </g>
        <circle cx="21" cy="37" r="2.4" fill="currentColor" />
        <circle cx="27.5" cy="36" r="1.9" fill="currentColor" />
      </g>
    </svg>
  );
}

// The product wordmark — glyph beside the name, unboxed to match the brand
// mark. Reused across auth pages (and anywhere the brand needs to appear) so
// the lockup is defined once. Renders the MindForge flame + "MindForge" by
// default, or an org's own logo/name when that org has set one (white-label).
export function BrandMark({ className, showName = true, iconClassName, nameClassName }: BrandMarkProps) {
  const { name, logoUrl } = useBranding();
  return (
    <span className={cn("inline-flex items-center gap-2", className)}>
      {logoUrl ? (
        /* eslint-disable-next-line @next/next/no-img-element -- org-uploaded logo from an arbitrary media host, same pattern as app/org/settings/page.tsx */
        <img
          alt={`${name} logo`}
          className={cn("h-8 w-8 shrink-0 rounded-sm object-contain", iconClassName)}
          src={logoUrl}
        />
      ) : (
        <FlameGlyph className={cn("h-8 w-8 shrink-0 text-brand", iconClassName)} />
      )}
      {showName && (
        <span className={cn("text-lg font-bold tracking-tight text-brand", nameClassName)}>
          {name}
        </span>
      )}
    </span>
  );
}
