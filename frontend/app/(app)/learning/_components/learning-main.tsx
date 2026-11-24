"use client";

import { usePathname } from "next/navigation";
import ROUTES from "@/lib/routes";

/** The notebook needs room for its sidebar and rail; the other tabs stay narrow. */
export function LearningMain({ children }: { children: React.ReactNode }) {
  const wide = usePathname().startsWith(ROUTES.LEARNING_SUBJECTS);
  return <main className={wide ? "page-container" : "page-container-sm"}>{children}</main>;
}
