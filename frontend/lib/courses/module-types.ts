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

// Module types an anonymous visitor can read on a public course (docs/anonymous.md); the rest need an account.
export const ANON_READABLE_TYPES = new Set(["notes", "system_design"]);
