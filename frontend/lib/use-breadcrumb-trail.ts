"use client";

import { useAllVisibleNavItems } from "@/lib/nav";

const ID_SEGMENT = /^(\d+|[0-9a-f]{8}-[0-9a-f-]{27}|[0-9a-f]{20,})$/i;

function humanize(segment: string): string {
  if (ID_SEGMENT.test(segment)) return "Details";
  const words = decodeURIComponent(segment).replace(/[-_]+/g, " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
}

// Trail derived from the URL: Home / Segment / … / Current. Labels come from
// the sidebar nav where a segment is a nav destination, else the humanized slug.
export function useBreadcrumbTrail(pathname: string) {
  const items = useAllVisibleNavItems();
  const navLabels = new Map(items.map((i) => [i.href, i.label]));
  const segments = pathname.split("/").filter(Boolean);
  return segments.map((segment, i) => {
    const href = "/" + segments.slice(0, i + 1).join("/");
    return { href, label: navLabels.get(href) ?? humanize(segment), current: i === segments.length - 1 };
  });
}
