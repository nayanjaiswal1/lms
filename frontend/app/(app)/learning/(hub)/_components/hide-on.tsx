"use client";

import { usePathname } from "next/navigation";

/** Renders children everywhere except on `path`, whose page draws its own toolbar. */
export function HideOn({ path, children }: { path: string; children: React.ReactNode }) {
  return usePathname() === path ? null : children;
}
