import { Briefcase, FlaskConical, Sparkles, Tag, ToggleLeft, UserPlus, type LucideIcon } from "lucide-react";
import ROUTES from "@/lib/routes";

interface PlatformNavItem {
  label: string;
  href:  string;
  icon:  LucideIcon;
  exact?: boolean;
}

interface PlatformNavGroup {
  label: string;
  items: PlatformNavItem[];
}

// Static — every super_admin sees every item. Unlike the tenant sidebar
// (lib/nav.ts), there is no per-item RBAC/feature axis here: the whole
// /platform namespace is gated once at app/platform/layout.tsx.
//
// Highlights (ROUTES.PLATFORM_HIGHLIGHTS) has no row here — it's reached via
// the "Confusing Content" tab on the tenant /highlights page (super_admin
// only), merged with Saved Highlights into one sidebar entry instead of two.
export const PLATFORM_NAV_GROUPS: PlatformNavGroup[] = [
  {
    label: "Platform",
    items: [
      // Jobs + Worker health share one entry; tabs live in app/platform/jobs/layout.tsx.
      { label: "Jobs",          href: ROUTES.PLATFORM_JOBS,         icon: Briefcase },
      { label: "Features",      href: ROUTES.PLATFORM_FEATURES,     icon: ToggleLeft },
      { label: "Pricing",       href: ROUTES.PLATFORM_PRICING,      icon: Tag },
      // Platform labs + Lab economics share one entry; tabs in components/layout/labs-tabs.tsx.
      { label: "Labs",          href: ROUTES.ADMIN_LABS_PLATFORM,   icon: FlaskConical },
      { label: "What's new",    href: ROUTES.PLATFORM_WHATS_NEW,    icon: Sparkles },
      { label: "Access requests", href: ROUTES.PLATFORM_ACCESS_REQUESTS, icon: UserPlus },
    ],
  },
];
