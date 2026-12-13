import { PlayCircle, FileText, ClipboardCheck, Terminal, Boxes, Code2, type LucideIcon } from "lucide-react";

export const MODULE_TYPE_ICON: Record<string, LucideIcon> = {
  video: PlayCircle,
  pdf: FileText,
  notes: FileText,
  assessment: ClipboardCheck,
  lab: Terminal,
  system_design: Boxes,
  coding: Code2,
};

export const MODULE_TYPE_LABEL: Record<string, string> = {
  video: "Video",
  pdf: "PDF",
  notes: "Reading",
  assessment: "Assessment",
  lab: "Lab",
  system_design: "System Design",
  coding: "Coding Practice",
};

export const ANON_READABLE_TYPES = new Set(["notes", "system_design"]);

export function moduleKind(type: string, hasLab: boolean): string {
  return hasLab && type === "notes" ? "lab" : type;
}

export function moduleKindLabel(type: string, hasLab: boolean): string {
  const kind = moduleKind(type, hasLab);
  return MODULE_TYPE_LABEL[kind] ?? kind;
}
