"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { cameFromThisApp } from "@/hooks/use-back-in-app";
import ROUTES from "@/lib/routes";

const BASE_MARK = "mfBase";

/**
 * Mounted once in the root layout: keeps the browser back button inside the platform.
 * When a visit starts from outside (external link, typed URL) its first history entry
 * is marked; going back onto that entry pushes home instead of letting the next back leave the site.
 */
export function BackGuard() {
  const router = useRouter();

  useEffect(() => {
    // Browser history is an external system; no server or hook equivalent exists.
    if (!cameFromThisApp()) {
      window.history.replaceState({ ...window.history.state, [BASE_MARK]: true }, "");
    }
    const onPopState = (e: PopStateEvent) => {
      if (e.state?.[BASE_MARK]) router.push(ROUTES.HOME);
    };
    window.addEventListener("popstate", onPopState);
    return () => window.removeEventListener("popstate", onPopState);
  }, [router]);

  return null;
}
