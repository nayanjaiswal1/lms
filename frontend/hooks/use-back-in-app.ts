"use client";

import { useRouter } from "next/navigation";
import ROUTES from "@/lib/routes";

export const cameFromThisApp = () => document.referrer.startsWith(window.location.origin);

export function useBackInApp() {
  const router = useRouter();
  return () => (cameFromThisApp() ? router.back() : router.replace(ROUTES.HOME));
}
