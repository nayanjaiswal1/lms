import type { Metadata } from "next";
import { headers } from "next/headers";
import { notFound, redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

import { DemoShell } from "@/app/demo/tour/demo-shell";
import { DEMO_LAB_KINDS, DEMO_TABS, type DemoLabKind, type DemoTabId } from "@/app/demo/tour/mock-data";

export const metadata: Metadata = {
  title: "Demo",
  description: "Try MindForge's courses, debug labs, quizzes and problem lists — no account needed.",
};

interface Props {
  params: Promise<{ path?: string[] }>;
  searchParams: Promise<{ tab?: string; course?: string; lab?: string }>;
}

// /demo/tour = dashboard; /demo/tour/<tab>; /demo/tour/courses/<course>; /demo/tour/labs/<kind>
export default async function DemoTourPage({ params, searchParams }: Props) {
  const { path: segments = [] } = await params;
  const legacy = await searchParams;
  // Old `?tab=…&course=…&lab=…` links: the tab and selection are path segments now.
  if (legacy.tab) {
    const rest = legacy.tab === "courses" ? legacy.course : legacy.tab === "labs" ? legacy.lab : undefined;
    redirect(ROUTES.demoTour(legacy.tab, rest));
  }
  const [tab, selection, ...extra] = segments;
  const known = DEMO_TABS.find((t) => t.id === tab)?.id;
  if (extra.length > 0 || (tab && !known) || (selection && tab !== "courses" && tab !== "labs")) notFound();
  if (tab === "dashboard" && !selection) redirect(ROUTES.DEMO_TOUR);
  const activeTab: DemoTabId = known ?? "dashboard";
  const course = tab === "courses" ? selection : undefined;

  const labKind: DemoLabKind = DEMO_LAB_KINDS.find((k) => k.id === (tab === "labs" ? selection : undefined))?.id ?? "debug";

  // proxy.ts puts the per-request CSP on the request; the preview iframe's
  // inline script needs that nonce because srcdoc frames inherit the policy.
  const csp = (await headers()).get("content-security-policy") ?? "";
  const nonce = /'nonce-([^']+)'/.exec(csp)?.[1] ?? "";

  return <DemoShell activeTab={activeTab} courseSlug={course} labKind={labKind} nonce={nonce} />;
}
