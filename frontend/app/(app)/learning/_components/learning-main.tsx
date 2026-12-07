"use client";

import { usePathname } from "next/navigation";
import ROUTES from "@/lib/routes";

const WIDE = [ROUTES.LEARNING_SUBJECTS, ROUTES.LEARNING_QUESTIONS, ROUTES.LEARNING_JD];

export function LearningMain({ children }: { children: React.ReactNode }) {
  const path = usePathname();
  const wide = path === ROUTES.LEARNING || WIDE.some((r) => path.startsWith(r));
  return <main className={wide ? "page-container" : "page-container-sm"}>{children}</main>;
}
