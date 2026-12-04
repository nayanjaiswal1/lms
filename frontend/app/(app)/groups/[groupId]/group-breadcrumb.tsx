"use client";

import { usePathname } from "next/navigation";

import { Breadcrumb, type BreadcrumbItem } from "@/components/shared/breadcrumb";
import ROUTES from "@/lib/routes";

export interface GroupTrailItem {
  id: string;
  name: string;
  levelLabel: string | null;
}

interface Props {
  trail: GroupTrailItem[];
  rootLabel: string;
  testsLabel: string;
}

const SEGMENT_LABELS: Record<string, string> = {
  analytics: "Analytics",
  chat: "Chat",
  courses: "Courses",
  import: "Import",
  progress: "Progress",
  projects: "Projects",
};

export function GroupBreadcrumb({ trail, rootLabel, testsLabel }: Props) {
  const pathname = usePathname();
  const current = trail[trail.length - 1];
  const base = ROUTES.group(current.id);
  const rest = pathname.startsWith(base) ? pathname.slice(base.length).replace(/^\/+/, "") : "";
  const segments = rest ? rest.split("/") : [];

  const isTestDetail = segments[0] === "tests" && segments.length === 2 && segments[1] !== "new";
  if (isTestDetail) return null;

  const items: BreadcrumbItem[] = [
    { label: rootLabel, href: ROUTES.GROUPS },
    ...trail.map((g, i) => ({
      label: g.name,
      href: i === trail.length - 1 && segments.length === 0 ? undefined : ROUTES.group(g.id),
      hint: g.levelLabel ?? undefined,
    })),
  ];

  if (segments[0] === "tests") {
    if (segments.length === 1) {
      items.push({ label: testsLabel });
    } else {
      items.push({ label: testsLabel, href: ROUTES.groupTab(current.id, "tests") });
      items.push({ label: "New" });
    }
  } else if (segments.length > 0) {
    items.push({ label: SEGMENT_LABELS[segments[0]] ?? segments[0] });
  }

  return <Breadcrumb items={items} />;
}
