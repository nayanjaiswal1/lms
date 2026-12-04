import { cn } from "@/lib/utils"

interface PrefRowProps {
  label: string
  description?: string
  labelId: string
  stacked?: boolean
  children: React.ReactNode
}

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
