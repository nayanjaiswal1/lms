import { ChevronDown, ChevronUp, Maximize, Minimize } from "lucide-react";
import { PracticeIconButton } from "@/components/courses/practice-icon-button";

interface PracticeEditorWindowProps {
  maximized: boolean;
  collapsed: boolean;
  collapsible: boolean;
  onToggleMaximized: () => void;
  onToggleCollapsed: () => void;
}

export function PracticeEditorWindow({ maximized, collapsed, collapsible, onToggleMaximized, onToggleCollapsed }: PracticeEditorWindowProps) {
  return (
    <div className="ml-auto flex items-center gap-0.5">
      <PracticeIconButton icon={maximized ? Minimize : Maximize} label={maximized ? "Restore panels" : "Maximize editor"} onClick={onToggleMaximized} />
      {collapsible && <PracticeIconButton icon={collapsed ? ChevronDown : ChevronUp} label={collapsed ? "Expand editor" : "Collapse editor"} onClick={onToggleCollapsed} />}
    </div>
  );
}
