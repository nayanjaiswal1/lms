"use client";

import { usePathname } from "next/navigation";
import ROUTES, { isCourseLearnRoute } from "@/lib/routes";

/** Page content wrapper: in the top-bar layout it becomes a centred, width-bounded column (CSS keyed on the nav preference); full-bleed screens (the course player, the dashboard) are left as they are. */
export function ContentColumn({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname) || pathname === ROUTES.DASHBOARD) return children;
  return <div className="top-nav-column">{children}</div>;
}
