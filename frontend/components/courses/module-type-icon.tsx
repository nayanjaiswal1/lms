import { FileText } from "lucide-react";
import { MODULE_TYPE_ICON } from "@/lib/courses/module-types";

interface ModuleTypeIconProps {
  type: string;
  hasLab?: boolean;
  className?: string;
}

export function ModuleTypeIcon({ type, hasLab = false, className }: ModuleTypeIconProps) {
  if (hasLab && type !== "lab") {
    return (
      <svg
        aria-hidden
        className={className}
        fill="none"
        stroke="currentColor"
        strokeLinecap="round"
        strokeLinejoin="round"
        strokeWidth={2}
        viewBox="0 0 24 24"
      >
        <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z" />
        <path d="M14 2v6h6" />
        <path d="m8 12.5 3 2.5-3 2.5" />
        <path d="M13 17.5h3" />
      </svg>
    );
  }
  const Icon = MODULE_TYPE_ICON[type] ?? FileText;
  return <Icon aria-hidden className={className} />;
}
