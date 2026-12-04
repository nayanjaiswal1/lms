"use client";

import { usePathname } from "next/navigation";
import { isCourseLearnRoute } from "@/lib/routes";

export function ContentColumn({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  if (isCourseLearnRoute(pathname)) return children;
  return <div className="top-nav-column">{children}</div>;
}
