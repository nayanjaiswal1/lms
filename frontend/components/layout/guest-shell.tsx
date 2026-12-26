"use client";

import type { ReactNode } from "react";
import { usePathname } from "next/navigation";
import { isCourseLearnRoute } from "@/lib/routes";

export function GuestShell({ children, publicShell }: { children: ReactNode; publicShell: ReactNode }) {
  return isCourseLearnRoute(usePathname()) ? children : publicShell;
}
