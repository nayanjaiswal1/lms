import type { ReactNode } from "react";

import { LandingMotionConfig } from "@/components/landing/landing-motion";
import { LandingHeroStage } from "@/components/landing/landing-hero-stage";
import { LandingScene } from "@/components/landing/landing-scene";
import { FlashcardMock, InterviewMock, SessionMock } from "@/components/landing/landing-mockups";
import { TerminalMock } from "@/components/landing/landing-terminal-mock";
import { RoadmapMock } from "@/components/landing/landing-roadmap-mock";
import { ConnectorMock } from "@/components/landing/landing-connector-mock";
import { CaptureMock } from "@/components/landing/landing-capture-mock";
import { LandingLoop } from "@/components/landing/landing-loop";
import { LandingCourses } from "@/components/landing/landing-courses";
import { LandingStats } from "@/components/landing/landing-stats";
import { LandingFeatures } from "@/components/landing/landing-features";
import { LandingPricing } from "@/components/landing/landing-pricing";
import { LandingFaq } from "@/components/landing/landing-faq";
import { LandingCta } from "@/components/landing/landing-cta";
import {
  LOOP_STEPS,
  NOTEBOOK_TILES,
  SCENES,
  faqs,
  practiceTiles,
  type SceneId,
} from "@/components/landing/landing-content";
import type { Course } from "@/lib/server/courses";
import type { PricingTier } from "@/lib/server/pricing";
import type { PlanOffer } from "@/lib/subscriptions/types";
import ROUTES from "@/lib/routes";

const SCENE_VISUALS: Record<SceneId, ReactNode> = {
  roadmaps: <RoadmapMock />,
  labs: <TerminalMock animated />,
  flashcards: <FlashcardMock />,
  interviews: <InterviewMock />,
  mentoring: <SessionMock />,
  connector: <ConnectorMock />,
};

interface LandingPageProps {
  courses: Course[];
  currency: string;
  total: number;
  tiers: PricingTier[];
  offers: PlanOffer[];
}

export function LandingPage({ courses, currency, total, tiers, offers }: LandingPageProps) {
  const sold = new Set(offers.map((o) => o.tier_id));
  const stats = [
    { value: total > 0 ? String(total) : "New", unit: "public courses", label: "Open to anyone to browse" },
    { value: "6", unit: "lab types", label: "From terminal to full IDE" },
    { value: "SM-2", unit: "reviews", label: "Spaced repetition for every card" },
    { value: "₹0", unit: "to start", label: "Free plan, no time limit" },
  ];

  return (
    <LandingMotionConfig>
        <main>
          <LandingHeroStage
            description="Courses with real labs in your browser, coding problems, and flashcards that come back on schedule. One account, from first lesson to interview day."
            eyebrow="Free plan is live. No card needed."
            eyebrowHref="#pricing"
            chip="Lab passed · 16 of 16 checks"
            footline={`${total > 0 ? `${total} public courses` : "New courses every week"} · Free plan, no time limit`}
            heading="Learn it. Build it. Keep it."
            primaryCta={{ label: "Start free", href: ROUTES.REGISTER }}
            secondaryCta={{ label: "Browse courses", href: ROUTES.COURSES }}
            stage={<TerminalMock />}
          />
          <LandingStats stats={stats} />
          <LandingLoop
            body="Every course follows the same loop, and every step saves into the same account."
            eyebrow="How it works"
            steps={LOOP_STEPS}
            title="One loop. Four steps."
          />
          <LandingCourses courses={courses} currency={currency} />
          {SCENES.map(({ id, ...scene }, index) => (
            <LandingScene id={id} key={id} reverse={index % 2 === 1} {...scene}>
              {SCENE_VISUALS[id]}
            </LandingScene>
          ))}
          <LandingFeatures
            id="practice"
            items={practiceTiles(sold)}
            subtitle="The tools you would otherwise piece together from five tabs, signed in once."
            title="Practice like the real thing."
          />
          <LandingFeatures
            id="notebook"
            items={NOTEBOOK_TILES}
            subtitle="What you capture stays next to the course it came from, and the useful parts come back for revision."
            title="Notes that study with you."
            visual={<CaptureMock />}
          />
          <LandingPricing
            note="Buying a single course? Its price is set by the instructor, shown on the course page, and paid once. Course prices are separate from these plans."
            offers={offers}
            planHref={ROUTES.BILLING}
            subtitle={
              sold.size > 0
                ? "The Free plan is live and has no time limit. Paid plans renew until you cancel."
                : "The Free plan is live and has no time limit. Plus and Pro are not on sale yet, and nothing is charged until they are."
            }
            tiers={tiers}
            title={sold.size > 0 ? "Start free. Upgrade when you need more." : "Free today. More later."}
          />
          <LandingFaq faqs={faqs(sold)} title="Questions, answered." />
          <LandingCta
            description="Free plan. No card. No time limit."
            heading="Start with one course."
            primaryCta={{ label: "Start free", href: ROUTES.REGISTER }}
            secondaryCta={{ label: "Training a team?", href: ROUTES.ORG_LANDING }}
          />
        </main>
    </LandingMotionConfig>
  );
}
