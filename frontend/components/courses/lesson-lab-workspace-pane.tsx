"use client"

import { useRouter } from "next/navigation"
import { LogOut } from "lucide-react"
import { Button } from "@/components/ui/button"
import { LabTimer } from "@/components/labs/lab-timer"
import { LabWorkspaceContent } from "@/components/labs/lab-workspace-content"
import { useLessonLab } from "@/components/courses/lesson-lab-provider"
import ROUTES from "@/lib/routes"

// Running-lab counterpart to LessonLabHero: the terminal, docked to the bottom
// of the window under the lesson, with the lab's timer and End Lab in its
// header so they stay usable however far the lesson is scrolled.
export function LessonLabWorkspacePane() {
  const router = useRouter()
  const { lab, initialSession, isEnding, handleEnd, setVerifyBridge } = useLessonLab()

  if (!initialSession) return null

  return (
    <LabWorkspaceContent
      consoleActions={
        <div className="flex items-center gap-3">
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
      lab={lab}
      session={initialSession.session}
      onLogin={() => router.push(ROUTES.LOGIN)}
      onVerifyStateChange={setVerifyBridge}
    />
  )
}
