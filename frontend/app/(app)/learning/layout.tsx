import type { Metadata } from "next";
import { Target } from "lucide-react";

import { LearningMain } from "./_components/learning-main";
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
const KNOWLEDGE_TABS = [
  { label: "Knowledge", href: ROUTES.LEARNING_KNOWLEDGE },
  { label: "Notebook", href: ROUTES.LEARNING_SUBJECTS },
];

export default async function LearningLayout({ children }: { children: React.ReactNode }) {
  const { orgFeatures, entitlements } = await getFeatureConfig();
  // Same test as requireAccess on the page: org on and the user not opted out.
  const showKnowledge = orgFeatures.includes(FEATURES.KNOWLEDGE_MEMORY) && entitlements.includes(FEATURES.KNOWLEDGE_MEMORY);
  const tabs = showKnowledge ? [...TABS, ...KNOWLEDGE_TABS] : TABS;
  return (
    <LearningMain>
      <PageHeader
        description="Your mistakes from paths, lessons and chats with Claude, grouped by kind."
        icon={<Target aria-hidden className="size-6 text-primary" />}
        title="My learning"
      />
      <RouteTabs tabs={tabs} />
      {children}
    </LearningMain>
  );
}
