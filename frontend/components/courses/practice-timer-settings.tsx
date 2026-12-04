import { Hourglass, Timer } from "lucide-react";
import { Segmented, type SegmentedOption } from "@nayanjaiswal1/kit/ui/segmented";
import { PracticeNumberSelect } from "@/components/courses/practice-number-select";
import { PracticeSettingRow } from "@/components/courses/practice-setting-row";
import type { PracticeSettingsSectionProps } from "@/components/courses/practice-settings-dialog";
import { PRACTICE_TIMER_MINUTES, type PracticeSettings } from "@/lib/courses/practice-settings";

const MODES: readonly SegmentedOption<PracticeSettings["practice_timer"]>[] = [
  { value: "stopwatch", label: "Stopwatch", icon: Timer },
  { value: "countdown", label: "Countdown", icon: Hourglass },
];

export function PracticeTimerSettings({ settings, onChange }: PracticeSettingsSectionProps) {
  return (
    <>
      <PracticeSettingRow label="Timer type">
        <Segmented ariaLabel="Timer type" itemWidth="8rem" options={MODES} showLabels value={settings.practice_timer}
          onChange={(v) => onChange({ practice_timer: v })} />
      </PracticeSettingRow>
      {settings.practice_timer === "countdown" && (
        <PracticeSettingRow label="Countdown length">
          <PracticeNumberSelect label="Countdown length" options={PRACTICE_TIMER_MINUTES} unit="min" value={settings.practice_timer_minutes}
            onChange={(v) => onChange({ practice_timer_minutes: v })} />
        </PracticeSettingRow>
      )}
      <p className="text-sm text-muted-foreground">The timer is only for you. Nothing is locked or submitted when it runs out.</p>
    </>
  );
}
