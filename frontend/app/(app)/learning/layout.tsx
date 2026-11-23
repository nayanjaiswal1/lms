import type { Metadata } from "next";
import { Target } from "lucide-react";

import { RouteTabs } from "@/components/layout/route-tabs";
import { PageHeader } from "@/components/shared/page-header";
import { FEATURES } from "@/lib/features";
import ROUTES from "@/lib/routes";
import { getFeatureConfig } from "@/lib/server/features";

export const metadata: Metadata = { title: "My learning" };

const TABS = [
  { label: "Weak spots", href: ROUTES.LEARNING, exact: true },
  { label: "Improving", href: ROUTES.LEARNING_IMPROVING },
  { label: "Mastered", href: ROUTES.LEARNING_RESOLVED },
];
const KNOWLEDGE_TAB = { label: "Knowledge", href: ROUTES.LEARNING_KNOWLEDGE };

export default async function LearningLayout({ children }: { children: React.ReactNode }) {
  const { orgFeatures } = await getFeatureConfig();
  const tabs = orgFeatures.includes(FEATURES.KNOWLEDGE_MEMORY) ? [...TABS, KNOWLEDGE_TAB] : TABS;
  return (
    <main className="page-container-sm">
      <PageHeader
        description="Your mistakes from paths, lessons and chats with Claude, grouped by kind."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      />
      <RouteTabs tabs={tabs} />
      {children}
    </main>
  );
}
