"use client";

import { usePathname, useRouter } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { Button } from "@/components/ui/button";
import ROUTES from "@/lib/routes";

/** Back for the top-bar layout (there is no breadcrumb trail): previous page, or the dashboard when this tab has no history. Hidden on the dashboard. */
export function TopBackButton() {
  const router = useRouter();
  const pathname = usePathname();
  if (pathname === ROUTES.DASHBOARD) return null;

  return (
    <Button
      aria-label="Go back"
      className="h-7 w-7 shrink-0"
      size="icon"
      title="Back"
      variant="ghost"
      onClick={() => (window.history.length > 1 ? router.back() : router.push(ROUTES.DASHBOARD))}
    >
      <ArrowLeft aria-hidden className="h-4 w-4" />
    </Button>
  );
}
