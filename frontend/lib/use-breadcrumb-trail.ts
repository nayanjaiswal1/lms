"use client";

import { useState, useSyncExternalStore } from "react";

import { ALL_NAV_ITEMS, useAllVisibleNavItems } from "@/lib/nav";
import { useBranding } from "@/lib/branding-context";
import { hasOwnPage, humanizeSegment, pageTitleLabel } from "@/lib/breadcrumb-labels";

const NAV_HREFS = new Set(Object.values(ALL_NAV_ITEMS).map((i) => i.href));

function subscribeTitle(onChange: () => void) {
  const observer = new MutationObserver(onChange);
  observer.observe(document.head, { childList: true, subtree: true, characterData: true });
  return () => observer.disconnect();
}

function usePageName(pathname: string): string | null {
  const { name } = useBranding();
  const title = useSyncExternalStore(subscribeTitle, () => document.title, () => "");
  const [nav, setNav] = useState({ pathname, staleTitle: "" });
  if (nav.pathname !== pathname) setNav({ pathname, staleTitle: title });
  return title && title !== nav.staleTitle ? pageTitleLabel(title, name) : null;
}

export function useBreadcrumbTrail(pathname: string) {
  const items = useAllVisibleNavItems();
  const pageName = usePageName(pathname);
  const navLabels = new Map(items.map((i) => [i.href, i.label]));
  const segments = pathname.split("/").filter(Boolean);
  return segments
    .map((segment, i) => {
      const href = "/" + segments.slice(0, i + 1).join("/");
      const current = i === segments.length - 1;
      return { href, label: navLabels.get(href) ?? (current ? pageName : null) ?? humanizeSegment(segment), current };
    })
    .filter((crumb) => crumb.current || (hasOwnPage(crumb.href) && (navLabels.has(crumb.href) || !NAV_HREFS.has(crumb.href))));
}
