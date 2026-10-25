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

// The MindForge mark — not a lucide icon: an anvil (forge) with a spark struck
// off its face (the idea igniting). Same path as
// public/logo-mark.svg. Keep the two files in sync if the mark ever changes.
function FlameGlyph({ className }: { className?: string }) {
  return (
    <svg aria-hidden className={className} fill="currentColor" viewBox="0 0 64 64">
      <path d="M4 32C12 31.500 17 29.500 20 26H56V36H45C45 41 42 43 41 47H50V56H14V47H23C22 43 21 41 21 37C15 37 8 35.500 4 32ZM37 2C38.32 9.15 40.85 11.68 48 13C40.85 14.32 38.32 16.85 37 24C35.68 16.85 33.15 14.32 26 13C33.15 11.68 35.68 9.15 37 2ZM51 4.8C51.504 7.53 52.47 8.496 55.2 9C52.47 9.504 51.504 10.47 51 13.2C50.496 10.47 49.53 9.504 46.8 9C49.53 8.496 50.496 7.53 51 4.8Z" />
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
