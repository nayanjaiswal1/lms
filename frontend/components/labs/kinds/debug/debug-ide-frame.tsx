"use client"

import { MonitorSmartphone, RefreshCw } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { DebugIdeUnavailable } from "@/components/labs/kinds/debug/debug-ide-unavailable"
import { Skeleton } from "@nayanjaiswal1/kit/ui/skeleton"
import { IconMessage } from "@nayanjaiswal1/kit/ui/icon-message"
import { useIdeFrameLoad } from "@/hooks/use-ide-frame-load"
import type { useLabIde } from "@/hooks/use-lab-ide"

interface DebugIdeFrameProps {
  ide: ReturnType<typeof useLabIde>
  sessionId: string
  labId: string
  reloaded: boolean
}

export function DebugIdeFrame({ ide, sessionId, labId, reloaded }: DebugIdeFrameProps) {
  const { ideUrl, refreshUrl, popOutUrl, hasError } = ide
  const { isReachable, isLoaded, reloadKey, gaveUp, onLoad, reload } = useIdeFrameLoad(ideUrl)
  const freshSrc = reloaded || reloadKey > 0

  return (
    <div className="flex h-full min-h-0 flex-col">
      <IconMessage className="bg-muted/50 md:hidden" icon={MonitorSmartphone} variant="strip">
        The IDE works best on a larger screen. Pop it out into its own tab for more room.
      </IconMessage>

      <div className="relative min-h-0 flex-1 bg-background">
        {hasError ? (
          <DebugIdeUnavailable labId={labId} sessionId={sessionId} onRetry={ide.retry} />
        ) : (
          <>
            {ideUrl && isReachable && (
              <iframe
                allow="clipboard-read; clipboard-write"
                className="h-full w-full border-0 bg-background"
                key={reloadKey}
                sandbox="allow-scripts allow-same-origin allow-forms allow-popups allow-modals allow-downloads"
                src={freshSrc ? (popOutUrl ?? ideUrl) : ideUrl}
                title="Browser IDE"
                onLoad={(e) => {
                  onLoad()
                  e.currentTarget.focus()
                }}
              />
            )}
            {!isLoaded && (
              <output
                aria-live="polite"
                className="absolute inset-0 flex flex-col items-center justify-center gap-3 bg-background"
              >
                {gaveUp ? (
                  <>
                    <p className="text-sm text-muted-foreground">The IDE did not start.</p>
                    <Button size="sm" variant="outline" onClick={reload}>
                      <RefreshCw aria-hidden className="mr-1.5 h-3.5 w-3.5" />
                      Reload IDE
                    </Button>
                  </>
                ) : (
                  <>
                    <Skeleton className="h-2 w-40" />
                    <p className="text-sm text-muted-foreground">Starting your IDE…</p>
                  </>
                )}
              </output>
            )}
          </>
        )}
      </div>

      {refreshUrl && (
        <iframe
          aria-hidden
          className="hidden"
          src={refreshUrl}
          tabIndex={-1}
          title="IDE session refresh"
        />
      )}
    </div>
  )
}
