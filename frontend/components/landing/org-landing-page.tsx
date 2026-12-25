import type { ReactNode } from "react";

import { LandingMotionConfig } from "@/components/landing/landing-motion";
import { LandingHeroStage } from "@/components/landing/landing-hero-stage";
import { LandingScene } from "@/components/landing/landing-scene";
import { LandingLoop } from "@/components/landing/landing-loop";
import { LandingStats } from "@/components/landing/landing-stats";
import { LandingFeatures } from "@/components/landing/landing-features";
import { LandingPricing } from "@/components/landing/landing-pricing";
import { LandingFaq } from "@/components/landing/landing-faq";
import { LandingCta } from "@/components/landing/landing-cta";
import { SessionMock } from "@/components/landing/landing-mockups";
import { OrgAssessmentMock } from "@/components/landing/org-assessment-mock";
import { OrgMembersMock } from "@/components/landing/org-members-mock";
import { OrgRolesMock } from "@/components/landing/org-roles-mock";
import { BatchChatMock, PublicTestMock } from "@/components/landing/org-product-mocks";
import {
  ORG_STATS,
  ORG_STEPS,
  orgFaqs,
  orgScenes,
  orgTiles,
  type OrgSceneId,
} from "@/components/landing/org-landing-content";
import type { PricingTier } from "@/lib/server/pricing";
import type { PlanOffer } from "@/lib/subscriptions/types";
import ROUTES from "@/lib/routes";

const SCENE_VISUALS: Record<OrgSceneId, ReactNode> = {
  roles: <OrgRolesMock />,
  batches: <BatchChatMock />,
  assessments: <OrgAssessmentMock />,
  mentors: <SessionMock />,
  "public-tests": <PublicTestMock />,
};

interface OrgLandingPageProps {
  tiers: PricingTier[];
  contactHref: string;
  offers: PlanOffer[];
}

export function OrgLandingPage({ tiers, contactHref, offers }: OrgLandingPageProps) {
  const sold = new Set(offers.map((o) => o.tier_id));
  return (
    <LandingMotionConfig>
      <main>
        <LandingHeroStage
          description="Invite your members, give each one a role, and run batches, courses and mentor sessions from one organization account."
          eyebrow="Starter is free for up to 10 members"
          eyebrowHref="#pricing"
          chip="4 roles, scoped to your organization"
          footline="4 roles per organization · Roles and data stay inside your organization"
          heading="Teach it. Track it. Prove it."
          primaryCta={{ label: "Sign in to set up your organization", href: ROUTES.ORG_CREATE }}
          secondaryCta={{ label: "See pricing", href: "#pricing" }}
          stage={<OrgMembersMock />}
        />
        <LandingStats stats={ORG_STATS} />
        <LandingLoop
          body="From first invite to a graded test, every step lives in one organization account."
          eyebrow="How it works"
          steps={ORG_STEPS}
          title="Four steps to a running program."
        />
        {orgScenes(sold).map(({ id, ...scene }, index) => (
          <LandingScene id={id} key={id} reverse={index % 2 === 1} {...scene}>
            {SCENE_VISUALS[id]}
          </LandingScene>
        ))}
        <LandingFeatures
          items={orgTiles(sold)}
          subtitle="The rest of what your members and admins get."
          title="And the rest of the toolkit."
        />
        <LandingPricing
          contactHref={contactHref}
          note="Buying course seats for one cohort instead of the whole organization? Instructors can still price courses per learner, separate from your organization plan."
          offers={offers}
          planHref={ROUTES.ORG_SETTINGS_USAGE}
          subtitle={
            sold.size > 0
              ? "Starter is free for up to 10 members. Paid plans renew until you cancel."
              : "Starter is free for up to 10 members. Growth and Enterprise are not on sale yet, and nothing is charged until they are."
          }
          tiers={tiers}
          title="Free to start."
        />
        <LandingFaq faqs={orgFaqs(sold)} title="Questions, answered." />
        <LandingCta
          description="Starter is free for up to 10 members."
          heading="Set up your organization."
          primaryCta={{ label: "Sign in to set up your organization", href: ROUTES.ORG_CREATE }}
          secondaryCta={{ label: "Learning on your own instead?", href: ROUTES.HOME }}
        />
      </main>
    </LandingMotionConfig>
  );
}
