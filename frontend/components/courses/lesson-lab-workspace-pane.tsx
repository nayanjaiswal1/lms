"use client"

import { useMemo } from "react"
import { useRouter } from "next/navigation"
import { CheckSquare, LogOut } from "lucide-react"
import { Button } from "@nayanjaiswal1/kit/ui/button"
import { LabTimer } from "@/components/labs/lab-timer"
import { LabWorkspaceContent } from "@/components/labs/lab-workspace-content"
import { useLessonLab } from "@/components/courses/lesson-lab-provider"
import ROUTES from "@/lib/routes"

// Running-lab counterpart to LessonLabHero: the terminal, docked to the bottom
// of the window under the lesson, with the lab's timer and End Lab in its
// header so they stay usable however far the lesson is scrolled.
export function LessonLabWorkspacePane() {
  const router = useRouter()
  const { lab, initialSession, isEnding, handleEnd, setVerifyBridge, verifyBridge } = useLessonLab()
  // The lesson docks every lab's terminal and lists its tasks inline in the lesson body, so whatever workspace
  // layout the lab authored (the default is the split Tasks + terminal one) must not decide the look here.
  const dockedLab = useMemo(() => ({ ...lab, layout: "console" as const }), [lab])

  if (!initialSession) return null

  return (
    <LabWorkspaceContent
      consoleActions={
        <div className="flex items-center gap-3">
          <span className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <CheckSquare aria-hidden className="h-3.5 w-3.5" />
            {verifyBridge?.completions.filter((c) => c.status === "passed").length ?? 0}/{lab.tasks.length} tasks
          </span>
          <span aria-hidden className="h-5 w-px bg-border" />
          <LabTimer expiresAt={initialSession.session.expires_at} onExpired={handleEnd} />
          <span aria-hidden className="h-5 w-px bg-border" />
          <Button className="h-8 text-destructive hover:text-destructive" disabled={isEnding} size="sm" variant="ghost" onClick={handleEnd}>
            <LogOut aria-hidden className="h-3.5 w-3.5" />
            {isEnding ? "Ending…" : "End Lab"}
          </Button>
        </div>
      }
      consoleMode="fixed"
      hideTaskChecklist
      initialCompletions={initialSession.task_completions}
      lab={dockedLab}
      session={initialSession.session}
      onLogin={() => router.push(ROUTES.LOGIN)}
      onVerifyStateChange={setVerifyBridge}
    />
  )
}
