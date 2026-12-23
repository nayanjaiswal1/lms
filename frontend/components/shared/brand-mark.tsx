"use client";

import { useId } from "react";

import { cn } from "@/lib/utils";
import { useBranding } from "@/lib/branding-context";

interface BrandMarkProps {
  className?: string;
  showName?: boolean;
  nameClassName?: string;
  iconClassName?: string;
}

const GLASS_TILT = "translate(21 25) rotate(-15) scale(0.88) translate(-24 -24)";
const GLASS_BODY = "M20 6V17L9 37Q7 42 12 42H36Q41 42 39 37L28 17V6";
const LANGUAGE_BADGES = [
  [20.5, 3.6, 6.2, -10, "#F7DF1E", "#231D1A", "JS"],
  [29.8, 6.8, 5.6, 12, "#3776AB", "#FFD43B", "PY"],
  [11.8, 5.2, 4.6, -16, "#00ADD8", "#fff", "GO"],
  [36.6, 13.6, 4.6, 18, "#CE422B", "#fff", "RS"],
] as const;
const LANGUAGE_BADGES_IMAGE = `data:image/svg+xml,${encodeURIComponent(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 48 48">${LANGUAGE_BADGES.map(
    ([x, y, size, rotate, bg, fg, label]) =>
      `<g transform="translate(${x} ${y}) rotate(${rotate})"><rect fill="${bg}" height="${size}" rx="${size * 0.24}" width="${size}" x="${-size / 2}" y="${-size / 2}"/><text fill="${fg}" font-family="Arial, Helvetica, sans-serif" font-size="${size * 0.48}" font-weight="800" text-anchor="middle" y="${size * 0.17}">${label}</text></g>`,
  ).join("")}</svg>`,
)}`;

function FlameGlyph({ className }: { className?: string }) {
  const id = useId();
  return (
    <svg aria-hidden className={className} fill="none" viewBox="0 0 48 48">
      <defs>
        <linearGradient id={`${id}liquid`} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0" stopColor="#F59E0B" />
          <stop offset="1" stopColor="#C2410C" />
        </linearGradient>
        <clipPath id={`${id}glass`}>
          <path d={`${GLASS_BODY}Z`} transform={GLASS_TILT} />
        </clipPath>
      </defs>
      <rect clipPath={`url(#${id}glass)`} fill={`url(#${id}liquid)`} height="19" width="48" y="29" />
      <path
        d={`M16 6H32M${GLASS_BODY.slice(1)}`}
        stroke="currentColor"
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeWidth="2.4"
        transform={GLASS_TILT}
      />
      <path
        d="M19.5 31L23 34L19.5 37M25.5 36.5H30"
        stroke="#fff"
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeWidth="2.4"
      />
      <image height="48" href={LANGUAGE_BADGES_IMAGE} width="48" />
    </svg>
  );
}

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
