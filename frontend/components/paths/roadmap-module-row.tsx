import Link from "next/link";
import { BookOpen, FlaskConical, Code2, Rocket, FileText, HelpCircle, ExternalLink } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { GuestModuleItem } from "@/components/paths/guest-module-item";
import { RoadmapModuleControls } from "@/components/paths/roadmap-module-controls";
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

export function moduleIcon(mod: PathItem): typeof BookOpen {
  return (mod.item_type && MODULE_ICON[mod.item_type]) || FileText;
}

export function resourceHref(mod: PathItem): string | null {
  if (mod.resource_type === "course" && mod.resource_slug) return ROUTES.course(mod.resource_slug);
  if (mod.resource_type === "lab" && mod.resource_id) return ROUTES.lab(mod.resource_id);
  if (mod.resource_type === "question") return ROUTES.QUESTION_BANK;
  return null;
}

interface RoadmapModuleRowProps {
  mod: PathItem;
  // Anonymous / non-owner view: no progress to track, no account to save it to.
  readOnly?: boolean;
  // Signed-out visitor of a public roadmap: a checkbox whose state lives in their browser (needs <GuestRoadmap>).
  guest?: boolean;
}

export function RoadmapModuleRow({ mod, readOnly, guest }: RoadmapModuleRowProps) {
  const Icon = moduleIcon(mod);
  const href = readOnly ? null : resourceHref(mod);
  const done = mod.status === "done";

  const content = (
    <div className="flex min-w-0 flex-1 flex-col gap-1">
      <div className="flex flex-wrap items-center gap-2">
        <Icon aria-hidden className="h-4 w-4 shrink-0 text-muted-foreground" />
        <span className={done ? "text-sm line-through text-muted-foreground" : "text-sm font-medium"}>{mod.title}</span>
        {mod.estimated_minutes ? <span className="text-xs text-muted-foreground">{mod.estimated_minutes} min</span> : null}
      </div>
      {mod.description && <p className="text-sm text-muted-foreground">{mod.description}</p>}
      {mod.resource_title &&
        (href ? (
          <Link className="ai-badge inline-flex w-fit items-center gap-1 text-xs" href={href}>
            <ExternalLink aria-hidden className="h-3 w-3" />
            {mod.resource_title}
          </Link>
        ) : (
          <Badge className="w-fit" variant="outline">{mod.resource_title}</Badge>
        ))}
    </div>
  );

  if (guest) return <GuestModuleItem item={mod}>{content}</GuestModuleItem>;

  return (
    <li className="flex items-start gap-3 rounded-md border border-border p-3">
      {readOnly ? content : <RoadmapModuleControls item={mod}>{content}</RoadmapModuleControls>}
    </li>
  );
}
