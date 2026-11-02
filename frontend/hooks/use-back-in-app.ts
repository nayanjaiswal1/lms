"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import ROUTES from "@/lib/routes";

const cameFromThisApp = () => document.referrer.startsWith(window.location.origin);

/**
 * Back navigation that never leaves the platform. Returns a `goBack` handler for
 * back buttons; when the visitor arrived from outside the app (external link,
 * typed URL) both `goBack` and the browser back button land on home instead.
 * Use it on any page that can be a visitor's first page (404, shared links).
 */
export function useBackInApp() {
  const router = useRouter();

  useEffect(() => {
    // Browser back is an external subscription; one guard entry keeps it inside the app.
    if (cameFromThisApp()) return;
    window.history.pushState(null, "", window.location.href);
    const toHome = () => router.replace(ROUTES.HOME);
    window.addEventListener("popstate", toHome);
    return () => window.removeEventListener("popstate", toHome);
  }, [router]);

  return () => (cameFromThisApp() ? router.back() : router.replace(ROUTES.HOME));
}
