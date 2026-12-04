"use client";

import { useSyncExternalStore, type ReactNode } from "react";
import { MotionConfig } from "framer-motion";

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
