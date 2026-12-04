import { Button } from "@nayanjaiswal1/kit/ui/button";
import { PracticeSettingRow } from "@/components/courses/practice-setting-row";
import type { PracticeSettingsSectionProps } from "@/components/courses/practice-settings-dialog";
import { cn } from "@/lib/utils";
import { PRACTICE_SETTINGS_DEFAULTS, type PracticeSettings } from "@/lib/courses/practice-settings";

interface PracticeLayoutSettingsProps extends PracticeSettingsSectionProps {
  onReset: () => void;
}

const PLACEMENTS: readonly { value: PracticeSettings["practice_buttons"]; label: string; mark: string }[] = [
  { value: "toolbar", label: "Toolbar", mark: "top-1 left-1/2 -translate-x-1/2" },
  { value: "editor", label: "Code Editor", mark: "bottom-2 right-2" },
];

export function PracticeLayoutSettings({ settings, onChange, onReset }: PracticeLayoutSettingsProps) {
  return (
    <>
      <PracticeSettingRow label="Default layout">
        <Button size="sm" type="button" variant="secondary"
          onClick={() => {
            onChange({
              practice_layout: PRACTICE_SETTINGS_DEFAULTS.practice_layout,
              practice_buttons: PRACTICE_SETTINGS_DEFAULTS.practice_buttons,
            });
            onReset();
          }}
        >
          Reset
        </Button>
      </PracticeSettingRow>
      <PracticeSettingRow label="Show Run / Submit buttons in">
        <div className="flex gap-4">
          {PLACEMENTS.map((p) => (
            <Button aria-pressed={settings.practice_buttons === p.value} className="flex h-auto flex-col items-center gap-2 p-0" key={p.value} type="button" variant="unstyled"
              onClick={() => onChange({ practice_buttons: p.value })}
            >
              <span aria-hidden className={cn("relative block h-16 w-28 rounded-lg border bg-muted", settings.practice_buttons === p.value ? "border-foreground" : "border-border")}>
                <span className={cn("absolute h-2 w-9 rounded-full bg-foreground", p.mark)} />
              </span>
              <span className={cn("text-sm", settings.practice_buttons === p.value ? "text-foreground" : "text-muted-foreground")}>{p.label}</span>
            </Button>
          ))}
        </div>
      </PracticeSettingRow>
    </>
  );
}
