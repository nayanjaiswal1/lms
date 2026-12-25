import { Briefcase, Cpu, CreditCard, Megaphone, Building2, LayoutDashboard, FlaskConical, FlaskRound, GitPullRequest, Mail, ScrollText, Sparkles, Tag, ToggleLeft, UserPlus, Users, type LucideIcon } from "lucide-react";
import ROUTES from "@/lib/routes";
import { isPlatformOwner } from "@/lib/platform";

interface PlatformNavItem {
  label: string;
  href:  string;
  icon:  LucideIcon;
  exact?: boolean;
  ownerOnly?: boolean;
  staffHref?: string;
}

interface PlatformNavGroup {
  label: string;
  items: PlatformNavItem[];
}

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
      { label: "Email",           href: ROUTES.PLATFORM_EMAIL,           icon: Mail },
    ],
  },
  {
    label: "Orgs",
    items: [
      { label: "Organizations",   href: ROUTES.PLATFORM_ORGS,            icon: Building2, ownerOnly: true },
      { label: "Change requests", href: ROUTES.PLATFORM_CHANGE_REQUESTS, icon: GitPullRequest },
    ],
  },
  {
    label: "Content",
    items: [
      { label: "What's new", href: ROUTES.PLATFORM_WHATS_NEW, icon: Sparkles },
      { label: "Site status", href: ROUTES.PLATFORM_SITE_STATUS, icon: Megaphone, ownerOnly: true },
    ],
  },
  {
    label: "Commerce",
    items: [
      { label: "Pricing", href: ROUTES.PLATFORM_PRICING, icon: Tag },
      { label: "Payments", href: ROUTES.PLATFORM_PAYMENTS, icon: CreditCard, ownerOnly: true },
      { label: "AI usage", href: ROUTES.PLATFORM_AI_USAGE, icon: Cpu },
    ],
  },
  {
    label: "Labs",
    items: [
      { label: "Labs", href: ROUTES.PLATFORM_LABS, icon: FlaskConical, staffHref: ROUTES.PLATFORM_LAB_ECONOMICS },
    ],
  },
  {
    label: "Jobs & ops",
    items: [
      { label: "Jobs",      href: ROUTES.PLATFORM_JOBS,      icon: Briefcase, ownerOnly: true },
      { label: "Audit log", href: ROUTES.PLATFORM_AUDIT_LOG, icon: ScrollText, ownerOnly: true },
    ],
  },
  {
    label: "Features",
    items: [
      { label: "Features",       href: ROUTES.PLATFORM_FEATURES,       icon: ToggleLeft },
      { label: "Experiments", href: ROUTES.PLATFORM_EXPERIMENTS, icon: FlaskConical, ownerOnly: true },
      { label: "Feature groups", href: ROUTES.PLATFORM_FEATURE_GROUPS, icon: FlaskRound },
    ],
  },
];

export function platformGroupsFor(user: { platform_role?: string | null }): PlatformNavGroup[] {
  if (isPlatformOwner(user)) return PLATFORM_NAV_GROUPS;
  return PLATFORM_NAV_GROUPS.map((g) => ({
    ...g,
    items: g.items
      .filter((i) => !i.ownerOnly)
      .map((i) => (i.staffHref ? { ...i, href: i.staffHref } : i)),
  })).filter((g) => g.items.length > 0);
}
