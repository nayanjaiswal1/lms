import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import { PracticeSettingRow } from "@/components/courses/practice-setting-row";
import type { PracticeSettingsSectionProps } from "@/components/courses/practice-settings-dialog";
import { PRACTICE_EDITOR_SHORTCUTS, PRACTICE_SHORTCUTS, type PracticeShortcut } from "@/lib/courses/practice-shortcuts";

const GROUPS: readonly { title: string; shortcuts: readonly Pick<PracticeShortcut, "label" | "keys">[] }[] = [
  { title: "Workspace", shortcuts: PRACTICE_SHORTCUTS },
  { title: "Code editor", shortcuts: PRACTICE_EDITOR_SHORTCUTS },
];

export function PracticeShortcutSettings({ settings, onChange }: PracticeSettingsSectionProps) {
  return (
    <>
      <PracticeSettingRow label="Workspace shortcuts">
        <Switch aria-label="Workspace shortcuts" checked={settings.practice_shortcuts === "on"}
          onCheckedChange={(on) => onChange({ practice_shortcuts: on ? "on" : "off" })} />
      </PracticeSettingRow>
      {GROUPS.map((group) => (
        <section className="flex flex-col gap-2.5" key={group.title}>
          <h3 className="text-sm font-semibold text-muted-foreground">{group.title}</h3>
          {group.shortcuts.map((s) => (
            <div className="flex items-center justify-between gap-3 text-sm" key={s.label}>
              <span>{s.label}</span>
              <span className="flex shrink-0 gap-1">
                {s.keys.map((k) => (
                  <kbd className="rounded border border-border bg-muted px-1.5 py-0.5 font-mono text-sm" key={k}>{k}</kbd>
                ))}
              </span>
            </div>
          ))}
        </section>
      ))}
    </>
  );
}
