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
}

export default async function DemoTourPage({ params }: Props) {
  const { path: segments = [] } = await params;
  const [tab, selection, ...extra] = segments;
  const known = DEMO_TABS.find((t) => t.id === tab)?.id;
  if (extra.length > 0 || (tab && !known) || (selection && tab !== "courses" && tab !== "labs")) notFound();
  if (tab === "dashboard" && !selection) redirect(ROUTES.DEMO_TOUR);
  const activeTab: DemoTabId = known ?? "dashboard";
  const course = tab === "courses" ? selection : undefined;

  const labKind: DemoLabKind = DEMO_LAB_KINDS.find((k) => k.id === (tab === "labs" ? selection : undefined))?.id ?? "debug";

  const csp = (await headers()).get("content-security-policy") ?? "";
  const nonce = /'nonce-([^']+)'/.exec(csp)?.[1] ?? "";

  return <DemoShell activeTab={activeTab} courseSlug={course} labKind={labKind} nonce={nonce} />;
}
