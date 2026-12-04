"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ArrowLeft } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { useBreadcrumbTrail } from "@/lib/use-breadcrumb-trail";
import ROUTES from "@/lib/routes";

/** Back for the top-bar layout: always the parent page of this app (never the browser history, which could leave the site). Hidden on the dashboard. */
export function TopBackButton() {
  const pathname = usePathname();
  const trail = useBreadcrumbTrail(pathname);
  if (pathname === ROUTES.DASHBOARD) return null;

  const parent = trail.length > 1 ? trail[trail.length - 2].href : ROUTES.DASHBOARD;

  return (
    <Button asChild aria-label="Go back" className="h-7 w-7 shrink-0" size="icon" title="Back" variant="ghost">
      <Link href={parent}>
        <ArrowLeft aria-hidden className="h-4 w-4" />
      </Link>
    </Button>
  );
}
