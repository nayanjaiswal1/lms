"use client";

import { useEffect } from "react";
import { useRouter, useSearchParams } from "next/navigation";

import ROUTES from "@/lib/routes";

// After /learning/revision redirects here, drop the flag and soft-navigate so the modal opens over this page.
export function ReopenRevision() {
  const router = useRouter();
  const open = useSearchParams().get("open") === "revision";
  useEffect(() => {
    if (!open) return;
    window.history.replaceState(null, "", ROUTES.LEARNING);
    router.push(ROUTES.REVIEW);
  }, [open, router]);
  return null;
}
