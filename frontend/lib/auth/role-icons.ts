import {
  BookOpen,
  Crown,
  Eye,
  HeartHandshake,
  LifeBuoy,
  Presentation,
  ShieldCheck,
  UserCog,
  type LucideIcon,
} from "lucide-react";

export const ROLE_ICONS: Record<string, LucideIcon> = {
  org_owner: Crown,
  tenant_admin: ShieldCheck,
  instructor: Presentation,
  mentor: HeartHandshake,
  member: BookOpen,
  viewer: Eye,
  support_agent: LifeBuoy,
};

export function roleIcon(name: string): LucideIcon {
  return ROLE_ICONS[name] ?? UserCog;
}
