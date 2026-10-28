import type { Metadata } from "next"
import { redirect } from "next/navigation"
import { Breadcrumb } from "@/components/shared/breadcrumb"
import { LAB_KIND_DEBRIEFS } from "@/components/labs/kinds/debrief-registry"
import { ClearActiveLabSession } from "@/components/labs/clear-active-lab-session"
import { ResultActivity } from "@/components/labs/result/result-activity"
import { ResultChecks } from "@/components/labs/result/result-checks"
import { ResultHeader } from "@/components/labs/result/result-header"
import { ResultMissedPoints } from "@/components/labs/result/result-missed-points"
import { ResultNext } from "@/components/labs/result/result-next"
import { FeedbackPrompt } from "@/components/feedback/feedback-prompt"
import { apiGet } from "@/lib/server/api"
import { getMyFeedback } from "@/lib/server/feedback"
import ROUTES from "@/lib/routes"
import { getResultOrigin } from "@/lib/labs/result-origin"
import { DEBUG_UI_MODE } from "@/lib/constants"
import type { ActivitySummary } from "@/lib/labs/kinds/debug-mission"
import type { Lab, GetSessionResponse } from "@/lib/labs"

export const metadata: Metadata = {
  title: "Lab Result",
  robots: { index: false, follow: false },
}

interface PageProps {
  params: Promise<{ sessionId: string }>
}

export default async function LabResultPage({ params }: PageProps) {
  const { sessionId } = await params
  const { session, task_completions, lab_ui } = await apiGet<GetSessionResponse>(`/api/labs/sessions/${sessionId}`)

  if (session.status === "provisioning" || session.status === "running" || session.status === "paused") {
    redirect(ROUTES.labSession(sessionId))
  }

  const lab = await apiGet<Lab>(`/api/labs/${session.lab_id}?task_version_id=${session.task_version_id}`)
  const completions = new Map(task_completions.map((c) => [c.task_id, c]))
  const required = lab.tasks.filter((t) => !t.is_optional)
  const requiredPassed = required.filter((t) => completions.get(t.task_id)?.status === "passed").length
  const didPass = required.length > 0 && requiredPassed === required.length

  // Kind labs (debug, ...) add a debrief once the session is completed.
  const Debrief = session.status === "completed" ? LAB_KIND_DEBRIEFS[lab.lab_type] : undefined

  const origin = await getResultOrigin(session.module_id)
  const myFeedback = await getMyFeedback("lab", session.lab_id).catch(() => null)
  // Mission attempts (new debug UI) also show what was recorded about them.
  const activity =
    lab_ui === DEBUG_UI_MODE.NEW && session.mission_started_at
      ? await apiGet<ActivitySummary>(`/api/labs/sessions/${sessionId}/activity`).catch(() => null)
      : null

  return (
    <main className="page-container flex max-w-4xl flex-col gap-6 pb-24">
      <Breadcrumb items={[{ label: origin.label, href: origin.href }, { label: "Result" }]} />
      <ClearActiveLabSession sessionId={sessionId} />
      <ResultHeader
        didPass={didPass}
        hintsUsed={task_completions.reduce((sum, c) => sum + c.hints_used, 0)}
        labType={lab.lab_type}
        maxScore={lab.tasks.reduce((s, t) => s + t.points, 0)}
        passedChecks={task_completions.filter((c) => c.status === "passed").length}
        score={session.score}
        session={session}
        title={lab.title}
        totalChecks={lab.tasks.length}
      />
      <ResultMissedPoints completions={completions} tasks={lab.tasks} />
      {lab.tasks.length > 0 && <ResultChecks completions={completions} tasks={lab.tasks} />}
      {activity && <ResultActivity summary={activity} />}
      {Debrief && <Debrief sessionId={sessionId} />}
      <FeedbackPrompt alreadyResponded={myFeedback !== null} subjectId={session.lab_id} subjectType="lab" />
      <ResultNext labId={session.lab_id} origin={origin} />
    </main>
  )
}
