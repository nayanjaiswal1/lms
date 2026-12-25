import { Switch } from "@nayanjaiswal1/kit/ui/switch";
import { PracticeNumberSelect } from "@/components/courses/practice-number-select";
import { PracticeSettingRow } from "@/components/courses/practice-setting-row";
import type { PracticeSettingsSectionProps } from "@/components/courses/practice-settings-dialog";
import { EDITOR_FONT_SIZES, EDITOR_TAB_SIZES } from "@/lib/labs/editor-settings";

export function PracticeEditorSettings({ settings, onChange }: PracticeSettingsSectionProps) {
  return (
    <>
      <PracticeSettingRow label="Font size">
        <PracticeNumberSelect label="Font size" options={EDITOR_FONT_SIZES} unit="px" value={settings.practice_font_size}
          onChange={(v) => onChange({ practice_font_size: v })} />
      </PracticeSettingRow>
      <PracticeSettingRow label="Tab size">
        <PracticeNumberSelect label="Tab size" options={EDITOR_TAB_SIZES} unit="spaces" value={settings.practice_tab_size}
          onChange={(v) => onChange({ practice_tab_size: v })} />
      </PracticeSettingRow>
      <PracticeSettingRow label="Word wrap">
        <Switch aria-label="Word wrap" checked={settings.practice_word_wrap === "on"}
          onCheckedChange={(on) => onChange({ practice_word_wrap: on ? "on" : "off" })} />
      </PracticeSettingRow>
      <PracticeSettingRow label="Minimap">
        <Switch aria-label="Minimap" checked={settings.practice_minimap === "on"}
          onCheckedChange={(on) => onChange({ practice_minimap: on ? "on" : "off" })} />
      </PracticeSettingRow>
      <PracticeSettingRow label="Vim keys">
        <Switch aria-label="Vim keys" checked={settings.practice_vim === "on"}
          onCheckedChange={(on) => onChange({ practice_vim: on ? "on" : "off" })} />
      </PracticeSettingRow>
    </>
  );
}
