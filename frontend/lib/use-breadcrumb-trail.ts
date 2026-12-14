"use client";

import { ALL_NAV_ITEMS, useAllVisibleNavItems } from "@/lib/nav";
import { hasOwnPage, humanizeSegment } from "@/lib/breadcrumb-labels";

const NAV_HREFS = new Set(Object.values(ALL_NAV_ITEMS).map((i) => i.href));

export function useBreadcrumbTrail(pathname: string) {
  const items = useAllVisibleNavItems();
  const navLabels = new Map(items.map((i) => [i.href, i.label]));
  const segments = pathname.split("/").filter(Boolean);
  return segments
    .map((segment, i) => {
      const href = "/" + segments.slice(0, i + 1).join("/");
      return { href, label: navLabels.get(href) ?? humanizeSegment(segment), current: i === segments.length - 1 };
    })
    .filter((crumb) => crumb.current || (hasOwnPage(crumb.href) && (navLabels.has(crumb.href) || !NAV_HREFS.has(crumb.href))));
}
