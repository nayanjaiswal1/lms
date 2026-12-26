import {
  LayoutDashboard, Globe, Shield, ScrollText, Cpu, GitBranch, FlaskConical, BadgeCheck, Gauge, Database, Webhook, Wallet, Users, MailPlus,
  type LucideIcon,
} from "lucide-react";
import ROUTES from "@/lib/routes";
import { PERMISSIONS } from "@/lib/auth/permission-codes";
import { isPermitted } from "@/lib/auth/permission-filter";

export interface OrgSettingsNavItem {
  label: string;
  href: string;
  icon: LucideIcon;
  requiredPermission: string;
  exact?: boolean;
}

const { APPROVE } = PERMISSIONS.CONTENT;
const { MANAGE_ORG, MANAGE_SECURITY, MANAGE_MEMBERS, VIEW_AUDIT_LOG } = PERMISSIONS.ADMIN;

const ORG_SETTINGS_NAV: OrgSettingsNavItem[] = [
  { label: "Overview",       href: ROUTES.ORG_SETTINGS,              icon: LayoutDashboard, requiredPermission: MANAGE_ORG, exact: true },
  { label: "Members",        href: ROUTES.USERS,                     icon: Users,           requiredPermission: MANAGE_MEMBERS },
  { label: "Invites",        href: ROUTES.ORG_SETTINGS_INVITES,      icon: MailPlus,        requiredPermission: MANAGE_MEMBERS },
  { label: "Domains",        href: ROUTES.ORG_SETTINGS_DOMAINS,      icon: Globe,           requiredPermission: MANAGE_SECURITY },
  { label: "Authentication", href: ROUTES.ORG_SETTINGS_AUTH,         icon: Shield,          requiredPermission: MANAGE_SECURITY },
  { label: "Integrations",   href: ROUTES.ORG_SETTINGS_INTEGRATIONS, icon: GitBranch,       requiredPermission: MANAGE_SECURITY },
  { label: "Webhooks",       href: ROUTES.ORG_SETTINGS_WEBHOOKS,     icon: Webhook,         requiredPermission: MANAGE_SECURITY },
  { label: "Revenue",        href: ROUTES.ORG_SETTINGS_REVENUE,      icon: Wallet,          requiredPermission: MANAGE_ORG },
  { label: "Data & retention", href: ROUTES.ORG_SETTINGS_DATA,    icon: Database,        requiredPermission: MANAGE_SECURITY },
  { label: "Labs",           href: ROUTES.ORG_SETTINGS_LABS,         icon: FlaskConical,    requiredPermission: MANAGE_ORG },
  { label: "Usage",          href: ROUTES.ORG_SETTINGS_USAGE,       icon: Gauge,           requiredPermission: MANAGE_ORG },
  { label: "Content approval", href: ROUTES.ORG_SETTINGS_CONTENT_APPROVAL, icon: BadgeCheck, requiredPermission: APPROVE },
  { label: "Audit log",      href: ROUTES.ORG_SETTINGS_AUDIT,        icon: ScrollText,      requiredPermission: VIEW_AUDIT_LOG },
  { label: "Jobs",           href: ROUTES.ORG_SETTINGS_JOBS,         icon: Cpu,             requiredPermission: MANAGE_ORG },
];

export const ORG_SETTINGS_ACCESS: readonly string[] = [
  ...new Set(ORG_SETTINGS_NAV.map((i) => i.requiredPermission)),
];

export const visibleOrgSettingsNav = (perms: ReadonlySet<string>): OrgSettingsNavItem[] =>
  ORG_SETTINGS_NAV.filter((i) => isPermitted(i, perms));
