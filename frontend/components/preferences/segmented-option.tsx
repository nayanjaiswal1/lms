import { Button } from "@nayanjaiswal1/kit/ui/button"

interface SegmentedOptionProps {
  labelId: string
  options: readonly { label: string; value: string }[]
  /** Active value; null/undefined while none is chosen or it is not known yet. */
  value: string | null | undefined
  onChange: (value: string) => void
  /** Equal width for every item so the sliding pill (translateX(i * 100%)) lines up with the active one. */
  itemWidth?: string
}

export function SegmentedOption({ labelId, options, value, onChange, itemWidth = "5.5rem" }: SegmentedOptionProps) {
  const activeIndex = options.findIndex((o) => o.value === value)
  const width = { width: itemWidth } as const
  return (
    <fieldset aria-labelledby={labelId} className="segmented max-w-full">
      <span
        aria-hidden
        className="segmented-pill"
        style={{ "--i": Math.max(activeIndex, 0), ...width, display: activeIndex < 0 ? "none" : undefined } as React.CSSProperties}
      />
      {options.map((o) => (
        <Button
          aria-pressed={o.value === value}
          className="segmented-item text-sm"
          key={o.value}
          style={width}
          type="button"
          variant="unstyled"
          onClick={() => onChange(o.value)}
        >
          {o.label}
        </Button>
      ))}
    </fieldset>
  )
}
