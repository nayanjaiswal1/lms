import { cn } from "@/lib/utils"
import type { UiPreferences } from "@/lib/constants"

interface InterfacePreviewProps {
  /** Larger text sizes give the rows more air. */
  roomy: boolean
  nav: UiPreferences["nav"]
}

/**
 * A miniature of the app that follows the choices beside it: navigation moves
 * between the side and the top, density tightens or loosens the rows, and the
 * accent and theme come for free because it is drawn with the real tokens.
 */
export function InterfacePreview({ roomy, nav }: InterfacePreviewProps) {
  const top = nav === "top"
  return (
    <div
      aria-hidden
      className={cn(
        "flex h-32 select-none overflow-hidden rounded-lg border border-border bg-background",
        top && "flex-col",
      )}
    >
      <div
        className={cn(
          "flex shrink-0 gap-1.5 border-border bg-card p-2 transition-all duration-normal ease-smooth motion-reduce:transition-none",
          top ? "h-8 items-center border-b" : "w-12 flex-col border-r",
        )}
      >
        <span className="h-3.5 w-3.5 shrink-0 rounded-sm bg-primary" />
        {[0, 1, 2].map((i) => (
          <span className={cn("rounded-full bg-muted", top ? "h-1.5 w-8" : "h-1.5 w-full")} key={i} />
        ))}
      </div>
      <div
        className={cn(
          "flex min-w-0 flex-1 flex-col p-3 transition-all duration-normal ease-smooth motion-reduce:transition-none",
          roomy ? "gap-3" : "gap-1.5",
        )}
      >
        <span className="h-2 w-2/5 rounded-full bg-foreground/80" />
        {[0, 1, 2].map((i) => (
          <span className="flex items-center gap-2 rounded-md border border-border bg-card px-2 py-1" key={i}>
            <span className="h-1.5 flex-1 rounded-full bg-muted" />
            {i === 0 && <span className="h-2.5 w-8 rounded-full bg-primary" />}
          </span>
        ))}
      </div>
    </div>
  )
}
