import { Briefcase, Cpu, CreditCard, Megaphone, Building2, LayoutDashboard, FlaskConical, FlaskRound, GitPullRequest, Mail, ScrollText, Sparkles, Tag, ToggleLeft, UserPlus, Users, type LucideIcon } from "lucide-react";
import ROUTES from "@/lib/routes";
import { isPlatformOwner } from "@/lib/platform";

interface PlatformNavItem {
  label: string;
  href:  string;
  icon:  LucideIcon;
  exact?: boolean;
  /** Hidden from platform staff; only the Platform owner sees it. */
  ownerOnly?: boolean;
  /** Where staff land instead of `href` for an item that is owner-only at `href` but has a staff-visible part. */
  staffHref?: string;
}

interface PlatformNavGroup {
  label: string;
  items: PlatformNavItem[];
}

// Static — the owner sees every item, staff only the non-`ownerOnly` ones.
// Unlike the tenant sidebar (lib/nav.ts), there is no per-item RBAC/feature
// axis here: the /platform namespace is gated at app/platform/layout.tsx and
// each owner-only page repeats its own owner guard.
//
// Highlights (ROUTES.PLATFORM_HIGHLIGHTS) has no row here — it's reached via
// the "Confusing Content" tab on the tenant /highlights page (platform staff
// only), merged with Saved Highlights into one sidebar entry instead of two.
const PLATFORM_NAV_GROUPS: PlatformNavGroup[] = [
  {
    label: "Platform",
    items: [{ label: "Overview", href: ROUTES.PLATFORM_HOME, icon: LayoutDashboard, exact: true }],
  },
  {
    label: "People",
    items: [
      { label: "Users",           href: ROUTES.PLATFORM_USERS,           icon: Users },
      { label: "Access requests", href: ROUTES.PLATFORM_ACCESS_REQUESTS, icon: UserPlus },
      // Delivery log and suppression list: staff answer "did my email arrive?" tickets.
      { label: "Email",           href: ROUTES.PLATFORM_EMAIL,           icon: Mail },
    ],
  },
  {
    label: "Orgs",
    items: [
      // Owner-only: suspend, transfer and delete are owner actions (the API rejects staff).
      { label: "Organizations",   href: ROUTES.PLATFORM_ORGS,            icon: Building2, ownerOnly: true },
      { label: "Change requests", href: ROUTES.PLATFORM_CHANGE_REQUESTS, icon: GitPullRequest },
    ],
  },
  {
    label: "Content",
    items: [
      { label: "What's new", href: ROUTES.PLATFORM_WHATS_NEW, icon: Sparkles },
      // Owner-only: maintenance mode stops every learner's writes (the API rejects staff).
      { label: "Site status", href: ROUTES.PLATFORM_SITE_STATUS, icon: Megaphone, ownerOnly: true },
    ],
  },
  {
    label: "Commerce",
    items: [
      { label: "Pricing", href: ROUTES.PLATFORM_PRICING, icon: Tag },
      // Owner-only: refunds move money and replays re-run webhook side effects (the API rejects staff).
      { label: "Payments", href: ROUTES.PLATFORM_PAYMENTS, icon: CreditCard, ownerOnly: true },
      // Staff read the spend; only the owner sets org budgets (the budget form is hidden for staff, the API rejects them).
      { label: "AI usage", href: ROUTES.PLATFORM_AI_USAGE, icon: Cpu },
    ],
  },
  {
    label: "Labs",
    items: [
      // Platform labs + Lab economics share one entry for the owner (tabs in
      // components/layout/labs-tabs.tsx); staff only get Lab economics.
      { label: "Labs", href: ROUTES.PLATFORM_LABS, icon: FlaskConical, staffHref: ROUTES.PLATFORM_LAB_ECONOMICS },
    ],
  },
  {
    label: "Jobs & ops",
    items: [
      // Jobs + Worker health share one entry; tabs live in app/platform/jobs/layout.tsx.
      { label: "Jobs",      href: ROUTES.PLATFORM_JOBS,      icon: Briefcase, ownerOnly: true },
      // Owner-only: the log records staff actions, so staff do not review their own trail.
      { label: "Audit log", href: ROUTES.PLATFORM_AUDIT_LOG, icon: ScrollText, ownerOnly: true },
    ],
  },
  {
    label: "Features",
    items: [
      { label: "Features",       href: ROUTES.PLATFORM_FEATURES,       icon: ToggleLeft },
      { label: "Feature groups", href: ROUTES.PLATFORM_FEATURE_GROUPS, icon: FlaskRound },
    ],
  },
];

/** The platform groups a user may see: the owner gets everything, staff the non-owner-only items. */
export function platformGroupsFor(user: { platform_role?: string | null }): PlatformNavGroup[] {
  if (isPlatformOwner(user)) return PLATFORM_NAV_GROUPS;
  return PLATFORM_NAV_GROUPS.map((g) => ({
    ...g,
    items: g.items
      .filter((i) => !i.ownerOnly)
      .map((i) => (i.staffHref ? { ...i, href: i.staffHref } : i)),
  })).filter((g) => g.items.length > 0);
}
