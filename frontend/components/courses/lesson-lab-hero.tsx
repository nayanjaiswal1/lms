"use client"

import { useRouter } from "next/navigation"
import { Terminal, Clock, CheckSquare, Loader2 } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { LabReadinessInline } from "@/components/labs/lab-readiness-inline"
import { useLessonLab } from "@/components/courses/lesson-lab-provider"

interface LessonLabHeroProps {
  /** The lesson page's own title — when it matches the lab's title (the
   * common case: one lab per lesson, same name), the not-started card skips
   * its own heading instead of repeating a title already visible above it. */
  pageTitle?: string
}

// Rendered once, immediately before the first [[lab-task:N]] marker in the
// lesson body — the Google Cloud Skills Boost equivalent of the top
// "instance details" panel that precedes the per-task check cards.
export function LessonLabHero({ pageTitle }: LessonLabHeroProps = {}) {
  const router = useRouter()
  const { lab, initialSession, isStarting, isOtherLabActive, handleStart } = useLessonLab()

  if (initialSession?.session.status === "provisioning") {
    return (
      <LabReadinessInline
        sessionId={initialSession.session.id}
        onFailed={() => router.refresh()}
        onReady={() => router.refresh()}
      />
    )
  }

  // Once running, the workspace and the floating session pill (status, tasks, timer, End Lab) live in
  // <LessonLabWorkspacePane>, so the hero has nothing left to show.
  if (initialSession && (initialSession.session.status === "running" || initialSession.session.status === "paused")) {
    return null
  }

  const totalPoints = lab.tasks.reduce((s, t) => s + t.points, 0)

  return (
    <div className="card-base flex flex-col gap-3 p-4">
      {/* lab_type now shown in the lesson header's badge row (page.tsx
          moduleMeta) instead — duration stays here rather than joining it
          up there, since the header already has the lesson's own estimated
          reading-time clock badge; two clock badges with different meanings
          but often the same number read as one duplicated fact. */}
      <div className="flex flex-wrap items-center gap-1.5">
        <Badge variant="secondary">
          <Clock aria-hidden className="mr-1 h-3 w-3" />{lab.max_duration} min
        </Badge>
        <Badge variant="secondary">
          <CheckSquare aria-hidden className="mr-1 h-3 w-3" />{lab.tasks.length} tasks
        </Badge>
        {totalPoints > 0 && <Badge variant="secondary">{totalPoints} pts</Badge>}
      </div>
      <div className="flex flex-col gap-1">
        {lab.title !== pageTitle && (
          <h3 className="text-sm font-semibold text-foreground">{lab.title}</h3>
        )}
        {lab.description && (
          <p className="text-xs leading-relaxed text-muted-foreground">{lab.description}</p>
        )}
      </div>
      <Button className="w-full" disabled={isStarting} onClick={handleStart}>
        {isStarting ? (
          <Loader2 aria-hidden className="mr-2 h-4 w-4 animate-spin" />
        ) : (
          <Terminal aria-hidden className="mr-2 h-4 w-4" />
        )}
        {isStarting ? "Starting…" : isOtherLabActive ? "Another lab is active" : "Launch Lab"}
      </Button>
    </div>
  )
}
