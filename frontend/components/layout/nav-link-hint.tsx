"use client";

import { useLinkStatus } from "next/link";
import { motion } from "framer-motion";
import { cn } from "@/lib/utils";

interface Props {
  className?: string;
}

export function NavLinkHint({ className }: Props) {
  const { pending } = useLinkStatus();
  return (
    <motion.span
      aria-hidden
      animate={{ opacity: pending ? [0.3, 1] : 0 }}
      className={cn("inline-block h-1.5 w-1.5 shrink-0 rounded-full bg-current", className)}
      transition={
        pending
          ? { duration: 0.9, repeat: Infinity, repeatType: "reverse", ease: "easeInOut", delay: 0.1 }
          : { duration: 0.15, ease: "easeOut" }
      }
    />
  );
}
