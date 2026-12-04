import { BookOpen, ClipboardCheck, Dumbbell, FileText, Layers, type LucideIcon, ShieldCheck, Users } from "lucide-react";

const MODULE_ICONS: Record<string, LucideIcon> = {
  courses: BookOpen,
  assessments: ClipboardCheck,
  practice: Dumbbell,
  mentoring: Users,
  content: FileText,
  admin: ShieldCheck,
};

export function getModuleIcon(module: string): LucideIcon {
  return MODULE_ICONS[module] ?? Layers;
}
