"use client";

import { openTab } from "@/lib/learning/editor-tabs";

export function OpenTab({ href, title }: { href: string; title: string }) {
  return (
    <span
      hidden
      ref={(el) => {
        if (el) openTab({ href, title });
      }}
    />
  );
}
