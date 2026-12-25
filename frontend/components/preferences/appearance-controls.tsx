import { PrefRow } from "@/components/preferences/pref-row"
import { SegmentedOption } from "@/components/preferences/segmented-option"
import { Check } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { Input } from "@nayanjaiswal1/kit/ui/input"
import { Label } from "@nayanjaiswal1/kit/ui/label"
import { RadioGroup, RadioGroupItem } from "@nayanjaiswal1/kit/ui/radio-group"
import { Slider } from "@nayanjaiswal1/kit/ui/slider"
import { isCustomAccent } from "@/lib/ui-accent"
import {
  UI_ACCENT_OPTIONS,
  UI_FONT_OPTIONS,
  UI_FONT_SIZE_MAX,
  UI_FONT_SIZE_MIN,
  UI_FONT_SIZE_PRESETS,
  UI_LEADING_OPTIONS,
  UI_MOTION_OPTIONS,
  UI_NAV_OPTIONS,
  UI_RADIUS_OPTIONS,
  UI_THEME_OPTIONS,
  type UiFont,
  type UiPreferences,
} from "@/lib/constants"
import { useI18n } from "@/lib/i18n/context"

export interface AppearanceDraft extends UiPreferences {
  theme: string
}

interface AppearanceControlsProps {
  draft: AppearanceDraft
  onChange: (changes: Partial<AppearanceDraft>) => void
}

const FONT_TILE =
  "flex min-h-14 cursor-pointer items-center gap-3 rounded-md border border-border px-3 transition-colors duration-fast ease-smooth hover:bg-muted has-[[data-state=checked]]:border-primary has-[[data-state=checked]]:bg-primary/5"

interface AccentSwatchProps {
  active: boolean
  color: string
  label: string
  onSelect: () => void
}

function AccentSwatch({ active, color, label, onSelect }: AccentSwatchProps) {
  return (
    <Button
      aria-label={label}
      aria-pressed={active}
      className="size-9 rounded-full border border-border p-0 aria-pressed:ring-2 aria-pressed:ring-primary aria-pressed:ring-offset-2 aria-pressed:ring-offset-background"
      title={label}
      type="button"
      variant="unstyled"
      onClick={onSelect}
    >
      <span className="flex size-full items-center justify-center rounded-full text-background" style={{ backgroundColor: color }}>
        {active && <Check aria-hidden className="size-4" />}
      </span>
    </Button>
  )
}

const GROUP = "text-xs font-semibold text-muted-foreground"

export function AppearanceControls({ draft, onChange }: AppearanceControlsProps) {
  const { t } = useI18n()
  return (
    <div className="space-y-6">
      <section aria-labelledby="ap-text" className="space-y-1">
        <h3 className={GROUP} id="ap-text">{t("Text")}</h3>
        <div className="divide-y divide-border">
          <PrefRow description={t("Scales the whole interface.")} label={t("Text size")} labelId="ap-size" stacked>
            <div className="flex flex-wrap items-center gap-4">
              <Slider
                className="min-w-40 flex-1"
                max={UI_FONT_SIZE_MAX}
                min={UI_FONT_SIZE_MIN}
                step={1}
                thumbLabel={t("Text size in pixels")}
                value={[draft.fontSize]}
                onValueChange={([fontSize]) => onChange({ fontSize })}
              />
              <output className="w-12 text-end text-sm font-medium tabular-nums" htmlFor="ap-size">{draft.fontSize} px</output>
              {UI_FONT_SIZE_PRESETS.map((p) => (
                <Button
                  aria-pressed={draft.fontSize === p.value}
                  key={p.value}
                  size="sm"
                  type="button"
                  variant={draft.fontSize === p.value ? "secondary" : "outline"}
                  onClick={() => onChange({ fontSize: p.value })}
                >
                  {t(p.label)}
                </Button>
              ))}
            </div>
          </PrefRow>
          <PrefRow label={t("Font")} labelId="ap-font" stacked>
            <RadioGroup
              aria-labelledby="ap-font"
              className="grid grid-cols-2 gap-2 sm:grid-cols-4"
              value={draft.font}
              onValueChange={(font) => onChange({ font: font as UiFont })}
            >
              {UI_FONT_OPTIONS.map((o) => (
                <Label className={FONT_TILE} htmlFor={`ap-font-${o.value}`} key={o.value}>
                  <RadioGroupItem id={`ap-font-${o.value}`} value={o.value} />
                  <span className="min-w-0">
                    <span className="block text-lg leading-none" style={{ fontFamily: o.sample }}>Aa</span>
                    <span className="block truncate text-xs font-normal text-muted-foreground">{t(o.label)}</span>
                  </span>
                </Label>
              ))}
            </RadioGroup>
          </PrefRow>
          <PrefRow description={t("Lessons and notes.")} label={t("Line spacing")} labelId="ap-leading">
            <SegmentedOption
              itemWidth="5rem"
              labelId="ap-leading"
              options={UI_LEADING_OPTIONS}
              value={draft.leading}
              onChange={(leading) => onChange({ leading: leading as UiPreferences["leading"] })}
            />
          </PrefRow>
        </div>
      </section>

      <section aria-labelledby="ap-look" className="space-y-1">
        <h3 className={GROUP} id="ap-look">{t("Look")}</h3>
        <div className="divide-y divide-border">
          <PrefRow description={t("This device only.")} label={t("Theme")} labelId="ap-theme">
            <SegmentedOption itemWidth="5rem" labelId="ap-theme" options={UI_THEME_OPTIONS} value={draft.theme} onChange={(theme) => onChange({ theme })} />
          </PrefRow>
          <PrefRow description={t("Buttons and highlights. Pick one or choose any color.")} label={t("Accent")} labelId="ap-accent" stacked>
            <fieldset aria-labelledby="ap-accent" className="flex flex-wrap items-center gap-2">
              {UI_ACCENT_OPTIONS.map((o) => (
                <AccentSwatch
                  active={draft.accent === o.value}
                  color={o.value === "ink" ? "hsl(var(--foreground))" : o.value === "amber" ? "#b83b0a" : o.value}
                  key={o.value}
                  label={t(o.label)}
                  onSelect={() => onChange({ accent: o.value })}
                />
              ))}
              <Label
                className="relative flex min-h-9 cursor-pointer items-center gap-2 rounded-full border border-border px-3 text-sm font-normal transition-colors duration-fast ease-smooth hover:bg-muted has-[:focus-visible]:ring-2 has-[:focus-visible]:ring-ring"
                htmlFor="ap-accent-custom"
              >
                <Input
                  className="size-5 cursor-pointer rounded-full border-0 bg-transparent p-0"
                  id="ap-accent-custom"
                  type="color"
                  value={isCustomAccent(draft.accent) ? draft.accent : "#2563eb"}
                  onChange={(e) => onChange({ accent: e.target.value.toLowerCase() })}
                />
                {isCustomAccent(draft.accent) ? draft.accent : t("Custom")}
              </Label>
            </fieldset>
          </PrefRow>
          <PrefRow description={t("Cards, inputs and buttons.")} label={t("Corners")} labelId="ap-radius">
            <SegmentedOption
              itemWidth="5rem"
              labelId="ap-radius"
              options={UI_RADIUS_OPTIONS}
              value={draft.radius}
              onChange={(radius) => onChange({ radius: radius as UiPreferences["radius"] })}
            />
          </PrefRow>
        </div>
      </section>

      <section aria-labelledby="ap-layout" className="space-y-1">
        <h3 className={GROUP} id="ap-layout">{t("Layout and motion")}</h3>
        <div className="divide-y divide-border">
          <PrefRow description={t("Where the main menu sits.")} label={t("Navigation")} labelId="ap-nav">
            <SegmentedOption
              itemWidth="5rem"
              labelId="ap-nav"
              options={UI_NAV_OPTIONS}
              value={draft.nav}
              onChange={(nav) => onChange({ nav: nav as UiPreferences["nav"] })}
            />
          </PrefRow>
          <PrefRow description={t("Animations and transitions.")} label={t("Motion")} labelId="ap-motion">
            <SegmentedOption
              itemWidth="6.5rem"
              labelId="ap-motion"
              options={UI_MOTION_OPTIONS}
              value={draft.motion}
              onChange={(motion) => onChange({ motion: motion as UiPreferences["motion"] })}
            />
          </PrefRow>
        </div>
      </section>
    </div>
  )
}
