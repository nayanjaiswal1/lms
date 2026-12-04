"use client"

import { useState } from "react"
import Link from "next/link"
import { usePathname } from "next/navigation"
import { Loader2, Play, Square } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { toast } from "sonner"
import { cn } from "@/lib/utils"
import { endLabSessionAction } from "@/app/(app)/labs/[labId]/actions"
import { LabSessionPill } from "@/components/labs/lab-session-pill"
import { LabTimer } from "@/components/labs/lab-timer"
import { useLabProvisioning } from "@/lib/labs/provisioning-context"
import { isLabSessionAlreadyEnded } from "@/lib/labs"
import { LAB_TYPE_ICONS } from "@/lib/labs/lab-type-ui"
import { ACTIVE_LAB_PILL_COPY as COPY } from "@/lib/constants"
import ROUTES, { isProctoredAssessmentRoute } from "@/lib/routes"

const STATUS_LABELS: Record<string, string> = {
  running: "Running",
  paused: "Paused",
}

// Persistent surface for the user's one active lab session — the backend
// allows only one at a time (labs.Service.StartSession). Seeded from the
// server via LabProvisioningProvider's initialSession (getActiveLabSession),
// so a lab left running stays resumable or endable across a page refresh or
// a fresh login, not just something remembered in this browser tab.
// Provisioning sessions are owned by LabProvisioningWatcher's toast instead —
// this only renders once there's something to resume or close. Hidden while
// the user is already on that session's own page — the lab environment there
// has its own end/pause controls, so a duplicate floating bar is just clutter.
// Same for a lesson embedding the lab.
//
// It is the same pill the lesson's docked console shows (LabSessionPill), so a
// running lab looks and moves the same on every page; here it also names the lab
// and offers Resume.
export function ActiveLabsBar() {
  const { session, clear, currentPageLabId } = useLabProvisioning()
  const [isEnding, setIsEnding] = useState(false)
  const [isExpanded, setIsExpanded] = useState(false)
  const pathname = usePathname()

  if (!session || session.status === "provisioning") return null
  if (pathname === ROUTES.labSession(session.session_id) || isProctoredAssessmentRoute(pathname)) return null
  // A lesson that embeds this lab shows its own floating pill (status, timer, End Lab), so this one would be a duplicate.
  if (session.lab_id === currentPageLabId) return null

  const Icon = LAB_TYPE_ICONS[session.lab_type]
  const isRunning = session.status === "running"
  const statusLabel = STATUS_LABELS[session.status] ?? session.status

  const handleEnd = async () => {
    setIsEnding(true)
    const result = await endLabSessionAction(session.session_id)
    if (result.error && !isLabSessionAlreadyEnded(result.code)) {
      toast.error(result.error)
      setIsEnding(false)
      return
    }
    clear(session.session_id)
    toast.success("Lab session ended.")
  }

  // By default only the lab's icon (with a status dot) floats here; a click opens the details.
  if (!isExpanded) {
    return (
      <LabSessionPill className="above-bottom-nav flex h-12 w-12 justify-center rounded-full p-1" movable={false}>
        <Button
          aria-expanded={false}
          aria-label={`${session.lab_title} lab is ${statusLabel.toLowerCase()} — show controls`}
          className="relative h-10 w-10 rounded-full"
          size="icon"
          title={session.lab_title}
          variant="ghost"
          onClick={() => setIsExpanded(true)}
        >
          <Icon aria-hidden className={cn("h-5 w-5", isRunning ? "text-success" : "text-warning")} />
          <span
            aria-hidden
            className={cn(
              "absolute -bottom-0.5 -right-0.5 h-2.5 w-2.5 rounded-full ring-2 ring-secondary",
              isRunning ? "bg-success animate-pulse" : "bg-warning",
            )}
          />
        </Button>
      </LabSessionPill>
    )
  }

  return (
    // Visible on every viewport here (the lesson's copy is desktop-only); above the mobile bottom-nav.
    <LabSessionPill className="above-bottom-nav flex h-auto py-3.5">
      <Button
        aria-expanded
        aria-label={COPY.COLLAPSE_LABEL}
        className={cn(
          "h-10 w-10 shrink-0 rounded-lg",
          isRunning
            ? "bg-success/10 text-success hover:bg-success/20"
            : "bg-warning/10 text-warning hover:bg-warning/20",
        )}
        size="icon"
        title={COPY.COLLAPSE_LABEL}
        variant="ghost"
        onClick={() => setIsExpanded(false)}
      >
        <Icon aria-hidden className="h-5 w-5" />
      </Button>
      <div className="flex min-w-0 flex-col gap-3">
        <p
          className="max-w-48 truncate text-sm font-semibold leading-none text-foreground sm:max-w-64"
          title={session.lab_title}
        >
          {session.lab_title}
        </p>
        <div className="flex items-center gap-2.5">
          <output
            className={cn(
              "flex items-center gap-1.5 rounded-full px-2 py-0.5 text-xs font-medium",
              isRunning ? "bg-success/10 text-success" : "bg-warning/10 text-warning",
            )}
          >
            <span aria-hidden className={cn("h-1.5 w-1.5 rounded-full bg-current", isRunning && "animate-pulse")} />
            {statusLabel}
          </output>
          <LabTimer expiresAt={session.expires_at} onExpired={handleEnd} />
          <div className="ml-auto flex items-center gap-1.5 pl-2">
            <Button asChild className="h-7 w-20 px-2.5 text-xs" size="sm" title={COPY.RESUME_LABEL}>
              <Link href={ROUTES.labSession(session.session_id)}>
                <Play aria-hidden className="h-3.5 w-3.5" />
                {COPY.RESUME}
              </Link>
            </Button>
            <Button
              className="h-7 w-20 border-destructive/40 px-2.5 text-xs text-destructive hover:bg-destructive/10 hover:text-destructive"
              disabled={isEnding}
              size="sm"
              title={COPY.STOP_LABEL}
              variant="outline"
              onClick={handleEnd}
            >
              {isEnding ? (
                <Loader2 aria-hidden className="h-3.5 w-3.5 animate-spin" />
              ) : (
                <Square aria-hidden className="h-3.5 w-3.5" />
              )}
              {COPY.STOP}
            </Button>
          </div>
        </div>
      </div>
    </LabSessionPill>
  )
}
