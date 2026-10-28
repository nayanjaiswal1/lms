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

// The MindForge mark — not a lucide icon: a lab flask holding liquid and rising
// bubbles (learning by running things). Same shapes as
// public/logo-mark.svg. Keep the two files in sync if the mark ever changes.
function FlameGlyph({ className }: { className?: string }) {
  return (
    <svg aria-hidden className={className} viewBox="0 0 48 48">
      <path d="M3 21C9 21 13 19.500 15 17H43Q45 17 45 19V24Q45 26 43 26H35C32 27 32 31 33 33C34 35 40 35 41 37V41Q41 43 39 43H15Q13 43 13 41V37C14 35 20 35 21 33C22 31 22 27 19 26C13 25.500 8 24 3 21Z" fill="currentColor" stroke="currentColor" strokeWidth="1" strokeLinejoin="round" />
      <path d="M36 1.500C36.800 5 38 6.700 41.500 8C38 9.300 36.800 11 36 14.500C35.200 11 34 9.300 30.500 8C34 6.700 35.200 5 36 1.500Z" fill="currentColor" stroke="currentColor" strokeWidth="1" strokeLinejoin="round" />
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
