"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { cameFromThisApp } from "@/hooks/use-back-in-app";
import ROUTES from "@/lib/routes";

const BASE_MARK = "mfBase";

export function BackGuard() {
  const router = useRouter();

  useEffect(() => {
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
