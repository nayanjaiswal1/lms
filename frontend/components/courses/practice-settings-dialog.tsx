"use client";

import { useState } from "react";
import { Code2, Keyboard, LayoutPanelLeft, Timer, type LucideIcon } from "lucide-react";
import { Button } from "@nayanjaiswal1/kit/ui/button";
import { Dialog, DialogContent, DialogTitle } from "@nayanjaiswal1/kit/ui/dialog";
import { PracticeEditorSettings } from "@/components/courses/practice-editor-settings";
import { PracticeLayoutSettings } from "@/components/courses/practice-layout-settings";
import { PracticeShortcutSettings } from "@/components/courses/practice-shortcut-settings";
import { PracticeTimerSettings } from "@/components/courses/practice-timer-settings";
import { cn } from "@/lib/utils";
import type { PracticeSettings } from "@/lib/courses/practice-settings";

export interface PracticeSettingsSectionProps {
  settings: PracticeSettings;
  onChange: (changes: Partial<PracticeSettings>) => void;
}

interface PracticeSettingsDialogProps extends PracticeSettingsSectionProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onResetLayout: () => void;
}

type Section = "layout" | "editor" | "shortcuts" | "timer";

const SECTIONS: readonly { value: Section; label: string; icon: LucideIcon }[] = [
  { value: "layout", label: "Dynamic Layout", icon: LayoutPanelLeft },
  { value: "editor", label: "Code Editor", icon: Code2 },
  { value: "shortcuts", label: "Shortcuts", icon: Keyboard },
  { value: "timer", label: "Timer", icon: Timer },
];

export function PracticeSettingsDialog({ open, onOpenChange, onResetLayout, settings, onChange }: PracticeSettingsDialogProps) {
  const [section, setSection] = useState<Section>("layout");
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent aria-describedby={undefined} className="flex max-h-dvh flex-col gap-0 overflow-hidden p-0 sm:max-w-3xl sm:flex-row">
        <nav aria-label="Settings sections" className="flex shrink-0 flex-col gap-3 border-b border-border bg-muted/50 p-3 sm:w-52 sm:border-b-0 sm:border-r">
          <DialogTitle className="px-2 pt-1">Settings</DialogTitle>
          <div className="flex gap-1 overflow-x-auto sm:flex-col">
            {SECTIONS.map(({ value, label, icon: Icon }) => (
              <Button aria-current={section === value ? "page" : undefined}
                className={cn("shrink-0 justify-start gap-2.5", section === value ? "bg-muted text-foreground" : "text-muted-foreground")}
                key={value}
                type="button"
                variant="ghost"
                onClick={() => setSection(value)}
              >
                <Icon aria-hidden className="h-4 w-4" />{label}
              </Button>
            ))}
          </div>
        </nav>
        <div className="flex min-h-96 min-w-0 flex-1 flex-col gap-5 overflow-y-auto p-6 pt-14">
          {section === "layout" && <PracticeLayoutSettings settings={settings} onChange={onChange} onReset={onResetLayout} />}
          {section === "editor" && <PracticeEditorSettings settings={settings} onChange={onChange} />}
          {section === "shortcuts" && <PracticeShortcutSettings settings={settings} onChange={onChange} />}
          {section === "timer" && <PracticeTimerSettings settings={settings} onChange={onChange} />}
        </div>
      </DialogContent>
    </Dialog>
  );
}
