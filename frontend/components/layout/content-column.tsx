"use client";

import { usePathname } from "next/navigation";
import ROUTES, { isCourseLearnRoute } from "@/lib/routes";

export function ContentColumn({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  // My learning docks its explorer at the left edge (VS Code style): no centred column there.
  if (isCourseLearnRoute(pathname) || pathname === ROUTES.LEARNING || pathname.startsWith(`${ROUTES.LEARNING}/`)) return children;
  return <div className="top-nav-column">{children}</div>;
}
