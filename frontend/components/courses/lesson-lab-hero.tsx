"use client"

import { useRouter } from "next/navigation"
import { Terminal, Timer, CheckSquare, Loader2 } from "lucide-react"
import { Badge } from "@nayanjaiswal1/kit/ui/badge"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { LabReadinessInline } from "@/components/labs/lab-readiness-inline"
import { useLessonLab } from "@/components/courses/lesson-lab-provider"
import { showLabFailedToast } from "@/lib/labs/lab-failed-toast"

interface LessonLabHeroProps {
  pageTitle?: string
}

export function LessonLabHero({ pageTitle }: LessonLabHeroProps = {}) {
  const router = useRouter()
  const { lab, initialSession, isStarting, isOtherLabActive, handleStart } = useLessonLab()

  if (initialSession?.session.status === "provisioning") {
    return (
      <LabReadinessInline
        sessionId={initialSession.session.id}
        onFailed={(message) => {
          showLabFailedToast(initialSession.session.id, message, handleStart)
          router.refresh()
        }}
        onReady={() => router.refresh()}
      />
    )
  }

  if (initialSession && (initialSession.session.status === "running" || initialSession.session.status === "paused")) {
    return null
  }

  const totalPoints = lab.tasks.reduce((s, t) => s + t.points, 0)

  return (
    <div className="card-base flex flex-col gap-3 p-4">
      <div className="flex flex-wrap items-center gap-1.5">
        <Badge variant="secondary">
          <Timer aria-hidden className="mr-1 h-3 w-3" />{lab.max_duration} min limit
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
