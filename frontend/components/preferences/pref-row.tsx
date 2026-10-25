import { cn } from "@/lib/utils"

interface PrefRowProps {
  label: string
  description?: string
  /** `id` of the control (or its group) this row labels. */
  labelId: string
  /** Put the control under the text instead of beside it (wide controls such as chip lists). */
  stacked?: boolean
  children: React.ReactNode
}

/** One setting: name and one-line explanation on the left, its control on the right. */
export function PrefRow({ label, description, labelId, stacked, children }: PrefRowProps) {
  return (
    <div
      className={cn(
        "flex flex-col gap-3 py-4 first:pt-0 last:pb-0",
        !stacked && "sm:flex-row sm:items-center sm:justify-between sm:gap-8",
      )}
    >
      <div className="min-w-0 space-y-0.5 sm:max-w-sm">
        <p className="text-sm font-medium text-foreground" id={labelId}>{label}</p>
        {description && <p className="text-xs text-muted-foreground">{description}</p>}
      </div>
      <div className={cn("min-w-0", !stacked && "sm:shrink-0")}>{children}</div>
    </div>
  )
}
