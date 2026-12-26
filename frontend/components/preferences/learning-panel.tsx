import { Check } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Label } from "@nayanjaiswal1/kit/ui/label"
import { RadioGroup, RadioGroupItem } from "@nayanjaiswal1/kit/ui/radio-group"
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@nayanjaiswal1/kit/ui/select"
import { SettingsSection } from "@/components/profile/settings-section"
import { PrefRow } from "@/components/preferences/pref-row"
import { SegmentedOption } from "@/components/preferences/segmented-option"
import {
  EXPERIENCE_LEVEL_OPTIONS,
  LEARNING_DOMAIN_OPTIONS,
  LEARNING_GOAL_OPTIONS,
  LEARNING_STYLE_OPTIONS,
} from "@/lib/constants"
import type { PreferenceValues } from "@/lib/preferences/types"
import { useI18n } from "@/lib/i18n/context"

interface LearningPanelProps {
  values: PreferenceValues
  onChange: (changes: Partial<PreferenceValues>) => void
}

const CHIP =
  "inline-flex min-h-9 items-center gap-1.5 rounded-full border border-border px-3.5 text-sm transition-colors duration-fast ease-smooth hover:bg-muted aria-pressed:border-primary aria-pressed:bg-primary/5"

const STYLE_TILE =
  "flex min-h-11 cursor-pointer items-center gap-2.5 rounded-md border border-border px-3 text-sm font-medium transition-colors duration-fast ease-smooth hover:bg-muted has-[[data-state=checked]]:border-primary has-[[data-state=checked]]:bg-primary/5"

export function LearningPanel({ values, onChange }: LearningPanelProps) {
  const { t } = useI18n()
  const topics = values.topics_interest
  const toggleTopic = (topic: string) =>
    onChange({ topics_interest: topics.includes(topic) ? topics.filter((id) => id !== topic) : [...topics, topic] })

  return (
    <SettingsSection
      description={t("We use these to pick courses and shape your AI roadmap.")}
      id="learning"
      title={t("Learning")}
    >
      <div className="divide-y divide-border">
        <PrefRow label={t("Experience level")} labelId="pref-experience">
          <SegmentedOption
            itemWidth="7rem"
            labelId="pref-experience"
            options={EXPERIENCE_LEVEL_OPTIONS}
            value={values.experience_level}
            onChange={(experience_level) => onChange({ experience_level })}
          />
        </PrefRow>

        <PrefRow description={t("What you are working towards right now.")} label={t("Goal")} labelId="pref-goal">
          <Select value={values.learning_goal ?? undefined} onValueChange={(learning_goal) => onChange({ learning_goal })}>
            <SelectTrigger aria-labelledby="pref-goal" className="w-full sm:w-64">
              <SelectValue placeholder={t("Choose a goal")} />
            </SelectTrigger>
            <SelectContent>
              {LEARNING_GOAL_OPTIONS.map((o) => (
                <SelectItem key={o.value} value={o.value}>{t(o.label)}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </PrefRow>

        <PrefRow
          description={topics.length ? t("{count} selected", { count: topics.length }) : t("Pick every area you want content for.")}
          label={t("Topics")}
          labelId="pref-topics"
          stacked
        >
          <fieldset aria-labelledby="pref-topics" className="flex flex-wrap gap-2">
            {LEARNING_DOMAIN_OPTIONS.map((d) => (
              <Button
                aria-pressed={topics.includes(d.value)}
                className={CHIP}
                key={d.value}
                type="button"
                variant="unstyled"
                onClick={() => toggleTopic(d.value)}
              >
                {topics.includes(d.value) && <Check aria-hidden className="size-3.5" />}
                {t(d.label)}
              </Button>
            ))}
          </fieldset>
        </PrefRow>

        <PrefRow description={t("How you like to learn new material.")} label={t("Learning style")} labelId="pref-style" stacked>
          <RadioGroup
            aria-labelledby="pref-style"
            className="grid grid-cols-2 gap-2 sm:grid-cols-4"
            value={values.preferred_learning_style ?? ""}
            onValueChange={(preferred_learning_style) => onChange({ preferred_learning_style })}
          >
            {LEARNING_STYLE_OPTIONS.map((o) => (
              <Label className={STYLE_TILE} htmlFor={`style-${o.value}`} key={o.value}>
                <RadioGroupItem id={`style-${o.value}`} value={o.value} />
                {t(o.label)}
              </Label>
            ))}
          </RadioGroup>
        </PrefRow>
      </div>
    </SettingsSection>
  )
}
