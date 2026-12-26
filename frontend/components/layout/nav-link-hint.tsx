"use client";

import { useLinkStatus } from "next/link";
import { cn } from "@/lib/utils";

interface Props {
  className?: string;
}

export function NavLinkHint({ className }: Props) {
  const { pending } = useLinkStatus();
  if (!pending) return null;
  return <span aria-hidden className={cn("inline-block h-1.5 w-1.5 shrink-0 animate-pulse rounded-full bg-current", className)} />;
}
