"use client";

import { useId } from "react";
import Link from "next/link";
import { MotionConfig, motion } from "framer-motion";
import { Building2, User } from "lucide-react";

import { cn } from "@/lib/utils";
import ROUTES from "@/lib/routes";

const AUDIENCE_TABS = [
  { id: "individual", label: "For individuals", href: ROUTES.HOME, Icon: User },
  { id: "org", label: "For organizations", href: ROUTES.ORG_LANDING, Icon: Building2 },
] as const;

interface LandingAudienceTabsProps {
  audience: "individual" | "org";
  className?: string;
}

/**
 * Individual/org segmented control. One markup for the desktop header slot and the
 * phone row under the header, so both look the same. Tabs are equal-width and
 * min-h-11 on phones (44px tap target); compact from md up.
 *
 * The header lives in the shared (landing) layout and stays mounted when you switch
 * pages, so the active pill (a shared layoutId) slides from one tab to the other.
 * Each instance gets its own layoutId, otherwise the hidden desktop copy and the
 * phone copy would fight over one pill. The header sits outside the page's motion
 * config, so this component carries its own MotionConfig: with prefers-reduced-motion
 * the pill jumps instead of sliding.
 */
export function LandingAudienceTabs({ audience, className }: LandingAudienceTabsProps) {
  const pillId = useId();
  return (
    <MotionConfig reducedMotion="user">
    <nav
      aria-label="Audience"
      className={cn("isolate grid grid-cols-2 gap-1 rounded-full border border-border bg-muted p-1", className)}
    >
      {AUDIENCE_TABS.map((tab) => {
        const active = audience === tab.id;
        return (
          <Link
            aria-current={active ? "page" : undefined}
            className={cn(
              "relative flex min-h-11 items-center justify-center gap-2 whitespace-nowrap rounded-full px-4 text-sm font-medium transition-colors duration-normal ease-smooth md:min-h-0 md:py-1.5",
              active ? "text-background" : "text-muted-foreground hover:text-foreground",
            )}
            href={tab.href}
            key={tab.id}
          >
            {active && (
              <motion.span
                aria-hidden
                className="absolute inset-0 -z-10 rounded-full bg-foreground"
                layoutId={pillId}
                transition={{ duration: 0.3, ease: [0.16, 1, 0.3, 1] }}
              />
            )}
            <tab.Icon aria-hidden className="size-4 shrink-0 max-sm:size-5" />
            <span className="sr-only sm:not-sr-only">{tab.label}</span>
          </Link>
        );
      })}
    </nav>
    </MotionConfig>
  );
}
