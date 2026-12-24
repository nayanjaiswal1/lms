"use client";

import { usePathname } from "next/navigation";
import { closeTab } from "@/lib/learning/editor-tabs";

export function CloseMissingTab() {
  const path = usePathname();
  return (
    <span
      hidden
      ref={(el) => {
        if (el) closeTab(path);
      }}
    />
  );
}
