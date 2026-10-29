"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import ROUTES from "@/lib/routes";

// Equal-width tabs so the sliding pill (translateX(i * 100%)) lines up with the active one.
const TAB_WIDTH = { width: "6.5rem" } as const;

const TABS = [
  { label: "Pending", href: ROUTES.PLATFORM_CHANGE_REQUESTS },
  { label: "History", href: ROUTES.PLATFORM_CHANGE_REQUESTS_HISTORY },
];

/** Pending / History switcher; lives in the layout so the pill slides between the two routes. */
export function ChangeRequestTabs() {
  const pathname = usePathname();
  const active = pathname.startsWith(ROUTES.PLATFORM_CHANGE_REQUESTS_HISTORY) ? 1 : 0;
  return (
    <nav aria-label="Change request views" className="segmented mt-6">
      <span aria-hidden className="segmented-pill" style={{ "--i": active, ...TAB_WIDTH } as React.CSSProperties} />
      {TABS.map((t, i) => (
        <Link
          aria-current={i === active ? "page" : undefined}
          className="segmented-item text-sm font-medium"
          href={t.href}
          key={t.href}
          style={TAB_WIDTH}
        >
          {t.label}
        </Link>
      ))}
    </nav>
  );
}
