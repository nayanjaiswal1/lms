import type { ReactNode } from "react";

import { Float } from "@/components/landing/landing-motion";

// Hand-drawn decorative SVG art for the landing page. Everything is aria-hidden,
// coloured only through theme tokens (stroke-/fill- utilities), so light and dark
// both follow the CSS variables.

const SVG_BASE = { "aria-hidden": true, fill: "none", focusable: false } as const;
const LINE = "stroke-foreground/40";

function DebugArt() {
  return (
    <svg {...SVG_BASE} className="h-full w-full" viewBox="0 0 240 112">
      <rect className={`fill-card ${LINE}`} height="76" rx="8" strokeWidth="2" width="150" x="16" y="18" />
      <path className={LINE} d="M16 36h150" strokeWidth="2" />
      <circle className="fill-primary" cx="28" cy="27" r="3" />
      <circle className="fill-ai" cx="40" cy="27" r="3" />
      <path className="stroke-ai" d="M28 50l8 6-8 6" strokeLinecap="round" strokeLinejoin="round" strokeWidth="3" />
      <path className="stroke-muted-foreground" d="M46 62h44M28 76h70M104 76h30" strokeLinecap="round" strokeWidth="3" />
      <ellipse className="fill-primary/25 stroke-primary" cx="190" cy="66" rx="20" ry="26" strokeWidth="3" />
      <circle className="fill-primary stroke-primary" cx="190" cy="36" r="9" strokeWidth="3" />
      <path className="stroke-primary" d="M190 42v48M170 56l-14-8M170 68h-16M170 80l-14 8M210 56l14-8M210 68h16M210 80l14 8M184 28l-6-10M196 28l6-10" strokeLinecap="round" strokeWidth="3" />
    </svg>
  );
}

function BlocksArt() {
  return (
    <svg {...SVG_BASE} className="h-full w-full" viewBox="0 0 240 112">
      <rect className="fill-primary/25 stroke-primary" height="26" rx="6" strokeWidth="3" width="120" x="60" y="76" />
      <rect className="fill-ai/25 stroke-ai" height="26" rx="6" strokeWidth="3" width="96" x="72" y="46" />
      <rect className="fill-card stroke-foreground/60" height="26" rx="6" strokeWidth="3" width="72" x="84" y="16" />
      <path className="stroke-muted-foreground" d="M96 29h24M84 59h12M72 89h14" strokeLinecap="round" strokeWidth="3" />
      <path className={LINE} d="M36 22v76M26 88l10 10 10-10" strokeDasharray="4 6" strokeLinecap="round" strokeLinejoin="round" strokeWidth="2" />
      <circle className="fill-primary" cx="206" cy="30" r="6" />
      <circle className="stroke-ai" cx="206" cy="30" r="14" strokeWidth="2" />
    </svg>
  );
}

function RoadmapArt() {
  return (
    <svg {...SVG_BASE} className="h-full w-full" viewBox="0 0 240 112">
      <rect className={`fill-card ${LINE}`} height="84" rx="8" strokeWidth="2" width="110" x="16" y="14" />
      <path className="fill-primary/25" d="M16 22a8 8 0 0 1 8-8h94a8 8 0 0 1 8 8v12H16z" />
      <path className="fill-muted-foreground/50" d="M32 48h10v8H32zM52 48h10v8H52zM72 48h10v8H72zM92 48h10v8H92zM32 66h10v8H32zM52 66h10v8H52zM72 66h10v8H72zM92 66h10v8H92z" />
      <path className="stroke-primary" d="M140 90c24 0 20-30 44-30s16-34 40-34" strokeDasharray="3 7" strokeLinecap="round" strokeWidth="3" />
      <circle className="fill-card stroke-primary" cx="140" cy="90" r="7" strokeWidth="3" />
      <circle className="fill-ai/25 stroke-ai" cx="184" cy="60" r="7" strokeWidth="3" />
      <path className="stroke-primary" d="M224 26v-16M224 10l14 5-14 5" strokeLinecap="round" strokeLinejoin="round" strokeWidth="3" />
    </svg>
  );
}

function CodeArt() {
  return (
    <svg {...SVG_BASE} className="h-full w-full" viewBox="0 0 240 112">
      <path className="stroke-primary" d="M84 34l-30 22 30 22" strokeLinecap="round" strokeLinejoin="round" strokeWidth="6" />
      <path className="stroke-ai" d="M156 34l30 22-30 22" strokeLinecap="round" strokeLinejoin="round" strokeWidth="6" />
      <path className="stroke-foreground/60" d="M130 24l-20 64" strokeLinecap="round" strokeWidth="6" />
      <circle className="fill-primary/25" cx="30" cy="22" r="8" />
      <circle className="stroke-ai" cx="212" cy="90" r="10" strokeWidth="3" />
      <path className="stroke-muted-foreground" d="M204 20h20M214 10v20" strokeLinecap="round" strokeWidth="3" />
    </svg>
  );
}

const COURSE_ARTS = [
  { match: /debug|bug|fix|error/i, Art: DebugArt },
  { match: /playbook|engineer|architect|system|design/i, Art: BlocksArt },
  { match: /interview|bootcamp|roadmap|prep/i, Art: RoadmapArt },
] as const;

const FALLBACK_ARTS = [DebugArt, BlocksArt, RoadmapArt, CodeArt] as const;

// Stable per course: keyword match on the slug/title first, else a hash of the slug
// so every course keeps the same art between renders.
export function CourseArt({ slug, title }: { slug: string; title: string }) {
  const keyed = COURSE_ARTS.find(({ match }) => match.test(slug) || match.test(title));
  const hash = Array.from({ length: slug.length }, (_, i) => slug.charCodeAt(i)).reduce((sum, code) => sum + code, 0);
  const Art = keyed ? keyed.Art : FALLBACK_ARTS[hash % FALLBACK_ARTS.length];
  return <Art />;
}

function Shape({ className, children }: { className: string; children: ReactNode }) {
  return (
    <svg {...SVG_BASE} className={className} viewBox="0 0 48 48">
      {children}
    </svg>
  );
}

const RING = <circle className="stroke-primary/50" cx="24" cy="24" r="16" strokeWidth="4" />;
const PLUS = <path className="stroke-ai/60" d="M24 8v32M8 24h32" strokeLinecap="round" strokeWidth="4" />;
const DOT = <circle className="fill-primary/30" cx="24" cy="24" r="14" />;
const TRIANGLE = <path className="stroke-foreground/30" d="M24 8l17 30H7z" strokeLinejoin="round" strokeWidth="4" />;

// Corner shapes for a relative, overflow-hidden section. Two shapes drift via the
// shared Float (motion is switched off by LandingMotionConfig under reduced motion).
export function ArtShapes() {
  return (
    <div aria-hidden className="pointer-events-none absolute inset-0 hidden sm:block">
      <Float className="absolute left-6 top-8" delay={0.4}>
        <Shape className="h-12 w-12">{RING}</Shape>
      </Float>
      <Shape className="absolute right-10 top-16 h-10 w-10">{PLUS}</Shape>
      <Shape className="absolute bottom-10 left-16 h-9 w-9">{TRIANGLE}</Shape>
      <Float className="absolute bottom-8 right-8" delay={1.2}>
        <Shape className="h-14 w-14">{DOT}</Shape>
      </Float>
    </div>
  );
}

// Dotted path with three nodes, sits under a section heading.
export function ArtStrip() {
  return (
    <svg {...SVG_BASE} className="mx-auto mt-6 h-8 w-full max-w-xs" viewBox="0 0 240 32">
      <path className="stroke-foreground/30" d="M12 16h216" strokeDasharray="2 8" strokeLinecap="round" strokeWidth="3" />
      <circle className="fill-card stroke-primary" cx="40" cy="16" r="9" strokeWidth="3" />
      <circle className="fill-primary" cx="120" cy="16" r="9" />
      <circle className="fill-card stroke-ai" cx="200" cy="16" r="9" strokeWidth="3" />
    </svg>
  );
}
