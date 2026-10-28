"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";
import { ClipboardCheck, MessageSquare } from "lucide-react";

import ROUTES from "@/lib/routes";

const TABS = [
  { key: "practice", label: "Practice", href: ROUTES.INTERVIEW_PREP, icon: ClipboardCheck },
  { key: "experiences", label: "Experiences", href: ROUTES.INTERVIEW_EXP, icon: MessageSquare },
] as const;

const ITEM_WIDTH = "8rem";

interface InterviewTabsProps {
  /** Tabs the learner may open; with fewer than two there is nothing to switch. */
  allowed: ReadonlyArray<(typeof TABS)[number]["key"]>;
}

// One Interview hub over two routes: mock-interview plans and shared experiences.
export function InterviewTabs({ allowed }: InterviewTabsProps) {
  const pathname = usePathname();
  const tabs = TABS.filter((t) => allowed.includes(t.key));
  if (tabs.length < 2) return null;
  const active = pathname.startsWith(ROUTES.INTERVIEW_EXP) ? "experiences" : "practice";

  return (
    <nav aria-label="Interview" className="segmented mb-6">
      <span
        aria-hidden
        className="segmented-pill"
        style={{ "--i": tabs.findIndex((t) => t.key === active), width: ITEM_WIDTH } as React.CSSProperties}
      />
      {tabs.map(({ key, label, href, icon: Icon }) => (
        <Link
          aria-current={key === active ? "page" : undefined}
          className="segmented-item inline-flex items-center justify-center gap-1.5 text-sm font-medium"
          href={href}
          key={key}
          style={{ width: ITEM_WIDTH }}
        >
          <Icon aria-hidden className="h-4 w-4" />
          {label}
        </Link>
      ))}
    </nav>
  );
}
