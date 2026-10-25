import { BookOpen, FlaskConical, Code2, Rocket, FileText, HelpCircle } from "lucide-react";
import ROUTES from "@/lib/routes";
import type { ItemType, PathItem } from "@/lib/server/paths";

const MODULE_ICON: Record<ItemType, typeof BookOpen> = {
  course: BookOpen,
  lab: FlaskConical,
  dsa_problem: Code2,
  project: Rocket,
  reading: FileText,
  quiz: HelpCircle,
};

/** The icon of a roadmap module's type. */
export function ModuleIcon({ item, className }: { item: PathItem; className?: string }) {
  const Icon = (item.item_type && MODULE_ICON[item.item_type]) || FileText;
  return <Icon aria-hidden className={className} />;
}

/** Where a roadmap module's linked resource lives in the app; null when it has none. */
export function resourceHref(mod: PathItem): string | null {
  if (mod.resource_type === "course" && mod.resource_slug) return ROUTES.course(mod.resource_slug);
  if (mod.resource_type === "lab" && mod.resource_id) return ROUTES.lab(mod.resource_id);
  if (mod.resource_type === "question") return ROUTES.QUESTION_BANK;
  return null;
}
