"use client";

import { useSyncExternalStore, type ReactNode } from "react";
import { MotionConfig } from "framer-motion";

// Wraps the whole app once so every framer-motion usage (nav-link-hint,
// journal cards/timeline, etc.) follows the motion setting without each call
// site opting in. It is framer-motion's equivalent of globals.css's reduced
// motion rules, which only ever applied to CSS animations, not the JS-driven
// `animate` prop. "system" follows the OS; Settings → Appearance can force
// reduced or full motion through <html data-motion>, which this watches live.
type Motion = "system" | "reduced" | "full";

function subscribe(onChange: () => void) {
  const observer = new MutationObserver(onChange);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-motion"] });
  return () => observer.disconnect();
}

const read = (): Motion => {
  const v = document.documentElement.dataset.motion;
  return v === "reduced" || v === "full" ? v : "system";
};

const POLICY = { system: "user", reduced: "always", full: "never" } as const;

export function AppMotionConfig({ children }: { children: ReactNode }) {
  const motion = useSyncExternalStore(subscribe, read, () => "system" as const);
  return <MotionConfig reducedMotion={POLICY[motion]}>{children}</MotionConfig>;
}
