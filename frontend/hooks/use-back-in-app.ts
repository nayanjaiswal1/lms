"use client";

import { useRouter } from "next/navigation";
import ROUTES from "@/lib/routes";

export const cameFromThisApp = () => document.referrer.startsWith(window.location.origin);

/** Handler for a "Go back" button that never leaves the platform: previous page if the visitor came from the app, home otherwise. */
export function useBackInApp() {
  const router = useRouter();
  return () => (cameFromThisApp() ? router.back() : router.replace(ROUTES.HOME));
}
