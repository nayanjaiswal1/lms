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
      <defs><clipPath id="mf-flask"><path d="M18 5.5H30Q31 5.5 31 6.5Q31 7.5 30 7.5H28.6V19.2L40.6 36.6Q43.2 41 38.4 42H9.6Q4.8 41 7.4 36.6L19.4 19.2V7.5H18Q17 7.5 17 6.5Q17 5.5 18 5.5Z" /></clipPath></defs>
      <path d="M18 5.5H30Q31 5.5 31 6.5Q31 7.5 30 7.5H28.6V19.2L40.6 36.6Q43.2 41 38.4 42H9.6Q4.8 41 7.4 36.6L19.4 19.2V7.5H18Q17 7.5 17 6.5Q17 5.5 18 5.5Z" fill="none" stroke="currentColor" strokeWidth="2.6" strokeLinejoin="round" />
      <path clipPath="url(#mf-flask)" d="M0 28.5Q6 25.5 12 28.5T24 28.5T36 28.5T48 28.5V48H0Z" fill="currentColor" />
      <circle cx="24" cy="20.5" r="1.9" fill="currentColor" />
      <circle cx="26.4" cy="14.2" r="1.4" fill="currentColor" />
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
