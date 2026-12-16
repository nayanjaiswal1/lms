"use client";

import { useEffect } from "react";
import { usePathname, useRouter, useSearchParams } from "next/navigation";

import ROUTES from "@/lib/routes";

const MODALS: Record<string, string> = { revision: ROUTES.REVIEW, overview: ROUTES.LEARNING_OVERVIEW };

// After /learning/revision or /learning/overview redirects here with ?open=…, drop the flag and
// soft-navigate so the modal opens over this page.
export function ReopenModal() {
  const router = useRouter();
  const pathname = usePathname();
  const target = MODALS[useSearchParams().get("open") ?? ""];
  useEffect(() => {
    if (!target) return;
    window.history.replaceState(null, "", pathname);
    router.push(target);
  }, [target, pathname, router]);
  return null;
}
