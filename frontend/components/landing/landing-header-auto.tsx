"use client";

import { usePathname } from "next/navigation";

import { LandingHeader } from "@/components/landing/landing-header";
import { NAV_LINKS, ORG_NAV_LINKS } from "@/components/landing/landing-content";
import ROUTES from "@/lib/routes";

// Picks the audience and anchor links from the URL so one header instance serves both landing pages.
export function LandingHeaderAuto() {
  const isOrg = usePathname().startsWith(ROUTES.ORG_LANDING);
  return <LandingHeader audience={isOrg ? "org" : "individual"} navLinks={isOrg ? ORG_NAV_LINKS : NAV_LINKS} />;
}
