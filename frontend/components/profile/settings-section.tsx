import { cn } from "@/lib/utils"

interface Props {
  id: string
  title: React.ReactNode
  description?: React.ReactNode
  action?: React.ReactNode
  className?: string
  children: React.ReactNode
}

export function SettingsSection({ id, title, description, action, className, children }: Props) {
  const headingId = `${id}-heading`
  return (
    <section aria-labelledby={headingId} className={cn("card-base p-6", className)}>
      <header className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1">
          <h2 className="subsection-title flex flex-wrap items-center gap-2 text-foreground" id={headingId}>
            {title}
          </h2>
          {description && <p className="text-sm text-muted-foreground">{description}</p>}
        </div>
        {action && <div className="shrink-0">{action}</div>}
      </header>
      <div className="mt-6">{children}</div>
    </section>
  )
}
