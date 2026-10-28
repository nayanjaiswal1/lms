import { ImageResponse } from "next/og";

import { SITE_DESCRIPTION, SITE_NAME } from "@/lib/site";

// The card shown when any page of the site is shared (WhatsApp, LinkedIn, Facebook, Slack, X). Pages inherit it;
// 1200x630 is the size every one of those scrapers renders without cropping.
export const alt = `${SITE_NAME} — courses, labs and interview practice`;
export const size = { width: 1200, height: 630 };
export const contentType = "image/png";

// Mirrors the light-mode tokens in globals.css (--background, --primary) and public/logo-mark.svg's flask gradient.
const INK = "#231D1A";
const PAPER = "#FAFAF7";
const FLASK_TOP = "#F59E0B";
const FLASK_BOTTOM = "#C2410C";

export default function OpenGraphImage() {
  return new ImageResponse(
    (
      <div style={{ width: "100%", height: "100%", display: "flex", flexDirection: "column", justifyContent: "space-between", padding: 80, background: PAPER, color: INK }}>
        <div style={{ display: "flex", alignItems: "center", gap: 28 }}>
          <svg height="112" viewBox="0 0 48 48" width="112">
            <defs>
              <linearGradient id="liq" x1="0" x2="0" y1="0" y2="1">
                <stop offset="0" stopColor={FLASK_TOP} />
                <stop offset="1" stopColor={FLASK_BOTTOM} />
              </linearGradient>
            </defs>
            <path d="M20 6V17L9 37Q7 42 12 42H36Q41 42 39 37L28 17V6Z" fill="url(#liq)" stroke={INK} strokeLinejoin="round" strokeWidth="2.4" />
            <path d="M16 6H32" stroke={INK} strokeLinecap="round" strokeWidth="2.4" />
          </svg>
          <div style={{ display: "flex", fontSize: 72, fontWeight: 700 }}>{SITE_NAME}</div>
        </div>
        <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>
          <div style={{ display: "flex", fontSize: 76, fontWeight: 700, lineHeight: 1.1 }}>Courses, labs and interview practice in one place</div>
          <div style={{ display: "flex", fontSize: 34, opacity: 0.7 }}>{SITE_DESCRIPTION}</div>
        </div>
        <div style={{ display: "flex", height: 12, borderRadius: 6, background: `linear-gradient(90deg, ${FLASK_TOP}, ${FLASK_BOTTOM})` }} />
      </div>
    ),
    size,
  );
}
